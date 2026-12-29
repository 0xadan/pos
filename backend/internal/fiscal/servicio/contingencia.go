package servicio

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

// Contingencia fiscal (T-PC3-08, RN-19, RN-21, 7.4, ADR 0039 y 0045): la pantalla «Facturación pendiente» y las tres
// acciones del Dueño (Reenviar, Descartar, Destrabar). Cada cambio de estado lleva su auditoría y su evento del outbox
// en la misma transacción; ARCA nunca se llama dentro de una transacción. Nada de lo que sale al log, a ultimo_error o a
// la auditoría lleva el documento del cliente ni texto de ARCA.

// Acciones de auditoría de RN-21 (propuesta 0033).
const (
	AccionComprobanteReenviado  = "COMPROBANTE_REENVIADO"
	AccionComprobanteDescartado = "COMPROBANTE_DESCARTADO"
	AccionSerieDestrabada       = "SERIE_DESTRABADA"
)

const (
	entidadComprobante = "comprobante_fiscal"
	maxLetrasMotivo    = 200
	// VentanaOmitidos es cuánto tiempo se listan los pagos que quedaron sin factura por falta de receptor.
	VentanaOmitidos = 30 * 24 * time.Hour
)

// ErrNCSuperaSaldo: reenviar la NC pasaría el saldo de su factura (lo frena el trigger de 0025).
var ErrNCSuperaSaldo = &dominio.Error{Codigo: "nc_supera_saldo", Mensaje: "Esa nota de crédito pasa el saldo de la factura."}

// FilaPendiente es un comprobante PendienteCAE o RechazadaARCA tal como lo lee el listado.
type FilaPendiente struct {
	dominio.Comprobante // VentaID y PagoID incluidos
	Creado, Actualizado time.Time
	ResponseXML         string
}

// FilaEvento es un evento del outbox (facturación abierta o cerrada con motivo).
type FilaEvento struct {
	ID                      int64
	Evento, Estado, Payload string
	UltimoError             string
	Intentos                int
	Creado                  time.Time
}

