package servicio

import (
	"context"

	"pos/backend/internal/catalogo/dominio"
)

// ProductosQueVencen son los productos a la venta con fecha de vencimiento hasta dentro de dias días, con lo ya
// vencido (RF-36). Es la lectura del asistente (T-NUE-156): misma regla que «Vence pronto», con otra ventana.
func (s *Servicio) ProductosQueVencen(ctx context.Context, dias int) ([]dominio.Producto, error) {
	ps, err := s.repo.ListarProductos(ctx, s.base.Lector(), FiltroProductos{
		Revisar:         RevisarPorVencer,
		VenceHasta:      dominio.DiaLocal(s.ahora().AddDate(0, 0, dias)),
		OcultarAgotados: s.StockGlobal(),
	})
	for i := range ps {
		ps[i] = s.completarStock(ps[i])
	}
	return ps, err
}
