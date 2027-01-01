package servicio

// Sorteo con cupones (T-NUE-161, RF-100, RN-32): lo que pos le avisa al sorteo y lo que el sorteo lee de las ventas.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// EventoCuponSorteoImpresionPedida lo publica el repartidor después del ticket, sin vencimiento; lo consume hardware.
const EventoCuponSorteoImpresionPedida = "CuponSorteoImpresionPedida"

// VentaConNumeros es lo que cuenta de una venta que se está confirmando.
type VentaConNumeros struct {
	VentaID, UsuarioID int64
	ConfirmadaEn       time.Time
	Base, Fiado        dinero.Centavos // dominio.BaseSorteo y lo fiado
}

// DevolucionDeNumeros es lo devuelto de una venta, contando la devolución que se está registrando.
type DevolucionDeNumeros struct {
	VentaID, DevolucionID int64
	Devuelto              dinero.Centavos // acumulado, dominio.DevueltoSorteo
	Anulada               bool
}

// Sorteos es el puerto al sorteo (lo cumple pos/adaptadores/ofertas). nil = sin sorteos.
type Sorteos interface {
	// EntregarTx da los números de la venta y devuelve el id de la impresión a pedir (0 = no participa). Va dentro de
	// un db.EnSavepoint: si falla, la venta se confirma sin números; solo ErrSavepointRoto la corta.
	EntregarTx(ctx context.Context, tx db.Ejecutor, v VentaConNumeros) (int64, error)
	// TieneCuponTx dice si la venta participa. No mira la llave: un número ya entregado se anula igual (RN-32).
	TieneCuponTx(ctx context.Context, tx db.Ejecutor, ventaID int64) (bool, error)
	// AnularTx anula los que ya no corresponden. Sin savepoint: si falla, la devolución entera no queda.
	AnularTx(ctx context.Context, tx db.Ejecutor, d DevolucionDeNumeros) error
}

// ConSorteos conecta el sorteo con la venta y la devolución; log recibe las fallas que no frenan la venta.
func (s *Servicio) ConSorteos(x Sorteos, log *slog.Logger) *Servicio {
	s.sorteos, s.logSorteos = x, log
	return s
}

// entregarNumeros da los números del sorteo de la venta que se confirma y devuelve la impresión a pedir (0 = nada). Va
// en un savepoint: el sorteo nunca frena un cobro (fila 65); solo corta si la transacción quedó inservible.
func (s *Servicio) entregarNumeros(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, fiado dinero.Centavos) (int64, error) {
	if s.sorteos == nil {
		return 0, nil
	}
	var impresion int64
	err := db.EnSavepoint(ctx, tx, "sorteo_venta", func() (err error) {
		impresion, err = s.sorteos.EntregarTx(ctx, tx, VentaConNumeros{VentaID: v.ID, UsuarioID: operador.ID(ctx, v.UsuarioID),
			ConfirmadaEn: v.FechaHora, Base: dominio.BaseSorteo(v.Items, fiado), Fiado: fiado})
		return err
	})
	if errors.Is(err, db.ErrSavepointRoto) {
		return 0, err
	}
	if err != nil {
		s.logSorteos.WarnContext(ctx, "no se pudieron dar los números del sorteo; la venta queda confirmada",
			"venta_id", v.ID, "error", err)
		return 0, nil
	}
	return impresion, nil
}

// anularNumeros avisa al sorteo, dentro de la transacción de la devolución, cuánto de lo que cuenta lleva devuelto la
// venta. Sin savepoint: si no se puede anular, la devolución no queda y se repite (D2: un número devuelto no gana).
func (s *Servicio) anularNumeros(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, devolucionID int64) error {
	if s.sorteos == nil {
		return nil
	}
	if tiene, err := s.sorteos.TieneCuponTx(ctx, tx, v.ID); err != nil || !tiene {
		return err
	}
	porItem, err := s.repo.DevueltoPorItem(ctx, tx, v.ID)
	if err != nil {
		return err
	}
	// Se relee: v todavía no trae las cantidades de esta devolución.
	ahora, err := s.repo.LeerVentaPorID(ctx, tx, v.ID)
	if err != nil {
		return err
	}
	if ahora == nil {
		return fmt.Errorf("sorteo: no está la venta %d", v.ID)
	}
	devuelto, err := dominio.DevueltoSinRecargos(ahora, porItem)
	if err != nil {
		return err
	}
	return s.sorteos.AnularTx(ctx, tx, DevolucionDeNumeros{VentaID: v.ID, DevolucionID: devolucionID, Devuelto: devuelto,
		Anulada: v.Estado == dominio.VentaAnulada})
}

// VentaParaSorteo son los datos de una venta con cupón.
type VentaParaSorteo struct {
	NumeroTicket    int64
	FechaHora       time.Time
	Total, Devuelto dinero.Centavos
	Anulada         bool
}

// VentasParaSorteo lee las ventas de esos cupones; una que no existe no está en el mapa.
func (s *Servicio) VentasParaSorteo(ctx context.Context, ids []int64) (map[int64]VentaParaSorteo, error) {
	out := make(map[int64]VentaParaSorteo, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		for _, id := range ids {
			v, err := s.repo.LeerVentaPorID(ctx, q, id)
			if err != nil {
				return err
			}
			if v == nil {
				continue
			}
			devs, err := s.repo.ListarDevolucionesDeVenta(ctx, q, id)
			if err != nil {
				return err
			}
			r := VentaParaSorteo{NumeroTicket: v.NumeroTicket, FechaHora: v.FechaHora, Total: v.TotalFinalCentavos,
				Anulada: v.Estado == dominio.VentaAnulada}
			for _, d := range devs {
				r.Devuelto += d.MontoCentavos
			}
			out[id] = r
		}
		return nil
	})
	return out, err
}
