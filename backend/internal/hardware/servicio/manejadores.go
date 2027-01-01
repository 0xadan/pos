package servicio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
)

// Eventos que consume hardware (los publican pos y contabilidad; ADR 0018,
// ADR 0019).
const (
	EventoCajonAperturaPedida   = "CajonAperturaPedida"
	EventoTicketImpresionPedida = "TicketImpresionPedida"
	EventoCajaImpresionPedida   = "CajaImpresionPedida"
)

// Tipos de impreso de CajaImpresionPedida (los mismos que contabilidad).
const (
	impresoMovimiento = "MOVIMIENTO"
	impresoCierreX    = "CIERRE_X"
	impresoCierreZ    = "CIERRE_Z"
	impresoCobroCC    = "COBRO_CC"
)

// MaxIntentosImpresora es el tope de respaldo del outbox; la ventana corta
// antes (unos 5 intentos del pulso y 6 del ticket).
const MaxIntentosImpresora = 8

// Dependencias de los manejadores de impresora y cajón.
type Dependencias struct {
	Impresora Impresora
	Fuente    FuenteTicket
	// FuenteCaja da los datos de los impresos de caja (T-PC1-18).
	FuenteCaja FuenteCaja
	// Facturas y Entrega son opcionales (T-PC3-06): con nil el ticket sale como en PC-1, sin espera ni facturas.
	Facturas FuenteFacturas
	Entrega  RegistroEntrega
	// Cobros da los datos del comprobante de un cobro de cuenta (T-NUE-43); nil = ese impreso se descarta.
	Cobros FuenteCobroCC
	// Sorteos da los cupones de un sorteo (T-NUE-161); nil = no hay manejador de cupones.
	Sorteos  FuenteCuponSorteo
	Avisador Avisador
	Comercio dominio.Comercio
	Config   dominio.ConfigImpresora
	Reloj    reloj.Reloj
	Log      *slog.Logger
}

func (d Dependencias) validar() error {
	switch {
	case d.Impresora == nil:
		return errors.New("hardware: falta la impresora")
	case d.Fuente == nil:
		return errors.New("hardware: falta la fuente de tickets")
	case d.FuenteCaja == nil:
		return errors.New("hardware: falta la fuente de caja")
	case d.Avisador == nil:
		return errors.New("hardware: falta el avisador")
	case d.Reloj == nil:
		return errors.New("hardware: falta el reloj")
	}
	if err := d.Config.Validar(); err != nil {
		return fmt.Errorf("hardware: impresora.json: %w", err)
	}
	if err := d.Comercio.Validar(); err != nil {
		return fmt.Errorf("hardware: comercio.json: %w", err)
	}
	return nil
}

// Manejadores son los manejadores de outbox de CajonAperturaPedida,
// TicketImpresionPedida y CajaImpresionPedida (RF-39, RN-13, RF-47, RNF-08).
// Los impresos de caja (ticket interno, Cierre X y Z) siguen la política del
// ticket: ventana de 120 s, reintento con cualquier error y dedup en memoria.
//
// Política (ADR 0018): si venció vence_en (o falta, o el payload es ilegible),
// PROCESADO sin efecto físico, Warn y aviso "descartado"; nunca ERROR. El pulso
// se reintenta solo con ErrNoEnviado (incierto o desconocido se descarta para
// no abrir dos veces); el ticket, con cualquier error. Los ids ya enviados o
// descartados se recuerdan en memoria para que una nueva entrega del mismo evento (falló el
// cierre) no imprima ni abra dos veces. Riesgo aceptado: tras un reinicio o
// una escritura parcial puede salir un ticket (o medio) de más.
type Manejadores struct {
	d Dependencias
	// mu protege d.Comercio, d.Config y pulso, que cambian en caliente.
	mu     sync.RWMutex
	pulso  []byte
	cajon  *manejador
	ticket *manejador
	caja   *manejador
	cupon  *manejadorCupon
	// muAvisos protege avisos: cada objeto avisa con su propio cerrojo tomado.
	muAvisos sync.Mutex
	avisos   map[claveAviso]avisoDado
}

