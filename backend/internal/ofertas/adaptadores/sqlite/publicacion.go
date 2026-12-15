package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

var _ servicio.RepositorioPublicacion = (*Repositorio)(nil)

// LeerPublicada devuelve la última vez que se marcó la oferta como publicada (nil si nunca).
func (r *Repositorio) LeerPublicada(ctx context.Context, q db.Ejecutor, id int64) (*time.Time, bool, error) {
	var texto sql.NullString
	err := q.QueryRowContext(ctx, `SELECT publicada_en FROM oferta WHERE id = ? AND deleted_at IS NULL`, id).Scan(&texto)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("leer publicada_en: %w", err)
	}
	if !texto.Valid {
		return nil, true, nil
	}
	t, err := db.LeerFecha(texto.String)
	if err != nil {
		return nil, false, err
	}
	return &t, true, nil
}

// MarcarPublicada guarda la fecha; no toca updated_at ni ningún otro campo.
func (r *Repositorio) MarcarPublicada(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	res, err := q.ExecContext(ctx, `UPDATE oferta SET publicada_en = ? WHERE id = ? AND deleted_at IS NULL`, db.Fecha(ahora), id)
	if err != nil {
		return fmt.Errorf("marcar publicada: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("marcar publicada: filas afectadas %d: %v", n, err)
	}
	return nil
}
