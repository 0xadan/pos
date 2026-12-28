package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Stock opcional (T-PC6-04, RF-19). movimiento_stock es de solo agregado: el saldo del producto lo fija un trigger.

// LeerControlStock lee lo que hace falta para decidir y encadenar un movimiento.
func (*Repositorio) LeerControlStock(ctx context.Context, q db.Ejecutor, productoID int64) (servicio.ControlStock, error) {
	var (
		c                         servicio.ControlStock
		tipo                      string
		activo, marca, marcaCateg int64
		saldo                     int64
	)
	err := q.QueryRowContext(ctx, `SELECT p.activo, p.tipo, p.controla_stock, c.controla_stock AND p.stock_excluido = 0, p.stock_milesimas
		FROM producto p JOIN categoria c ON c.id = p.categoria_id WHERE p.id = ?`, productoID).
		Scan(&activo, &tipo, &marca, &marcaCateg, &saldo)
	if err != nil {
		return c, noExiste(err)
	}
	c.Activo, c.Tipo, c.Marca, c.MarcaCategoria, c.Saldo = activo == 1, dominio.Tipo(tipo), marca == 1, marcaCateg == 1, dinero.Milesimas(saldo)
	return c, nil
}

// InsertarMovimientoStock agrega un movimiento y devuelve su id.
func (*Repositorio) InsertarMovimientoStock(ctx context.Context, q db.Ejecutor, m dominio.MovimientoStock) (int64, error) {
	var motivo, clave any
	if m.Tipo == dominio.MovStockAjuste {
		motivo, clave = m.Motivo, m.ClaveSolicitud
	}
	r, err := q.ExecContext(ctx, `INSERT INTO movimiento_stock (producto_id, tipo, item_venta_id, devolucion_id, compra_id,
		delta_milesimas, stock_anterior_milesimas, stock_nuevo_milesimas, usuario_id, dispositivo_id, motivo,
		clave_solicitud, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ProductoID, m.Tipo, entero(m.ItemVentaID), entero(m.DevolucionID), entero(m.CompraID),
		int64(m.DeltaMilesimas), int64(m.StockAnteriorMilesimas), int64(m.StockNuevoMilesimas), m.UsuarioID,
		entero(m.DispositivoID), motivo, clave, db.Fecha(m.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("insertar movimiento de stock: %w", err)
	}
	return r.LastInsertId()
}

// LeerAjusteStock busca el AJUSTE de esa clave de solicitud.
func (*Repositorio) LeerAjusteStock(ctx context.Context, q db.Ejecutor, clave string) (dominio.MovimientoStock, bool, error) {
	var (
		m                      dominio.MovimientoStock
		delta, anterior, nuevo int64
		disp                   sql.NullInt64
		motivo, creado         string
	)
	err := q.QueryRowContext(ctx, `SELECT id, producto_id, delta_milesimas, stock_anterior_milesimas, stock_nuevo_milesimas,
		usuario_id, dispositivo_id, motivo, created_at FROM movimiento_stock WHERE tipo = 'AJUSTE' AND clave_solicitud = ?`, clave).
		Scan(&m.ID, &m.ProductoID, &delta, &anterior, &nuevo, &m.UsuarioID, &disp, &motivo, &creado)
	if errors.Is(err, sql.ErrNoRows) {
		return m, false, nil
	}
	if err != nil {
		return m, false, fmt.Errorf("leer ajuste de stock: %w", err)
	}
	m.Tipo, m.ClaveSolicitud, m.Motivo = dominio.MovStockAjuste, clave, motivo
	m.DeltaMilesimas, m.StockAnteriorMilesimas, m.StockNuevoMilesimas = dinero.Milesimas(delta), dinero.Milesimas(anterior), dinero.Milesimas(nuevo)
	m.DispositivoID = enteroNulo[int64](disp)
	if m.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return m, false, err
	}
	return m, true, nil
}

func existe(ctx context.Context, q db.Ejecutor, consulta string, args ...any) (bool, error) {
	var n int
	if err := q.QueryRowContext(ctx, "SELECT EXISTS ("+consulta+")", args...).Scan(&n); err != nil {
		return false, fmt.Errorf("consultar movimiento de stock: %w", err)
	}
	return n == 1, nil
}

// ExisteMovimientoVenta dice si ese ítem de venta ya descontó stock.
func (*Repositorio) ExisteMovimientoVenta(ctx context.Context, q db.Ejecutor, itemVentaID int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM movimiento_stock WHERE tipo = 'VENTA' AND item_venta_id = ?", itemVentaID)
}

// ExisteMovimientoDevolucion dice si esa devolución ya repuso ese ítem.
func (*Repositorio) ExisteMovimientoDevolucion(ctx context.Context, q db.Ejecutor, devolucionID, itemVentaID int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM movimiento_stock WHERE tipo = 'DEVOLUCION' AND devolucion_id = ? AND item_venta_id = ?",
		devolucionID, itemVentaID)
}

// ExisteMovimientoCompra dice si esa compra ya sumó ese producto.
func (*Repositorio) ExisteMovimientoCompra(ctx context.Context, q db.Ejecutor, compraID, productoID int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM movimiento_stock WHERE tipo = 'COMPRA' AND compra_id = ? AND producto_id = ?",
		compraID, productoID)
}