// RepoContingencia lee y escribe lo de la contingencia. Las escrituras exigen exactamente una fila en el estado esperado.
type RepoContingencia interface {
	RepoSinFactura
	ListarPendientes(ctx context.Context, q db.Ejecutor) ([]FilaPendiente, error)
	LeerPendiente(ctx context.Context, q db.Ejecutor, id int64) (FilaPendiente, bool, error)
	// EmisionesAbiertas devuelve los comprobantes con un ComprobanteEmisionPedida PENDIENTE o EN_PROCESO y el último
	// código de cierre de los eventos de emisión cerrados con motivo.
	EmisionesDetenidas(ctx context.Context, q db.Ejecutor) (map[int64]bool, error)
	SoltarEmision(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) error
	EmisionesAbiertas(ctx context.Context, q db.Ejecutor) (abiertas map[int64]bool, cierres map[int64]string, err error)
	// EmisionAbierta dice si el comprobante ya tiene un ComprobanteEmisionPedida PENDIENTE o EN_PROCESO.
	EmisionAbierta(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
	// EventoEmisionAbierto devuelve el ComprobanteEmisionPedida PENDIENTE o EN_PROCESO del comprobante (el más nuevo);
	// ok = false si no hay ninguno (serie trabada).
	EventoEmisionAbierto(ctx context.Context, q db.Ejecutor, id int64) (ev EventoEmision, ok bool, err error)
	// EventosFacturacion devuelve los eventos de facturación abiertos con intentos, en espera o en ERROR.
	EventosFacturacion(ctx context.Context, q db.Ejecutor) ([]FilaEvento, error)
	// PedidosFacturaAbiertos devuelve los pedidos de factura (venta, cobro de cuenta y cobro recibido) que el worker va a
	// procesar, hayan corrido o no.
	PedidosFacturaAbiertos(ctx context.Context, q db.Ejecutor) ([]FilaEvento, error)
	// FacturasPorSalir devuelve las facturas PendienteCAE del CUIT con su emisión abierta y sin detener.
	FacturasPorSalir(ctx context.Context, q db.Ejecutor, cuit string) ([]FacturaAtrasada, error)
	// Omitidos devuelve los VentaFacturacionPedida cerrados con omitido_receptor desde la fecha.
	Omitidos(ctx context.Context, q db.Ejecutor, desde time.Time) ([]FilaEvento, error)
	// TopeDeComprobante es el tope de RN-09 congelado para el comprobante (nil = no se encontró).
	TopeDeComprobante(ctx context.Context, q db.Ejecutor, c dominio.Comprobante) (*int64, error)
	// VolverAPendiente: RechazadaARCA -> PendienteCAE, con el receptor corregido si viene.
	VolverAPendiente(ctx context.Context, tx db.Ejecutor, id int64, r *dominio.Receptor, ahora time.Time) error
	// NumeroUsado: otro comprobante de la serie ya tiene ese número.
	NumeroUsado(ctx context.Context, q db.Ejecutor, serie dominio.Serie, numero int64) (bool, error)
	// Descartar: RechazadaARCA -> Descartado.
	Descartar(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) error
	// LiberarNumero: PendienteCAE sin CAE -> RechazadaARCA, sin número ni fecha.
	LiberarNumero(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) error
}

// ConContingencia conecta la contingencia: el Emisor (candado de la serie y cliente de ARCA), el manejador de facturación
// (para calcular los eventos sin punto de venta) y el outbox.
// Si pub también adelanta eventos (el outbox real), «Reintentar ahora» queda conectado.
func (s *Servicio) ConContingencia(e *Emisor, m *ManejadorFacturacion, pub PublicadorOutbox) *Servicio {
	s.emi, s.fact, s.pub = e, m, pub
	s.adel, _ = pub.(AdelantadorOutbox)
	return s
}

// ---------------------------------------------------------------------------------------------------------------
// Listado

// ReceptorEnmascarado es el receptor del comprobante sin el documento completo.
type ReceptorEnmascarado struct {
	DocTipo           int
	DocNroEnmascarado string
	CondicionIVA      int
}

// PendienteComprobante es un comprobante a mirar.
type PendienteComprobante struct {
	ID            int64
	VentaID       *int64
	PagoID        *int64
	CUIT          string
	PuntoVenta    int
	TipoCbte      int
	Numero        *int64
	FechaCbte     *string
	LimiteFecha   *string
	MontoCentavos int64
	Estado        string
	Intentos      int
	Creado        time.Time
	Motivo        string // RECHAZADO, VENCIDO, SERIE_TRABADA, DETENIDA, ESPERA_ANTERIOR, MAS_DE_24H o EN_TRAMITE
	// EsperaAID es el comprobante de la serie que traba a este (solo con ESPERA_ANTERIOR).
	EsperaAID *int64
	Codigo    *string
	Receptor  ReceptorEnmascarado
	Rechazo   []dominio.MotivoARCA
	Acciones  []string
	Alerta    bool
	// Reintentable: PendienteCAE no vencido con su evento de emisión abierto («Reintentar ahora», T-DIS-06).
	Reintentable bool
}

// PendienteEvento es un evento de facturación en espera o con error.
type PendienteEvento struct {
	ID      int64
	Evento  string
	Estado  string // PENDIENTE o ERROR
	Motivo  string // SIN_PUNTO_VENTA, ELEGIR_TRANSFERENCIA, ERROR o EN_ESPERA
	Codigo  *string
	VentaID *int64
	PagoID  *int64
	// CobroRecibidoID es el cobro sin venta cuya factura se pidió (a mano o en el Cierre Z); sin venta ni pago.
	CobroRecibidoID *int64
	Intentos        int
	Creado          time.Time
	Alerta          bool
	DatosSinFactura
}

// PendienteOmitido es una venta con pagos sin factura por falta de receptor.
type PendienteOmitido struct {
	EventoID int64
	VentaID  *int64
	PagoID   *int64 // cobro de cuenta corriente
	Creado   time.Time
	Alerta   bool
	DatosSinFactura
}

// Pendientes es la pantalla «Facturación pendiente». Alertas cuenta lo que merece el aviso en la caja.
type Pendientes struct {
	Alertas      int
	Comprobantes []PendienteComprobante
	Eventos      []PendienteEvento
	Omitidos     []PendienteOmitido
	// Descartados son las facturas descartadas en los últimos 30 días.
	Descartados []Descartado
}

func idO0(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func opcionalID(n int64) *int64 {
	if n <= 0 {
		return nil
	}
	return &n
}

// Pendientes arma el listado. Solo lectura; sin PIN.
func (s *Servicio) Pendientes(ctx context.Context) (Pendientes, error) {
	out := Pendientes{Comprobantes: []PendienteComprobante{}, Eventos: []PendienteEvento{}, Omitidos: []PendienteOmitido{}, Descartados: []Descartado{}}
	ahora := s.reloj.Ahora()
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		filas, err := s.repo.ListarPendientes(ctx, q)
		if err != nil {
			return err
		}
		abiertas, cierres, err := s.repo.EmisionesAbiertas(ctx, q)
		if err != nil {
			return err
		}
		detenidas, err := s.repo.EmisionesDetenidas(ctx, q)
		if err != nil {
			return err
		}
		for _, f := range filas {
			cierre := cierres[f.ID]
			if abiertas[f.ID] { // hay un intento más nuevo en marcha: el código del cierre viejo ya no vale
				cierre = ""
			}
			out.Comprobantes = append(out.Comprobantes, armarPendiente(f, abiertas[f.ID], detenidas[f.ID], cierre, ahora))
		}
		marcarEsperas(filas, out.Comprobantes)
		evs, err := s.repo.EventosFacturacion(ctx, q)
		if err != nil {
			return err
		}
		for _, ev := range evs {
			p := s.armarEvento(ctx, q, ev, ahora)
			var pl pedidoFactura
			_ = json.Unmarshal([]byte(ev.Payload), &pl) // armarEvento ya lo registró si está dañado
			if p.CobroRecibidoID != nil {
				p.DatosSinFactura, err = s.repo.SinFacturaCobro(ctx, q, *p.CobroRecibidoID)
			} else {
				// Un cobro de cuenta en efectivo solo tiene pedido si se eligió facturarlo.
				p.DatosSinFactura, err = s.repo.SinFactura(ctx, q, idO0(p.VentaID), idO0(p.PagoID), pl.FacturarManual || p.PagoID != nil)
			}
			if err != nil {
				return err
			}
			out.Eventos = append(out.Eventos, p)
		}
		oms, err := s.repo.Omitidos(ctx, q, ahora.Add(-VentanaOmitidos))
		if err != nil {
			return err
		}
		for _, ev := range oms {
			var p pedidoFactura
			leerPedido(ev, &p)
			// Un cobro de cuenta en efectivo que se omitió también se había pedido facturar.
			datos, err := s.repo.SinFactura(ctx, q, p.VentaID, p.PagoID, p.FacturarManual || p.PagoID > 0)
			if err != nil {
				return err
			}
			out.Omitidos = append(out.Omitidos, PendienteOmitido{EventoID: ev.ID, VentaID: opcionalID(p.VentaID), PagoID: opcionalID(p.PagoID), Creado: ev.Creado,
				Alerta: ahora.Sub(ev.Creado) < dominio.AlertaPendienteCAE, DatosSinFactura: datos})
		}
		desc, err := s.repo.Descartados(ctx, q, ahora.Add(-VentanaOmitidos))
		if err != nil {
			return err
		}
		out.Descartados = append(out.Descartados, desc...)
		return nil
	})
	if err != nil {
		return Pendientes{}, err
	}
	for _, c := range out.Comprobantes {
		if c.Alerta {
			out.Alertas++
		}
	}
	for _, e := range out.Eventos {
		if e.Alerta {
			out.Alertas++
		}
	}
	for _, o := range out.Omitidos {
		if o.Alerta {
			out.Alertas++
		}
	}
	return out, nil
}

