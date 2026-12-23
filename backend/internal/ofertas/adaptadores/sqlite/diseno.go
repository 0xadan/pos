package sqlite

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

var _ servicio.RepositorioDisenos = (*Repositorio)(nil)

// ListarDisenos devuelve los diseños activos por nombre.
func (*Repositorio) ListarDisenos(ctx context.Context, q db.Ejecutor) ([]servicio.Diseno, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, nombre, plantilla, colores, formato, texto, producto_ids, created_at
		FROM diseno_publicacion WHERE activo = 1 ORDER BY nombre_clave`)
	if err != nil {
		return nil, fmt.Errorf("leer los diseños: %w", err)
	}
	defer filas.Close()
	out := []servicio.Diseno{}
	for filas.Next() {
		var d servicio.Diseno
		var ids, creado string
		if err := filas.Scan(&d.ID, &d.Nombre, &d.Plantilla, &d.Colores, &d.Formato, &d.Texto, &ids, &creado); err != nil {
			return nil, fmt.Errorf("leer un diseño: %w", err)
		}
		if err := json.Unmarshal([]byte(ids), &d.ProductoIDs); err != nil {
			return nil, fmt.Errorf("leer los productos del diseño %d: %w", d.ID, err)
		}
		if d.CreatedAt, err = db.LeerFecha(creado); err != nil {
			return nil, fmt.Errorf("leer la fecha del diseño %d: %w", d.ID, err)
		}
		out = append(out, d)
	}
	return out, filas.Err()
}

// NombreDisenoUsado dice si un diseño activo ya usa ese nombre.
func (*Repositorio) NombreDisenoUsado(ctx context.Context, q db.Ejecutor, clave string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, "SELECT count(*) FROM diseno_publicacion WHERE nombre_clave = ? AND activo = 1", clave).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("buscar el diseño: %w", err)
	}
	return n > 0, nil
}

// InsertarDiseno guarda un diseño nuevo.
func (*Repositorio) InsertarDiseno(ctx context.Context, q db.Ejecutor, d servicio.Diseno, clave string, ahora time.Time) (int64, error) {
	ids, err := json.Marshal(d.ProductoIDs)
	if err != nil {
		return 0, err
	}
	r, err := q.ExecContext(ctx, `INSERT INTO diseno_publicacion
		(nombre, nombre_clave, plantilla, colores, formato, texto, producto_ids, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		d.Nombre, clave, d.Plantilla, d.Colores, d.Formato, d.Texto, string(ids), db.Fecha(ahora), db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("guardar el diseño: %w", err)
	}
	return r.LastInsertId()
}

// BajaDiseno desactiva el diseño; false si no existe.
func (*Repositorio) BajaDiseno(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) (bool, error) {
	if _, err := q.ExecContext(ctx, "UPDATE diseno_publicacion SET activo = 0, updated_at = ? WHERE id = ? AND activo = 1", db.Fecha(ahora), id); err != nil {
		return false, fmt.Errorf("dar de baja el diseño: %w", err)
	}
	var n int
	if err := q.QueryRowContext(ctx, "SELECT count(*) FROM diseno_publicacion WHERE id = ?", id).Scan(&n); err != nil {
		return false, fmt.Errorf("buscar el diseño: %w", err)
	}
	return n > 0, nil
}
