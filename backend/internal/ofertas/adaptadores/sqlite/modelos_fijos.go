package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
)

// LeerAjusteModelos devuelve los modelos fijos eliminados y el que se usa siempre (uno subido solo si sigue activo).
func (*Repositorio) LeerAjusteModelos(ctx context.Context, q db.Ejecutor) (dominio.AjusteModelos, error) {
	a := dominio.AjusteModelos{Eliminados: map[string]bool{}}
	filas, err := q.QueryContext(ctx, "SELECT clave FROM modelo_cartel_fijo WHERE activo = 0")
	if err != nil {
		return a, fmt.Errorf("leer los modelos de cartel eliminados: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var c string
		if err := filas.Scan(&c); err != nil {
			return a, fmt.Errorf("leer un modelo de cartel eliminado: %w", err)
		}
		a.Eliminados[c] = true
	}
	if err := filas.Err(); err != nil {
		return a, err
	}
	filas.Close()
	var clave sql.NullString
	var id sql.NullInt64
	err = q.QueryRowContext(ctx, `SELECT p.clave, m.id FROM modelo_cartel_predeterminado p
		LEFT JOIN modelo_cartel m ON m.id = p.modelo_cartel_id AND m.activo = 1 WHERE p.id = 1`).Scan(&clave, &id)
	if err != nil {
		return a, fmt.Errorf("leer el modelo de cartel de siempre: %w", err)
	}
	a.Predeterminado = clave.String
	if id.Valid {
		a.Predeterminado = "subido:" + strconv.FormatInt(id.Int64, 10)
	}
	return a, nil
}

// FijarModeloFijoActivo elimina o vuelve a poner un modelo del sistema.
func (*Repositorio) FijarModeloFijoActivo(ctx context.Context, q db.Ejecutor, clave string, activo bool, ahora time.Time) error {
	r, err := q.ExecContext(ctx, "UPDATE modelo_cartel_fijo SET activo = ?, updated_at = ? WHERE clave = ?", activo, db.Fecha(ahora), clave)
	return uno(r, err, "cambiar el modelo de cartel "+clave)
}

// FijarPredeterminadoCartel guarda el modelo que se usa siempre (clave vacía y modeloID 0 = ninguno).
func (*Repositorio) FijarPredeterminadoCartel(ctx context.Context, q db.Ejecutor, clave string, modeloID int64, ahora time.Time) error {
	r, err := q.ExecContext(ctx, "UPDATE modelo_cartel_predeterminado SET clave = nullif(?, ''), modelo_cartel_id = nullif(?, 0), updated_at = ? WHERE id = 1",
		clave, modeloID, db.Fecha(ahora))
	return uno(r, err, "fijar el modelo de cartel de siempre")
}