func armarPendiente(f FilaPendiente, abierta, detenida bool, cierre string, ahora time.Time) PendienteComprobante {
	c := f.Comprobante
	p := PendienteComprobante{ID: f.ID, VentaID: opcionalID(c.VentaID), PagoID: opcionalID(c.PagoID), CUIT: c.CUIT, PuntoVenta: c.PuntoVenta,
		TipoCbte: c.TipoCbte, MontoCentavos: int64(c.MontoCentavos), Estado: string(c.Estado), Intentos: c.Intentos, Creado: f.Creado,
		Receptor: ReceptorEnmascarado{DocTipo: c.DocTipo, DocNroEnmascarado: dominio.EnmascararDocumento(fmt.Sprint(c.DocNro)), CondicionIVA: c.CondicionIVAReceptor},
		Rechazo:  []dominio.MotivoARCA{}, Acciones: []string{}}
	if cierre != "" {
		p.Codigo = &cierre
	}
	if c.Numero > 0 {
		n := c.Numero
		p.Numero = &n
	}
	if !c.FechaCbte.IsZero() {
		fecha := c.FechaCbte.Format("2006-01-02")
		lim := c.FechaCbte.AddDate(0, 0, dominio.DiasLimiteCbte).Format("2006-01-02")
		p.FechaCbte, p.LimiteFecha = &fecha, &lim
	}
	if c.Estado == dominio.RechazadaARCA {
		p.Motivo, p.Alerta = "RECHAZADO", true
		p.Acciones = append(p.Acciones, "reenviar")
		if c.TipoCbte != 13 {
			p.Acciones = append(p.Acciones, "descartar")
		}
		if r := dominio.MotivosRechazo(f.ResponseXML); r != nil {
			p.Rechazo = r
		}
		return p
	}
	if detenida && c.Numero == 0 { // ADR 0083: espera que el Dueño mire en ARCA y la suelte con su PIN
		p.Motivo, p.Alerta, p.Acciones = "DETENIDA", true, append(p.Acciones, "destrabar")
		return p
	}
	trabado := !abierta
	vencido := dominio.CbteVencido(c.FechaCbte, ahora)
	mas24 := dominio.MasDe24h(f.Creado, ahora)
	switch {
	case vencido:
		p.Motivo = "VENCIDO"
	case trabado:
		p.Motivo = "SERIE_TRABADA"
	case mas24:
		p.Motivo = "MAS_DE_24H"
	default:
		p.Motivo = "EN_TRAMITE"
	}
	if p.Alerta = vencido || trabado || mas24; p.Alerta {
		p.Acciones = append(p.Acciones, "destrabar")
	}
	p.Reintentable = !trabado && !vencido
	return p
}

// marcarEsperas cambia a ESPERA_ANTERIOR el motivo de los que todavía no tienen número y esperan porque otro de su serie
// (CUIT, punto de venta y tipo) tiene un número trabado o vencido. Es derivado: no es un estado y no tienen acciones.
func marcarEsperas(filas []FilaPendiente, out []PendienteComprobante) {
	trabadas := map[dominio.Serie]int64{}
	for i, p := range out {
		if p.Estado == string(dominio.PendienteCAE) && p.Numero != nil && (p.Motivo == "SERIE_TRABADA" || p.Motivo == "VENCIDO") {
			trabadas[filas[i].Comprobante.Serie()] = p.ID
		}
	}
	for i := range out {
		p := &out[i]
		id, hay := trabadas[filas[i].Comprobante.Serie()]
		if !hay || p.Estado != string(dominio.PendienteCAE) || p.Numero != nil || (p.Motivo != "EN_TRAMITE" && p.Motivo != "MAS_DE_24H") {
			continue
		}
		p.Motivo, p.EsperaAID = "ESPERA_ANTERIOR", &id
		p.Acciones, p.Reintentable = []string{}, false
	}
}

