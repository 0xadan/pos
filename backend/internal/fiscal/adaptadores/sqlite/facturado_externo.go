package sqlite

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
)

// ListarFacturadoExterno devuelve lo cargado de un CUIT (o de todos con cuit ""), del mes más nuevo al más viejo.
func (*Repositorio) ListarFacturadoExterno(ctx context.Context, q db.Ejecutor, cuit string) ([]dominio.FacturadoExterno, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, cuit, mes, monto_centavos FROM facturado_externo
		WHERE ?1 = '' OR cuit = ?1 ORDER BY mes DESC, cuit`, cuit)
	if err != nil {
		return nil, fmt.Errorf("fiscal: listar lo facturado afuera: %w", err)
	}
	defer filas.Close()
	out := []dominio.FacturadoExterno{}
	for filas.Next() {
		var f dominio.FacturadoExterno
		if err := filas.Scan(&f.ID, &f.CUIT, &f.Mes, &f.Monto); err != nil {
			return nil, fmt.Errorf("fiscal: leer lo facturado afuera: %w", err)
		}
		out = append(out, f)
	}
	return out, filas.Err()
}

// GuardarFacturadoExterno da de alta o cambia el total de un CUIT y mes, y devuelve su id.
func (*Repositorio) GuardarFacturadoExterno(ctx context.Context, tx db.Ejecutor, f dominio.FacturadoExterno, ahora time.Time) (int64, error) {
	a := db.Fecha(ahora)
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO facturado_externo (cuit, mes, monto_centavos, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (cuit, mes) DO UPDATE SET monto_centavos = excluded.monto_centavos, updated_at = excluded.updated_at
		RETURNING id`, f.CUIT, f.Mes, int64(f.Monto), a, a).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("fiscal: guardar lo facturado afuera: %w", err)
	}
	return id, nil
}

// BorrarFacturadoExterno saca el total de un mes (es configuración; el valor queda en la auditoría).
func (*Repositorio) BorrarFacturadoExterno(ctx context.Context, tx db.Ejecutor, id int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM facturado_externo WHERE id = ?`, id); err != nil {
		return fmt.Errorf("fiscal: borrar lo facturado afuera: %w", err)
	}
	return nil
}

// CuitsSinFacturadoExterno devuelve los CUIT activos sin ningún mes cargado y sin la marca de que no facturaron afuera.
func (*Repositorio) CuitsSinFacturadoExterno(ctx context.Context, q db.Ejecutor) ([]string, error) {
	filas, err := q.QueryContext(ctx, `SELECT cuit FROM cuit_monotributo c WHERE activo = 1 AND sin_facturado_externo = 0
		AND NOT EXISTS (SELECT 1 FROM facturado_externo f WHERE f.cuit = c.cuit) ORDER BY cuit`)
	if err != nil {
		return nil, fmt.Errorf("fiscal: buscar los CUIT sin lo facturado afuera: %w", err)
	}
	defer filas.Close()
	var out []string
	for filas.Next() {
		var cuit string
		if err := filas.Scan(&cuit); err != nil {
			return nil, fmt.Errorf("fiscal: leer los CUIT sin lo facturado afuera: %w", err)
		}
		out = append(out, cuit)
	}
	return out, filas.Err()
}

// MarcarSinFacturadoExterno guarda que un CUIT no facturó nada afuera; dice si cambió algo.
func (*Repositorio) MarcarSinFacturadoExterno(ctx context.Context, tx db.Ejecutor, cuit string) (bool, error) {
	r, err := tx.ExecContext(ctx, `UPDATE cuit_monotributo SET sin_facturado_externo = 1 WHERE cuit = ? AND sin_facturado_externo = 0`, cuit)
	if err != nil {
		return false, fmt.Errorf("fiscal: marcar que no facturó afuera: %w", err)
	}
	n, err := r.RowsAffected()
	return n > 0, err
}
