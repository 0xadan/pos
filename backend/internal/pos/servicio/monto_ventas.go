package servicio

import (
	"context"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Periodo es [Desde, Hasta).
type Periodo struct{ Desde, Hasta time.Time }

// ResumenPorMonto son las ventas de unos períodos vistas desde una oferta por monto (RF-14).
type ResumenPorMonto struct {
	Llegaron, ConDescuento int
	Descontado             dinero.Centavos
}

// ResumenPorMonto cuenta las ventas confirmadas que llegaron al monto y las que tuvieron el descuento de la oferta.
func (s *Servicio) ResumenPorMonto(ctx context.Context, ofertaID int64, minimo dinero.Centavos, periodos []Periodo) (ResumenPorMonto, error) {
	return s.repo.ResumenPorMonto(ctx, s.base.Lector(), ofertaID, minimo, periodos)
}

// UltimaVentaDeMonto es la venta confirmada más nueva que llega al monto, si hay.
func (s *Servicio) UltimaVentaDeMonto(ctx context.Context, minimo dinero.Centavos) (int64, bool, error) {
	return s.repo.UltimaVentaDeMonto(ctx, s.base.Lector(), minimo)
}