func (s *Servicio) armarEvento(ctx context.Context, q db.Ejecutor, ev FilaEvento, ahora time.Time) PendienteEvento {
	p := PendienteEvento{ID: ev.ID, Evento: ev.Evento, Estado: ev.Estado, Intentos: ev.Intentos, Creado: ev.Creado}
	if ev.UltimoError != "" {
		c := ev.UltimoError
		p.Codigo = &c
	}
	var pl pedidoFactura
	leerPedido(ev, &pl)
	p.VentaID, p.PagoID, p.CobroRecibidoID = opcionalID(pl.VentaID), opcionalID(pl.PagoID), opcionalID(pl.CobroID)
	if ev.Estado == "ERROR" {
		p.Motivo, p.Alerta = "ERROR", true
		return p
	}
	espera := s.planDelEvento(ctx, q, ev.Evento, pl)
	switch {
	case espera.retenido: // depende de una persona: avisa desde el primer momento
		p.Motivo, p.Alerta = "ELEGIR_TRANSFERENCIA", true
		return p
	case espera.faltaPV: // también depende de una persona: hasta que cargue el punto de venta no sale nada
		p.Motivo, p.Alerta = "SIN_PUNTO_VENTA", true
		return p
	default:
		p.Motivo = "EN_ESPERA"
	}
	p.Alerta = dominio.MasDe24h(ev.Creado, ahora)
	return p
}

// pedidoFactura es el payload de los tres pedidos de factura (venta, cobro de cuenta y cobro recibido sin venta).
type pedidoFactura struct {
	VentaID        int64  `json:"venta_id"`
	PagoID         int64  `json:"pago_id"`
	CobroID        int64  `json:"cobro_recibido_id"`
	FacturarManual bool   `json:"facturar_manual"`
	Manual         bool   `json:"manual"` // el del cobro recibido
	CuitFactura    string `json:"cuit_factura"`
	TopeCentavos   *int64 `json:"tope_centavos"`
}

// planDelEvento calcula en lectura, con el mismo plan del manejador, qué espera el evento; vacío si no se puede calcular.
func (s *Servicio) planDelEvento(ctx context.Context, q db.Ejecutor, evento string, p pedidoFactura) plan {
	if s.fact == nil {
		return plan{}
	}
	var pl plan
	var err error
	switch evento {
	case EventoVentaFacturacionPedida:
		pl, err = s.fact.planVenta(ctx, q, s.fact.politicaCallada(), p.VentaID, p.FacturarManual, p.CuitFactura, p.TopeCentavos)
	case EventoCobroCCFacturacionPedida:
		pl, err = s.fact.planCC(ctx, q, s.fact.politicaCallada(), p.PagoID, p.TopeCentavos)
	case EventoCobroRecibidoFacturacionPedida:
		var d decisionCobro
		if d, err = s.fact.evaluarCobro(ctx, q, p.CobroID, p.Manual, p.TopeCentavos); err == nil && d.accion == dominio.CobroFacturar {
			pl, err = s.fact.armar(ctx, q, []dominio.ComprobanteAPedir{dominio.DecidirCobroRecibido(d.cobro)}, true)
		}
	}
	if err != nil {
		return plan{}
	}
	return pl
}

// ---------------------------------------------------------------------------------------------------------------
// Pedidos con PIN

// PedidoReenvio es Reenviar: el receptor corregido y el motivo de la corrección son opcionales.
type PedidoReenvio struct {
	PIN      registro.Secreto
	Receptor *dominio.Receptor
	Motivo   string
}

// PedidoDescarte es Descartar.
type PedidoDescarte struct {
	PIN    registro.Secreto
	Motivo string
}

// PedidoDestrabe es Destrabar; ConfirmarConflicto es el segundo pedido que libera pese al conflicto.
type PedidoDestrabe struct {
	PIN                registro.Secreto
	Motivo             string
	ConfirmarConflicto bool
	// NumeroARCA es el número con que el Dueño encontró en ARCA la factura (0 = no estaba): una detenida al restaurar
	// (ADR 0085) o una en conflicto, cuyo número propio es de otra cosa en ARCA.
	NumeroARCA int64
}

func motivoValido(m string) (string, error) {
	m = strings.TrimSpace(m)
	if n := utf8.RuneCountInString(m); n < 1 || n > maxLetrasMotivo {
		return "", &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Escribí el motivo (hasta 200 letras)."}
	}
	return dominio.Enmascarar(m), nil // un documento escrito en el motivo no llega a la auditoría
}

func (s *Servicio) leerPendiente(ctx context.Context, q db.Ejecutor, id int64) (FilaPendiente, error) {
	f, ok, err := s.repo.LeerPendiente(ctx, q, id)
	if err != nil {
		return FilaPendiente{}, err
	}
	if !ok {
		return FilaPendiente{}, dominio.ErrComprobanteNoExiste
	}
	return f, nil
}

// detalleAuditoria es lo que se audita de un comprobante: nunca el documento del receptor ni texto de ARCA.
func detalleAuditoria(c dominio.Comprobante, extra map[string]any) map[string]any {
	d := map[string]any{"comprobante_id": c.ID, "cuit": c.CUIT, "punto_venta": c.PuntoVenta, "tipo_cbte": c.TipoCbte,
		"monto_centavos": int64(c.MontoCentavos)}
	if c.VentaID > 0 {
		d["venta_id"] = c.VentaID
	}
	if c.PagoID > 0 {
		d["pago_id"] = c.PagoID
	}
	if c.Numero > 0 {
		d["numero"] = c.Numero
	}
	for k, v := range extra {
		d[k] = v
	}
	return d
}

