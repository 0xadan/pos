package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Cobro de cuenta corriente con el QR de la caja o con MP Point (INTENTO_COBRO_CC, RF-08, RF-21, RN-03, propuesta 0131).
// Los estados y pasos son los del intento de una venta (7.4); lo único propio es qué se hace con un pago que llegó tarde.

// Medios de un cobro integrado de cuenta.
const (
	CobroCCQR    = "QR"
	CobroCCPoint = "POINT"
)

// Estados de 7.4, como los guarda intento_cobro_cc.
const (
	CobroCCCreado    = "Creado"
	CobroCCEsperando = "EsperandoPago"
	CobroCCAprobado  = "Aprobado"
	CobroCCRechazado = "Rechazado"
	CobroCCVencido   = "Vencido"
	CobroCCCancelado = "Cancelado"
	CobroCCTimeout   = "Timeout"
)

// Qué se decidió sobre un pago aprobado que llegó tarde.
const (
	TardioPendiente = "PENDIENTE"
	TardioAnotado   = "ANOTADO"
	TardioDevuelto  = "DEVUELTO"
)

var (
	ErrCobroQRApagado  = &Error{Codigo: "no_disponible", Mensaje: "El cobro con QR integrado está apagado."}
	ErrCobroPointEnCC  = &Error{Codigo: "no_disponible", Mensaje: "Con la terminal, el cobro de una deuda se carga a mano."}
	ErrMedioIntegrado  = DatosInvalidos("Ese medio no se cobra desde acá.")
	ErrCobroCCNoExiste = &Error{Codigo: CodigoNoExiste, Mensaje: "Ese cobro no existe."}
	ErrCuentaOcupada   = &Error{Codigo: "cobro_en_curso", Mensaje: "Esa cuenta está esperando otro cobro. Terminá ese primero."}
	// ErrCobroDeOtroEquipo: el cobro en espera lo verifica, confirma o cancela quien lo inició, o la PC (T-AND1-02).
	ErrCobroDeOtroEquipo = &Error{Codigo: "cobro_en_curso", Mensaje: "Otro equipo está esperando un pago de este cliente."}
	ErrTarjetaEnLaCaja   = &Error{Codigo: "tarjeta_en_la_caja", Mensaje: "Con tarjeta se cobra en la caja de la PC."}
	ErrPagoSinAnotar     = &Error{Codigo: "pago_sin_anotar", Mensaje: "Hay un pago de este cliente sin anotar. Miralo en la PC."}
	ErrClienteEsperando  = &Error{Codigo: "cobro_en_curso", Mensaje: "Este cliente tiene un cobro esperando el pago. Terminá ese primero."}
	ErrMPSiResponde      = &Error{Codigo: "mp_responde", Mensaje: "Mercado Pago está respondiendo: esperá o cancelá el cobro."}
	ErrMPNoResponde      = &Error{Codigo: "no_disponible", Mensaje: "Mercado Pago no responde. Probá de nuevo."}
	ErrNoSeCancelo       = &Error{Codigo: "no_disponible", Mensaje: "Todavía no se pudo cancelar. Probá de nuevo."}
	ErrPagoSinTardio     = &Error{Codigo: "cobro_cerrado", Mensaje: "Ese cobro no tiene un pago para resolver."}
	ErrPagoResuelto      = &Error{Codigo: "pago_resuelto", Mensaje: "Ese pago ya se resolvió."}
	ErrPagoNoCoincide    = &Error{Codigo: "pago_no_coincide", Mensaje: "Ese cobro ya no coincide con este pago. Fijate de nuevo."}
)

// PagoAnotadoA es un cobro anotado a mano a otro cliente que puede ser la plata de un pago tardío (RN-03).
type PagoAnotadoA struct {
	PagoID        int64
	ClienteID     int64
	ClienteNombre string
}

// CobroCuentaEnCurso traba el Cierre Z con un cobro de cuenta que espera el pago (RF-20).
func CobroCuentaEnCurso(cliente string) *Error {
	return &Error{Codigo: "cobro_cuenta_en_curso", Mensaje: "Hay un cobro de cuenta de " + cliente +
		" esperando el pago. Resolvelo, cancelalo o pasalo a cobro a mano antes de cerrar."}
}

// IntentoCobroCC es una orden de Mercado Pago por la deuda de un cliente. OrdenID queda vacío hasta que Mercado Pago
// responde.
type IntentoCobroCC struct {
	ID, ClienteID, CuentaCobroID int64
	Medio                        string
	MontoCentavos                dinero.Centavos
	ClaveSolicitud               string // la del envío; después es la del pago
	ClaveIdempotencia            string
	ReferenciaExterna            string
	OrdenID                      string
	Estado                       string
	VenceEn, CreatedAt           time.Time
	Respuesta                    string // respuesta_json
	Nota                         *string
	Receptor                     *ReceptorCC
	TopeCentavos                 dinero.Centavos
	AFavor, Imprimir             bool
	UsuarioID, DispositivoID     int64
	PagoID                       *int64
	Tardio                       string // "" = no llegó tarde
	Visto                        bool
}

// Abierto dice si todavía no se sabe qué pasó con el cobro.
func (i IntentoCobroCC) Abierto() bool {
	return i.Estado == CobroCCCreado || i.Estado == CobroCCEsperando || i.Estado == CobroCCTimeout
}

// MedioPago es el medio con el que queda el PAGO.
func (i IntentoCobroCC) MedioPago() string {
	if i.Medio == CobroCCPoint {
		return "TARJETA"
	}
	return i.Medio
}

// OrdenCobroCC es lo que informa Mercado Pago. Resultado es un estado de 7.4; vacío: sigue pendiente.
type OrdenCobroCC struct {
	ID, Resultado, PagoID string
	MontoCentavos         dinero.Centavos
}
