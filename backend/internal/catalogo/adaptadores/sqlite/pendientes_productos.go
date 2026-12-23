package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Lecturas y escrituras de los pendientes de Productos (T-PC6-22, ADR 0086; migración 0069).

// ListarSueltos devuelve los productos NORMAL activos sin grupo de precio.
func (*Repositorio) ListarSueltos(ctx context.Context, q db.Ejecutor) ([]dominio.Producto, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasProducto+
		" FROM producto WHERE activo = 1 AND tipo = 'NORMAL' AND grupo_precio_id IS NULL ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar productos sin grupo: %w", err)
	}
	defer filas.Close()
	out := []dominio.Producto{}
	for filas.Next() {
		p, err := leerProducto(filas)
		if err != nil {
			return nil, fmt.Errorf("leer producto sin grupo: %w", err)
		}
		out = append(out, p)
	}
	return out, filas.Err()
}

// HistorialDeComprasPorGrupo devuelve, por cada grupo con alguna compra, el historial de costo y precio del
// producto que tuvo el último cambio de costo por compra o boleta.
func (*Repositorio) HistorialDeComprasPorGrupo(ctx context.Context, q db.Ejecutor) ([]servicio.HistorialDeGrupo, error) {
	filas, err := q.QueryContext(ctx, `SELECT u.grupo_id, h.campo, h.valor_anterior_centavos, h.valor_nuevo_centavos, h.origen, h.fecha_hora
		FROM (SELECT p.grupo_precio_id AS grupo_id, h2.producto_id,
				row_number() OVER (PARTITION BY p.grupo_precio_id ORDER BY h2.id DESC) AS n
			FROM historial_precio h2 JOIN producto p ON p.id = h2.producto_id
			WHERE h2.campo = 'COSTO' AND h2.origen IN ('COMPRA', 'BOLETA_IA') AND p.grupo_precio_id IS NOT NULL AND p.activo = 1) u
		JOIN historial_precio h ON h.producto_id = u.producto_id AND h.campo IN ('COSTO', 'PRECIO')
		WHERE u.n = 1 ORDER BY u.grupo_id, h.fecha_hora, h.id`)
	if err != nil {
		return nil, fmt.Errorf("historial de compras por grupo: %w", err)
	}
	defer filas.Close()
	var out []servicio.HistorialDeGrupo
	for filas.Next() {
		var (
			grupo               int64
			campo, origen, when string
			anterior, nuevo     sql.NullInt64
		)
		if err := filas.Scan(&grupo, &campo, &anterior, &nuevo, &origen, &when); err != nil {
			return nil, fmt.Errorf("leer historial de un grupo: %w", err)
		}
		h := dominio.HistorialPrecio{Campo: dominio.CampoPrecio(campo), Origen: dominio.OrigenPrecio(origen),
			ValorAnteriorCentavos: enteroNulo[dinero.Centavos](anterior), ValorNuevoCentavos: enteroNulo[dinero.Centavos](nuevo)}
		if h.FechaHora, err = db.LeerFecha(when); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].GrupoID != grupo {
			out = append(out, servicio.HistorialDeGrupo{GrupoID: grupo})
		}
		out[len(out)-1].Historial = append(out[len(out)-1].Historial, h)
	}
	return out, filas.Err()
}

// ContarProductosPorRubro cuenta los productos activos de cada rubro (incluidos los genéricos).
func (*Repositorio) ContarProductosPorRubro(ctx context.Context, q db.Ejecutor) (map[int64]int, error) {
	filas, err := q.QueryContext(ctx, `SELECT c.rubro_id, count(*) FROM producto p JOIN categoria c ON c.id = p.categoria_id
		WHERE p.activo = 1 GROUP BY c.rubro_id`)
	if err != nil {
		return nil, fmt.Errorf("contar productos por rubro: %w", err)
	}
	defer filas.Close()
	out := map[int64]int{}
	for filas.Next() {
		var id int64
		var n int
		if err := filas.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("leer productos por rubro: %w", err)
		}
		out[id] = n
	}
	return out, filas.Err()
}