func (s *Servicio) auditarComprobante(ctx context.Context, tx db.Ejecutor, accion string, op, dueno, dispID, id int64, detalle map[string]any) error {
	aut := dueno
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: op, AutorizadoPor: &aut, DispositivoID: dispID, Accion: accion,
		Entidad: entidadComprobante, EntidadID: &id, Detalle: detalle})
	return err
}

func (s *Servicio) publicarEmision(ctx context.Context, tx db.Ejecutor, id int64) error {
	if s.pub == nil {
		return errors.New("fiscal: la contingencia no está conectada al outbox")
	}
	return publicarEmision(ctx, s.pub, tx, id)
}

// ReceptorCompleto devuelve el receptor sin enmascarar de un comprobante rechazado, solo con el PIN del Dueño: es lo que
// precarga el formulario de Reenviar. Nunca se loguea ni se audita.
func (s *Servicio) ReceptorCompleto(ctx context.Context, id int64, pin registro.Secreto) (dominio.Receptor, error) {
	if _, _, _, err := s.verificarPINPara(ctx, pin, AccionComprobanteReenviado); err != nil {
		return dominio.Receptor{}, err
	}
	var r dominio.Receptor
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		f, err := s.leerPendiente(ctx, q, id)
		if err != nil {
			return err
		}
		if f.Estado != dominio.RechazadaARCA {
			return dominio.ErrNoRechazado
		}
		r = dominio.Receptor{DocTipo: f.DocTipo, DocNro: fmt.Sprint(f.DocNro), CondicionIVA: f.CondicionIVAReceptor}
		return nil
	})
	return r, err
}

// puntoVentaActual es el punto de venta de hoy del CUIT: 0 si no tiene configurado (eso sí cuenta como cambio de PV).
// Un error de lectura se propaga: no se decide un destrabe ni un reenvío con un PV que no se pudo leer.
func (s *Servicio) puntoVentaActual(ctx context.Context, q db.Ejecutor, cuit string) (int, error) {
	f, ok, err := s.repo.ObtenerFiscal(ctx, q, cuit)
	if err != nil {
		return 0, err
	}
	if !ok || f.PuntoVenta == nil {
		return 0, nil
	}
	return *f.PuntoVenta, nil
}

func errPVCambiado(pv int) *dominio.Error {
	return &dominio.Error{Codigo: dominio.ErrPVCambiado.Codigo,
		Mensaje: fmt.Sprintf("Cambió el punto de venta. Volvé a poner el N.º %d y reenviá.", pv)}
}

// Reenviar lleva un comprobante RechazadaARCA a PendienteCAE (7.4), con el receptor corregido si viene, y pide su emisión
// por el outbox en la misma transacción. Monto, CUIT, punto de venta y tipo no cambian (RN-21, ADR 0045).
func (s *Servicio) Reenviar(ctx context.Context, id int64, p PedidoReenvio) (ComprobanteVenta, error) {
	var motivo string
	if strings.TrimSpace(p.Motivo) != "" {
		var err error
		if motivo, err = motivoValido(p.Motivo); err != nil {
			return ComprobanteVenta{}, err
		}
	}
	// Una factura rechazada la corrige y la reenvía solo el Dueño (ADR 0045, enmienda de 2026-12-26): operando un Cajero
	// se corta antes de mirar el PIN. La nota de crédito, que no se corrige, la sigue reenviando con el PIN.
	if quien, ok := operador.De(ctx); ok && quien.Rol == operador.RolCajero {
		if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
			f, err := s.leerPendiente(ctx, q, id)
			if err == nil && f.Comprobante.TipoCbte != 13 {
				err = dominio.ErrSoloDueno
			}
			return err
		}); err != nil {
			return ComprobanteVenta{}, err
		}
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, p.PIN, AccionComprobanteReenviado)
	if err != nil {
		return ComprobanteVenta{}, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		f, err := s.leerPendiente(ctx, tx, id)
		if err != nil {
			return err
		}
		c := f.Comprobante
		if c.Estado != dominio.RechazadaARCA {
			return dominio.ErrNoRechazado
		}
		if c.TipoCbte == 13 && p.Receptor != nil {
			return dominio.ErrNCSinCorreccion
		}
		pv, err := s.puntoVentaActual(ctx, tx, c.CUIT)
		if err != nil {
			return err
		}
		if pv != c.PuntoVenta {
			return errPVCambiado(c.PuntoVenta)
		}
		if c.TipoCbte != 13 {
			if err := s.validarReceptorReenvio(ctx, tx, c, p.Receptor); err != nil {
				return err
			}
		}
		if err := s.repo.VolverAPendiente(ctx, tx, id, p.Receptor, s.reloj.Ahora()); err != nil {
			return err
		}
		if err := s.publicarEmision(ctx, tx, id); err != nil {
			return err
		}
		extra := map[string]any{"resultado": "REENVIADO", "corrigio_receptor": p.Receptor != nil}
		if motivo != "" {
			extra["motivo"] = motivo
		}
		return s.auditarComprobante(ctx, tx, AccionComprobanteReenviado, op, dueno, disp.ID, id, detalleAuditoria(c, extra))
	})
	if err != nil {
		return ComprobanteVenta{}, err
	}
	return s.ComprobanteDe(ctx, id)
}

