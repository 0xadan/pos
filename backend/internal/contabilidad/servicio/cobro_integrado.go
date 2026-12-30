package servicio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// Cobrar una deuda con el QR de la caja (RF-08, RF-21, RN-03, propuesta 0131, ADR 0128). Copia las defensas del QR de una
// venta: el intento se guarda antes de salir a la red, el mismo pedido se repite con la misma clave, siempre se consulta
// después de cancelar, y ninguna llamada va dentro de una transacción. El medio es un dato: Point usa la misma tabla y
// los mismos pasos cuando se conecte.

// Acciones de RN-21.
const (
	AccionCobroIntegradoCC = "COBRO_CC_INTEGRADO"
	AccionPasadoManualCC   = "COBRO_CC_PASADO_MANUAL"
	AccionTardioCC         = "PAGO_CC_TARDIO_RESUELTO"
	// Las dos de la caja (pos/servicio), con el mismo nombre: un cobro sin confirmar o un pago que no coincide son lo mismo.
	accionQRNoCoincide   = "PAGO_QR_NO_COINCIDE"
	accionQRSinConfirmar = "COBRO_QR_SIN_CONFIRMAR"
)

// AvisoCobroIntegrado es el evento de WebSocket: cambió un cobro de cuenta con QR. Va sin datos; la pantalla relee.
const AvisoCobroIntegrado = "cobro_cc_cambio"

const (
	entidadIntentoCC = "intento_cobro_cc"
	// Las mismas medidas que en la venta (ADR 0030).
	fallosSinConexion = 3                // consultas seguidas sin respuesta que habilitan Manual
	enviosMaximos     = 4                // de la orden, antes de pasar a Timeout
	margenVencida     = 30 * time.Second // pasado vence_en, una orden que sigue pendiente se cancela

	avisoManualCC         = "Mercado Pago no responde. Si el cliente ya pagó con el QR, anotalo a mano en esta cuenta; si no, que no escanee el QR de la caja."
	avisoLimiteManualCC   = "Mercado Pago sigue pidiendo esperar. Si el cliente ya pagó con el QR, anotalo a mano en esta cuenta; si no, que no escanee el QR de la caja."
	avisoTokenRechazadoCC = "Mercado Pago rechazó el acceso de esta cuenta; revisá la conexión en Cuentas de cobro."
)

// CobrosIntegrados es lo que el cobro de cuenta necesita de pagos. Los métodos sin ejecutor llaman a Mercado Pago: nunca
// dentro de una transacción.
type CobrosIntegrados interface {
	// Cuenta exige que la cuenta esté conectada y tenga la caja (o la terminal) de ese medio.
	Cuenta(ctx context.Context, q db.Ejecutor, medio string, cuentaID int64) error
	// Ocupada dice si la cuenta tiene otro cobro abierto, de una venta o de una deuda.
	Ocupada(ctx context.Context, q db.Ejecutor, cuentaID int64) (bool, error)
	NuevaClave() string
	CambioValido(desde, hacia string) error
	Usado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error)

	Enviar(ctx context.Context, i dominio.IntentoCobroCC) (dominio.OrdenCobroCC, error)
	Consultar(ctx context.Context, i dominio.IntentoCobroCC) (dominio.OrdenCobroCC, error)
	Cancelar(ctx context.Context, i dominio.IntentoCobroCC) error
}

// CoordinadorCuentaMP suma al candado y a la espera ante 429 saber si la espera ya habilita Manual (ADR 0031).
type CoordinadorCuentaMP interface {
	CoordinadorMP
	Estado(cuentaID int64, ahora time.Time) (limitado bool, hasta time.Time, manual bool)
}

// ConfigIntegrado es la llave del QR integrado y su vencimiento, leídos al momento.
type ConfigIntegrado struct {
	QR          bool
	Vencimiento time.Duration
}

type integrados struct {
	puerto   CobrosIntegrados
	coord    CoordinadorCuentaMP
	config   func() ConfigIntegrado
	avisador AvisadorEsperas

	mu       sync.Mutex
	candados map[int64]*sync.Mutex // por cuenta de cobro: hay un solo intento abierto en cada una
	marcas   map[int64]marcaCC     // por intento abierto
	// rechazadas: cuentas cuyo token Mercado Pago rechazó; no se consultan hasta reconectarlas.
	rechazadas map[int64]bool
}

// marcaCC es lo que se recuerda de un intento solo en memoria.
type marcaCC struct {
	fallos, envios int
	mensaje        string
	visto          string // lo último que se avisó a las pantallas
}

// ConCobrosIntegrados conecta el cobro de cuenta con QR.
func (s *Servicio) ConCobrosIntegrados(p CobrosIntegrados, c CoordinadorCuentaMP, config func() ConfigIntegrado, a AvisadorEsperas) *Servicio {
	s.integ = &integrados{puerto: p, coord: c, config: config, avisador: a, candados: map[int64]*sync.Mutex{},
		marcas: map[int64]marcaCC{}, rechazadas: map[int64]bool{}}
	return s
}

func (n *integrados) candado(cuentaID int64) *sync.Mutex {
	n.mu.Lock()
	defer n.mu.Unlock()
	m := n.candados[cuentaID]
	if m == nil {
		m = &sync.Mutex{}
		n.candados[cuentaID] = m
	}
	return m
}

func (n *integrados) marca(id int64) marcaCC {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.marcas[id]
}

func (n *integrados) marcar(id int64, f func(*marcaCC)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	m := n.marcas[id]
	f(&m)
	n.marcas[id] = m
}

func (n *integrados) rechazada(cuentaID int64) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.rechazadas[cuentaID]
}

// CuentaReconectada levanta el freno de una cuenta cuyo token había sido rechazado.
func (s *Servicio) CuentaReconectada(cuentaID int64) {
	if s.integ == nil {
		return
	}
	s.integ.mu.Lock()
	defer s.integ.mu.Unlock()
	delete(s.integ.rechazadas, cuentaID)
}

// respuestaCC es lo que se guarda en respuesta_json. id_externo, aviso y pasado_manual los leen consultas SQL por nombre.
type respuestaCC struct {
	Status        string          `json:"status,omitempty"`
	PagoID        string          `json:"pago_id,omitempty"`
	MontoCentavos dinero.Centavos `json:"monto_centavos,omitempty"` // lo que informó Mercado Pago
	Motivo        string          `json:"motivo,omitempty"`
	Revisar       bool            `json:"revisar,omitempty"` // el pago no sirve para este cobro
	Aviso         string          `json:"aviso,omitempty"`   // pendiente hasta «Entendido»
	IDExterno     string          `json:"id_externo,omitempty"`
	PasadoManual  bool            `json:"pasado_manual,omitempty"`
	PasadoEn      *time.Time      `json:"pasado_en,omitempty"`
}

func respuestaDeCC(i dominio.IntentoCobroCC) (r respuestaCC) {
	if i.Respuesta != "" {
		_ = json.Unmarshal([]byte(i.Respuesta), &r) // lo escribe solo este archivo
	}
	return r
}

func (r respuestaCC) texto() string {
	b, _ := json.Marshal(r) // textos, números y fechas: no falla
	return string(b)
}

// montoEntrado es lo que entró de verdad: lo que informó Mercado Pago.
func montoEntrado(i dominio.IntentoCobroCC) dinero.Centavos {
	if r := respuestaDeCC(i); r.MontoCentavos > 0 {
		return r.MontoCentavos
	}
	return i.MontoCentavos
}

