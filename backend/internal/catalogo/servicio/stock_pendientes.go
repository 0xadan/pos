package servicio

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// Stock inicial, «Avisar con» y el resumen de ventas de la ficha (T-PC6-22, RF-18, RF-19, RN-05, ADR 0086).

const (
	motivoStockInicial = "Stock inicial"
	// maxStockMinimo es el tope de «Avisar con», en unidades.
	maxStockMinimo = 1_000_000
)

// FijarStockInicial carga el stock con el que arranca un producto que controla stock y no tuvo movimientos.
// Es un movimiento AJUSTE con una clave por producto: repetir el mismo pedido no suma de nuevo.
func (s *Servicio) FijarStockInicial(ctx context.Context, productoID int64, cantidad dinero.Milesimas) error {
	if op, ok := operador.De(ctx); !ok || op.Rol != operador.RolDueno || !op.DuenoVerificado {
		return dominio.ErrDuenoSinVerificar
	}
	if cantidad <= 0 || cantidad > dominio.LimiteAjusteStockMilesimas {
		return dominio.DatosInvalidos("Ese stock no es válido.")
	}
	clave := "stock-inicial:" + strconv.FormatInt(productoID, 10)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		previo, ok, err := s.repo.LeerAjusteStock(ctx, tx, clave)
		if err != nil {
			return err
		}
		if ok {
			if previo.DeltaMilesimas != cantidad {
				return dominio.ErrStockConMovimientos
			}
			return nil
		}
		ctl, err := s.repo.LeerControlStock(ctx, tx, productoID)
		if err != nil {
			return err
		}
		hubo, err := s.repo.TieneMovimientosStock(ctx, tx, productoID)
		if err != nil {
			return err
		}
		nuevo, cabe := dominio.NuevoSaldo(ctl.Saldo, cantidad)
		switch {
		case !ctl.Activo:
			return dominio.ErrProductoDeBaja
		case !dominio.ControlaStockEfectivo(s.StockGlobal(), ctl.Marca, ctl.MarcaCategoria, ctl.Tipo):
			return dominio.ErrStockNoControlado
		case hubo:
			return dominio.ErrStockConMovimientos
		case !cabe:
			return dominio.DatosInvalidos("Ese stock no es válido.")
		}
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		disp := quien.DispositivoID
		_, err = s.repo.InsertarMovimientoStock(ctx, tx, dominio.MovimientoStock{
			ProductoID: productoID, Tipo: dominio.MovStockAjuste, DeltaMilesimas: cantidad,
			StockAnteriorMilesimas: ctl.Saldo, StockNuevoMilesimas: nuevo,
			UsuarioID: quien.UsuarioID, DispositivoID: &disp,
			Motivo: motivoStockInicial, ClaveSolicitud: clave, CreatedAt: s.ahora(),
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("stock inicial del producto %d: %w", productoID, err)
	}
	return nil
}

// FijarStockMinimo guarda «Avisar con» en unidades (nil = sin aviso). Para ponerlo, el producto tiene que
// controlar stock; borrarlo se puede siempre.
func (s *Servicio) FijarStockMinimo(ctx context.Context, productoID int64, unidades *int64) error {
	var minimo *dinero.Milesimas
	if unidades != nil {
		if *unidades < 0 || *unidades > maxStockMinimo {
			return dominio.DatosInvalidos("Poné un número de 0 a 1.000.000.")
		}
		m := dinero.Milesimas(*unidades * 1000)
		minimo = &m
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ctl, err := s.repo.LeerControlStock(ctx, tx, productoID)
		if err != nil {
			return err
		}
		if minimo != nil && !dominio.ControlaStockEfectivo(s.StockGlobal(), ctl.Marca, ctl.MarcaCategoria, ctl.Tipo) {
			return dominio.ErrStockNoControlado
		}
		return s.repo.FijarStockMinimo(ctx, tx, productoID, minimo, s.ahora())
	})
	if err != nil {
		return fmt.Errorf("stock mínimo del producto %d: %w", productoID, err)
	}
	return nil
}

// ResumenVentas es lo vendido en el mes calendario local (neto de devoluciones, en unidades) y el día de la
// última compra no anulada (nil si no hay).
type ResumenVentas struct {
	VendidoMes   dinero.Milesimas
	UltimaCompra *string
}

// ResumenVentasProducto lee el renglón «Vendiste N este mes · última compra» de la ficha.
func (s *Servicio) ResumenVentasProducto(ctx context.Context, productoID int64) (ResumenVentas, error) {
	hoy := s.ahora().In(zonaCompras)
	mes := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, zonaCompras)
	var out ResumenVentas
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.repo.LeerProducto(ctx, q, productoID); err != nil {
			return err
		}
		var err error
		out, err = s.repo.ResumenVentasProducto(ctx, q, productoID, mes.UTC())
		return err
	})
	return out, err
}
