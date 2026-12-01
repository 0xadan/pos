package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

const columnasProveedor = `id, nombre, cuit, telefono, contacto, dias_visita, notas, activo,
	created_at, updated_at, deleted_at`

func leerProveedor(f escaneable) (dominio.Proveedor, error) {
	var (
		p                                     dominio.Proveedor
		cuit, tel, contacto, dias, notas, baj sql.NullString
		activo                                int64
		creado, modi                          string
	)
	if err := f.Scan(&p.ID, &p.Nombre, &cuit, &tel, &contacto, &dias, &notas, &activo,
		&creado, &modi, &baj); err != nil {
		return p, err
	}
	p.CUIT = textoNulo(cuit)
	p.Telefono = textoNulo(tel)
	p.Contacto = textoNulo(contacto)
	p.DiasVisita = textoNulo(dias)
	p.Notas = textoNulo(notas)
	p.Activo = activo == 1
	var err error
	if p.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return p, err
	}
	if p.UpdatedAt, err = db.LeerFecha(modi); err != nil {
		return p, err
	}
	if p.DeletedAt, err = leerFechaNula(baj); err != nil {
		return p, err
	}
	return p, nil
}

// LeerProveedor devuelve un proveedor por id.
func (*Repositorio) LeerProveedor(ctx context.Context, q db.Ejecutor, id int64) (dominio.Proveedor, error) {
	p, err := leerProveedor(q.QueryRowContext(ctx, "SELECT "+columnasProveedor+" FROM proveedor WHERE id = ?", id))
	if err != nil {
		return p, noExiste(err)
	}
	return p, nil
}

// ListarProveedores lista en orden de id.
func (*Repositorio) ListarProveedores(ctx context.Context, q db.Ejecutor, incluirBajas bool) ([]dominio.Proveedor, error) {
	consulta := "SELECT " + columnasProveedor + " FROM proveedor"
	if !incluirBajas {
		consulta += " WHERE activo = 1"
	}
	filas, err := q.QueryContext(ctx, consulta+" ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar proveedores: %w", err)
	}
	defer filas.Close()
	ps := []dominio.Proveedor{}
	for filas.Next() {
		p, err := leerProveedor(filas)
		if err != nil {
			return nil, fmt.Errorf("leer proveedor: %w", err)
		}
		ps = append(ps, p)
	}
	return ps, filas.Err()
}

// InsertarProveedor da de alta un proveedor activo.
func (*Repositorio) InsertarProveedor(ctx context.Context, q db.Ejecutor, d dominio.DatosProveedor, ahora time.Time) (int64, error) {
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, `INSERT INTO proveedor (nombre, cuit, telefono, contacto, dias_visita,
		notas, activo, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)`,
		d.Nombre, texto(d.CUIT), texto(d.Telefono), texto(d.Contacto), texto(d.DiasVisita), texto(d.Notas), f, f)
	if err != nil {
		return 0, traducirUnico(err)
	}
	return r.LastInsertId()
}

// ActualizarProveedor reemplaza los datos (no toca activo, deleted_at ni created_at).
func (*Repositorio) ActualizarProveedor(ctx context.Context, q db.Ejecutor, id int64, d dominio.DatosProveedor, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, `UPDATE proveedor SET nombre = ?, cuit = ?, telefono = ?,
		contacto = ?, dias_visita = ?, notas = ?, updated_at = ? WHERE id = ?`,
		d.Nombre, texto(d.CUIT), texto(d.Telefono), texto(d.Contacto), texto(d.DiasVisita), texto(d.Notas),
		db.Fecha(ahora), id))
}

// FijarBajaProveedor da de baja (baja no nil) o reactiva (nil).
func (*Repositorio) FijarBajaProveedor(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE proveedor SET activo = ?, deleted_at = ?, updated_at = ? WHERE id = ?",
		bit(baja == nil), fechaNula(baja), db.Fecha(ahora), id))
}
