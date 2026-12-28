package usuarios

import (
	"context"
	"database/sql"
	"errors"

	"pos/backend/internal/shared/db"
)

// DuenoConPIN devuelve el id del Dueño activo que tiene PIN, para anotar quién hizo algo sin operador en la sesión.
// Sin ninguno, ErrPINSinConfigurar: cada módulo lo traduce a su «falta el Dueño».
func DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM usuario
		WHERE rol = 'DUENO' AND activo = 1 AND deleted_at IS NULL AND pin_hash IS NOT NULL
		ORDER BY id LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrPINSinConfigurar
	}
	return id, err
}
