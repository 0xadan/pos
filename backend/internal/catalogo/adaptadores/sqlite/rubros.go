package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const columnasRubro = "id, nombre, created_at, updated_at, deleted_at, color, boton_en_caja"

type escaneable interface {
	Scan(dest ...any) error
}

func leerRubro(f escaneable) (dominio.Rubro, error) {
	var (
		r            dominio.Rubro
		creado, modi string
		baja, color  sql.NullString
		boton        int64
	)
	if err := f.Scan(&r.ID, &r.Nombre, &creado, &modi, &baja, &color, &boton); err != nil {
		return r, err
	}
	var err error
	if r.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return r, err
	}
	if r.UpdatedAt, err = db.LeerFecha(modi); err != nil {
		return r, err
	}
	if r.DeletedAt, err = leerFechaNula(baja); err != nil {
		return r, err
	}
	r.Activo = r.DeletedAt == nil
	r.Color, r.BotonEnCaja = textoNulo(color), boton == 1
	return r, nil
}

// LeerRubro devuelve un rubro por id.
func (*Repositorio) LeerRubro(ctx context.Context, q db.Ejecutor, id int64) (dominio.Rubro, error) {
	r, err := leerRubro(q.QueryRowContext(ctx, "SELECT "+columnasRubro+" FROM rubro WHERE id = ?", id))
	if err != nil {
		return r, noExiste(err)
	}
	return r, nil
}

// ListarRubros lista los rubros en orden de id.
func (*Repositorio) ListarRubros(ctx context.Context, q db.Ejecutor, incluirBajas bool) ([]dominio.Rubro, error) {
	consulta := "SELECT " + columnasRubro + " FROM rubro"
	if !incluirBajas {
		consulta += " WHERE deleted_at IS NULL"
	}
	filas, err := q.QueryContext(ctx, consulta+" ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar rubros: %w", err)
	}
	defer filas.Close()
	rs := []dominio.Rubro{}
	for filas.Next() {
		r, err := leerRubro(filas)
		if err != nil {
			return nil, fmt.Errorf("leer rubro: %w", err)
		}
		rs = append(rs, r)
	}
	return rs, filas.Err()
}

// InsertarRubro da de alta un rubro.
func (*Repositorio) InsertarRubro(ctx context.Context, q db.Ejecutor, nombre string, ahora time.Time) (int64, error) {
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, "INSERT INTO rubro (nombre, created_at, updated_at) VALUES (?, ?, ?)", nombre, f, f)
	if err != nil {
		return 0, traducirUnico(err)
	}
	return r.LastInsertId()
}

// ActualizarRubro cambia el nombre.
func (*Repositorio) ActualizarRubro(ctx context.Context, q db.Ejecutor, id int64, nombre string, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE rubro SET nombre = ?, updated_at = ? WHERE id = ?", nombre, db.Fecha(ahora), id))
}

// FijarBajaRubro da de baja (baja no nil) o reactiva (nil).
func (*Repositorio) FijarBajaRubro(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE rubro SET deleted_at = ?, updated_at = ? WHERE id = ?",
		fechaNula(baja), db.Fecha(ahora), id))
}

const columnasCategoria = "id, rubro_id, nombre, margen_objetivo_pb, created_at, updated_at, deleted_at, controla_stock"

func leerCategoria(f escaneable) (dominio.Categoria, error) {
	var (
		c            dominio.Categoria
		margen       int64
		creado, modi string
		baja         sql.NullString
		marcaStock   int64
	)
	if err := f.Scan(&c.ID, &c.RubroID, &c.Nombre, &margen, &creado, &modi, &baja, &marcaStock); err != nil {
		return c, err
	}
	c.ControlaStock = marcaStock == 1
	c.MargenObjetivoPB = dinero.PuntosBasicos(margen)
	var err error
	if c.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return c, err
	}
	if c.UpdatedAt, err = db.LeerFecha(modi); err != nil {
		return c, err
	}
	if c.DeletedAt, err = leerFechaNula(baja); err != nil {
		return c, err
	}
	c.Activo = c.DeletedAt == nil
	return c, nil
}

// LeerCategoria devuelve una categoría por id.
func (*Repositorio) LeerCategoria(ctx context.Context, q db.Ejecutor, id int64) (dominio.Categoria, error) {
	c, err := leerCategoria(q.QueryRowContext(ctx, "SELECT "+columnasCategoria+" FROM categoria WHERE id = ?", id))
	if err != nil {
		return c, noExiste(err)
	}
	return c, nil
}

// ListarCategorias lista en orden de id; rubroID 0 = todas.
func (*Repositorio) ListarCategorias(ctx context.Context, q db.Ejecutor, rubroID int64, incluirBajas bool) ([]dominio.Categoria, error) {
	consulta := "SELECT " + columnasCategoria + " FROM categoria WHERE (? = 0 OR rubro_id = ?)"
	if !incluirBajas {
		consulta += " AND deleted_at IS NULL"
	}
	filas, err := q.QueryContext(ctx, consulta+" ORDER BY id", rubroID, rubroID)
	if err != nil {
		return nil, fmt.Errorf("listar categorías: %w", err)
	}
	defer filas.Close()
	cs := []dominio.Categoria{}
	for filas.Next() {
		c, err := leerCategoria(filas)
		if err != nil {
			return nil, fmt.Errorf("leer categoría: %w", err)
		}
		cs = append(cs, c)
	}
	return cs, filas.Err()
}

// InsertarCategoria da de alta una categoría.
func (*Repositorio) InsertarCategoria(ctx context.Context, q db.Ejecutor, d dominio.DatosCategoria, ahora time.Time) (int64, error) {
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, `INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at, controla_stock)
		VALUES (?, ?, ?, ?, ?, ?)`, d.RubroID, d.Nombre, int64(d.MargenObjetivoPB), f, f, marcaStock(d.ControlaStock))
	if err != nil {
		return 0, traducirUnico(err)
	}
	return r.LastInsertId()
}

// ActualizarCategoria reemplaza rubro, nombre y margen objetivo.
func (*Repositorio) ActualizarCategoria(ctx context.Context, q db.Ejecutor, id int64, d dominio.DatosCategoria, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, `UPDATE categoria SET rubro_id = ?, nombre = ?, margen_objetivo_pb = ?, updated_at = ?,
		controla_stock = COALESCE(?, controla_stock) WHERE id = ?`, d.RubroID, d.Nombre, int64(d.MargenObjetivoPB), db.Fecha(ahora),
		marcaStockNula(d.ControlaStock), id))
}

// FijarBajaCategoria da de baja (baja no nil) o reactiva (nil).
func (*Repositorio) FijarBajaCategoria(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE categoria SET deleted_at = ?, updated_at = ? WHERE id = ?",
		fechaNula(baja), db.Fecha(ahora), id))
}
