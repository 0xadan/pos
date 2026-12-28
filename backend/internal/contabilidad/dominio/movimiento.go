package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// maxConceptoMovimiento es el largo máximo del concepto, en caracteres
// (supuesto 3 del plan T-PC1-18; igual al CHECK de la 0008).
const maxConceptoMovimiento = 80

// TipoMovimiento es MOVIMIENTO_CAJA.tipo (7.2).
type TipoMovimiento string

const (
	MovCajaRetiro        TipoMovimiento = "RETIRO"
	MovCajaPagoProveedor TipoMovimiento = "PAGO_PROVEEDOR"
	MovCajaGasto         TipoMovimiento = "GASTO"
	MovCajaIngreso       TipoMovimiento = "INGRESO"
)

// MovimientoCaja es una fila inmutable de MOVIMIENTO_CAJA (7.2).
type MovimientoCaja struct {
	ID             int64
	TurnoID        int64
	UsuarioID      int64
	Tipo           TipoMovimiento
	ProveedorID    *int64
	MontoCentavos  dinero.Centavos
	Concepto       *string
	FechaHora      time.Time
	CreatedAt      time.Time
	ClaveSolicitud *string // clave por envío (ADR 0019); solo se escribe en el INSERT
}

// PedidoMovimiento es lo que llega por API para R (retiro), Alt+I (ingreso)
// e Y (pago a proveedor).
type PedidoMovimiento struct {
	Tipo          TipoMovimiento
	MontoCentavos dinero.Centavos
	Concepto      *string
	ProveedorID   *int64
	// ClaveSolicitud identifica el envío: repetirla devuelve el primer movimiento (ADR 0019). nil = sin protección.
	ClaveSolicitud *string
}

// MismoMovimiento compara un pedido ya validado con el movimiento que guardó su clave.
func (p PedidoMovimiento) MismoMovimiento(m MovimientoCaja) bool {
	return p.Tipo == m.Tipo && p.MontoCentavos == m.MontoCentavos &&
		punterosIguales(p.Concepto, m.Concepto) && punterosIguales(p.ProveedorID, m.ProveedorID)
}

func punterosIguales[T comparable](a, b *T) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// ValidarMovimiento valida el pedido y lo devuelve normalizado: concepto
// recortado (nil si queda vacío). RF-50, RF-69, HU-20, RNF-12. GASTO existe
// en la tabla pero no se acepta por API en esta etapa (supuesto 11).
func ValidarMovimiento(p PedidoMovimiento) (PedidoMovimiento, error) {
	switch p.Tipo {
	case MovCajaRetiro, MovCajaIngreso, MovCajaPagoProveedor:
	default:
		return PedidoMovimiento{}, DatosInvalidos("Ese tipo de movimiento no existe.")
	}
	if p.MontoCentavos < 1 || p.MontoCentavos > dinero.MaxImporteCentavos {
		return PedidoMovimiento{}, ErrMontoInvalido
	}

	var concepto *string
	if p.Concepto != nil {
		if c := strings.TrimSpace(*p.Concepto); c != "" {
			concepto = &c
		}
	}
	if concepto != nil && utf8.RuneCountInString(*concepto) > maxConceptoMovimiento {
		return PedidoMovimiento{}, ErrConceptoInvalido
	}
	if p.Tipo == MovCajaIngreso && concepto == nil {
		return PedidoMovimiento{}, ErrConceptoInvalido
	}

	var proveedor *int64
	if p.Tipo == MovCajaPagoProveedor {
		if p.ProveedorID == nil || *p.ProveedorID <= 0 {
			return PedidoMovimiento{}, ErrProveedorInvalido
		}
		id := *p.ProveedorID
		proveedor = &id
	} else if p.ProveedorID != nil {
		return PedidoMovimiento{}, DatosInvalidos("Ese movimiento no lleva proveedor.")
	}

	return PedidoMovimiento{
		Tipo:           p.Tipo,
		MontoCentavos:  p.MontoCentavos,
		Concepto:       concepto,
		ProveedorID:    proveedor,
		ClaveSolicitud: p.ClaveSolicitud,
	}, nil
}

// DetalleMovimiento es un movimiento con los nombres que se muestran e
// imprimen: el del proveedor (el de hoy, por JOIN) y el del usuario.
type DetalleMovimiento struct {
	MovimientoCaja
	ProveedorNombre *string
	UsuarioNombre   string
	// Repetido: la clave ya estaba y este es el primer movimiento; no se escribió nada.
	Repetido bool
}