func codigoCC(err error) string {
	if _, ok := errors.AsType[*dominio.EsperaMP](err); ok {
		return "mp_limite"
	}
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		return e.Codigo
	}
	return ""
}

// VistaCobroCC es el cobro como lo ve la pantalla.
type VistaCobroCC struct {
	dominio.IntentoCobroCC
	ClienteNombre string
	Saldo         dinero.Centavos
	Mensaje       string
	SinConexion   bool // habilita «Cargar a mano»
	Limitado      bool
	ReintentoEn   *time.Time
	RevisarPago   bool
	PasadoManual  bool
	MontoPagado   dinero.Centavos // de un pago tardío
	// AnotadosA son los otros clientes con un cobro igual anotado a mano después de pasar este: el pago tardío puede ser esa misma plata.
	AnotadosA []dominio.PagoAnotadoA
	// Resultado es el cobro ya registrado en la cuenta de este cliente; nil si el pago se unió al de otro.
	Resultado *dominio.ResultadoCobroCC
}

func (s *Servicio) vistaCobroCC(ctx context.Context, q db.Ejecutor, i dominio.IntentoCobroCC) (VistaCobroCC, error) {
	cli, err := s.repo.ObtenerClientePorID(ctx, q, i.ClienteID)
	if err != nil {
		return VistaCobroCC{}, err
	}
	v := s.estadoCobroCC(i)
	v.ClienteNombre, v.Saldo = cli.Nombre, cli.SaldoCentavos
	if i.Tardio == dominio.TardioPendiente {
		v.MontoPagado = montoEntrado(i)
		v.Mensaje = "Entró un pago " + medioTardio(i) + " de " + dinero.FormatearPantalla(v.MontoPagado) + " de " + cli.Nombre + " sin anotar."
		if v.AnotadosA, err = s.anotadosAOtros(ctx, q, i); err != nil {
			return VistaCobroCC{}, err
		}
	}
	if i.PagoID != nil {
		r, err := s.detallePagoCC(ctx, q, 0, *i.PagoID)
		if err != nil {
			return VistaCobroCC{}, err
		}
		if r.Movimiento.ClienteID == i.ClienteID {
			v.Resultado = &r
		}
	}
	return v, nil
}

// anotadosAOtros son los cobros a mano de otros clientes que pueden ser el pago tardío i (RN-03).
func (s *Servicio) anotadosAOtros(ctx context.Context, q db.Ejecutor, i dominio.IntentoCobroCC) ([]dominio.PagoAnotadoA, error) {
	r := respuestaDeCC(i)
	if !r.PasadoManual || r.PasadoEn == nil {
		return nil, nil
	}
	return s.repo.PagosManualesDeOtrosCC(ctx, q, i.ClienteID, i.CuentaCobroID, i.MedioPago(), montoEntrado(i), *r.PasadoEn)
}

func medioTardio(i dominio.IntentoCobroCC) string {
	if i.Medio == dominio.CobroCCPoint {
		return "con tarjeta"
	}
	return "QR"
}

// estadoCobroCC es la parte de la vista que no sale de la base.
func (s *Servicio) estadoCobroCC(i dominio.IntentoCobroCC) VistaCobroCC {
	r, m := respuestaDeCC(i), s.integ.marca(i.ID)
	v := VistaCobroCC{IntentoCobroCC: i, Mensaje: m.mensaje, RevisarPago: r.Revisar, PasadoManual: r.PasadoManual}
	if r.Motivo != "" { // lo guardado manda sobre lo que está en memoria
		v.Mensaje = r.Motivo
	}
	if !i.Abierto() {
		return v
	}
	v.SinConexion = i.Estado == dominio.CobroCCTimeout || m.fallos >= fallosSinConexion
	if limitado, hasta, manual := s.integ.coord.Estado(i.CuentaCobroID, s.reloj.Ahora()); limitado {
		v.Limitado = true
		if !hasta.IsZero() {
			h := hasta.UTC()
			v.ReintentoEn = &h
		}
		if manual {
			v.SinConexion = true
			if !strings.Contains(v.Mensaje, avisoLimiteManualCC) {
				v.Mensaje = strings.TrimSpace(v.Mensaje + " " + avisoLimiteManualCC)
			}
		}
	}
	if v.PasadoManual && v.Mensaje == "" {
		v.Mensaje = avisoManualCC
	}
	return v
}

// avisarCobroCC publica si cambió algo de lo que muestra la pantalla.
func (s *Servicio) avisarCobroCC(i dominio.IntentoCobroCC) {
	v := s.estadoCobroCC(i)
	reintento := ""
	if v.ReintentoEn != nil {
		reintento = v.ReintentoEn.String()
	}
	ahora := fmt.Sprint(i.Estado, i.OrdenID != "", i.Tardio, v.SinConexion, v.Limitado, reintento, v.PasadoManual, v.Mensaje)
	cambio := false
	s.integ.marcar(i.ID, func(m *marcaCC) { cambio, m.visto = m.visto != ahora, ahora })
	if !i.Abierto() {
		s.integ.mu.Lock()
		delete(s.integ.marcas, i.ID)
		s.integ.mu.Unlock()
	}
	if cambio {
		s.avisarCambioCC()
	}
}

// avisarCambioCC hace que las pantallas relean los cobros de cuenta.
func (s *Servicio) avisarCambioCC() {
	if s.integ != nil && s.integ.avisador != nil {
		_ = s.integ.avisador.Publicar(AvisoCobroIntegrado, struct{}{}) // si no llega, la caja lo relee al reconectar
	}
}

// IniciarCobroIntegrado (CU-01, Alternativo E) valida todo con el cliente presente, guarda el intento y recién después
// carga la orden en Mercado Pago. Repetir la clave devuelve el mismo cobro.
func (s *Servicio) IniciarCobroIntegrado(ctx context.Context, clienteID int64, p dominio.PedidoCobroCC) (VistaCobroCC, bool, error) {
	if clienteID <= 0 {
		return VistaCobroCC{}, false, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	if err := dominio.ValidarClaveSolicitud(p.ClaveSolicitud); err != nil {
		return VistaCobroCC{}, false, err
	}
	if p.ClaveSolicitud == nil {
		return VistaCobroCC{}, false, dominio.DatosInvalidos("Falta la clave de la solicitud.")
	}
	switch p.Medio {
	case dominio.CobroCCQR:
	case dominio.CobroCCPoint:
		return VistaCobroCC{}, false, dominio.ErrCobroPointEnCC
	default:
		return VistaCobroCC{}, false, dominio.ErrMedioIntegrado
	}
	if s.integ == nil {
		return VistaCobroCC{}, false, dominio.ErrCobroQRApagado
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return VistaCobroCC{}, false, ErrSinDispositivo
	}
	if p.CuentaCobroID == nil || *p.CuentaCobroID <= 0 {
		return VistaCobroCC{}, false, dominio.DatosInvalidos("Elegí una cuenta de cobro válida.")
	}
	p.EfectivoRecibidoCentavos = nil
	if disp.Tipo == sesion.TipoPWA {
		p.Imprimir = false
	}
	// Sin esperar el candado: lo tiene quien habla con Mercado Pago por el cobro abierto de esa cuenta.
	var out dominio.IntentoCobroCC
	repetida := false
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		if out, repetida, err = s.cobroCCRepetido(ctx, q, clienteID, p); err != nil || repetida {
			return err
		}
		return s.cuentaLibre(ctx, q, clienteID, *p.CuentaCobroID)
	})
	if err != nil {
		return VistaCobroCC{}, false, err
	}
	if !repetida {
		// Los candados van antes de la transacción: quien los tiene puede estar por escribir.
		candado := s.integ.candado(*p.CuentaCobroID)
		candado.Lock()
		defer candado.Unlock()
		mp := s.integ.coord.LockCuenta(*p.CuentaCobroID)
		mp.Lock()
		defer mp.Unlock()
		err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) (err error) {
			if out, repetida, err = s.cobroCCRepetido(ctx, tx, clienteID, p); err != nil || repetida {
				return err
			}
			out, err = s.abrirCobroCC(ctx, tx, clienteID, disp.ID, p)
			return err
		})
		if err != nil {
			return VistaCobroCC{}, false, err
		}
		if !repetida {
			if _, err := s.enviarCobroCC(ctx, &out, true); err != nil {
				return VistaCobroCC{}, false, err
			}
			s.avisarCobroCC(out)
		}
	}
	v, err := s.verCobroCC(ctx, out.ID)
	return v, repetida, err
}

