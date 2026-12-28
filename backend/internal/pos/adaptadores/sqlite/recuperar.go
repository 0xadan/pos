package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/shared/db"
)

// UltimoDescarte lee del registro de auditoría cuándo se descartó la venta desde la espera (RF-02).
func (*Repositorio) UltimoDescarte(ctx context.Context, q db.Ejecutor, ventaID int64) (time.Time, bool, error) {
	var fecha string
	err := q.QueryRowContext(ctx, `SELECT fecha_hora FROM log_auditoria
		WHERE accion = 'TICKET_CANCELADO' AND entidad = 'venta' AND entidad_id = ? AND json_extract(detalle_json, '$.en_espera') = 1
		ORDER BY id DESC LIMIT 1`, ventaID).Scan(&fecha)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("leer descarte de venta %d: %w", ventaID, err)
	}
	t, err := db.LeerFecha(fecha)
	return t, err == nil, err
}

// VentaRecuperada devuelve la venta nueva que salió de un descarte deshecho.
func (*Repositorio) VentaRecuperada(ctx context.Context, q db.Ejecutor, ventaID int64) (int64, bool, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT json_extract(detalle_json, '$.venta_nueva_id') FROM log_auditoria
		WHERE accion = 'TICKET_RECUPERADO' AND entidad = 'venta' AND entidad_id = ? ORDER BY id DESC LIMIT 1`, ventaID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("leer recupero de venta %d: %w", ventaID, err)
	}
	return id, true, nil
}
