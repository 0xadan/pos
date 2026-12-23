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

const claveLimiteFiado = "fiado_limite_defecto_centavos"

// LimiteFiadoDefecto lee el límite de los clientes nuevos; nil = no hay.
func (*Repositorio) LimiteFiadoDefecto(ctx context.Context, q db.Ejecutor) (*dinero.Centavos, error) {
	var v int64
	err := q.QueryRowContext(ctx, "SELECT valor FROM ajuste_sistema WHERE clave = ?", claveLimiteFiado).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer el límite de fiado por defecto: %w", err)
	}
	c := dinero.Centavos(v)
	return &c, nil
}

// GuardarLimiteFiadoDefecto reemplaza el límite; nil lo borra (es configuración, no registro).
func (*Repositorio) GuardarLimiteFiadoDefecto(ctx context.Context, q db.Ejecutor, limite *dinero.Centavos, ahora time.Time) error {
	var err error
	if limite == nil {
		_, err = q.ExecContext(ctx, "DELETE FROM ajuste_sistema WHERE clave = ?", claveLimiteFiado)
	} else {
		_, err = q.ExecContext(ctx, `INSERT INTO ajuste_sistema (clave, valor, updated_at) VALUES (?, ?, ?)
			ON CONFLICT (clave) DO UPDATE SET valor = excluded.valor, updated_at = excluded.updated_at`,
			claveLimiteFiado, int64(*limite), db.Fecha(ahora))
	}
	if err != nil {
		return fmt.Errorf("guardar el límite de fiado por defecto: %w", err)
	}
	return nil
}