// cobroCCRepetido busca el intento de esa clave. Con otros datos, o usada por otro cobro o espera, es clave_repetida.
func (s *Servicio) cobroCCRepetido(ctx context.Context, q db.Ejecutor, clienteID int64, p dominio.PedidoCobroCC) (dominio.IntentoCobroCC, bool, error) {
	i, ok, err := s.repo.IntentoCCPorClave(ctx, q, *p.ClaveSolicitud)
	if err != nil {
		return i, false, err
	}
	if ok {
		if i.ClienteID != clienteID || i.MontoCentavos != p.MontoCentavos || i.CuentaCobroID != *p.CuentaCobroID || i.Medio != p.Medio {
			return i, false, dominio.ErrClaveCobroRepetida
		}
		return i, true, nil
	}
	if _, usada, err := s.repo.CobroCCPorClave(ctx, q, *p.ClaveSolicitud); err != nil || usada {
		return i, false, errOClave(err)
	}
	if _, usada, err := s.repo.EsperaPorClave(ctx, q, *p.ClaveSolicitud); err != nil || usada {
		return i, false, errOClave(err)
	}
	return i, false, nil
}

func errOClave(err error) error {
	if err != nil {
		return err
	}
	return dominio.ErrClaveCobroRepetida
}

// cuentaLibre: un cobro abierto por cuenta (de una venta o de una deuda) y uno por cliente.
func (s *Servicio) cuentaLibre(ctx context.Context, q db.Ejecutor, clienteID, cuentaID int64) error {
	if err := s.sinCobroEsperando(ctx, q, clienteID); err != nil {
		return err
	}
	ocupada, err := s.integ.puerto.Ocupada(ctx, q, cuentaID)
	if err == nil && ocupada {
		err = dominio.ErrCuentaOcupada
	}
	return err
}

// sinCobroEsperando: con el pago sin resolver no se anota otro cobro de ese cliente, salvo que se pase a mano (RF-21).
func (s *Servicio) sinCobroEsperando(ctx context.Context, q db.Ejecutor, clienteID int64) error {
	_, hay, err := s.repo.IntentoCCEsperando(ctx, q, clienteID)
	if err == nil && hay {
		err = dominio.ErrClienteEsperando
	}
	return err
}

func (s *Servicio) abrirCobroCC(ctx context.Context, tx db.Ejecutor, clienteID, dispositivoID int64, p dominio.PedidoCobroCC) (dominio.IntentoCobroCC, error) {
	var nada dominio.IntentoCobroCC
	cfg := s.integ.config()
	if !cfg.QR {
		return nada, dominio.ErrCobroQRApagado
	}
	if err := s.sinPagoSinAnotar(ctx, tx, clienteID); err != nil {
		return nada, err
	}
	if err := s.cuentaLibre(ctx, tx, clienteID, *p.CuentaCobroID); err != nil {
		return nada, err
	}
	ap, err := s.validarAperturaCC(ctx, tx, clienteID, p, func() error { return s.integ.puerto.Cuenta(ctx, tx, p.Medio, *p.CuentaCobroID) })
	if err != nil {
		return nada, err
	}
	if err := s.sinEsperaMP(*p.CuentaCobroID); err != nil {
		return nada, err
	}
	ahora := s.ahoraMs()
	if err := s.cerrarEsperaVencida(ctx, tx, clienteID, ahora); err != nil {
		return nada, err
	}
	usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
	if err != nil {
		return nada, err
	}
	return s.repo.InsertarIntentoCC(ctx, tx, dominio.IntentoCobroCC{ClienteID: clienteID, CuentaCobroID: *p.CuentaCobroID, Medio: p.Medio,
		MontoCentavos: ap.val.MontoCentavos, ClaveSolicitud: *p.ClaveSolicitud, ClaveIdempotencia: s.integ.puerto.NuevaClave(),
		Estado: dominio.CobroCCCreado, VenceEn: ahora.Add(cfg.Vencimiento), CreatedAt: ahora, Nota: ap.val.Nota, Receptor: ap.receptor,
		TopeCentavos: ap.tope, AFavor: p.AFavor, Imprimir: p.Imprimir, UsuarioID: operador.ID(ctx, usuarioID), DispositivoID: dispositivoID})
}

// sinEsperaMP impide salir a la red antes de lo que pidió Mercado Pago.
func (s *Servicio) sinEsperaMP(cuentaID int64) error {
	ahora := s.reloj.Ahora()
	hasta, ok := s.integ.coord.PuedeConsultar(cuentaID, ahora)
	if ok {
		return nil
	}
	n := max(int((hasta.Sub(ahora)+time.Second-1)/time.Second), 1)
	return &dominio.Error{Codigo: "mp_limite", Mensaje: fmt.Sprintf("Mercado Pago pide esperar. Probá en %d s.", n)}
}

func (s *Servicio) verCobroCC(ctx context.Context, id int64) (v VistaCobroCC, err error) {
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		i, ok, err := s.repo.IntentoCCPorID(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCobroCCNoExiste
		}
		v, err = s.vistaCobroCC(ctx, q, i)
		return err
	})
	return v, err
}

// CobroIntegradoDelCliente es el último cobro con QR del cliente; false si nunca hubo. No llama a Mercado Pago.
func (s *Servicio) CobroIntegradoDelCliente(ctx context.Context, clienteID int64) (v VistaCobroCC, hay bool, err error) {
	if s.integ == nil {
		return v, false, nil
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		i, ok, err := s.repo.UltimoIntentoCC(ctx, q, clienteID)
		if err != nil || !ok {
			return err
		}
		hay = true
		v, err = s.vistaCobroCC(ctx, q, i)
		return err
	})
	return v, hay, err
}

// CobrosIntegradosPendientes son los que siguen esperando, los pagos tardíos sin resolver y los que no se pudieron
// confirmar: lo que la caja tiene que mostrar al abrir o al reconectar.
func (s *Servicio) CobrosIntegradosPendientes(ctx context.Context) (out []VistaCobroCC, err error) {
	if s.integ == nil {
		return nil, nil
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		out = nil
		abiertos, err := s.repo.IntentosCCAbiertos(ctx, q)
		if err != nil {
			return err
		}
		conAviso, err := s.repo.IntentosCCConAviso(ctx, q)
		if err != nil {
			return err
		}
		for _, i := range append(abiertos, conAviso...) {
			v, err := s.vistaCobroCC(ctx, q, i)
			if err != nil {
				return err
			}
			out = append(out, v)
		}
		return nil
	})
	return out, err
}

