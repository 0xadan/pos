package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// columnasEtiqueta suma el precio actual y el anterior del último cambio
// (índice historial_precio_producto; T-DIS-04).
const columnasEtiqueta = `e.id, e.producto_id, p.nombre, e.motivo, e.estado, e.impresa_en, e.created_at, e.updated_at,
	p.tipo = 'PESABLE', COALESCE(p.precio_venta_centavos, p.precio_kg_centavos),
	(SELECT h.valor_anterior_centavos FROM historial_precio h
		WHERE h.producto_id = p.id AND h.campo = CASE p.tipo WHEN 'PESABLE' THEN 'PRECIO_KG' ELSE 'PRECIO' END
		ORDER BY h.id DESC LIMIT 1),
	e.origen, e.asistente_paso_id
	FROM cola_etiqueta e JOIN producto p ON p.id = e.producto_id`

func leerEtiqueta(f escaneable) (dominio.Etiqueta, error) {
	var (
		e                  dominio.Etiqueta
		motivo, estado     string
		impresa            sql.NullString
		creado, modificado string
		precio, anterior   sql.NullInt64
		paso               sql.NullInt64
	)
	if err := f.Scan(&e.ID, &e.ProductoID, &e.Nombre, &motivo, &estado, &impresa, &creado, &modificado,
		&e.Pesable, &precio, &anterior, &e.Origen, &paso); err != nil {
		return e, err
	}
	if precio.Valid {
		v := dinero.Centavos(precio.Int64)
		e.PrecioCentavos = &v
	}
	if anterior.Valid {
		v := dinero.Centavos(anterior.Int64)
		e.PrecioAnteriorCentavos = &v
	}
	if paso.Valid {
		v := paso.Int64
		e.AsistentePasoID = &v
	}
	e.Motivo, e.Estado = dominio.MotivoEtiqueta(motivo), dominio.EstadoEtiqueta(estado)
	var err error
	if impresa.Valid {
		t, err := db.LeerFecha(impresa.String)
		if err != nil {
			return e, err
		}
		e.ImpresaEn = &t
	}
	if e.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return e, err
	}
	if e.UpdatedAt, err = db.LeerFecha(modificado); err != nil {
		return e, err
	}
	return e, nil
}

// LeerEtiqueta devuelve una fila de la cola; ErrNoExiste si no está.
func (*Repositorio) LeerEtiqueta(ctx context.Context, q db.Ejecutor, id int64) (dominio.Etiqueta, error) {
	e, err := leerEtiqueta(q.QueryRowContext(ctx, "SELECT "+columnasEtiqueta+" WHERE e.id = ?", id))
	if err != nil {
		return e, noExiste(err)
	}
	return e, nil
}

// LeerEtiquetaPendiente devuelve la PENDIENTE del producto, si hay.
func (*Repositorio) LeerEtiquetaPendiente(ctx context.Context, q db.Ejecutor, productoID int64) (dominio.Etiqueta, bool, error) {
	e, err := leerEtiqueta(q.QueryRowContext(ctx, "SELECT "+columnasEtiqueta+
		" WHERE e.producto_id = ? AND e.estado = 'PENDIENTE'", productoID))
	if errors.Is(err, sql.ErrNoRows) {
		return e, false, nil
	}
	if err != nil {
		return e, false, fmt.Errorf("leer etiqueta pendiente del producto %d: %w", productoID, err)
	}
	return e, true, nil
}

// InsertarEtiqueta agrega una PENDIENTE.
func (*Repositorio) InsertarEtiqueta(ctx context.Context, q db.Ejecutor, productoID int64, motivo dominio.MotivoEtiqueta, ahora time.Time) (int64, error) {
	r, err := q.ExecContext(ctx, `INSERT INTO cola_etiqueta (producto_id, motivo, estado, created_at, updated_at)
		VALUES (?, ?, 'PENDIENTE', ?, ?)`, productoID, string(motivo), db.Fecha(ahora), db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("insertar etiqueta del producto %d: %w", productoID, err)
	}
	return r.LastInsertId()
}

// ActualizarMotivoEtiqueta cambia el motivo de una PENDIENTE.
func (*Repositorio) ActualizarMotivoEtiqueta(ctx context.Context, q db.Ejecutor, id int64, motivo dominio.MotivoEtiqueta, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `UPDATE cola_etiqueta SET motivo = ?, updated_at = ?
		WHERE id = ? AND estado = 'PENDIENTE'`, string(motivo), db.Fecha(ahora), id); err != nil {
		return fmt.Errorf("actualizar motivo de la etiqueta %d: %w", id, err)
	}
	return nil
}

// CerrarEtiqueta pasa una PENDIENTE a IMPRESA o DESCARTADA; false si ya no
// estaba PENDIENTE.
func (*Repositorio) CerrarEtiqueta(ctx context.Context, q db.Ejecutor, id int64, estado dominio.EstadoEtiqueta, impresaEn *time.Time, ahora time.Time) (bool, error) {
	var impresa any
	if impresaEn != nil {
		impresa = db.Fecha(*impresaEn)
	}
	r, err := q.ExecContext(ctx, `UPDATE cola_etiqueta SET estado = ?, impresa_en = ?, updated_at = ?
		WHERE id = ? AND estado = 'PENDIENTE'`, string(estado), impresa, db.Fecha(ahora), id)
	if err != nil {
		return false, fmt.Errorf("cerrar etiqueta %d: %w", id, err)
	}
	n, err := r.RowsAffected()
	return n == 1, err
}

// ListarEtiquetas lista la cola en un estado, en orden de alta.
func (*Repositorio) ListarEtiquetas(ctx context.Context, q db.Ejecutor, estado dominio.EstadoEtiqueta) ([]dominio.Etiqueta, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasEtiqueta+
		" WHERE e.estado = ? ORDER BY e.created_at, e.id", string(estado))
	if err != nil {
		return nil, fmt.Errorf("listar etiquetas: %w", err)
	}
	defer filas.Close()
	out := []dominio.Etiqueta{}
	for filas.Next() {
		e, err := leerEtiqueta(filas)
		if err != nil {
			return nil, fmt.Errorf("leer etiqueta: %w", err)
		}
		out = append(out, e)
	}
	return out, filas.Err()
}

// ListarCodigosProducto lista los códigos de barras del producto por código.
func (*Repositorio) ListarCodigosProducto(ctx context.Context, q db.Ejecutor, productoID int64) ([]dominio.CodigoBarra, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasCodigo+
		" FROM codigo_barra WHERE producto_id = ? ORDER BY codigo", productoID)
	if err != nil {
		return nil, fmt.Errorf("listar códigos del producto %d: %w", productoID, err)
	}
	defer filas.Close()
	out := []dominio.CodigoBarra{}
	for filas.Next() {
		c, err := leerCodigo(filas)
		if err != nil {
			return nil, fmt.Errorf("leer código: %w", err)
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// MarcarEtiquetaAsistente fija el origen ASISTENTE y el paso de una etiqueta recién encolada (T-PC6-09).
func (*Repositorio) MarcarEtiquetaAsistente(ctx context.Context, q db.Ejecutor, id, pasoID int64) error {
	res, err := q.ExecContext(ctx, `UPDATE cola_etiqueta SET origen = 'ASISTENTE', asistente_paso_id = ?
		WHERE id = ? AND origen = 'MANUAL' AND asistente_paso_id IS NULL`, pasoID, id)
	if err != nil {
		return fmt.Errorf("marcar la etiqueta %d como del asistente: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("marcar la etiqueta %d como del asistente: filas afectadas %d, error %v", id, n, err)
	}
	return nil
}
