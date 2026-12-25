package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Movimientos de stock de un producto (RF-19, propuesta 0133): solo lectura.

// LimiteMovimientosStock es de a cuántos se muestran si no se pide otra cosa.
const LimiteMovimientosStock = 50

// FiltroMovimientosStock pagina hacia atrás: AntesDeID es exclusivo (0 = desde el más nuevo).
type FiltroMovimientosStock struct {
	SinVentas bool
	AntesDeID int64
	Limite    int // 0 = LimiteMovimientosStock
}

// MovimientosStockProducto es una página y el producto con su stock, leídos en la misma instantánea.
type MovimientosStockProducto struct {
	Producto    dominio.Producto
	Movimientos []dominio.MovimientoStockVista
	// SiguienteAntesDeID es el AntesDeID de la página siguiente; nil si no hay más.
	SiguienteAntesDeID *int64
}

// MovimientosStock lista cómo se llegó al stock de un producto, del más nuevo al más viejo. ErrNoExiste si no está.
func (s *Servicio) MovimientosStock(ctx context.Context, productoID int64, f FiltroMovimientosStock) (MovimientosStockProducto, error) {
	limite := f.Limite
	if limite <= 0 {
		limite = LimiteMovimientosStock
	}
	f.Limite = limite + 1 // uno de más dice si hay otra página
	var out MovimientosStockProducto
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		p, err := s.repo.LeerProducto(ctx, q, productoID)
		if err != nil {
			return err
		}
		out.Producto = s.completarStock(p)
		out.Movimientos, err = s.repo.ListarMovimientosStock(ctx, q, productoID, f)
		return err
	})
	if err != nil {
		return MovimientosStockProducto{}, fmt.Errorf("movimientos de stock del producto %d: %w", productoID, err)
	}
	if len(out.Movimientos) > limite {
		out.Movimientos = out.Movimientos[:limite]
		id := out.Movimientos[limite-1].ID
		out.SiguienteAntesDeID = &id
	}
	return out, nil
}
