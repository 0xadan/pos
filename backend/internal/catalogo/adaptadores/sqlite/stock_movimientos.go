package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// ListarMovimientosStock lee los movimientos de un producto, del más nuevo al más viejo (propuesta 0133). Qué AJUSTE
// es (a mano, stock inicial, merma o compra anulada) sale de la clave que le puso el sistema al guardarlo. Una venta
// que confirmó el sistema, sin sesión, es de quien tenía el ticket.
func (*Repositorio) ListarMovimientosStock(ctx context.Context, q db.Ejecutor, productoID int64, f servicio.FiltroMovimientosStock) ([]dominio.MovimientoStockVista, error) {
	filas, err := q.QueryContext(ctx, `WITH m AS (
			SELECT id, tipo, item_venta_id, delta_milesimas, stock_anterior_milesimas, stock_nuevo_milesimas, usuario_id,
				dispositivo_id, motivo, created_at,
				CASE WHEN tipo <> 'AJUSTE' THEN tipo
					WHEN clave_solicitud GLOB 'compra-anulada:[0-9]*' THEN 'COMPRA_ANULADA'
					WHEN clave_solicitud GLOB 'merma:[0-9]*' THEN 'MERMA'
					WHEN clave_solicitud GLOB 'stock-inicial:[0-9]*' THEN 'STOCK_INICIAL'
					ELSE tipo END AS que,
				CASE WHEN clave_solicitud GLOB 'compra-anulada:[0-9]*'
					THEN CAST(substr(clave_solicitud, length('compra-anulada:') + 1) AS INTEGER) ELSE compra_id END AS compra_id,
				CASE WHEN clave_solicitud GLOB 'merma:[0-9]*'
					THEN CAST(substr(clave_solicitud, length('merma:') + 1) AS INTEGER) END AS merma_id
			FROM movimiento_stock
			WHERE producto_id = ? AND (? = 0 OR id < ?) AND (? = 0 OR tipo <> 'VENTA')
			ORDER BY id DESC LIMIT ?)
		SELECT m.id, CASE WHEN me.tipo = 'CONSUMO_INTERNO' THEN me.tipo ELSE m.que END,
			m.delta_milesimas, m.stock_anterior_milesimas, m.stock_nuevo_milesimas, u.nombre,
			v.id, v.numero_ticket, m.compra_id, c.numero_comprobante, p.nombre, m.merma_id,
			CASE m.que WHEN 'AJUSTE' THEN m.motivo WHEN 'MERMA' THEN me.motivo END, m.created_at
		FROM m
		LEFT JOIN item_venta iv ON iv.id = m.item_venta_id
		LEFT JOIN venta v ON v.id = iv.venta_id
		LEFT JOIN compra c ON c.id = m.compra_id
		LEFT JOIN proveedor p ON p.id = c.proveedor_id
		LEFT JOIN merma_consumo me ON me.id = m.merma_id
		JOIN usuario u ON u.id = CASE WHEN m.tipo = 'VENTA' AND m.dispositivo_id IS NULL THEN v.usuario_id ELSE m.usuario_id END
		ORDER BY m.id DESC`,
		productoID, f.AntesDeID, f.AntesDeID, f.SinVentas, f.Limite)
	if err != nil {
		return nil, fmt.Errorf("listar movimientos de stock: %w", err)
	}
	defer filas.Close()
	ms := []dominio.MovimientoStockVista{}
	for filas.Next() {
		var (
			m                          dominio.MovimientoStockVista
			delta, anterior, nuevo     int64
			venta, ticket, compra, mer sql.NullInt64
			numero, proveedor, motivo  sql.NullString
			creado                     string
		)
		if err := filas.Scan(&m.ID, &m.Tipo, &delta, &anterior, &nuevo, &m.Usuario, &venta, &ticket, &compra, &numero,
			&proveedor, &mer, &motivo, &creado); err != nil {
			return nil, fmt.Errorf("leer movimiento de stock: %w", err)
		}
		m.DeltaMilesimas, m.StockAnteriorMilesimas, m.StockNuevoMilesimas = dinero.Milesimas(delta), dinero.Milesimas(anterior), dinero.Milesimas(nuevo)
		m.VentaID, m.NumeroTicket, m.CompraID, m.MermaID = enteroNulo[int64](venta), enteroNulo[int64](ticket), enteroNulo[int64](compra), enteroNulo[int64](mer)
		m.CompraNumero, m.Proveedor, m.Motivo = textoNulo(numero), textoNulo(proveedor), textoNulo(motivo)
		if m.CreatedAt, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return ms, filas.Err()
}