func (s *Servicio) intentoDelCliente(ctx context.Context, q db.Ejecutor, clienteID, id int64) (dominio.IntentoCobroCC, error) {
	i, ok, err := s.repo.IntentoCCPorID(ctx, q, id)
	if err == nil && (!ok || i.ClienteID != clienteID) {
		err = dominio.ErrCobroCCNoExiste
	}
	return i, err
}

// operarCobroCC corre f sobre un cobro abierto, de a una operación por cuenta. Uno ya cerrado se devuelve como está.
func (s *Servicio) operarCobroCC(ctx context.Context, clienteID, id int64, f func(*dominio.IntentoCobroCC) error) (VistaCobroCC, error) {
	if s.integ == nil {
		return VistaCobroCC{}, dominio.ErrCobroQRApagado
	}
	var i dominio.IntentoCobroCC
	leer := func() error {
		return s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
			i, err = s.intentoDelCliente(ctx, q, clienteID, id)
			return err
		})
	}
	if err := leer(); err != nil {
		return VistaCobroCC{}, err
	}
	if deOtroEquipo(ctx, &i.DispositivoID) {
		return VistaCobroCC{}, dominio.ErrCobroDeOtroEquipo
	}
	candado := s.integ.candado(i.CuentaCobroID)
	candado.Lock()
	defer candado.Unlock()
	mp := s.integ.coord.LockCuenta(i.CuentaCobroID)
	mp.Lock()
	defer mp.Unlock()
	if err := leer(); err != nil { // el poller pudo haberlo resuelto
		return VistaCobroCC{}, err
	}
	if i.Abierto() {
		err := f(&i)
		s.avisarCobroCC(i)
		if err != nil {
			return VistaCobroCC{}, err
		}
	}
	return s.verCobroCC(ctx, id)
}

// VerificarCobroIntegrado consulta ahora a Mercado Pago.
func (s *Servicio) VerificarCobroIntegrado(ctx context.Context, clienteID, id int64) (VistaCobroCC, error) {
	return s.operarCobroCC(ctx, clienteID, id, func(i *dominio.IntentoCobroCC) error {
		if err := s.sinEsperaMP(i.CuentaCobroID); err != nil {
			return err
		}
		if err := s.avanzarCobroCC(ctx, i); err != nil {
			return err
		}
		return noCoincideCC(*i)
	})
}

// noCoincideCC responde con el motivo mientras el cobro siga abierto con un pago que no sirve.
func noCoincideCC(i dominio.IntentoCobroCC) error {
	if r := respuestaDeCC(i); r.Revisar && i.Abierto() {
		return &dominio.Error{Codigo: "pago_no_coincide", Mensaje: r.Motivo}
	}
	return nil
}

// CancelarCobroIntegrado pide cancelar y siempre consulta después: si el cliente ya pagó, el cobro se registra.
func (s *Servicio) CancelarCobroIntegrado(ctx context.Context, clienteID, id int64) (VistaCobroCC, error) {
	return s.operarCobroCC(ctx, clienteID, id, func(i *dominio.IntentoCobroCC) error {
		if err := noCoincideCC(*i); err != nil {
			return err // ya está pagada: no hay nada que cancelar
		}
		if err := s.sinEsperaMP(i.CuentaCobroID); err != nil {
			return err
		}
		if i.OrdenID == "" { // sin orden conocida se repite el mismo envío para saber cuál es
			if _, err := s.enviarCobroCC(ctx, i, false); err != nil {
				return err
			}
			if !i.Abierto() {
				return nil // la respuesta ya traía el resultado
			}
			if i.OrdenID == "" {
				return dominio.ErrMPNoResponde
			}
		}
		err := s.cancelarYConsultarCC(ctx, i)
		if propio := noCoincideCC(*i); propio != nil {
			return propio
		}
		return err
	})
}

// PasarCobroIntegradoAManual deja de esperar cuando Mercado Pago no contesta: habilita anotar el cobro a mano y el sistema
// sigue preguntando por este hasta saber qué pasó (RF-77, RN-21). Repetirlo no cambia nada.
func (s *Servicio) PasarCobroIntegradoAManual(ctx context.Context, clienteID, id int64) (VistaCobroCC, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return VistaCobroCC{}, ErrSinDispositivo
	}
	return s.operarCobroCC(ctx, clienteID, id, func(i *dominio.IntentoCobroCC) error {
		v := s.estadoCobroCC(*i)
		if v.PasadoManual {
			return nil
		}
		if !v.SinConexion {
			return dominio.ErrMPSiResponde
		}
		r, ahora := respuestaDeCC(*i), s.ahoraMs()
		r.PasadoManual, r.PasadoEn = true, &ahora
		return s.cambiarCobroCC(ctx, i, func(n *dominio.IntentoCobroCC) { n.Estado, n.Respuesta = dominio.CobroCCTimeout, r.texto() },
			func(ctx context.Context, tx db.Ejecutor) error {
				usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
				if err != nil {
					return err
				}
				return s.auditarCC(ctx, tx, AccionPasadoManualCC, *i, operador.ID(ctx, usuarioID), disp.ID, nil, detalleDeCC(*i))
			})
	})
}

// EntenderCobroIntegrado saca de la caja el aviso de un cobro que no se pudo confirmar.
func (s *Servicio) EntenderCobroIntegrado(ctx context.Context, clienteID, id int64) error {
	if s.integ == nil {
		return dominio.ErrCobroQRApagado
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.intentoDelCliente(ctx, tx, clienteID, id); err != nil {
			return err
		}
		return s.repo.MarcarIntentoCCVisto(ctx, tx, id, s.ahoraMs())
	})
}

// ResolverPagoTardio decide sobre un pago que llegó cuando ya nadie lo esperaba: TardioAnotado lo registra en la cuenta (una
// sola vez; si ya estaba anotado a mano, se une) y TardioDevuelto deja dicho que se devolvió desde Mercado Pago. Un Cajero
// necesita el PIN del Dueño (RN-21). Repetir la misma decisión no cambia nada.
func (s *Servicio) ResolverPagoTardio(ctx context.Context, clienteID, id int64, decision string, pin registro.Secreto) (VistaCobroCC, error) {
	return s.resolverTardio(ctx, clienteID, id, decision, 0, pin)
}

// UnirPagoTardio une un pago tardío con un cobro que ya se le anotó a mano a otro cliente (RN-03): no agrega un pago, no toca
// ninguna deuda y no factura. Las mismas reglas de PIN que ResolverPagoTardio.
func (s *Servicio) UnirPagoTardio(ctx context.Context, clienteID, id, pagoID int64, pin registro.Secreto) (VistaCobroCC, error) {
	if pagoID <= 0 {
		return VistaCobroCC{}, dominio.DatosInvalidos("Elegí a qué cobro corresponde.")
	}
	return s.resolverTardio(ctx, clienteID, id, dominio.TardioAnotado, pagoID, pin)
}

