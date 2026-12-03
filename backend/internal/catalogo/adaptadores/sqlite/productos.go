package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const columnasProducto = `id, referencia, nombre, marca, categoria_id, proveedor_id, tipo, codigo_generico, plu,
	costo_centavos, costo_real, precio_venta_centavos, precio_kg_centavos, margen_estimado_pb,
	precio_actualizado_en, activo, created_at, updated_at, deleted_at`

func texto(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func entero[T ~int64](v *T) any {
	if v == nil {
		return nil
	}
	return int64(*v)
}

func textoNulo(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}

func enteroNulo[T ~int64](n sql.NullInt64) *T {
	if !n.Valid {
		return nil
	}
	v := T(n.Int64)
	return &v
}

func columnasProductoPrefijo(prefijo string) string {
	cols := []string{
		"id", "referencia", "nombre", "marca", "categoria_id", "proveedor_id", "tipo",
		"codigo_generico", "plu", "costo_centavos", "costo_real", "precio_venta_centavos",
		"precio_kg_centavos", "margen_estimado_pb", "precio_actualizado_en", "activo",
		"created_at", "updated_at", "deleted_at",
	}
	for i, c := range cols {
		cols[i] = prefijo + c
	}
	return strings.Join(cols, ", ")
}

func leerProducto(f escaneable) (dominio.Producto, error) {
	return leerProductoConExtras(f)
}

func leerProductoConExtras(f escaneable, extras ...any) (dominio.Producto, error) {
	var (
		p                         dominio.Producto
		ref, marca, gen           sql.NullString
		plu, precio, precioKg, mg sql.NullInt64
		proveedor                 sql.NullInt64
		tipo                      string
		costo, costoReal, activo  int64
		actualizado, creado, modi string
		baja                      sql.NullString
	)
	dest := []any{
		&p.ID, &ref, &p.Nombre, &marca, &p.CategoriaID, &proveedor, &tipo, &gen, &plu,
		&costo, &costoReal, &precio, &precioKg, &mg,
		&actualizado, &activo, &creado, &modi, &baja,
	}
	dest = append(dest, extras...)
	if err := f.Scan(dest...); err != nil {
		return p, err
	}
	p.Referencia = textoNulo(ref)
	p.Marca = textoNulo(marca)
	p.ProveedorID = enteroNulo[int64](proveedor)
	p.Tipo = dominio.Tipo(tipo)
	p.CodigoGenerico = textoNulo(gen)
	p.PLU = enteroNulo[int64](plu)
	p.CostoCentavos = dinero.Centavos(costo)
	p.CostoReal = costoReal == 1
	p.PrecioVentaCentavos = enteroNulo[dinero.Centavos](precio)
	p.PrecioKgCentavos = enteroNulo[dinero.Centavos](precioKg)
	p.MargenEstimadoPB = enteroNulo[dinero.PuntosBasicos](mg)
	p.Activo = activo == 1
	var err error
	if p.PrecioActualizadoEn, err = db.LeerFecha(actualizado); err != nil {
		return p, err
	}
	if p.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return p, err
	}
	if p.UpdatedAt, err = db.LeerFecha(modi); err != nil {
		return p, err
	}
	if p.DeletedAt, err = leerFechaNula(baja); err != nil {
		return p, err
	}
	return p, nil
}

// LeerProducto devuelve un producto por id.
func (*Repositorio) LeerProducto(ctx context.Context, q db.Ejecutor, id int64) (dominio.Producto, error) {
	p, err := leerProducto(q.QueryRowContext(ctx, "SELECT "+columnasProducto+" FROM producto WHERE id = ?", id))
	if err != nil {
		return p, noExiste(err)
	}
	return p, nil
}

// ListarProductos lista en orden de id según el filtro.
func (*Repositorio) ListarProductos(ctx context.Context, q db.Ejecutor, f servicio.FiltroProductos) ([]dominio.Producto, error) {
	var (
		cond []string
		args []any
	)
	if !f.IncluirBajas {
		cond = append(cond, "activo = 1")
	}
	if f.Tipo != "" {
		cond = append(cond, "tipo = ?")
		args = append(args, string(f.Tipo))
	}
	if f.CategoriaID != 0 {
		cond = append(cond, "categoria_id = ?")
		args = append(args, f.CategoriaID)
	}
	if f.DesdeID != 0 {
		cond = append(cond, "id > ?")
		args = append(args, f.DesdeID)
	}
	consulta := "SELECT " + columnasProducto + " FROM producto"
	if len(cond) > 0 {
		consulta += " WHERE " + strings.Join(cond, " AND ")
	}
	consulta += " ORDER BY id"
	if f.Limite > 0 {
		consulta += " LIMIT ?"
		args = append(args, f.Limite)
	}
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar productos: %w", err)
	}
	defer filas.Close()
	ps := []dominio.Producto{}
	for filas.Next() {
		p, err := leerProducto(filas)
		if err != nil {
			return nil, fmt.Errorf("leer producto: %w", err)
		}
		ps = append(ps, p)
	}
	return ps, filas.Err()
}

// ContarProductosActivos cuenta los productos activos de una categoría.
func (*Repositorio) ContarProductosActivos(ctx context.Context, q db.Ejecutor, categoriaID int64) (int, error) {
	var n int
	if err := q.QueryRowContext(ctx, "SELECT count(*) FROM producto WHERE categoria_id = ? AND activo = 1",
		categoriaID).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar productos de la categoría %d: %w", categoriaID, err)
	}
	return n, nil
}

