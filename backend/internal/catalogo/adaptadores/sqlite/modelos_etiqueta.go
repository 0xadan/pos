package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const columnasModelo = "id, nombre, svg, alto_px, para_pesables, predeterminado, activo, coalesce(fabrica, '')"

func leerModelo(f escaneable) (dominio.ModeloEtiqueta, error) {
	var (
		m    dominio.ModeloEtiqueta
		svg  sql.NullString
		alto sql.NullInt64
	)
	if err := f.Scan(&m.ID, &m.Nombre, &svg, &alto, &m.ParaPesables, &m.Predeterminado, &m.Activo, &m.Fabrica); err != nil {
		return m, err
	}
	m.Clasica = !svg.Valid
	if svg.Valid {
		v := svg.String
		m.SVG = &v
	}
	if alto.Valid {
		v := int(alto.Int64)
		m.AltoPx = &v
	}
	return m, nil
}

// ListarModelosEtiqueta devuelve los activos, la clásica primero.
func (*Repositorio) ListarModelosEtiqueta(ctx context.Context, q db.Ejecutor) ([]dominio.ModeloEtiqueta, error) {
	// Primero los del sistema y después los subidos, como en los carteles.
	return listarModelos(ctx, q, "activo = 1 ORDER BY svg IS NOT NULL, fabrica IS NULL, id")
}

// ListarModelosFabricaEliminados devuelve los del sistema dados de baja.
func (*Repositorio) ListarModelosFabricaEliminados(ctx context.Context, q db.Ejecutor) ([]dominio.ModeloEtiqueta, error) {
	return listarModelos(ctx, q, "activo = 0 AND fabrica IS NOT NULL ORDER BY id")
}

// RestaurarModeloEtiqueta vuelve a activar uno del sistema; si hay otro activo con su nombre, modelo_repetido.
func (*Repositorio) RestaurarModeloEtiqueta(ctx context.Context, q db.Ejecutor, m dominio.ModeloEtiqueta, ahora time.Time) error {
	r, err := q.ExecContext(ctx, "UPDATE modelo_etiqueta SET activo = 1, updated_at = ? WHERE id = ? AND activo = 0 AND fabrica IS NOT NULL",
		db.Fecha(ahora), m.ID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return dominio.ErrModeloRepetido(m.Nombre)
		}
		return fmt.Errorf("volver a poner el modelo de etiqueta %d: %w", m.ID, err)
	}
	return exigirUnaFila(r, "volver a poner el modelo de etiqueta", m.ID)
}

func listarModelos(ctx context.Context, q db.Ejecutor, donde string) ([]dominio.ModeloEtiqueta, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasModelo+" FROM modelo_etiqueta WHERE "+donde)
	if err != nil {
		return nil, fmt.Errorf("listar modelos de etiqueta: %w", err)
	}
	defer filas.Close()
	var out []dominio.ModeloEtiqueta
	for filas.Next() {
		m, err := leerModelo(filas)
		if err != nil {
			return nil, fmt.Errorf("leer modelo de etiqueta: %w", err)
		}
		out = append(out, m)
	}
	return out, filas.Err()
}

// LeerModeloEtiqueta devuelve un modelo, activo o no; ErrModeloNoExiste si no está.
func (*Repositorio) LeerModeloEtiqueta(ctx context.Context, q db.Ejecutor, id int64) (dominio.ModeloEtiqueta, error) {
	m, err := leerModelo(q.QueryRowContext(ctx, "SELECT "+columnasModelo+" FROM modelo_etiqueta WHERE id = ?", id))
	if err == sql.ErrNoRows {
		return m, dominio.ErrModeloNoExiste
	}
	if err != nil {
		return m, fmt.Errorf("leer modelo de etiqueta %d: %w", id, err)
	}
	return m, nil
}