// FijarAjustesRubro guarda el color y el botón en la caja.
func (*Repositorio) FijarAjustesRubro(ctx context.Context, q db.Ejecutor, id int64, color *string, boton bool, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE rubro SET color = ?, boton_en_caja = ?, updated_at = ? WHERE id = ?",
		texto(color), bit(boton), db.Fecha(ahora), id))
}

// RubroEnCuit dice si algún CUIT tiene el rubro habilitado (CUIT_RUBRO, RF-54).
func (*Repositorio) RubroEnCuit(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM cuit_rubro WHERE rubro_id = ?", id)
}

// RubroEnCuentaCobro dice si alguna cuenta de cobro activa usa el rubro para sus facturas (RN-23).
func (*Repositorio) RubroEnCuentaCobro(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM cuenta_cobro WHERE rubro_id = ? AND activo = 1", id)
}

// TieneMovimientosStock dice si el producto ya tuvo algún movimiento de stock.
func (*Repositorio) TieneMovimientosStock(ctx context.Context, q db.Ejecutor, productoID int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM movimiento_stock WHERE producto_id = ?", productoID)
}

// FijarStockMinimo guarda «Avisar con» (nil = sin aviso).
func (*Repositorio) FijarStockMinimo(ctx context.Context, q db.Ejecutor, productoID int64, minimo *dinero.Milesimas, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE producto SET stock_minimo_milesimas = ?, updated_at = ? WHERE id = ?",
		entero(minimo), db.Fecha(ahora), productoID))
}

// ResumenVentasProducto suma lo vendido desde «desde» y busca la última compra no anulada.
func (*Repositorio) ResumenVentasProducto(ctx context.Context, q db.Ejecutor, productoID int64, desde time.Time) (servicio.ResumenVentas, error) {
	var (
		out     servicio.ResumenVentas
		vendido int64
		ultima  sql.NullString
	)
	err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM((iv.cantidad_milesimas - iv.devuelto_milesimas) * iv.unidades_por_pack), 0)
		FROM item_venta iv JOIN venta ve ON ve.id = iv.venta_id
		WHERE iv.producto_id = ? AND iv.tipo IN ('PRODUCTO', 'PESABLE') AND ve.estado IN ('Confirmada', 'DevueltaParcial')
		AND ve.fecha_hora >= ?`, productoID, db.Fecha(desde)).Scan(&vendido)
	if err != nil {
		return out, fmt.Errorf("vendido del producto %d: %w", productoID, err)
	}
	err = q.QueryRowContext(ctx, `SELECT max(c.fecha) FROM compra_item ci JOIN compra c ON c.id = ci.compra_id
		WHERE ci.producto_id = ? AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = c.id)`, productoID).Scan(&ultima)
	if err != nil {
		return out, fmt.Errorf("última compra del producto %d: %w", productoID, err)
	}
	out.VendidoMes, out.UltimaCompra = dinero.Milesimas(vendido), textoNulo(ultima)
	return out, nil
}

// ListarMarcas devuelve las marcas de los productos activos, una por marca sin mirar mayúsculas.
func (*Repositorio) ListarMarcas(ctx context.Context, q db.Ejecutor) ([]string, error) {
	filas, err := q.QueryContext(ctx, `SELECT min(trim(marca)) FROM producto
		WHERE activo = 1 AND marca IS NOT NULL AND trim(marca) <> ''
		GROUP BY lower(trim(marca)) ORDER BY lower(trim(marca))`)
	if err != nil {
		return nil, fmt.Errorf("listar marcas: %w", err)
	}
	defer filas.Close()
	out := []string{}
	for filas.Next() {
		var m string
		if err := filas.Scan(&m); err != nil {
			return nil, fmt.Errorf("leer marca: %w", err)
		}
		out = append(out, m)
	}
	return out, filas.Err()
}