// validarReceptorReenvio valida el receptor nuevo y la regla de RN-09 sobre el tope congelado: un receptor anónimo no
// vuelve si el monto alcanza el tope (ni si no se encontró el tope).
func (s *Servicio) validarReceptorReenvio(ctx context.Context, q db.Ejecutor, c dominio.Comprobante, r *dominio.Receptor) error {
	anonimo := c.DocTipo == 99
	if r != nil {
		var ids []int
		if conds, err := s.CondicionesIVA(ctx, q); err == nil {
			for _, x := range conds {
				ids = append(ids, x.ID)
			}
		}
		if err := dominio.ValidarReceptor(*r, ids); err != nil {
			if forma, ok := errors.AsType[*dominio.ErrReceptor](err); ok {
				return &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Revisá los datos del cliente: " + forma.Mensaje + "."}
			}
			return err
		}
		anonimo = false
	}
	if !anonimo {
		return nil
	}
	tope, err := s.repo.TopeDeComprobante(ctx, q, c)
	if err != nil {
		return err
	}
	if tope == nil || dominio.ExigeIdentificacion(c.MontoCentavos, dinero.Centavos(*tope)) {
		return dominio.ErrReceptorRequerido
	}
	return nil
}

// Descartar lleva una factura RechazadaARCA a Descartado, con motivo (7.4). La NC no se descarta.
func (s *Servicio) Descartar(ctx context.Context, id int64, p PedidoDescarte) (ComprobanteVenta, error) {
	motivo, err := motivoValido(p.Motivo)
	if err != nil {
		return ComprobanteVenta{}, err
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, p.PIN, AccionComprobanteDescartado)
	if err != nil {
		return ComprobanteVenta{}, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		f, err := s.leerPendiente(ctx, tx, id)
		if err != nil {
			return err
		}
		c := f.Comprobante
		if c.Estado != dominio.RechazadaARCA {
			return dominio.ErrNoRechazado
		}
		if c.TipoCbte == 13 {
			return dominio.ErrNCNoSeDescarta
		}
		if err := s.repo.Descartar(ctx, tx, id, s.reloj.Ahora()); err != nil {
			return err
		}
		return s.auditarComprobante(ctx, tx, AccionComprobanteDescartado, op, dueno, disp.ID, id,
			detalleAuditoria(c, map[string]any{"motivo": motivo, "resultado": "DESCARTADO"}))
	})
	if err != nil {
		return ComprobanteVenta{}, err
	}
	return s.ComprobanteDe(ctx, id)
}

// ---------------------------------------------------------------------------------------------------------------
// Destrabar

// LadoCbte es un lado de la comparación de un conflicto (el documento va enmascarado).
type LadoCbte struct {
	Numero            int64
	FechaCbte         string // AAAA-MM-DD
	MontoCentavos     int64
	DocTipo           int
	DocNroEnmascarado string
}

// ConflictoARCA es el error de destrabe cuando ARCA tiene ese número con otro contenido: lleva los dos lados.
type ConflictoARCA struct{ ARCA, Propio LadoCbte }

func (e *ConflictoARCA) Error() string { return dominio.ErrConflictoARCA.Error() }

// Unwrap hace que errors.Is(err, dominio.ErrConflictoARCA) valga.
func (e *ConflictoARCA) Unwrap() error { return dominio.ErrConflictoARCA }

// ResultadoDestrabe es lo que pasó con el comprobante trabado: FACTURADO, REENCOLADO o LIBERADO.
type ResultadoDestrabe struct {
	Resultado   string
	Comprobante ComprobanteVenta
}

func fechaARCA(f string) string {
	if len(f) == 8 {
		return f[:4] + "-" + f[4:6] + "-" + f[6:]
	}
	return f
}

// Destrabar resuelve un comprobante PendienteCAE trabado (sin evento abierto), con más de 24 h o vencido, bajo el
// candado de su serie y consultando a ARCA antes de decidir (tabla del ADR 0045). La consulta va fuera de toda
// transacción y no cambia nada hasta decidir.
func (s *Servicio) Destrabar(ctx context.Context, id int64, p PedidoDestrabe) (ResultadoDestrabe, error) {
	motivo, err := motivoValido(p.Motivo)
	if err != nil {
		return ResultadoDestrabe{}, err
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, p.PIN, AccionSerieDestrabada)
	if err != nil {
		return ResultadoDestrabe{}, err
	}
	if s.emi == nil {
		return ResultadoDestrabe{}, errors.New("fiscal: la contingencia no está conectada a la emisión")
	}
	if p.NumeroARCA < 0 || p.NumeroARCA > maxNumeroCbte {
		return ResultadoDestrabe{}, &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Ese número de factura no es válido."}
	}
	var f FilaPendiente
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		f, err = s.leerPendiente(ctx, q, id)
		return err
	}); err != nil {
		return ResultadoDestrabe{}, err
	}
	var res string
	err = s.emi.BajoCandado(f.Comprobante.Serie(), func() error {
		var err error
		if p.NumeroARCA > 0 {
			res = "FACTURADO"
			return s.recuperarConNumero(ctx, id, p.NumeroARCA, motivo, disp.ID, op, dueno)
		}
		res, err = s.destrabarBajoCandado(ctx, id, p.ConfirmarConflicto, motivo, disp.ID, op, dueno)
		return err
	})
	if err != nil {
		return ResultadoDestrabe{}, err
	}
	c, err := s.ComprobanteDe(ctx, id)
	if err != nil {
		return ResultadoDestrabe{}, err
	}
	return ResultadoDestrabe{Resultado: res, Comprobante: c}, nil
}

