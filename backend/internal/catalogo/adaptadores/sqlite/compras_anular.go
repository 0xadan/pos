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

// ingresoAlGrupo es cuándo entró cada producto al grupo actual de ?1, según la auditoría (la primera vez y la
// última). El cambio que copia el costo del grupo al entrar se guarda justo antes, así que «después de ultima»
// lo deja afuera.
const ingresoAlGrupo = `WITH ingreso AS MATERIALIZED (
	SELECT json_extract(detalle_json, '$.producto_id') AS producto_id, MIN(fecha_hora) AS primera, MAX(fecha_hora) AS ultima
	FROM log_auditoria
	WHERE accion = 'GRUPO_PRECIO_PRODUCTO_SUMADO' AND entidad = 'grupo_precio'
		AND entidad_id = (SELECT grupo_precio_id FROM producto WHERE id = ?1)
	GROUP BY 1) `

// CostoPrevioACompra devuelve el costo que tendría el producto sin la compra que se anula (ya marcada en
// compra_anulacion): el último que puso una compra sin anular o un cambio que no vino de una compra, del
// producto o, desde que está en el grupo, de cualquiera de su grupo de precio (RF-93); si no hay ninguno, el que
// tenía antes de su primer cambio. Reponer un costo queda en el historial con origen COMPRA, así que no cuenta
// como cambio a mano. nil = no hay nada que reponer: la compra no llegó a cambiar el costo, o el producto entró
// después de ella a un grupo que ya tenía productos (su costo no salió de esta compra).
func (*Repositorio) CostoPrevioACompra(ctx context.Context, q db.Ejecutor, productoID int64, desde time.Time) (*dinero.Centavos, error) {
	const historial = " FROM historial_precio WHERE producto_id = ?1 AND campo = 'COSTO'"
	var cambio, entroDespues bool
	if err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1"+historial+" AND fecha_hora >= ?2)", productoID, db.Fecha(desde)).Scan(&cambio); err != nil {
		return nil, fmt.Errorf("buscar cambios de costo: %w", err)
	}
	if !cambio {
		return nil, nil
	}
	if err := q.QueryRowContext(ctx, ingresoAlGrupo+`SELECT EXISTS (
		SELECT 1 FROM ingreso yo JOIN ingreso otro ON otro.producto_id <> yo.producto_id AND otro.ultima < yo.primera
		JOIN producto p ON p.id = otro.producto_id AND p.grupo_precio_id = (SELECT grupo_precio_id FROM producto WHERE id = ?1)
		WHERE yo.producto_id = ?1 AND yo.primera > ?2)`, productoID, db.Fecha(desde)).Scan(&entroDespues); err != nil {
		return nil, fmt.Errorf("buscar cuándo entró al grupo: %w", err)
	}
	if entroDespues {
		return nil, nil
	}
	var v int64
	err := q.QueryRowContext(ctx, ingresoAlGrupo+`, miembro AS (
			SELECT p.id, CASE WHEN p.id = yo.id THEN '' ELSE COALESCE(i.ultima, '') END AS desde
			FROM producto p JOIN producto yo ON yo.id = ?1
			LEFT JOIN ingreso i ON i.producto_id = p.id
			WHERE p.id = yo.id OR p.grupo_precio_id = yo.grupo_precio_id
		)
		SELECT costo FROM (
			SELECT ci.costo_unitario_centavos AS costo, c.created_at AS cuando, 0 AS manual, c.id AS id
			FROM compra_item ci JOIN compra c ON c.id = ci.compra_id JOIN miembro m ON m.id = ci.producto_id
			WHERE ci.costo_unitario_centavos > 0 AND c.created_at > m.desde`+sinAnular+`
			UNION ALL
			SELECT h.valor_nuevo_centavos, h.fecha_hora, 1, h.id FROM historial_precio h JOIN miembro m ON m.id = h.producto_id
			WHERE h.campo = 'COSTO' AND h.origen NOT IN ('COMPRA', 'BOLETA_IA') AND h.fecha_hora > m.desde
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
