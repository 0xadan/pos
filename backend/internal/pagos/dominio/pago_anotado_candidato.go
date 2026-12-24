package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// BusquedaPagoAnotado dice qué pagos anotados a mano pueden ser un cobro que se va a facturar a mano (RN-23):
// los de monto igual creados en [Desde, Hasta] y los que difieren hasta Margen creados en [DiaDesde, DiaHasta).
type BusquedaPagoAnotado struct {
	Monto              dinero.Centavos
	Margen             dinero.Centavos
	Desde, Hasta       time.Time
	DiaDesde, DiaHasta time.Time
}

// MargenMontoCercano es el mayor entre pb puntos básicos del monto y el fijo. No es plata que se cobre: es un umbral,
// y truncar equivale a comparar diferencia*10000 <= pb*monto.
func MargenMontoCercano(monto dinero.Centavos, pb int64, fijo dinero.Centavos) dinero.Centavos {
	return max(monto*dinero.Centavos(pb)/10_000, fijo)
}

// BusquedaDe arma la búsqueda para un cobro: 7 días antes de su pago y hasta ahora, y el mismo día (Buenos Aires)
// para un monto distinto.
func BusquedaDe(c CobroRecibido, ahora time.Time, cfg ConfigCobrosRecibidos) BusquedaPagoAnotado {
	f := c.FechaPago.In(ZonaBuenosAires)
	dia := time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, ZonaBuenosAires)
	return BusquedaPagoAnotado{
		Monto: c.Monto, Margen: MargenMontoCercano(c.Monto, cfg.MontoCercanoPB, cfg.MontoCercanoCentavos),
		Desde: c.FechaPago.Add(-AntesParaElegir), Hasta: ahora,
		DiaDesde: dia, DiaHasta: dia.AddDate(0, 0, 1),
	}
}

// CandidatoPagoAnotado es un pago de una venta o de un cobro de cuenta que puede ser el cobro que se quiere facturar.
// No lleva ningún dato de quien pagó.
type CandidatoPagoAnotado struct {
	PagoID        int64
	Fecha         time.Time
	Medio         string
	Monto         dinero.Centavos
	CuentaCobroID *int64
	Cuenta        string
	VentaTicket   *int64
	DeCuenta      bool
	Cliente       string
	// Factura del pago que no esté descartada; nil si no tiene.
	Factura *FacturaDePago
}

// FacturaDePago resume la factura de un pago anotado.
type FacturaDePago struct {
	Estado     string
	Numero     *int64
	PuntoVenta int
}

// PagoAnotadoError es ErrCobroYaAnotado con los pagos que hacen dudar.
type PagoAnotadoError struct{ Candidatos []CandidatoPagoAnotado }

func (e *PagoAnotadoError) Error() string { return ErrCobroYaAnotado.Error() }

// Unwrap permite errors.Is(err, ErrCobroYaAnotado).
func (e *PagoAnotadoError) Unwrap() error { return ErrCobroYaAnotado }