// maxNumeroCbte: ARCA numera con hasta 8 dígitos.
const maxNumeroCbte = 99_999_999

// recuperarConNumero cierra con el número que encontró el Dueño en ARCA una factura detenida al restaurar (ADR 0083 y
// 0085), que no sabe su número, o una trabada en conflicto, cuyo número propio ARCA tiene con otros datos (ADR 0099).
// Se adopta solo si ARCA la tiene con el mismo contenido y ningún otro comprobante usa ese número.
func (s *Servicio) recuperarConNumero(ctx context.Context, id, numero int64, motivo string, dispID, op, dueno int64) error {
	var (
		c        dominio.Comprobante
		creado   time.Time
		detenida bool
	)
	leer := func(ctx context.Context, q db.Ejecutor) error {
		f, err := s.leerPendiente(ctx, q, id)
		if err != nil {
			return err
		}
		detenidas, err := s.repo.EmisionesDetenidas(ctx, q)
		if err != nil {
			return err
		}
		c, creado = f.Comprobante, f.Creado
		detenida = detenidas[id] && c.Numero == 0
		if c.Estado != dominio.PendienteCAE {
			return dominio.ErrNoDetenida
		}
		if !detenida {
			if c.Numero == 0 {
				return dominio.ErrNoDetenida
			}
			abiertas, _, err := s.repo.EmisionesAbiertas(ctx, q)
			if err != nil {
				return err
			}
			ahora := s.reloj.Ahora()
			if abiertas[id] && !dominio.MasDe24h(creado, ahora) && !dominio.CbteVencido(c.FechaCbte, ahora) {
				return dominio.ErrNoTrabado
			}
			if numero == c.Numero { // ese número es justamente el que está en conflicto
				return dominio.ErrOtraFactura
			}
		}
		if usado, err := s.repo.NumeroUsado(ctx, q, c.Serie(), numero); err != nil || usado {
			return cmp.Or(err, error(dominio.ErrNumeroUsado))
		}
		if ocupada, err := s.emi.repo.HayNumeroEnVuelo(ctx, q, c.Serie(), id); err != nil || ocupada {
			return cmp.Or(err, error(dominio.ErrSerieOcupada))
		}
		return nil
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error { return leer(ctx, q) }); err != nil {
		return err
	}
	if !detenida { // solo vale si ARCA tiene el número propio con otra cosa
		propio := s.emi.ConsultarEnPV(ctx, c)
		switch {
		case propio.Fallo:
			return dominio.ErrConsultaFallida
		case propio.Existe && propio.ARCA.CAE == "":
			return dominio.ErrConsultaAmbigua
		case !propio.Existe || dominio.MismoContenido(c, propio.ARCA):
			return dominio.ErrNoDetenida
		}
	}
	anterior := c.Numero
	buscada := c
	buscada.Numero = numero
	q := s.emi.ConsultarEnPV(ctx, buscada)
	switch {
	case q.Fallo:
		return dominio.ErrConsultaFallida
	case !q.Existe:
		return dominio.ErrNumeroNoEsta
	case q.ARCA.CAE == "":
		return dominio.ErrConsultaAmbigua
	}
	fecha, ok := dominio.FechaDeARCA(q.ARCA.CbteFch)
	buscada.FechaCbte = fecha // se toma la de ARCA, que no puede ser anterior a la venta
	if !ok || !dominio.MismoContenido(buscada, q.ARCA) || q.ARCA.CbteFch < dominio.FechaCbte(creado) {
		return dominio.ErrOtraFactura
	}
	if err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := leer(ctx, tx); err != nil { // pudo cambiar mientras se consultaba
			return err
		}
		if c.Numero != anterior {
			return dominio.ErrNoTrabado
		}
		ahora := s.reloj.Ahora()
		extra := map[string]any{"motivo": motivo, "resultado": "FACTURADO", "recuperada": true}
		if detenida {
			if err := s.repo.SoltarEmision(ctx, tx, id, ahora); err != nil { // el evento se cierra solo: ya tiene CAE
				return err
			}
		} else {
			// Un número guardado no se reemplaza: se libera (PendienteCAE -> RechazadaARCA) y vuelve a PendienteCAE, las
			// dos transiciones de 7.4, en la misma transacción.
			if err := s.repo.LiberarNumero(ctx, tx, id, ahora); err != nil {
				return err
			}
			if err := s.repo.VolverAPendiente(ctx, tx, id, nil, ahora); err != nil {
				return err
			}
			extra["numero_anterior"] = anterior
		}
		if err := s.emi.repo.ReservarNumero(ctx, tx, id, numero, fecha.Format("2006-01-02"), ahora); err != nil {
			return err
		}
		if err := s.emi.AdoptarEnTx(ctx, tx, buscada, q.ARCA, ahora); err != nil {
			return err
		}
		return s.auditarComprobante(ctx, tx, AccionSerieDestrabada, op, dueno, dispID, id, detalleAuditoria(buscada, extra))
	}); err != nil {
		return err
	}
	s.emi.AvisarFacturada(c.CUIT)
	return nil
}