// BuscarRepetidos revisa referencia, genérico y PLU contra los demás activos.
// Un valor NULL no choca con nada.
func (*Repositorio) BuscarRepetidos(ctx context.Context, q db.Ejecutor, d dominio.DatosProducto, exceptoID int64) (servicio.Unicidad, error) {
	var u servicio.Unicidad
	err := q.QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM producto WHERE activo = 1 AND id <> ? AND referencia = ?),
		EXISTS (SELECT 1 FROM producto WHERE activo = 1 AND id <> ? AND codigo_generico = ?),
		EXISTS (SELECT 1 FROM producto WHERE activo = 1 AND id <> ? AND plu = ?)`,
		exceptoID, texto(d.Referencia), exceptoID, texto(d.CodigoGenerico), exceptoID, entero(d.PLU)).
		Scan(&u.Referencia, &u.CodigoGenerico, &u.PLU)
	if err != nil {
		return u, fmt.Errorf("buscar repetidos: %w", err)
	}
	return u, nil
}

func bit(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// InsertarProducto da de alta un producto.
func (*Repositorio) InsertarProducto(ctx context.Context, q db.Ejecutor, p dominio.Producto) (int64, error) {
	r, err := q.ExecContext(ctx, `INSERT INTO producto (referencia, nombre, marca, categoria_id, proveedor_id,
		tipo, codigo_generico, plu, costo_centavos, costo_real, precio_venta_centavos, precio_kg_centavos,
		margen_estimado_pb, precio_actualizado_en, activo, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		texto(p.Referencia), p.Nombre, texto(p.Marca), p.CategoriaID, entero(p.ProveedorID), string(p.Tipo),
		texto(p.CodigoGenerico), entero(p.PLU), int64(p.CostoCentavos), bit(p.CostoReal),
		entero(p.PrecioVentaCentavos), entero(p.PrecioKgCentavos), entero(p.MargenEstimadoPB),
		db.Fecha(p.PrecioActualizadoEn), bit(p.Activo), db.Fecha(p.CreatedAt), db.Fecha(p.UpdatedAt),
		fechaNula(p.DeletedAt))
	if err != nil {
		return 0, traducirUnico(err)
	}
	return r.LastInsertId()
}

// ActualizarProducto reemplaza los datos (no toca activo, deleted_at ni created_at).
func (*Repositorio) ActualizarProducto(ctx context.Context, q db.Ejecutor, p dominio.Producto) error {
	return unaFila(q.ExecContext(ctx, `UPDATE producto SET referencia = ?, nombre = ?, marca = ?,
		categoria_id = ?, proveedor_id = ?, tipo = ?, codigo_generico = ?, plu = ?, costo_centavos = ?, costo_real = ?,
		precio_venta_centavos = ?, precio_kg_centavos = ?, margen_estimado_pb = ?,
		precio_actualizado_en = ?, updated_at = ? WHERE id = ?`,
		texto(p.Referencia), p.Nombre, texto(p.Marca), p.CategoriaID, entero(p.ProveedorID), string(p.Tipo),
		texto(p.CodigoGenerico), entero(p.PLU), int64(p.CostoCentavos), bit(p.CostoReal),
		entero(p.PrecioVentaCentavos), entero(p.PrecioKgCentavos), entero(p.MargenEstimadoPB),
		db.Fecha(p.PrecioActualizadoEn), db.Fecha(p.UpdatedAt), p.ID))
}

// FijarBajaProducto da de baja (baja no nil) o reactiva (nil).
func (*Repositorio) FijarBajaProducto(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE producto SET activo = ?, deleted_at = ?, updated_at = ? WHERE id = ?",
		bit(baja == nil), fechaNula(baja), db.Fecha(ahora), id))
}

func buscarActivoPorColumna(ctx context.Context, q db.Ejecutor, columna, valor string) (servicio.ProductoParaVenta, bool, error) {
	var rubroID int64
	p, err := leerProductoConExtras(q.QueryRowContext(ctx, `SELECT `+columnasProductoPrefijo("p.")+`, c.rubro_id
		FROM producto p
		JOIN categoria c ON c.id = p.categoria_id
		WHERE p.`+columna+` = ? AND p.activo = 1 AND p.deleted_at IS NULL`, valor), &rubroID)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.ProductoParaVenta{}, false, nil
	}
	if err != nil {
		return servicio.ProductoParaVenta{}, false, err
	}
	return servicio.ProductoParaVenta{
		Producto:        p,
		RubroID:         rubroID,
		UnidadesPorPack: 1,
	}, true, nil
}

// BuscarActivoPorReferencia busca un producto activo por referencia con su rubro.
func (*Repositorio) BuscarActivoPorReferencia(ctx context.Context, q db.Ejecutor, ref string) (servicio.ProductoParaVenta, bool, error) {
	return buscarActivoPorColumna(ctx, q, "referencia", ref)
}

// BuscarActivoPorGenerico busca un producto activo por código genérico con su rubro.
func (*Repositorio) BuscarActivoPorGenerico(ctx context.Context, q db.Ejecutor, codigo string) (servicio.ProductoParaVenta, bool, error) {
	return buscarActivoPorColumna(ctx, q, "codigo_generico", codigo)
}