// resolverTardio guarda la decisión; deOtro es el pago de otro cliente al que se une, 0 = ninguno.
func (s *Servicio) resolverTardio(ctx context.Context, clienteID, id int64, decision string, deOtro int64, pin registro.Secreto) (VistaCobroCC, error) {
	if s.integ == nil {
		return VistaCobroCC{}, dominio.ErrCobroQRApagado
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return VistaCobroCC{}, ErrSinDispositivo
	}
	var autorizo *int64
	if op, ok := operador.De(ctx); ok && op.Rol == operador.RolCajero {
		a, err := s.autorizarConPIN(ctx, AccionTardioCC, "Ingresá el PIN del Dueño para resolver este pago.", op.UsuarioID, pin)
		if err != nil {
			return VistaCobroCC{}, err
		}
		autorizo = &a
	}
	if decision == dominio.TardioAnotado && deOtro == 0 {
		if err := s.sigueAprobadoCC(ctx, clienteID, id); err != nil {
			return VistaCobroCC{}, err
		}
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		i, err := s.intentoDelCliente(ctx, tx, clienteID, id)
		switch {
		case err != nil:
			return err
		case i.Tardio == "":
			return dominio.ErrPagoSinTardio
		case i.Tardio == decision && i.PagoID != nil:
			// Repetir vale solo si el pago quedó donde se pide: en la cuenta de este cliente o en ese cobro de otro.
			r, err := s.detallePagoCC(ctx, tx, 0, *i.PagoID)
			if err != nil {
				return err
			}
			if (deOtro == 0 && r.Movimiento.ClienteID == i.ClienteID) || (deOtro != 0 && r.Pago.ID == deOtro) {
				return nil
			}
			return dominio.ErrPagoResuelto
		case i.Tardio == decision:
			return nil
		case i.Tardio != dominio.TardioPendiente:
			return dominio.ErrPagoResuelto
		}
		usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		var otro int64
		if deOtro != 0 {
			if otro, err = s.unirAOtroCC(ctx, tx, i, deOtro); err != nil {
				return err
			}
			i.Tardio, i.PagoID = decision, &deOtro
		} else if i.Tardio = decision; decision == dominio.TardioAnotado {
			pagoID, err := s.unirCC(ctx, tx, i)
			if err != nil {
				return err
			}
			if pagoID == 0 {
				if pagoID, err = s.registrarCC(ctx, tx, i); err != nil {
					return err
				}
			}
			i.PagoID = &pagoID
		}
		if err := s.repo.CambiarIntentoCC(ctx, tx, i.Estado, i); err != nil {
			return err
		}
		d := detalleDeCC(i)
		d.Decision, d.Unido, d.ClienteDelPagoID = decision, otro != 0, otro
		return s.auditarCC(ctx, tx, AccionTardioCC, i, operador.ID(ctx, usuarioID), disp.ID, autorizo, d)
	})
	if err != nil {
		return VistaCobroCC{}, err
	}
	if s.pub != nil {
		s.pub.Despertar()
	}
	s.avisarCambioCC()
	return s.verCobroCC(ctx, id)
}

var errPagoDevuelto = &dominio.Error{Codigo: "pago_devuelto",
	Mensaje: "Mercado Pago informa que ese pago se devolvió: no lo anotes, marcalo como devuelto."}

var errPagoNoConfirmado = &dominio.Error{Codigo: "pago_no_confirmado",
	Mensaje: "Mercado Pago no confirma ese pago: revisalo antes de anotarlo."}

// sigueAprobadoCC consulta la orden de un pago tardío sin resolver antes de anotarlo (RN-03): devuelto en Mercado Pago, o
// sin respuesta, no se anota. Nunca dentro de una transacción.
func (s *Servicio) sigueAprobadoCC(ctx context.Context, clienteID, id int64) error {
	var i dominio.IntentoCobroCC
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		i, err = s.intentoDelCliente(ctx, q, clienteID, id)
		return err
	})
	if err != nil || i.Tardio != dominio.TardioPendiente || i.OrdenID == "" {
		return err // lo que no está pendiente lo contesta la transacción
	}
	if err := s.sinEsperaMP(i.CuentaCobroID); err != nil {
		return err
	}
	mp := s.integ.coord.LockCuenta(i.CuentaCobroID)
	mp.Lock()
	defer mp.Unlock()
	o, err := s.consultarCC(ctx, i)
	if codigoCC(err) == "mp_limite" {
		if espera := s.sinEsperaMP(i.CuentaCobroID); espera != nil {
			return espera
		}
	}
	if err != nil {
		return err
	}
	switch o.Resultado {
	case dominio.CobroCCAprobado:
		return nil
	case "": // un estado que no se reconoce (un contracargo, por ejemplo) no confirma nada
		return errPagoNoConfirmado
	}
	return errPagoDevuelto
}