// NuevosManejadores valida las dependencias y arma los manejadores.
func NuevosManejadores(d Dependencias) (*Manejadores, error) {
	if err := d.validar(); err != nil {
		return nil, err
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	pulso, err := dominio.PulsoCajon(d.Config.CajonPin)
	if err != nil {
		return nil, fmt.Errorf("hardware: %w", err)
	}
	m := &Manejadores{d: d, pulso: pulso, avisos: map[claveAviso]avisoDado{}}
	m.cajon = &manejador{m: m, objeto: ObjetoCajon, estado: nuevoEstado()}
	m.ticket = &manejador{m: m, objeto: ObjetoTicket, estado: nuevoEstado()}
	m.caja = &manejador{m: m, objeto: ObjetoCaja, estado: nuevoEstado()}
	m.cupon = &manejadorCupon{m: m, enviados: map[int64]bool{}}
	return m, nil
}

// FijarComercio cambia el encabezado de los impresos siguientes (11.1).
func (m *Manejadores) FijarComercio(c dominio.Comercio) error {
	if err := c.Validar(); err != nil {
		return fmt.Errorf("hardware: comercio.json: %w", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.d.Comercio = c
	return nil
}

// FijarConfig cambia el ancho y el pin del cajón de los envíos siguientes (RF-39).
func (m *Manejadores) FijarConfig(c dominio.ConfigImpresora) error {
	if err := c.Validar(); err != nil {
		return fmt.Errorf("hardware: impresora.json: %w", err)
	}
	pulso, err := dominio.PulsoCajon(c.CajonPin)
	if err != nil {
		return fmt.Errorf("hardware: %w", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.d.Config, m.pulso = c, pulso
	return nil
}

// vigente es una foto de lo que cambia en caliente.
func (m *Manejadores) vigente() (dominio.Comercio, int, []byte) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.d.Comercio, m.d.Config.Columnas, m.pulso
}

// Cajon es el manejador de CajonAperturaPedida.
func (m *Manejadores) Cajon() outbox.Manejador { return m.cajon }

// Ticket es el manejador de TicketImpresionPedida.
func (m *Manejadores) Ticket() outbox.Manejador { return m.ticket }

// Caja es el manejador de CajaImpresionPedida.
func (m *Manejadores) Caja() outbox.Manejador { return m.caja }

// pedido es el payload de los tres eventos. El pulso de un movimiento de caja
// trae movimiento_id en lugar de venta_id; los impresos de caja, tipo,
// movimiento_id, movimiento_tipo, turno_id y hasta.
type pedido struct {
	VentaID        int64      `json:"venta_id"`
	DevolucionID   int64      `json:"devolucion_id"`
	NumeroTicket   int64      `json:"numero_ticket"`
	DispositivoID  int64      `json:"dispositivo_id"`
	Reimpresion    bool       `json:"reimpresion"`
	DesdeConsulta  bool       `json:"desde_consulta"`
	VenceEn        *time.Time `json:"vence_en"`
	Tipo           string     `json:"tipo"`
	MovimientoID   int64      `json:"movimiento_id"`
	MovimientoTipo string     `json:"movimiento_tipo"`
	TurnoID        int64      `json:"turno_id"`
	Hasta          *time.Time `json:"hasta"`
	// T-PC3-06: espera del CAE y solo-factura.
	FacturacionEventoID int64      `json:"facturacion_evento_id"`
	EsperaCAEHasta      *time.Time `json:"espera_cae_hasta"`
	ComprobanteID       int64      `json:"comprobante_id"`
	PagoID              int64      `json:"pago_id"`
	APedido             bool       `json:"a_pedido"`
}

// esperaCAEPaso es cada cuánto se vuelve a mirar si llegó el CAE mientras el ticket espera (RN-13, ADR 0043). Con
// EsperaFiscal, además, apenas termina una emisión (ADR 0074).
const esperaCAEPaso = 2 * time.Second

// ventanaMaxima es lo más lejos que puede vencer un pedido: la ventana más larga (120 s) y un minuto de tolerancia por los
// ajustes chicos del reloj.
const ventanaMaxima = 3 * time.Minute

// errEsperarCAE: el ticket espera al CAE; no es un error ni gasta intentos.
var errEsperarCAE = errors.New("hardware: esperando el CAE")

// marcaEntrega es lo que hay que marcar IMPRESO cuando cierra el evento. Se recuerda por id de evento para que, si
// el cierre falló y el evento vuelve, no se reimprima pero se devuelva el mismo Aplicar.
type marcaEntrega struct {
	ids          []int64
	sobrescribir bool
	vence        time.Time
}

// estado recuerda, por id de evento, lo resuelto (enviado o descartado) y lo
// que ya falló (para los avisos). Cada entrada vive hasta su vence_en:
// después, el evento se descarta por la ventana y no hace falta recordarlo.
type estado struct {
	mu        sync.Mutex
	resueltos map[int64]time.Time
	fallaron  map[int64]time.Time
	marcas    map[int64]marcaEntrega
	vistos    map[int64]visto
}

// visto recuerda cuándo se vio por primera vez un ticket que espera el CAE.
type visto struct{ primera, vence time.Time }

func nuevoEstado() *estado {
	return &estado{resueltos: map[int64]time.Time{}, fallaron: map[int64]time.Time{}, marcas: map[int64]marcaEntrega{}, vistos: map[int64]visto{}}
}

func (e *estado) podar(ahora time.Time) {
	for id, vence := range e.resueltos {
		if ahora.After(vence) {
			delete(e.resueltos, id)
		}
	}
	for id, vence := range e.fallaron {
		if ahora.After(vence) {
			delete(e.fallaron, id)
		}
	}
	for id, m := range e.marcas {
		if ahora.After(m.vence) {
			delete(e.marcas, id)
		}
	}
	for id, v := range e.vistos {
		if ahora.After(v.vence) {
			delete(e.vistos, id)
		}
	}
}

type manejador struct {
	m      *Manejadores
	objeto string
	estado *estado
}

// Manejar aplica la ventana, manda los bytes y decide si reintentar.
func (h *manejador) Manejar(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
	log := h.m.d.Log.With("evento_id", ev.ID, "tipo", ev.Tipo, "intento", ev.Intento)
	var p pedido
	if err := json.Unmarshal(ev.Payload, &p); err != nil {
		log.Warn("pedido de impresora ilegible: se descarta", "error", err)
		return outbox.Resultado{}, nil
	}
	if h.objeto == ObjetoCaja {
		log = log.With("impreso", p.Tipo, "movimiento_id", p.MovimientoID, "turno_id", p.TurnoID)
		switch p.Tipo {
		case impresoMovimiento, impresoCierreX, impresoCierreZ:
		case impresoCobroCC:
			if h.m.d.Cobros == nil {
				log.Warn("no hay fuente de cobros de cuenta: se descarta")
				return outbox.Resultado{}, nil
			}
		default:
			log.Warn("impreso de caja desconocido: se descarta")
			return outbox.Resultado{}, nil
		}
	} else {
		log = log.With("venta_id", p.VentaID, "devolucion_id", p.DevolucionID, "numero_ticket", p.NumeroTicket, "movimiento_id", p.MovimientoID, "pago_id", p.PagoID)
	}
	if p.VenceEn == nil || p.VenceEn.IsZero() {
		log.Warn("pedido de impresora sin vence_en: se descarta")
		return outbox.Resultado{}, nil
	}
	vence := p.VenceEn.UTC()

	h.estado.mu.Lock()
	defer h.estado.mu.Unlock()
	ahora := h.m.d.Reloj.Ahora().UTC()
	h.estado.podar(ahora)

	if _, ok := h.estado.resueltos[ev.ID]; ok {
		log.Info("pedido de impresora ya resuelto: no se repite")
		return h.aplicarMarca(ev.ID), nil
	}
	if !ahora.Before(vence) {
		log.Warn("pedido de impresora vencido: se descarta sin enviar", "vence_en", vence)
		h.descartar(ev.ID, vence, p)
		return outbox.Resultado{}, nil
	}
	if vence.Sub(ahora) > ventanaMaxima {
		// Se pidió con la hora de la PC adelantada y ya se corrigió (RNF-15): no se sabe de cuándo es, y el cajón no se
		// abre solo.
		log.Warn("pedido de impresora con una hora que no llegó: se descarta sin enviar", "vence_en", vence)
		h.descartar(ev.ID, ahora, p)
		return outbox.Resultado{}, nil
	}

	datos, marca, err := h.bytes(ctx, p, ev.ID, ahora, vence)
	if errors.Is(err, errEsperarCAE) {
		return outbox.Resultado{SeguirEn: esperaCAEPaso, EsperaFiscal: true}, nil
	}
	if err != nil {
		var permanente errPermanente
		if errors.As(err, &permanente) {
			log.Warn("no se pudo armar el ticket: se descarta", "error", err)
			h.descartar(ev.ID, vence, p)
			return outbox.Resultado{}, nil
		}
		h.reintentar(ev.ID, vence, p)
		return outbox.Resultado{}, err
	}

	err = h.m.d.Impresora.Enviar(ctx, datos)
	if err == nil {
		h.estado.resueltos[ev.ID] = vence
		if len(marca.ids) > 0 {
			marca.vence = vence
			h.estado.marcas[ev.ID] = marca
		}
		if _, fallo := h.estado.fallaron[ev.ID]; fallo {
			delete(h.estado.fallaron, ev.ID)
			h.avisar(AvisoOK, p)
		}
		return h.aplicarMarca(ev.ID), nil
	}
	if h.objeto == ObjetoCajon && (!errors.Is(err, ErrNoEnviado) || errors.Is(err, ErrIncierto)) {
		// Un pulso que pudo haber salido no se repite: abriría el cajón dos veces.
		log.Warn("el pulso del cajón quedó incierto: se descarta", "error", err)
		h.descartar(ev.ID, vence, p)
		return outbox.Resultado{}, nil
	}
	h.reintentar(ev.ID, vence, p)
	return outbox.Resultado{}, err
}

// errPermanente es una falla que no se arregla reintentando.
type errPermanente struct{ err error }

func (e errPermanente) Error() string { return e.err.Error() }
func (e errPermanente) Unwrap() error { return e.err }

// aplicarMarca devuelve el Aplicar que marca IMPRESO (vacío si no hay nada que marcar o no hay registro).
func (h *manejador) aplicarMarca(id int64) outbox.Resultado {
	m, ok := h.estado.marcas[id]
	if !ok || h.m.d.Entrega == nil {
		return outbox.Resultado{}
	}
	entrega := h.m.d.Entrega
	return outbox.Resultado{Aplicar: func(ctx context.Context, tx db.Ejecutor) error {
		return entrega.MarcarImpresos(ctx, tx, m.ids, m.sobrescribir)
	}}
}

// bytes arma lo que sale a la impresora. Para el ticket de venta devuelve además las facturas que hay que marcar
// IMPRESO si el envío sale bien; o errEsperarCAE si todavía conviene esperar la autorización.
func (h *manejador) bytes(ctx context.Context, p pedido, id int64, ahora, vence time.Time) ([]byte, marcaEntrega, error) {
	comercio, columnas, pulso := h.m.vigente()
	if h.objeto == ObjetoCajon {
		return pulso, marcaEntrega{}, nil
	}
	if h.objeto == ObjetoCaja && p.Tipo == impresoCobroCC {
		return h.bytesCobroCC(ctx, p, comercio, columnas, id, ahora, vence)
	}
	if h.objeto == ObjetoCaja {
		b, err := h.bytesCaja(ctx, p, comercio, columnas)
		return b, marcaEntrega{}, err
	}
	if p.ComprobanteID != 0 && h.m.d.Facturas != nil {
		return h.bytesSoloFactura(ctx, p, comercio, columnas)
	}
	var fv FacturasVenta
	if h.m.d.Facturas != nil {
		evID := p.FacturacionEventoID
		if p.Reimpresion {
			evID = 0 // no hay evento que esperar
		}
		var err error
		if fv, err = h.m.d.Facturas.FacturasDeVenta(ctx, p.VentaID, evID); err != nil {
			return nil, marcaEntrega{}, fmt.Errorf("leer las facturas de la venta %d: %w", p.VentaID, err)
		}
		if !p.Reimpresion && p.FacturacionEventoID != 0 && sinResolver(fv) && !fv.ConError && ahora.Before(h.limiteEspera(p, id, ahora, vence)) {
			return nil, marcaEntrega{}, errEsperarCAE
		}
		// Pedido a mano: lleva las mismas facturas que la reimpresión, también la de un cobro recibido unido a la
		// venta, que el ticket automático no imprime solo. La espera y «Resuelta» salen de la lectura anterior.
		if p.APedido && evID != 0 {
			resuelta := fv.Resuelta
			if fv, err = h.m.d.Facturas.FacturasDeVenta(ctx, p.VentaID, 0); err != nil {
				return nil, marcaEntrega{}, fmt.Errorf("leer las facturas de la venta %d: %w", p.VentaID, err)
			}
			fv.Resuelta = resuelta
		}
	}
	d, err := h.m.d.Fuente.DatosTicket(ctx, p.VentaID)
	if err != nil {
		return nil, marcaEntrega{}, fmt.Errorf("leer el ticket %d: %w", p.NumeroTicket, err)
	}
	d.Comercio = comercio
	d.Reimpresion = p.Reimpresion
	d.ComprobanteEnTramite = h.m.d.Facturas != nil && sinResolver(fv)
	if papelUnico(d, fv) {
		// El papel único también es copia si «Imprimir factura» ya lo había sacado.
		d.Reimpresion = d.Reimpresion || fv.Facturas[0].Impresa
		b, marca, err := impresoConDetalle(d, fv.Facturas[0], comercio, columnas)
		return b, marca, err
	}
	b, err := dominio.ImpresoTicket(d, columnas)
	if err != nil {
		return nil, marcaEntrega{}, errPermanente{fmt.Errorf("armar el ticket %d: %w", p.NumeroTicket, err)}
	}
	var marca marcaEntrega
	for _, f := range fv.Facturas {
		f.Datos.Comercio = comercio
		fb, err := dominio.ImpresoFactura(f.Datos, columnas)
		if err != nil {
			return nil, marcaEntrega{}, errPermanente{fmt.Errorf("armar la factura %d: %w", f.ComprobanteID, err)}
		}
		b = append(b, fb...)
		marca.ids = append(marca.ids, f.ComprobanteID)
	}
	return b, marca, nil
}

// bytesCobroCC arma el comprobante del cobro de cuenta y, si ya tiene CAE, su factura detrás. Espera el CAE igual que
// el ticket de venta (RN-13, ADR 0043).
func (h *manejador) bytesCobroCC(ctx context.Context, p pedido, comercio dominio.Comercio, cols int, id int64, ahora, vence time.Time) ([]byte, marcaEntrega, error) {
	evID := p.FacturacionEventoID
	if p.Reimpresion {
		evID = 0
	}
	fv, err := h.m.d.Cobros.FacturasDeCobro(ctx, p.PagoID, evID)
	if err != nil {
		return nil, marcaEntrega{}, fmt.Errorf("leer la factura del cobro %d: %w", p.PagoID, err)
	}
	if evID != 0 && sinResolver(fv) && !fv.ConError && ahora.Before(h.limiteEspera(p, id, ahora, vence)) {
		return nil, marcaEntrega{}, errEsperarCAE
	}
	d, err := h.m.d.Cobros.DatosCobroCC(ctx, p.PagoID)
	if err != nil {
		return nil, marcaEntrega{}, fmt.Errorf("leer el cobro %d: %w", p.PagoID, err)
	}
	d.Comercio, d.Reimpresion = comercio, p.Reimpresion
	// Sin evento de facturación que mirar, solo lo que ya es un comprobante pendiente.
	d.ComprobanteEnTramite = fv.Pendientes > 0 || evID != 0 && !fv.Resuelta
	b, err := dominio.ImpresoCobroCC(d, cols)
	if err != nil {
		return nil, marcaEntrega{}, errPermanente{fmt.Errorf("armar el cobro %d: %w", p.PagoID, err)}
	}
	var marca marcaEntrega
	for _, f := range fv.Facturas {
		f.Datos.Comercio = comercio
		fb, err := dominio.ImpresoFactura(f.Datos, cols)
		if err != nil {
			return nil, marcaEntrega{}, errPermanente{fmt.Errorf("armar la factura %d: %w", f.ComprobanteID, err)}
		}
		b = append(b, fb...)
		marca.ids = append(marca.ids, f.ComprobanteID)
	}
	return b, marca, nil
}

// sinResolver: la venta tiene facturación sin terminar o comprobantes sin CAE (leyenda "Comprobante en trámite").
func sinResolver(fv FacturasVenta) bool { return !fv.Resuelta || fv.Pendientes > 0 }

// maxEsperaCAE es el tope de espera del CAE contado desde que este manejador ve el evento por primera vez (el mismo
// valor que pos/servicio.EsperaCAE): defensa por si el payload trae una espera absurda (RN-13, ADR 0043).
const maxEsperaCAE = 10 * time.Second

// limiteEspera es hasta cuándo espera el ticket al CAE: espera_cae_hasta, nunca más allá de la ventana de 120 s ni de
// maxEsperaCAE desde la primera vez que se vio el evento.
func (h *manejador) limiteEspera(p pedido, id int64, ahora, vence time.Time) time.Time {
	if p.EsperaCAEHasta == nil || p.EsperaCAEHasta.IsZero() {
		return time.Time{}
	}
	limite := p.EsperaCAEHasta.UTC()
	if vence.Before(limite) {
		limite = vence
	}
	v, ok := h.estado.vistos[id]
	if !ok {
		v = visto{primera: ahora, vence: vence}
		h.estado.vistos[id] = v
	}
	if tope := v.primera.Add(maxEsperaCAE); tope.Before(limite) {
		limite = tope
	}
	return limite
}

// bytesSoloFactura imprime únicamente la factura del botón "Imprimir factura" y sobrescribe la entrega.
func (h *manejador) bytesSoloFactura(ctx context.Context, p pedido, comercio dominio.Comercio, cols int) ([]byte, marcaEntrega, error) {
	f, err := h.m.d.Facturas.Factura(ctx, p.ComprobanteID)
	if errors.Is(err, dominio.ErrFacturaSinCAE) { // sin CAE no hay factura que imprimir: no se reintenta
		return nil, marcaEntrega{}, errPermanente{fmt.Errorf("la factura %d no tiene CAE: %w", p.ComprobanteID, err)}
	}
	if err != nil {
		return nil, marcaEntrega{}, fmt.Errorf("leer la factura %d: %w", p.ComprobanteID, err)
	}
	// En el caso de un solo papel, el botón lo saca igual, con los renglones; si ya figuraba impresa, es una copia.
	d, fv, err := h.ventaDeFactura(ctx, p, f)
	if err != nil {
		return nil, marcaEntrega{}, err
	}
	if papelUnico(d, fv) && fv.Facturas[0].ComprobanteID == f.ComprobanteID {
		d.Comercio, d.Reimpresion = comercio, f.Impresa
		b, marca, err := impresoConDetalle(d, f, comercio, cols)
		marca.sobrescribir = true
		return b, marca, err
	}
	f.Datos.Comercio = comercio
	b, err := dominio.ImpresoFactura(f.Datos, cols)
	if err != nil {
		return nil, marcaEntrega{}, errPermanente{fmt.Errorf("armar la factura %d: %w", p.ComprobanteID, err)}
	}
	return b, marcaEntrega{ids: []int64{f.ComprobanteID}, sobrescribir: true}, nil
}

// ventaDeFactura lee la venta de la factura que pide el botón y, solo si podría salir en un papel, sus facturas.
func (h *manejador) ventaDeFactura(ctx context.Context, p pedido, f FacturaImprimible) (dominio.DatosTicket, FacturasVenta, error) {
	var d dominio.DatosTicket
	var fv FacturasVenta
	if f.Datos.TipoCbte == 13 {
		return d, fv, nil
	}
	d, err := h.m.d.Fuente.DatosTicket(ctx, p.VentaID)
	if err != nil {
		return d, fv, fmt.Errorf("leer el ticket %d: %w", p.NumeroTicket, err)
	}
	if !dominio.PapelUnico(d, f.Datos) {
		return d, fv, nil
	}
	if fv, err = h.m.d.Facturas.FacturasDeVenta(ctx, p.VentaID, 0); err != nil {
		return d, fv, fmt.Errorf("leer las facturas de la venta %d: %w", p.VentaID, err)
	}
	return d, fv, nil
}

// papelUnico: toda la facturación resuelta, una sola factura y que cubra la venta entera (RF-55).
func papelUnico(d dominio.DatosTicket, fv FacturasVenta) bool {
	return !sinResolver(fv) && len(fv.Facturas) == 1 && dominio.PapelUnico(d, fv.Facturas[0].Datos)
}

// impresoConDetalle arma el papel único y lo que hay que marcar IMPRESO.
func impresoConDetalle(d dominio.DatosTicket, f FacturaImprimible, comercio dominio.Comercio, cols int) ([]byte, marcaEntrega, error) {
	f.Datos.Comercio = comercio
	b, err := dominio.ImpresoFacturaConDetalle(d, f.Datos, cols)
	if err != nil {
		return nil, marcaEntrega{}, errPermanente{fmt.Errorf("armar la factura %d: %w", f.ComprobanteID, err)}
	}
	return b, marcaEntrega{ids: []int64{f.ComprobanteID}}, nil
}

// bytesCaja arma el ticket interno o el cierre con la fuente de caja; el
// comercio, el tipo de cierre y la marca de reimpresión salen del manejador.
func (h *manejador) bytesCaja(ctx context.Context, p pedido, comercio dominio.Comercio, cols int) ([]byte, error) {
	if p.Tipo == impresoMovimiento {
		d, err := h.m.d.FuenteCaja.DatosMovimiento(ctx, p.MovimientoID)
		if err != nil {
			return nil, fmt.Errorf("leer el movimiento %d: %w", p.MovimientoID, err)
		}
		d.Comercio = comercio
		b, err := dominio.ImpresoMovimiento(d, cols)
		if err != nil {
			return nil, errPermanente{fmt.Errorf("armar el movimiento %d: %w", p.MovimientoID, err)}
		}
		return b, nil
	}
	d, err := h.m.d.FuenteCaja.DatosCierre(ctx, p.TurnoID, p.Hasta)
	if err != nil {
		return nil, fmt.Errorf("leer el cierre del turno %d: %w", p.TurnoID, err)
	}
	d.Comercio = comercio
	d.Tipo = dominio.CierreX
	if p.Tipo == impresoCierreZ {
		d.Tipo = dominio.CierreZ
	}
	d.Reimpresion = p.Reimpresion
	b, err := dominio.ImpresoCierre(d, cols)
	if err != nil {
		return nil, errPermanente{fmt.Errorf("armar el cierre del turno %d: %w", p.TurnoID, err)}
	}
	return b, nil
}

func (h *manejador) reintentar(id int64, vence time.Time, p pedido) {
	if _, ya := h.estado.fallaron[id]; ya {
		return
	}
	h.estado.fallaron[id] = vence
	h.avisar(AvisoReintentando, p)
}

// descartar deja el evento resuelto (hasta vence): una nueva entrega no
// manda nada ni vuelve a avisar.
func (h *manejador) descartar(id int64, vence time.Time, p pedido) {
	delete(h.estado.fallaron, id)
	h.estado.resueltos[id] = vence
	h.avisar(AvisoDescartado, p)
}

func (h *manejador) avisar(estado string, p pedido) {
	a := Aviso{
		Estado:        estado,
		Objeto:        h.objeto,
		NumeroTicket:  p.NumeroTicket,
		DispositivoID: p.DispositivoID,
		Mensaje:       mensaje(h.objeto, estado, p),
	}
	h.m.recordar(a)
	h.m.d.Avisador.Avisar(a)
}

// claveAviso: la caja muestra un solo aviso por objeto.
type claveAviso struct {
	dispositivo int64
	objeto      string
}

type avisoDado struct {
	aviso  Aviso
	cuando time.Time
}

// AvisoVigente es el último aviso de falla de un objeto, con el tiempo que pasó desde que se dio.
type AvisoVigente struct {
	Aviso
	Hace time.Duration
}

// recordar guarda el último aviso de falla y lo saca cuando el impreso sale. Vive en memoria: al reiniciar, lo que
// siga sin salir vuelve a avisar en su próximo intento.
func (m *Manejadores) recordar(a Aviso) {
	m.muAvisos.Lock()
	defer m.muAvisos.Unlock()
	k := claveAviso{a.DispositivoID, a.Objeto}
	if a.Estado == AvisoOK {
		delete(m.avisos, k)
		return
	}
	m.avisos[k] = avisoDado{aviso: a, cuando: m.d.Reloj.Ahora()}
}

// avisosVigentes son los avisos de falla de esa caja, para la que no los pudo recibir (RF-39, RF-47).
func (m *Manejadores) avisosVigentes(dispositivoID int64) []AvisoVigente {
	m.muAvisos.Lock()
	defer m.muAvisos.Unlock()
	ahora := m.d.Reloj.Ahora()
	vigentes := []AvisoVigente{}
	for _, objeto := range []string{ObjetoTicket, ObjetoCajon, ObjetoCaja} {
		if d, ok := m.avisos[claveAviso{dispositivoID, objeto}]; ok {
			vigentes = append(vigentes, AvisoVigente{Aviso: d.aviso, Hace: max(0, ahora.Sub(d.cuando))})
		}
	}
	return vigentes
}

// mensaje es el texto para el cajero, corto y sin jerga.
func mensaje(objeto, estado string, p pedido) string {
	n := strconv.FormatInt(p.NumeroTicket, 10)
	if objeto == ObjetoCaja {
		return mensajeCaja(estado, p)
	}
	if objeto == ObjetoCajon {
		switch estado {
		case AvisoReintentando:
			return "No se pudo abrir el cajón. Reintentando…"
		case AvisoOK:
			return "Se abrió el cajón."
		default:
			return "No se pudo abrir el cajón. Revisá la impresora."
		}
	}
	switch estado {
	case AvisoReintentando:
		return "No se pudo imprimir el ticket Nº " + n + ". Reintentando…"
	case AvisoOK:
		return "Se imprimió el ticket Nº " + n + "."
	default:
		if p.DesdeConsulta {
			return "No se imprimió el ticket Nº " + n + ". Revisá la impresora y reimprimilo desde Alt+T."
		}
		return "No se imprimió el ticket Nº " + n + ". Revisá la impresora y apretá Alt+P para reimprimir."
	}
}

// mensajeCaja nombra el impreso de caja: el aviso sale aunque el evento venza
// sin leer la fuente (por eso el payload trae movimiento_tipo y turno_id).
func mensajeCaja(estado string, p pedido) string {
	var que string
	switch p.Tipo {
	case impresoCobroCC:
		que = "el comprobante del cobro"
	case impresoCierreX:
		que = "el Cierre X"
	case impresoCierreZ:
		que = "el Cierre Z Nº " + strconv.FormatInt(p.TurnoID, 10)
	default:
		switch p.MovimientoTipo {
		case "RETIRO":
			que = "el retiro"
		case "INGRESO":
			que = "el ingreso"
		case "PAGO_PROVEEDOR":
			que = "el pago a proveedor"
		default:
			que = "el movimiento de caja"
		}
	}
	switch estado {
	case AvisoReintentando:
		return "No se pudo imprimir " + que + ". Reintentando…"
	case AvisoOK:
		return "Se imprimió " + que + "."
	}
	if p.Tipo == impresoCierreZ {
		return "No se imprimió " + que + ". Revisá la impresora y apretá F6 para reimprimir."
	}
	return "No se imprimió " + que + ". Revisá la impresora."
}
