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
	"pos/backend/internal/shared/dinero"
)

// Grupos de precio (T-DIS-23, RF-93, ADR 0081; migración 0061).

const columnasGrupoPrecio = `id, nombre, costo_centavos, costo_real, margen_pb, precio_venta_centavos, created_at, updated_at,
	(SELECT count(*) FROM producto WHERE producto.grupo_precio_id = grupo_precio.id)`

func leerGrupoPrecio(f escaneable) (dominio.GrupoPrecio, error) {
	var (
		g                  dominio.GrupoPrecio
		costo, margen, pre sql.NullInt64
		costoReal          int64
		creado, modi       string
	)
	if err := f.Scan(&g.ID, &g.Nombre, &costo, &costoReal, &margen, &pre, &creado, &modi, &g.CantidadProductos); err != nil {
		return g, err
	}
	g.CostoCentavos = enteroNulo[dinero.Centavos](costo)
	g.CostoReal = costoReal == 1
	g.MargenPB = enteroNulo[dinero.PuntosBasicos](margen)
	g.PrecioVentaCentavos = enteroNulo[dinero.Centavos](pre)
	var err error
	if g.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return g, err
	}
	g.UpdatedAt, err = db.LeerFecha(modi)
	return g, err
}

// traducirNombreGrupo convierte la violación del índice del nombre en dominio.ErrGrupoRepetido.
func traducirNombreGrupo(err error) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") && strings.Contains(err.Error(), "grupo_precio_nombre") {
		return dominio.ErrGrupoRepetido
	}
	return err
}

// LeerGrupoPrecio devuelve un grupo con su cantidad de productos; dominio.ErrGrupoNoExiste si no está.
func (*Repositorio) LeerGrupoPrecio(ctx context.Context, q db.Ejecutor, id int64) (dominio.GrupoPrecio, error) {
	g, err := leerGrupoPrecio(q.QueryRowContext(ctx, "SELECT "+columnasGrupoPrecio+" FROM grupo_precio WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return g, dominio.ErrGrupoNoExiste
	}
	if err != nil {
		return g, fmt.Errorf("leer grupo de precio %d: %w", id, err)
	}
	return g, nil
}

// ListarGruposPrecio lista los grupos por nombre; buscar (opcional) filtra por «contiene».
func (*Repositorio) ListarGruposPrecio(ctx context.Context, q db.Ejecutor, buscar string) ([]dominio.GrupoPrecio, error) {
	consulta := "SELECT " + columnasGrupoPrecio + " FROM grupo_precio"
	var args []any
	if b := strings.TrimSpace(buscar); b != "" {
		consulta += ` WHERE nombre LIKE ? ESCAPE '\'`
		args = append(args, "%"+escaparLike(b)+"%")
	}
	consulta += " ORDER BY lower(nombre), id"
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar grupos de precio: %w", err)
	}
	defer filas.Close()
	out := []dominio.GrupoPrecio{}
	for filas.Next() {
		g, err := leerGrupoPrecio(filas)
		if err != nil {
			return nil, fmt.Errorf("leer grupo de precio: %w", err)
		}
		out = append(out, g)
	}
	return out, filas.Err()
}

// MuestraGrupos devuelve hasta limite nombres de productos por grupo (orden de id).
func (*Repositorio) MuestraGrupos(ctx context.Context, q db.Ejecutor, limite int) (map[int64][]string, error) {
	filas, err := q.QueryContext(ctx, `SELECT grupo_precio_id, nombre FROM (
		SELECT grupo_precio_id, nombre, row_number() OVER (PARTITION BY grupo_precio_id ORDER BY id) AS n
		FROM producto WHERE grupo_precio_id IS NOT NULL) WHERE n <= ? ORDER BY grupo_precio_id, n`, limite)
	if err != nil {
		return nil, fmt.Errorf("muestra de los grupos de precio: %w", err)
	}
	defer filas.Close()
	out := map[int64][]string{}
	for filas.Next() {
		var (
			id     int64
			nombre string
		)
		if err := filas.Scan(&id, &nombre); err != nil {
			return nil, fmt.Errorf("leer la muestra de un grupo: %w", err)
		}
		out[id] = append(out[id], nombre)
	}
	return out, filas.Err()
}

// InsertarGrupoPrecio crea un grupo vacío; un nombre repetido da dominio.ErrGrupoRepetido.
func (*Repositorio) InsertarGrupoPrecio(ctx context.Context, q db.Ejecutor, nombre string, ahora time.Time) (int64, error) {
	r, err := q.ExecContext(ctx, `INSERT INTO grupo_precio (nombre, costo_real, created_at, updated_at) VALUES (?, 0, ?, ?)`,
		nombre, db.Fecha(ahora), db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("insertar grupo de precio: %w", traducirNombreGrupo(err))
	}
	return r.LastInsertId()
}

// ActualizarGrupoPrecio escribe nombre, importes, costo real y margen del grupo (no toca created_at).
func (*Repositorio) ActualizarGrupoPrecio(ctx context.Context, q db.Ejecutor, g dominio.GrupoPrecio, ahora time.Time) error {
	r, err := q.ExecContext(ctx, `UPDATE grupo_precio SET nombre = ?, costo_centavos = ?, costo_real = ?, margen_pb = ?,
		precio_venta_centavos = ?, updated_at = ? WHERE id = ?`,
		g.Nombre, entero(g.CostoCentavos), bit(g.CostoReal), entero(g.MargenPB), entero(g.PrecioVentaCentavos), db.Fecha(ahora), g.ID)
	if err != nil {
		return fmt.Errorf("actualizar grupo de precio %d: %w", g.ID, traducirNombreGrupo(err))
	}
	return exigirUnaFila(r, "actualizar el grupo de precio", g.ID)
}

// BorrarGrupoPrecio borra un grupo (el servicio exige que esté vacío).
func (*Repositorio) BorrarGrupoPrecio(ctx context.Context, q db.Ejecutor, id int64) error {
	r, err := q.ExecContext(ctx, "DELETE FROM grupo_precio WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("borrar grupo de precio %d: %w", id, err)
	}
	return exigirUnaFila(r, "borrar el grupo de precio", id)
}

// ListarProductosDeGrupo devuelve los productos del grupo en orden de id; soloActivos deja afuera las bajas.
func (*Repositorio) ListarProductosDeGrupo(ctx context.Context, q db.Ejecutor, grupoID int64, soloActivos bool) ([]dominio.Producto, error) {
	consulta := "SELECT " + columnasProducto + " FROM producto WHERE grupo_precio_id = ?"
	if soloActivos {
		consulta += " AND activo = 1"
	}
	filas, err := q.QueryContext(ctx, consulta+" ORDER BY id", grupoID)
	if err != nil {
		return nil, fmt.Errorf("listar productos del grupo %d: %w", grupoID, err)
	}
	defer filas.Close()
	out := []dominio.Producto{}
	for filas.Next() {
		p, err := leerProducto(filas)
		if err != nil {
			return nil, fmt.Errorf("leer producto del grupo: %w", err)
		}
		out = append(out, p)
	}
	return out, filas.Err()
}

// FijarGrupoProducto pone (o saca, con nil) el grupo de un producto. Es el único camino que escribe la
// columna: ActualizarProducto no la toca.
func (*Repositorio) FijarGrupoProducto(ctx context.Context, q db.Ejecutor, productoID int64, grupoID *int64) error {
	return unaFila(q.ExecContext(ctx, "UPDATE producto SET grupo_precio_id = ? WHERE id = ?", entero(grupoID), productoID))
}