// detalleCC es lo que queda en la auditoría de un cobro integrado de cuenta.
type detalleCC struct {
	ClienteID     int64           `json:"cliente_id"`
	Medio         string          `json:"medio"`
	CuentaCobroID int64           `json:"cuenta_cobro_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	IDExterno     string          `json:"id_externo,omitempty"`
	PagoID        *int64          `json:"pago_id,omitempty"`
	Decision      string          `json:"decision,omitempty"`
	// Unido: el pago ya estaba anotado a mano.
	Unido bool `json:"unido,omitempty"`
	// ClienteDelPagoID: ese pago estaba anotado a otro cliente.
	ClienteDelPagoID int64 `json:"cliente_del_pago_id,omitempty"`
}

func detalleDeCC(i dominio.IntentoCobroCC) detalleCC {
	return detalleCC{ClienteID: i.ClienteID, Medio: i.Medio, CuentaCobroID: i.CuentaCobroID, MontoCentavos: montoEntrado(i),
		IDExterno: respuestaDeCC(i).IDExterno, PagoID: i.PagoID}
}

func (s *Servicio) auditarCC(ctx context.Context, tx db.Ejecutor, accion string, i dominio.IntentoCobroCC, usuarioID, dispositivoID int64,
	autorizo *int64, d detalleCC) error {
	id := i.ID
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: usuarioID, DispositivoID: dispositivoID, AutorizadoPor: autorizo,
		Accion: accion, Entidad: entidadIntentoCC, EntidadID: &id, Detalle: d})
	return err
}

// cambiarCobroCC guarda un cambio del intento (y lo que haga tambien) en una transacción. Nunca se corta a la mitad.
func (s *Servicio) cambiarCobroCC(ctx context.Context, i *dominio.IntentoCobroCC, cambio func(*dominio.IntentoCobroCC),
	tambien func(context.Context, db.Ejecutor) error) error {
	nuevo := *i
	cambio(&nuevo)
	if nuevo.Estado != i.Estado {
		if err := s.integ.puerto.CambioValido(i.Estado, nuevo.Estado); err != nil {
			return err
		}
	}
	ctx = context.WithoutCancel(ctx)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.repo.CambiarIntentoCC(ctx, tx, i.Estado, nuevo); err != nil || tambien == nil {
			return err
		}
		return tambien(ctx, tx)
	})
	if err == nil {
		*i = nuevo
	}
	return err
}

// anotarMPCC toma nota de lo que contestó Mercado Pago (ADR 0031): un 429 arma la espera de la cuenta, un token rechazado la
// frena y una respuesta válida las levanta. Un corte de red no cambia nada.
func (s *Servicio) anotarMPCC(i dominio.IntentoCobroCC, err error) {
	n := s.integ
	if e, ok := errors.AsType[*dominio.EsperaMP](err); ok {
		n.coord.Registrar429(i.CuentaCobroID, s.reloj.Ahora(), e.Espera)
		return
	}
	switch c := codigoCC(err); {
	case c == "mp_token_rechazado":
		n.mu.Lock()
		nueva := !n.rechazadas[i.CuentaCobroID]
		n.rechazadas[i.CuentaCobroID] = true
		n.mu.Unlock()
		n.marcar(i.ID, func(m *marcaCC) { m.mensaje, m.fallos = avisoTokenRechazadoCC, fallosSinConexion })
		if nueva {
			slog.Warn("Mercado Pago rechazó el token de la cuenta: no se consulta hasta reconectarla", "cuenta_cobro_id", i.CuentaCobroID)
		}
		return
	case err != nil && (c == "" || c == dominio.ErrMPNoResponde.Codigo):
		return
	}
	n.coord.RegistrarExito(i.CuentaCobroID)
	if err == nil {
		n.mu.Lock()
		delete(n.rechazadas, i.CuentaCobroID)
		n.mu.Unlock()
		n.marcar(i.ID, func(m *marcaCC) {
			if m.mensaje == avisoTokenRechazadoCC {
				m.mensaje = ""
			}
		})
	}
}

func (s *Servicio) consultarCC(ctx context.Context, i dominio.IntentoCobroCC) (dominio.OrdenCobroCC, error) {
	o, err := s.integ.puerto.Consultar(ctx, i)
	s.anotarMPCC(i, err)
	return o, err
}

func (s *Servicio) falloCC(id int64) { s.integ.marcar(id, func(m *marcaCC) { m.fallos++ }) }

// avanzarCobroCC acerca un cobro a su resultado. Actualiza i.
func (s *Servicio) avanzarCobroCC(ctx context.Context, i *dominio.IntentoCobroCC) error {
	ahora := s.reloj.Ahora()
	if i.OrdenID == "" {
		o, err := s.enviarCobroCC(ctx, i, false)
		if err != nil || o == nil || !i.Abierto() {
			return err
		}
		// Un envío tardío no puede dejar una orden vieja cargada en la caja.
		if i.Estado == dominio.CobroCCTimeout || (o.Resultado == "" && ahora.After(i.VenceEn)) {
			return s.cerrarPendienteCC(ctx, i, *o)
		}
		return nil
	}
	o, err := s.consultarCC(ctx, *i)
	if err != nil {
		switch codigoCC(err) {
		case "":
			return err
		case "mp_limite":
			return nil // pide esperar: no es un corte ni suma fallos
		}
		s.falloCC(i.ID)
		return nil
	}
	s.integ.marcar(i.ID, func(m *marcaCC) { m.fallos = 0 })
	if i.Estado == dominio.CobroCCTimeout || (o.Resultado == "" && ahora.After(i.VenceEn.Add(margenVencida))) {
		return s.cerrarPendienteCC(ctx, i, o)
	}
	return s.aplicarCC(ctx, i, o)
}

// cerrarPendienteCC resuelve un Timeout o una orden vencida: si sigue pendiente se cancela y se vuelve a consultar.
func (s *Servicio) cerrarPendienteCC(ctx context.Context, i *dominio.IntentoCobroCC, o dominio.OrdenCobroCC) error {
	if o.Resultado != "" {
		return s.aplicarCC(ctx, i, o)
	}
	err := s.cancelarYConsultarCC(ctx, i)
	if codigoCC(err) != "" {
		return nil // se reintenta en la próxima vuelta
	}
	return err
}

// cancelarYConsultarCC pide cancelar con la clave del intento y siempre consulta.
func (s *Servicio) cancelarYConsultarCC(ctx context.Context, i *dominio.IntentoCobroCC) error {
	errCancelar := s.integ.puerto.Cancelar(ctx, *i)
	s.anotarMPCC(*i, errCancelar)
	if codigoCC(errCancelar) == "mp_limite" {
		return s.sinEsperaMP(i.CuentaCobroID)
	}
	o, err := s.consultarCC(ctx, *i)
	if err != nil {
		switch codigoCC(err) {
		case "":
			return err
		case "mp_limite":
			return s.sinEsperaMP(i.CuentaCobroID)
		}
		s.falloCC(i.ID)
		return dominio.ErrMPNoResponde
	}
	if o.Resultado != "" {
		return s.aplicarCC(ctx, i, o)
	}
	if codigoCC(errCancelar) == "mp_orden_bloqueada" {
		return errCancelar
	}
	return dominio.ErrNoSeCancelo
}

// enviarCobroCC carga la orden (siempre la misma clave y el mismo cuerpo) y la devuelve si Mercado Pago contestó. Solo para
// intentos sin orden. primero es el envío de Iniciar: en cualquier otro pudo quedar uno anterior sin respuesta, y un
// rechazo ya no prueba que no haya orden.
func (s *Servicio) enviarCobroCC(ctx context.Context, i *dominio.IntentoCobroCC, primero bool) (*dominio.OrdenCobroCC, error) {
	o, err := s.integ.puerto.Enviar(ctx, *i)
	s.anotarMPCC(*i, err)
	if err == nil {
		if err := s.cambiarCobroCC(ctx, i, func(n *dominio.IntentoCobroCC) {
			n.OrdenID = o.ID
			if n.Estado == dominio.CobroCCCreado {
				n.Estado = dominio.CobroCCEsperando
			}
		}, nil); err != nil {
			return nil, err
		}
		s.integ.marcar(i.ID, func(m *marcaCC) { m.fallos, m.envios = 0, 0 })
		if i.Estado == dominio.CobroCCEsperando && o.Resultado != "" {
			return &o, s.aplicarCC(ctx, i, o)
		}
		return &o, nil
	}
	codigo := codigoCC(err)
	rechazo := codigo == "mp_orden_rechazada" || codigo == "mp_token_rechazado"
	ahora := s.reloj.Ahora()
	switch {
	case codigo == "":
		return nil, err
	case i.Estado == dominio.CobroCCCreado && primero && rechazo:
		e, _ := errors.AsType[*dominio.Error](err)
		return nil, s.cerrarCC(ctx, i, dominio.CobroCCRechazado, e.Mensaje)
	case i.Estado == dominio.CobroCCTimeout && (codigo == "mp_orden_rechazada" || (codigo == "mp_clave_usada" && ahora.After(i.VenceEn))):
		return nil, s.sinConfirmarCC(ctx, i)
	// La orden ya venció en Mercado Pago y no puede entrar un pago nuevo: se cierra aunque no haya respuesta.
	case i.Estado == dominio.CobroCCTimeout && ahora.After(i.VenceEn.Add(margenVencida)) &&
		(codigo == "mp_token_rechazado" || codigo == dominio.ErrMPNoResponde.Codigo || codigo == "mp_limite"):
		return nil, s.sinConfirmarCC(ctx, i)
	case codigo == "mp_limite":
		return nil, nil // se repite el mismo pedido cuando toque
	}
	s.integ.marcar(i.ID, func(m *marcaCC) { m.envios++; m.fallos++ })
	if i.Estado == dominio.CobroCCCreado && (s.integ.marca(i.ID).envios >= enviosMaximos || codigo == "mp_clave_usada" || rechazo) {
		return nil, s.cambiarCobroCC(ctx, i, func(n *dominio.IntentoCobroCC) { n.Estado = dominio.CobroCCTimeout }, nil)
	}
	return nil, nil
}

// cerrarCC cierra el intento sin cobro y guarda el motivo. La deuda no cambia.
func (s *Servicio) cerrarCC(ctx context.Context, i *dominio.IntentoCobroCC, hacia, motivo string) error {
	r := respuestaDeCC(*i)
	r.Motivo, r.Revisar = motivo, false
	return s.cambiarCobroCC(ctx, i, func(n *dominio.IntentoCobroCC) { n.Estado, n.Respuesta = hacia, r.texto() }, nil)
}

// sinConfirmarCC cancela un cobro del que no se puede saber si se pagó: se audita y queda el aviso para revisarlo a mano.
func (s *Servicio) sinConfirmarCC(ctx context.Context, i *dominio.IntentoCobroCC) error {
	que := "cobro QR"
	if i.Medio == dominio.CobroCCPoint {
		que = "cobro con tarjeta"
	}
	r := respuestaDeCC(*i)
	r.Aviso = "No pudimos confirmar el " + que + " de " + dinero.FormatearPantalla(i.MontoCentavos) + ": revisá en Mercado Pago."
	r.Motivo, r.Revisar = r.Aviso, false
	return s.cambiarCobroCC(ctx, i, func(n *dominio.IntentoCobroCC) { n.Estado, n.Respuesta = dominio.CobroCCCancelado, r.texto() },
		func(ctx context.Context, tx db.Ejecutor) error {
			return s.auditarCC(ctx, tx, accionQRSinConfirmar, *i, i.UsuarioID, i.DispositivoID, nil, detalleDeCC(*i))
		})
}

// aplicarCC lleva al intento el resultado de la orden.
func (s *Servicio) aplicarCC(ctx context.Context, i *dominio.IntentoCobroCC, o dominio.OrdenCobroCC) error {
	switch o.Resultado {
	case "":
		return nil
	case dominio.CobroCCAprobado:
		return s.cobradoCC(ctx, i, o)
	}
	que := "El QR"
	if i.Medio == dominio.CobroCCPoint {
		que = "El cobro"
	}
	mensaje := map[string]string{dominio.CobroCCVencido: que + " venció. No se cobró nada.",
		dominio.CobroCCRechazado: "Mercado Pago rechazó el pago. No se cobró nada.",
		dominio.CobroCCCancelado: "El cobro se canceló. No se cobró nada."}[o.Resultado]
	if o.Resultado == dominio.CobroCCCancelado && s.reloj.Ahora().After(i.VenceEn) {
		mensaje = que + " venció. No se cobró nada."
	}
	hacia := o.Resultado
	if i.Estado == dominio.CobroCCTimeout {
		hacia = dominio.CobroCCCancelado // 7.4: Timeout solo pasa a Aprobado o Cancelado
	}
	return s.cerrarCC(ctx, i, hacia, mensaje)
}

// cobradoCC resuelve un pago aprobado en una sola transacción, releyendo el intento:
//   - si se esperaba, registra el cobro (pago, movimiento, imputación, factura, comprobante) y cierra el intento;
//   - si se pasó a mano, lo une al cobro anotado después de ese pase o lo deja PENDIENTE de que alguien decida;
//   - si no coincide el monto o ese pago ya está en otro cobro, queda para revisar en Mercado Pago.
func (s *Servicio) cobradoCC(ctx context.Context, i *dominio.IntentoCobroCC, o dominio.OrdenCobroCC) error {
	if o.PagoID == "" {
		s.falloCC(i.ID)
		return nil
	}
	ctx = context.WithoutCancel(ctx)
	var nuevo dominio.IntentoCobroCC
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		cur, ok, err := s.repo.IntentoCCPorID(ctx, tx, i.ID)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCobroCCNoExiste
		}
		nuevo = cur
		if !cur.Abierto() {
			return nil // ya lo resolvió otra vuelta
		}
		r := respuestaDeCC(cur)
		yaRevisado := r.Revisar
		r.Status, r.PagoID, r.MontoCentavos, r.IDExterno = "processed", o.PagoID, o.MontoCentavos, "mp:"+o.PagoID
		r.Motivo, r.Revisar = "", false
		usado, err := s.integ.puerto.Usado(ctx, tx, r.IDExterno)
		if err != nil {
			return err
		}
		if !r.PasadoManual && (usado || o.MontoCentavos != cur.MontoCentavos) {
			if yaRevisado {
				return nil // ya está anotado y auditado
			}
			r.Revisar, r.Motivo = true, "Ese pago de Mercado Pago ya está en otro cobro. Revisalo en Mercado Pago."
			if !usado {
				r.Motivo = "Mercado Pago informa un pago de " + dinero.FormatearPantalla(o.MontoCentavos) + " y el cobro era de " +
					dinero.FormatearPantalla(cur.MontoCentavos) + ". Revisalo en Mercado Pago."
			}
			nuevo.Estado, nuevo.Respuesta = dominio.CobroCCTimeout, r.texto()
			if err := s.guardarCC(ctx, tx, cur, nuevo); err != nil {
				return err
			}
			return s.auditarCC(ctx, tx, accionQRNoCoincide, nuevo, cur.UsuarioID, cur.DispositivoID, nil, detalleDeCC(nuevo))
		}
		if usado { // pasado a mano y ya anotado con ese mismo pago
			nuevo.Estado, nuevo.Respuesta = dominio.CobroCCCancelado, r.texto()
			return s.guardarCC(ctx, tx, cur, nuevo)
		}
		nuevo.Estado, nuevo.Respuesta = dominio.CobroCCAprobado, r.texto()
		pagoID, unido := int64(0), false
		if r.PasadoManual {
			if pagoID, err = s.unirCC(ctx, tx, nuevo); err != nil {
				return err
			}
			unido = pagoID != 0
		} else if _, err = s.ExigirTurnoAbierto(ctx, tx); err == nil {
			if pagoID, err = s.registrarCC(ctx, tx, nuevo); err != nil {
				return err
			}
		} else if !errors.Is(err, dominio.ErrSinTurno) {
			return err
		}
		if pagoID == 0 {
			nuevo.Tardio = dominio.TardioPendiente
		} else {
			nuevo.PagoID = &pagoID
		}
		if err := s.guardarCC(ctx, tx, cur, nuevo); err != nil || !unido {
			return err
		}
		d := detalleDeCC(nuevo)
		d.Unido = true
		return s.auditarCC(ctx, tx, AccionCobroIntegradoCC, nuevo, cur.UsuarioID, cur.DispositivoID, nil, d)
	})
	if err != nil {
		return err
	}
	*i = nuevo
	if s.pub != nil && nuevo.PagoID != nil {
		s.pub.Despertar()
	}
	return nil
}

func (s *Servicio) guardarCC(ctx context.Context, tx db.Ejecutor, cur, nuevo dominio.IntentoCobroCC) error {
	desde := cur.Estado
	if desde != nuevo.Estado {
		if err := s.integ.puerto.CambioValido(desde, nuevo.Estado); err != nil {
			return err
		}
	}
	return s.repo.CambiarIntentoCC(ctx, tx, desde, nuevo)
}

// unirCC busca el cobro anotado a mano después de pasar i a mano y le pone el pago de Mercado Pago. 0 = no hay.
func (s *Servicio) unirCC(ctx context.Context, tx db.Ejecutor, i dominio.IntentoCobroCC) (int64, error) {
	r := respuestaDeCC(i)
	if !r.PasadoManual || r.PasadoEn == nil {
		return 0, nil
	}
	return s.repo.UnirPagoManualCC(ctx, tx, i.ClienteID, i.CuentaCobroID, i.MedioPago(), montoEntrado(i), *r.PasadoEn, r.IDExterno)
}

// unirAOtroCC une el pago tardío i con el cobro a mano pagoID de otro cliente y devuelve ese cliente. Vuelve a comprobar que
// coincida: entre el aviso y el botón se pudo anular o unir a otro pago.
func (s *Servicio) unirAOtroCC(ctx context.Context, tx db.Ejecutor, i dominio.IntentoCobroCC, pagoID int64) (int64, error) {
	otros, err := s.anotadosAOtros(ctx, tx, i)
	if err != nil {
		return 0, err
	}
	for _, o := range otros {
		if o.PagoID == pagoID {
			return o.ClienteID, s.repo.PonerIDExternoCC(ctx, tx, pagoID, respuestaDeCC(i).IDExterno)
		}
	}
	return 0, dominio.ErrPagoNoCoincide
}

// tardioSinAnotar es el otro orden de unirCC: el pago de Mercado Pago llegó antes de que se anotara el cobro a mano. Devuelve
// el primero sin resolver, pasado a mano, de ese cliente, cuenta, medio y monto; nil si no hay.
func (s *Servicio) tardioSinAnotar(ctx context.Context, tx db.Ejecutor, clienteID, cuentaID int64, medio string, monto dinero.Centavos) (*dominio.IntentoCobroCC, error) {
	conAviso, err := s.repo.IntentosCCConAviso(ctx, tx)
	if err != nil {
		return nil, err
	}
	for _, i := range conAviso {
		if i.Tardio == dominio.TardioPendiente && i.ClienteID == clienteID && i.CuentaCobroID == cuentaID && i.MedioPago() == medio &&
			montoEntrado(i) == monto && respuestaDeCC(i).PasadoManual {
			return &i, nil
		}
	}
	return nil, nil
}

// unirTardioCC cierra un pago tardío con el cobro recién anotado a mano, que ya lleva su ID externo.
func (s *Servicio) unirTardioCC(ctx context.Context, tx db.Ejecutor, i dominio.IntentoCobroCC, pagoID, usuarioID, dispositivoID int64, autorizo *int64) error {
	i.Tardio, i.PagoID = dominio.TardioAnotado, &pagoID
	if err := s.repo.CambiarIntentoCC(ctx, tx, i.Estado, i); err != nil {
		return err
	}
	d := detalleDeCC(i)
	d.Decision, d.Unido = dominio.TardioAnotado, true
	return s.auditarCC(ctx, tx, AccionTardioCC, i, usuarioID, dispositivoID, autorizo, d)
}

// registrarCC anota en la cuenta el pago aprobado de i. La plata ya entró: no se vuelve a validar nada (RF-21).
func (s *Servicio) registrarCC(ctx context.Context, tx db.Ejecutor, i dominio.IntentoCobroCC) (int64, error) {
	if i.Tardio == "" { // lo registra el sistema: queda a nombre de quien abrió el cobro, en su caja
		ctx = operador.Con(ctx, operador.Operador{UsuarioID: i.UsuarioID, DispositivoID: i.DispositivoID})
		ctx = sesion.ConDispositivo(ctx, sesion.Dispositivo{ID: i.DispositivoID})
	}
	cuenta, clave, tope := i.CuentaCobroID, i.ClaveSolicitud, i.TopeCentavos
	out, err := s.cobrarEnTx(ctx, tx, i.ClienteID, dominio.PedidoCobroCC{MontoCentavos: montoEntrado(i), Medio: i.MedioPago(),
		CuentaCobroID: &cuenta, Nota: i.Nota, Receptor: i.Receptor, AFavor: i.AFavor, Imprimir: i.Imprimir, ClaveSolicitud: &clave},
		nil, &cobroIntegrado{idExterno: respuestaDeCC(i).IDExterno, accion: AccionCobroIntegradoCC, tope: &tope})
	if err != nil {
		return 0, err
	}
	if out.Repetido {
		return 0, dominio.ErrClaveCobroRepetida // la clave ya la usó otro cobro
	}
	return out.Pago.ID, nil
}

// VueltaCobrosIntegrados es un paso del poller: a lo sumo una operación por cuenta con un cobro de deuda abierto. También
// recupera tras un reinicio (RNF-08). Sin cobros abiertos no sale a la red.
func (s *Servicio) VueltaCobrosIntegrados(ctx context.Context) error {
	if s.integ == nil {
		return nil
	}
	var abiertos []dominio.IntentoCobroCC
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		abiertos, err = s.repo.IntentosCCAbiertos(ctx, q)
		return err
	})
	if err != nil {
		return err
	}
	errs := make([]error, len(abiertos))
	var wg sync.WaitGroup
	for k, i := range abiertos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer registro.AtajarPanico(nil, "consulta de cobros de cuenta") // B-056
			if err := s.seguirCobroCC(ctx, i.ID, i.CuentaCobroID); err != nil {
				errs[k] = fmt.Errorf("cobro de cuenta %d: %w", i.ID, err)
			}
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (s *Servicio) seguirCobroCC(ctx context.Context, id, cuentaID int64) error {
	candado := s.integ.candado(cuentaID)
	if !candado.TryLock() {
		return nil // lo está atendiendo la pantalla
	}
	defer candado.Unlock()
	var i dominio.IntentoCobroCC
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		i, _, err = s.repo.IntentoCCPorID(ctx, q, id)
		return err
	})
	if err != nil || !i.Abierto() {
		return err
	}
	defer func() { s.avisarCobroCC(i) }()
	ahora := s.reloj.Ahora()
	vencido := ahora.After(i.VenceEn.Add(margenVencida))
	if s.integ.rechazada(cuentaID) && !vencido {
		return nil // no sale a la red hasta reconectar la cuenta; los vencidos se cierran igual
	}
	if _, ok := s.integ.coord.PuedeConsultar(cuentaID, ahora); !ok {
		return nil
	}
	mp := s.integ.coord.LockCuenta(cuentaID)
	mp.Lock()
	defer mp.Unlock()
	if s.integ.rechazada(cuentaID) {
		return s.cerrarSinTokenCC(ctx, &i)
	}
	return s.avanzarCobroCC(ctx, &i)
}

// cerrarSinTokenCC cierra un cobro vencido de una cuenta cuyo token fue rechazado: no se le puede preguntar y, abierto, no
// deja cerrar la caja. El rechazo pudo ser pasajero: con orden conocida se pregunta una última vez.
func (s *Servicio) cerrarSinTokenCC(ctx context.Context, i *dominio.IntentoCobroCC) error {
	if i.OrdenID != "" {
		_, err := s.consultarCC(ctx, *i)
		if !s.integ.rechazada(i.CuentaCobroID) {
			return nil // el token anda: la próxima vuelta lo resuelve
		}
		switch codigoCC(err) {
		case "":
			return err
		case dominio.ErrMPNoResponde.Codigo, "mp_limite":
			return nil // un corte no dice nada del cobro
		}
	}
	if i.Estado == dominio.CobroCCCreado { // 7.4: Creado no pasa directo a Cancelado
		if err := s.cambiarCobroCC(ctx, i, func(n *dominio.IntentoCobroCC) { n.Estado = dominio.CobroCCTimeout }, nil); err != nil {
			return err
		}
	}
	return s.sinConfirmarCC(ctx, i)
}
