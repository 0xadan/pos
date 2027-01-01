package ofertas

import (
	"context"

	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

// AdaptadorSorteos implementa pos/servicio.Sorteos sobre el servicio de sorteos.
type AdaptadorSorteos struct{ svc *ofservicio.Sorteos }

var _ servicio.Sorteos = (*AdaptadorSorteos)(nil)

// NuevoSorteos arma el adaptador.
func NuevoSorteos(svc *ofservicio.Sorteos) *AdaptadorSorteos { return &AdaptadorSorteos{svc} }

// EntregarTx da los números de la venta en su transacción.
func (a *AdaptadorSorteos) EntregarTx(ctx context.Context, tx db.Ejecutor, v servicio.VentaConNumeros) (int64, error) {
	return a.svc.EntregarTx(ctx, tx, ofservicio.VentaSorteo{VentaID: v.VentaID, UsuarioID: v.UsuarioID,
		ConfirmadaEn: v.ConfirmadaEn, Base: v.Base, Fiado: v.Fiado})
}

// TieneCuponTx dice si la venta tiene cupón.
func (a *AdaptadorSorteos) TieneCuponTx(ctx context.Context, tx db.Ejecutor, ventaID int64) (bool, error) {
	return a.svc.TieneCuponTx(ctx, tx, ventaID)
}

// AnularTx anula los números que la devolución deja sin pagar.
func (a *AdaptadorSorteos) AnularTx(ctx context.Context, tx db.Ejecutor, d servicio.DevolucionDeNumeros) error {
	return a.svc.AnularTx(ctx, tx, ofservicio.AjusteSorteo{VentaID: d.VentaID, DevolucionID: d.DevolucionID,
		Devuelto: d.Devuelto, Anulada: d.Anulada})
}
