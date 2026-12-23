package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// sinAnular filtra las compras anuladas; la tabla compra va con el alias c.
const sinAnular = " AND NOT EXISTS (SELECT 1 FROM compra_anulacion ca WHERE ca.compra_id = c.id)"

// InsertarAnulacionCompra marca la compra como anulada.
func (*Repositorio) InsertarAnulacionCompra(ctx context.Context, q db.Ejecutor, compraID, usuarioID int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, "INSERT INTO compra_anulacion (compra_id, usuario_id, created_at) VALUES (?, ?, ?)",
		compraID, usuarioID, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("anular compra: %w", err)
	}
	return nil
}

// AnularPagoDeCompra anula el pago de la agenda nacido de la compra si sigue PENDIENTE; dice si lo hizo.
func (*Repositorio) AnularPagoDeCompra(ctx context.Context, q db.Ejecutor, compraID, usuarioID int64, ahora time.Time) (bool, error) {
	r, err := q.ExecContext(ctx, `UPDATE pago_pendiente_proveedor SET estado = 'ANULADO', cerrado_por_usuario_id = ?, cerrado_en = ?
		WHERE compra_id = ? AND estado = 'PENDIENTE'`, usuarioID, db.Fecha(ahora), compraID)
	if err != nil {
		return false, fmt.Errorf("anular el pago de la compra: %w", err)
	}
	n, err := r.RowsAffected()
	return n > 0, err
}

// CostoPrevioACompra devuelve el costo que tendría el producto sin la compra que se anula (ya marcada en
// compra_anulacion): el último que puso una compra sin anular (de él o de su grupo de precio) o un cambio que no
// vino de una compra; si no hay ninguno, el que tenía antes de su primer cambio. Reponer un costo queda en el
// historial con origen COMPRA, así que no cuenta como cambio a mano. nil = la compra no llegó a cambiar el costo.
func (*Repositorio) CostoPrevioACompra(ctx context.Context, q db.Ejecutor, productoID int64, desde time.Time) (*dinero.Centavos, error) {
	const historial = " FROM historial_precio WHERE producto_id = ? AND campo = 'COSTO'"
	var cambio bool
	if err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1"+historial+" AND fecha_hora >= ?)", productoID, db.Fecha(desde)).Scan(&cambio); err != nil {
		return nil, fmt.Errorf("buscar cambios de costo: %w", err)
	}
	if !cambio {
		return nil, nil
	}
	var v int64
	err := q.QueryRowContext(ctx, `SELECT costo FROM (
			SELECT ci.costo_unitario_centavos AS costo, c.created_at AS cuando, 0 AS manual, c.id AS id
			FROM compra_item ci JOIN compra c ON c.id = ci.compra_id
			WHERE ci.costo_unitario_centavos > 0 AND ci.producto_id IN (
				SELECT p.id FROM producto p JOIN producto yo ON yo.id = ?1
				WHERE p.id = yo.id OR p.grupo_precio_id = yo.grupo_precio_id)`+sinAnular+`
			UNION ALL
			SELECT valor_nuevo_centavos, fecha_hora, 1, id FROM historial_precio
			WHERE producto_id = ?1 AND campo = 'COSTO' AND origen NOT IN ('COMPRA', 'BOLETA_IA')
		) ORDER BY cuando DESC, manual DESC, id DESC LIMIT 1`, productoID).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		err = q.QueryRowContext(ctx, "SELECT valor_anterior_centavos"+historial+" ORDER BY id LIMIT 1", productoID).Scan(&v)
	}
	if err != nil {
		return nil, fmt.Errorf("leer el costo anterior: %w", err)
	}
	c := dinero.Centavos(v)
	return &c, nil
}
