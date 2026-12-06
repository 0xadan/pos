package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// ComponentesEsperado son los sumandos de RN-22 para un turno. Retiros,
// pagos a proveedores y gastos van en positivo (restan); las devoluciones en
// efectivo vienen ya negativas, como en PAGO (suman).
type ComponentesEsperado struct {
	FondoFijoCentavos            dinero.Centavos
	PagosEfectivoVentasCentavos  dinero.Centavos // neto de vuelto
	CobrosCCEfectivoCentavos     dinero.Centavos
	IngresosCentavos             dinero.Centavos
	RetirosCentavos              dinero.Centavos
	PagosProveedorCentavos       dinero.Centavos
	GastosCentavos               dinero.Centavos
	DevolucionesEfectivoCentavos dinero.Centavos
}

// CalcularEsperado aplica RN-22: fondo + efectivo de ventas + cobros CC en
// efectivo + ingresos − retiros − pagos a proveedores − gastos +
// devoluciones. Puede dar negativo (supuesto 4: sin tope contra el esperado).
func CalcularEsperado(c ComponentesEsperado) dinero.Centavos {
	return c.FondoFijoCentavos +
		c.PagosEfectivoVentasCentavos +
		c.CobrosCCEfectivoCentavos +
		c.IngresosCentavos -
		c.RetirosCentavos -
		c.PagosProveedorCentavos -
		c.GastosCentavos +
		c.DevolucionesEfectivoCentavos
}

// Diferencia es contado − esperado (RF-20): positiva = Sobrante, negativa =
// Faltante, cero = Sin diferencia.
func Diferencia(contado, esperado dinero.Centavos) dinero.Centavos {
	return contado - esperado
}

// VentasMedio es el total cobrado de ventas con un medio (PAGO.medio). En
// EFECTIVO es neto de vuelto, como PAGO.monto_centavos.
type VentasMedio struct {
	Medio         string
	MontoCentavos dinero.Centavos
}

// ResumenTurno es lo que muestran e imprimen el Cierre X, F2 y el Cierre Z.
// Todo se suma por PAGO.turno_id y MOVIMIENTO_CAJA.turno_id hasta Hasta
// (inclusive): un ticket pausado cuenta en el turno donde se cobró.
type ResumenTurno struct {
	TurnoID        int64
	Apertura       time.Time
	Hasta          time.Time
	Operador       string // quien abrió el turno
	CantidadVentas int    // ventas distintas con PAGO de este turno
	VentasPorMedio []VentasMedio
	Componentes    ComponentesEsperado
	Movimientos    []DetalleMovimiento
}

// EsperadoCentavos es el efectivo esperado del resumen (RN-22).
func (r ResumenTurno) EsperadoCentavos() dinero.Centavos { return CalcularEsperado(r.Componentes) }

// CierreTurno es un turno CERRADO con los importes congelados en CAJA_TURNO.
type CierreTurno struct {
	TurnoID            int64
	Apertura, Cierre   time.Time
	Operador           string
	FondoFijoCentavos  dinero.Centavos
	EsperadoCentavos   dinero.Centavos
	ContadoCentavos    dinero.Centavos
	DiferenciaCentavos dinero.Centavos
}

// PreviaCierre es F2 y el paso 1 del Z: no se guarda.
type PreviaCierre struct {
	Resumen            ResumenTurno
	EsperadoCentavos   dinero.Centavos
	ContadoCentavos    dinero.Centavos
	DiferenciaCentavos dinero.Centavos
}

// ResultadoCierreZ es el turno recién cerrado.
type ResultadoCierreZ struct {
	Resumen            ResumenTurno
	EsperadoCentavos   dinero.Centavos
	ContadoCentavos    dinero.Centavos
	DiferenciaCentavos dinero.Centavos
	Cierre             time.Time
	TicketsEnEspera    int
}

// ImpresionCierre es lo que hace falta para imprimir un X o un Z.
type ImpresionCierre struct {
	Resumen         ResumenTurno
	Cierre          *CierreTurno // nil si el turno sigue abierto
	TicketsEnEspera int          // en un turno cerrado, los que había al cerrar
}
