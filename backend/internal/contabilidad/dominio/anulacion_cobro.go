package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Anulación de un cobro de cuenta corriente mal cargado (RF-21, RN-01, RN-21, RN-22, ADR 0126).

// maxMotivoAnulacion es el largo máximo del motivo, en caracteres (igual al CHECK de anulacion_cobro_cc).
const maxMotivoAnulacion = 120

var (
	// ErrClaveAnulacionRepetida: la clave del envío ya se usó para anular otro cobro o con otro motivo.
	ErrClaveAnulacionRepetida = &Error{"clave_repetida", "Esa anulación ya se registró con otros datos. Revisá la cuenta del cliente."}
	// ErrCobroAnulado: el cobro ya se anuló.
	ErrCobroAnulado = &Error{"cobro_anulado", "Ese cobro ya está anulado."}
)

// Por qué un cobro todavía no se puede anular. El código también va en la cuenta del cliente.
var (
	ErrAnularConFactura  = &Error{"requiere_nota_credito", "Ese cobro tiene factura. Primero hacé la nota de crédito por el total."}
	ErrAnularNCEnTramite = &Error{"nota_credito_en_tramite", "La nota de crédito de ese cobro todavía está en trámite. Probá cuando ARCA la autorice."}
	ErrAnularNCRechazada = &Error{"nota_credito_rechazada", "ARCA rechazó la nota de crédito de ese cobro. Primero resolvela en Facturación pendiente."}
	ErrAnularEnTramite   = &Error{"factura_en_tramite", "La factura de ese cobro todavía está en trámite. Probá cuando salga."}
	ErrAnularRechazada   = &Error{"factura_rechazada", "ARCA rechazó la factura de ese cobro. Primero resolvela en Facturación pendiente."}
	ErrAnularElegirCobro = &Error{"transferencia_a_elegir", "Primero elegí a qué transferencia corresponde ese cobro."}
	// ErrAnularSaldoFacturado: al abrirse la deuda, plata a favor que ya salió en la factura de otro cobro pasaría a una
	// compra que ya tiene la suya, y quedaría facturada dos veces (RN-04, ADR 0097).
	ErrAnularSaldoFacturado = &Error{"saldo_ya_facturado", "Este cliente tiene plata a favor ya facturada por otro cobro, y pasaría a una compra que ya tiene factura. Primero anulá ese otro cobro."}
	bloqueosAnulacion       = []*Error{ErrAnularElegirCobro, ErrAnularRechazada, ErrAnularEnTramite, ErrAnularNCRechazada, ErrAnularNCEnTramite, ErrAnularConFactura}
	errPagoInvalidoAnular   = DatosInvalidos("Ese cobro no es válido.")
)

// FacturaDeCobroAnular es lo que se mira de la factura de un cobro, la suya o la del cobro recibido unido, antes de anularlo.
type FacturaDeCobroAnular struct {
	Elegir                   bool // falta elegir a qué transferencia corresponde
	Rechazada                bool
	EnTramite                bool // sin CAE todavía, o pedida y sin crear
	Vigente                  bool // con CAE y sin anular entera
	NCRechazada, NCEnTramite bool
}

// Bloqueo es el motivo por el que ese cobro no se puede anular, o nil.
func (f FacturaDeCobroAnular) Bloqueo() *Error {
	for i, si := range []bool{f.Elegir, f.Rechazada, f.EnTramite, f.NCRechazada, f.NCEnTramite, f.Vigente} {
		if si {
			return bloqueosAnulacion[i]
		}
	}
	return nil
}

// PedidoAnulacionCobro es lo que llega para anular un cobro.
type PedidoAnulacionCobro struct {
	Motivo string
	// ClaveSolicitud identifica el envío: repetirla devuelve la primera anulación.
	ClaveSolicitud string
	// PIN del Dueño, siempre. No se guarda.
	PIN registro.Secreto
}

// AnulacionCobro es una fila de ANULACION_COBRO_CC (7.2), de solo agregado.
type AnulacionCobro struct {
	ID             int64
	PagoID         int64
	MovimientoID   int64 // el AJUSTE que devuelve la deuda
	TurnoID        int64 // el turno abierto al anular
	MontoCentavos  dinero.Centavos
	Motivo         string
	ClaveSolicitud string
	UsuarioID      int64
	AutorizadoPor  int64
	CreatedAt      time.Time
	// Solo lectura, para mostrar «Se anuló el cobro del 24/12», con quién y por qué.
	UsuarioNombre  string
	AutorizoNombre string
	FechaCobro     time.Time
}

// ResultadoAnulacionCobro es la anulación con el saldo de antes y de después de ella.
type ResultadoAnulacionCobro struct {
	Cliente               Cliente
	Anulacion             AnulacionCobro
	Movimiento            MovimientoCC
	Pago                  Pago
	SaldoAnteriorCentavos dinero.Centavos
	SaldoActualCentavos   dinero.Centavos
	// OtroTurno: el cobro era de un turno ya cerrado; el descuento cuenta en el de hoy.
	OtroTurno bool
	// Repetida: la clave ya estaba y esta es la primera anulación; no se escribió nada.
	Repetida bool
}

// AjustePropio es un saldo a favor que baja primero una deuda en particular.
type AjustePropio struct {
	MovimientoID      int64
	RemanenteCentavos dinero.Centavos
	CargoID           int64 // la compra devuelta; 0 = la deuda inicial
}

// ValidarAnulacionCobro controla los datos y devuelve el pedido con el motivo sin espacios de más.
func ValidarAnulacionCobro(pagoID int64, p PedidoAnulacionCobro) (PedidoAnulacionCobro, error) {
	if pagoID <= 0 {
		return p, errPagoInvalidoAnular
	}
	if p.ClaveSolicitud == "" {
		return p, DatosInvalidos("Falta la clave de la solicitud.")
	}
	if err := ValidarClaveSolicitud(&p.ClaveSolicitud); err != nil {
		return p, err
	}
	p.Motivo = strings.TrimSpace(p.Motivo)
	if n := utf8.RuneCountInString(p.Motivo); n == 0 || n > maxMotivoAnulacion {
		return p, DatosInvalidos("Escribí el motivo, de hasta 120 letras.")
	}
	return p, nil
}

// CobrosAnulados son los cobros de cuenta de un medio y una cuenta anulados en un turno. El monto va en positivo.
type CobrosAnulados struct {
	Medio         string
	CuentaCobroID *int64 // nil: efectivo
	CuentaNombre  string
	Cantidad      int
	MontoCentavos dinero.Centavos
}