// ContarModelosSubidosActivos cuenta los modelos con SVG activos (la clásica y los de fábrica no cuentan).
func (*Repositorio) ContarModelosSubidosActivos(ctx context.Context, q db.Ejecutor) (int, error) {
	var n int
	if err := q.QueryRowContext(ctx, "SELECT count(*) FROM modelo_etiqueta WHERE svg IS NOT NULL AND fabrica IS NULL AND activo = 1").Scan(&n); err != nil {
		return 0, fmt.Errorf("contar modelos de etiqueta: %w", err)
	}
	return n, nil
}

// InsertarModeloEtiqueta agrega un modelo subido (activo, no predeterminado).
func (*Repositorio) InsertarModeloEtiqueta(ctx context.Context, q db.Ejecutor, nombre, svg string, altoPx int, paraPesables bool, ahora time.Time) (int64, error) {
	r, err := q.ExecContext(ctx, `INSERT INTO modelo_etiqueta (nombre, svg, alto_px, para_pesables, predeterminado, activo, created_at, updated_at)
		VALUES (?, ?, ?, ?, 0, 1, ?, ?)`, nombre, svg, altoPx, paraPesables, db.Fecha(ahora), db.Fecha(ahora))
	if err != nil {
		// Respaldo del índice único de nombre activo (lo normal lo revisa el servicio).
		if strings.Contains(err.Error(), "UNIQUE constraint failed") && strings.Contains(err.Error(), "modelo_etiqueta_nombre_activo") {
			return 0, dominio.ErrModeloRepetido(nombre)
		}
		return 0, fmt.Errorf("insertar modelo de etiqueta: %w", err)
	}
	return r.LastInsertId()
}

// BajaModeloEtiqueta da de baja un modelo (final) y le saca el predeterminado.
func (*Repositorio) BajaModeloEtiqueta(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	r, err := q.ExecContext(ctx, "UPDATE modelo_etiqueta SET activo = 0, predeterminado = 0, updated_at = ? WHERE id = ? AND activo = 1",
		db.Fecha(ahora), id)
	if err != nil {
		return fmt.Errorf("dar de baja el modelo de etiqueta %d: %w", id, err)
	}
	return exigirUnaFila(r, "dar de baja el modelo de etiqueta", id)
}

// FijarPredeterminadoModelo deja a id como único predeterminado.
func (*Repositorio) FijarPredeterminadoModelo(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, "UPDATE modelo_etiqueta SET predeterminado = 0, updated_at = ? WHERE predeterminado = 1 AND id <> ?",
		db.Fecha(ahora), id); err != nil {
		return fmt.Errorf("sacar el predeterminado: %w", err)
	}
	r, err := q.ExecContext(ctx, "UPDATE modelo_etiqueta SET predeterminado = 1, updated_at = ? WHERE id = ? AND activo = 1 AND predeterminado = 0",
		db.Fecha(ahora), id)
	if err != nil {
		return fmt.Errorf("fijar el modelo de etiqueta %d como predeterminado: %w", id, err)
	}
	return exigirUnaFila(r, "fijar como predeterminado el modelo de etiqueta", id)
}

// exigirUnaFila falla si la UPDATE no tocó exactamente una fila.
func exigirUnaFila(r sql.Result, accion string, id int64) error {
	n, err := r.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s %d: %w", accion, id, err)
	}
	if n != 1 {
		return fmt.Errorf("%s %d: se tocaron %d filas, tenía que ser 1", accion, id, n)
	}
	return nil
}

// PrecioAnteriorProducto devuelve el valor anterior del último cambio de precio (por kg en PESABLE).
func (*Repositorio) PrecioAnteriorProducto(ctx context.Context, q db.Ejecutor, productoID int64) (*dinero.Centavos, error) {
	var v sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT (SELECT h.valor_anterior_centavos FROM historial_precio h
		WHERE h.producto_id = p.id AND h.campo = CASE p.tipo WHEN 'PESABLE' THEN 'PRECIO_KG' ELSE 'PRECIO' END
		ORDER BY h.id DESC LIMIT 1) FROM producto p WHERE p.id = ?`, productoID).Scan(&v)
	if err == sql.ErrNoRows || (err == nil && !v.Valid) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer el precio anterior del producto %d: %w", productoID, err)
	}
	c := dinero.Centavos(v.Int64)
	return &c, nil
}