func (s *Servicio) destrabarBajoCandado(ctx context.Context, id int64, confirmar bool, motivo string, dispID, op, dueno int64) (string, error) {
	var (
		f        FilaPendiente
		pvActual int
		trabado  bool
		detenida bool
	)
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		if f, err = s.leerPendiente(ctx, q, id); err != nil {
			return err
		}
		if pvActual, err = s.puntoVentaActual(ctx, q, f.CUIT); err != nil {
			return err
		}
		abiertas, _, err := s.repo.EmisionesAbiertas(ctx, q)
		if err != nil {
			return err
		}
		detenidas, err := s.repo.EmisionesDetenidas(ctx, q)
		detenida = detenidas[id] && f.Comprobante.Numero == 0
		trabado = !abiertas[id] || detenida
		return err
	}); err != nil {
		return "", err
	}
	c := f.Comprobante
	ahora := s.reloj.Ahora()
	if c.Estado != dominio.PendienteCAE || !(trabado || dominio.MasDe24h(f.Creado, ahora) || dominio.CbteVencido(c.FechaCbte, ahora)) {
		return "", dominio.ErrNoTrabado
	}
	entrada := dominio.EntradaDestrabe{Comprobante: c, PVActual: pvActual, Creado: f.Creado, UltimoIntento: f.Actualizado,
		Trabado: trabado, ConfirmarConflicto: confirmar, Ahora: ahora}
	if c.Numero != 0 {
		entrada.Consulta = s.emi.ConsultarEnPV(ctx, c)
		entrada.Ahora = s.reloj.Ahora()
	}
	r, err := dominio.DecidirDestrabe(entrada)
	if err != nil {
		if c.Numero != 0 && f.Actualizado.After(entrada.Ahora) {
			// La hora del último intento es de cuando la PC estuvo adelantada (RNF-15): los 10 minutos corren desde ahora.
			if err := s.emi.anotarIntento(ctx, id); err != nil {
				return "", err
			}
		}
		if errors.Is(err, dominio.ErrConflictoARCA) && entrada.Consulta != nil {
			return "", conflictoDe(c, entrada.Consulta.ARCA)
		}
		return "", err
	}
	var resultado string
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.reloj.Ahora()
		if detenida { // su evento sigue abierto: le toca ya (o se cierra solo, si abajo se libera)
			if err := s.repo.SoltarEmision(ctx, tx, id, ahora); err != nil {
				return err
			}
		}
		switch r {
		case dominio.DestrabeFacturado:
			resultado = "FACTURADO"
			if err := s.emi.AdoptarEnTx(ctx, tx, c, entrada.Consulta.ARCA, ahora); err != nil {
				return err
			}
		case dominio.DestrabeReencolado:
			resultado = "REENCOLADO"
			// Se relee dentro de la transacción: si en el medio se resolvió o ya hay un evento abierto, no se duplica ni se
			// vuelve a auditar (el destrabe es idempotente).
			actual, err := s.leerPendiente(ctx, tx, id)
			if err != nil {
				return err
			}
			if actual.Estado != dominio.PendienteCAE {
				return dominio.ErrNoTrabado
			}
			abierta, err := s.repo.EmisionAbierta(ctx, tx, id)
			if err != nil {
				return err
			}
			if abierta && !detenida {
				return nil
			}
			if !abierta {
				if err := s.publicarEmision(ctx, tx, id); err != nil {
					return err
				}
			}
		default:
			resultado = "LIBERADO"
			if err := s.repo.LiberarNumero(ctx, tx, id, ahora); err != nil {
				return err
			}
		}
		return s.auditarComprobante(ctx, tx, AccionSerieDestrabada, op, dueno, dispID, id,
			detalleAuditoria(c, map[string]any{"motivo": motivo, "resultado": resultado}))
	})
	if err != nil {
		return "", err
	}
	if resultado == "FACTURADO" {
		s.emi.AvisarFacturada(c.CUIT)
	}
	return resultado, nil
}

func conflictoDe(c dominio.Comprobante, a dominio.ComprobanteARCA) *ConflictoARCA {
	propio := LadoCbte{Numero: c.Numero, MontoCentavos: int64(c.MontoCentavos), DocTipo: c.DocTipo,
		DocNroEnmascarado: dominio.EnmascararDocumento(fmt.Sprint(c.DocNro))}
	if !c.FechaCbte.IsZero() {
		propio.FechaCbte = c.FechaCbte.Format("2006-01-02")
	}
	return &ConflictoARCA{
		ARCA: LadoCbte{Numero: a.Nro, FechaCbte: fechaARCA(a.CbteFch), MontoCentavos: int64(a.ImpTotalCentavos), DocTipo: a.DocTipo,
			DocNroEnmascarado: dominio.EnmascararDocumento(fmt.Sprint(a.DocNro))},
		Propio: propio,
	}
}

// leerPedido lee el pedido de factura de un evento. Si está dañado queda en el registro y la lista se muestra igual.
func leerPedido(ev FilaEvento, p *pedidoFactura) {
	if err := json.Unmarshal([]byte(ev.Payload), p); err != nil {
		slog.Warn("facturación: el pedido guardado está dañado", "evento_id", ev.ID, "error", err)
	}
}
