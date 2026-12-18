package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Modelos de cartel del Dueño (T-DIS-14, RF-16, ADR 0078; migración 0060).

const columnasModeloCartel = "id, nombre, svg, alto_px, activo"

func leerModeloCartel(f escaneable) (dominio.ModeloCartel, error) {
	var m dominio.ModeloCartel
	err := f.Scan(&m.ID, &m.Nombre, &m.SVG, &m.AltoPx, &m.Activo)
	return m, err
}

// ListarModelosCartel devuelve los activos por orden de alta.
func (*Repositorio) ListarModelosCartel(ctx context.Context, q db.Ejecutor) ([]dominio.ModeloCartel, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasModeloCartel+" FROM modelo_cartel WHERE activo = 1 ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar modelos de cartel: %w", err)
	}
	defer filas.Close()
	var out []dominio.ModeloCartel
	for filas.Next() {
		m, err := leerModeloCartel(filas)
		if err != nil {
			return nil, fmt.Errorf("leer modelo de cartel: %w", err)
		}
		out = append(out, m)
	}
	return out, filas.Err()
}

// LeerModeloCartel devuelve un modelo, activo o no; ErrModeloCartelNoExiste si no está.
func (*Repositorio) LeerModeloCartel(ctx context.Context, q db.Ejecutor, id int64) (dominio.ModeloCartel, error) {
	m, err := leerModeloCartel(q.QueryRowContext(ctx, "SELECT "+columnasModeloCartel+" FROM modelo_cartel WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return m, dominio.ErrModeloCartelNoExiste
	}
	if err != nil {
		return m, fmt.Errorf("leer modelo de cartel %d: %w", id, err)
	}
	return m, nil
}

// InsertarModeloCartel agrega un modelo activo.
func (*Repositorio) InsertarModeloCartel(ctx context.Context, q db.Ejecutor, nombre, svg string, altoPx int, ahora time.Time) (int64, error) {
	r, err := q.ExecContext(ctx, `INSERT INTO modelo_cartel (nombre, svg, alto_px, activo, created_at, updated_at)
		VALUES (?, ?, ?, 1, ?, ?)`, nombre, svg, altoPx, db.Fecha(ahora), db.Fecha(ahora))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") && strings.Contains(err.Error(), "modelo_cartel_nombre_activo") {
			return 0, dominio.ErrModeloRepetido(nombre)
		}
		if strings.Contains(err.Error(), "hay 20 modelos activos") {
			return 0, dominio.ErrModelosCartelTope
		}
		return 0, fmt.Errorf("insertar modelo de cartel: %w", err)
	}
	return r.LastInsertId()
}

// BajaModeloCartel da de baja un modelo activo (final).
func (*Repositorio) BajaModeloCartel(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	r, err := q.ExecContext(ctx, "UPDATE modelo_cartel SET activo = 0, updated_at = ? WHERE id = ? AND activo = 1", db.Fecha(ahora), id)
	if err != nil {
		return fmt.Errorf("dar de baja el modelo de cartel %d: %w", id, err)
	}
	return exigirUnaFila(r, "dar de baja el modelo de cartel", id)
}
