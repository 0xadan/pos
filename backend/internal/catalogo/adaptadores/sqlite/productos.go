package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

var columnasProducto = `id, referencia, nombre, marca, categoria_id, proveedor_id, tipo, codigo_generico, plu,
	costo_centavos, costo_real, precio_venta_centavos, precio_kg_centavos, margen_estimado_pb,
	precio_actualizado_en, activo, created_at, updated_at, deleted_at, foto_path, vence_el,
	controla_stock, stock_milesimas, contenido_milesimas, unidad_contenido, stock_minimo_milesimas, stock_excluido,
	COALESCE((SELECT categoria.controla_stock FROM categoria WHERE categoria.id = producto.categoria_id), 0),
	` + costoNetoSQL("producto") + `,
	grupo_precio_id,
	(SELECT g.nombre FROM grupo_precio g WHERE g.id = producto.grupo_precio_id),
	(SELECT count(*) FROM producto h WHERE h.grupo_precio_id = producto.grupo_precio_id)`

// costoNetoSQL lee costo_neto_centavos y costo_impuestos_ids de la tabla t; si algún impuesto guardado
// ya no está activo, los dos salen NULL (RF-92: el costo final sigue valiendo).
func costoNetoSQL(t string) string {
	ok := "(SELECT count(*) FROM json_each(" + t + ".costo_impuestos_ids) j JOIN impuesto_compra i ON i.id = j.value AND i.activo = 1)" +
		" = json_array_length(" + t + ".costo_impuestos_ids)"
	return "CASE WHEN " + t + ".costo_iva_pb IS NOT NULL OR (" + t + ".costo_impuestos_ids IS NOT NULL AND " + ok +
		") THEN " + t + ".costo_neto_centavos END, " +
		"CASE WHEN " + t + ".costo_impuestos_ids IS NOT NULL AND " + ok + " THEN " + t + ".costo_impuestos_ids END, " +
		t + ".costo_iva_pb, " + t + ".costo_otros_pb"
}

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

// columnasProductoPrefijo lista las columnas del producto para las lecturas de caja (búsqueda por código).
// A propósito NO trae el grupo de precio: la caja lee el precio del producto (una copia del grupo) y
// el producto sale con GrupoPrecio nil y GrupoPrecioID nil. Para el grupo está columnasProducto.
func columnasProductoPrefijo(prefijo string) string {
	cols := []string{
		"id", "referencia", "nombre", "marca", "categoria_id", "proveedor_id", "tipo",
		"codigo_generico", "plu", "costo_centavos", "costo_real", "precio_venta_centavos",
		"precio_kg_centavos", "margen_estimado_pb", "precio_actualizado_en", "activo",
		"created_at", "updated_at", "deleted_at", "foto_path", "vence_el", "controla_stock", "stock_milesimas",
		"contenido_milesimas", "unidad_contenido", "stock_minimo_milesimas", "stock_excluido",
	}
	for i, c := range cols {
		cols[i] = prefijo + c
	}
	cols = append(cols, "COALESCE((SELECT categoria.controla_stock FROM categoria WHERE categoria.id = "+prefijo+"categoria_id), 0)")
	cols = append(cols, costoNetoSQL(strings.TrimSuffix(prefijo, ".")))
	return strings.Join(cols, ", ")
}

// leerProducto lee una fila de columnasProducto: el producto y, si lo tiene, su grupo de precio (RF-93).
func leerProducto(f escaneable) (dominio.Producto, error) {
	var (
		gid    sql.NullInt64
		nombre sql.NullString
		cant   int64
	)
	p, err := leerProductoConExtras(f, &gid, &nombre, &cant)
	if err != nil || !gid.Valid {
		return p, err
	}
	id := gid.Int64
	p.GrupoPrecioID = &id
	p.GrupoPrecio = &dominio.GrupoDeProducto{ID: id, Nombre: nombre.String, CantidadProductos: int(cant)}
	return p, nil
}

func leerProductoConExtras(f escaneable, extras ...any) (dominio.Producto, error) {
	var (
		p                           dominio.Producto
		ref, marca, gen             sql.NullString
		plu, precio, precioKg, mg   sql.NullInt64
		proveedor                   sql.NullInt64
		tipo                        string
		costo, costoReal, activo    int64
		actualizado, creado, modi   string
		baja, foto, vence           sql.NullString
		contenido                   sql.NullInt64
		unidadContenido             sql.NullString
		marcaStock, stock, catMarca int64
		excluido                    int64
		minimo                      sql.NullInt64
		neto                        sql.NullInt64
		idsImpuestos                sql.NullString
		ivaPB, otrosPB              sql.NullInt64
	)
	dest := []any{
		&p.ID, &ref, &p.Nombre, &marca, &p.CategoriaID, &proveedor, &tipo, &gen, &plu,
		&costo, &costoReal, &precio, &precioKg, &mg,
		&actualizado, &activo, &creado, &modi, &baja, &foto, &vence, &marcaStock, &stock, &contenido, &unidadContenido, &minimo, &excluido, &catMarca, &neto, &idsImpuestos, &ivaPB, &otrosPB,
	}
	dest = append(dest, extras...)
	if err := f.Scan(dest...); err != nil {
		return p, err
	}
	p.StockMinimo = enteroNulo[dinero.Milesimas](minimo)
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
	p.FotoPath = textoNulo(foto)
	p.ControlaStock = marcaStock == 1
	p.StockMilesimas = dinero.Milesimas(stock)
	p.CategoriaControlaStock = catMarca == 1
	p.StockExcluido = excluido == 1
	p.VenceEl = textoNulo(vence)
	p.ContenidoMilesimas = enteroNulo[int64](contenido)
	p.UnidadContenido = textoNulo(unidadContenido)
	if neto.Valid && idsImpuestos.Valid {
		if err := json.Unmarshal([]byte(idsImpuestos.String), &p.CostoImpuestosIDs); err == nil && len(p.CostoImpuestosIDs) > 0 {
			p.CostoNetoCentavos = enteroNulo[dinero.Centavos](neto)
		} else {
			p.CostoImpuestosIDs = nil
		}
	}
	if neto.Valid && ivaPB.Valid && otrosPB.Valid {
		p.CostoNetoCentavos = enteroNulo[dinero.Centavos](neto)
		p.CostoPorcentajes = &dominio.PorcentajesCosto{IVAPB: dinero.PuntosBasicos(ivaPB.Int64), OtrosPB: dinero.PuntosBasicos(otrosPB.Int64)}
	}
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

// condicionesProductos arma el WHERE del filtro de productos, sin la paginación (DesdeID y Limite).
func condicionesProductos(f servicio.FiltroProductos) ([]string, []any) {
	var (
		cond []string
		args []any
	)
	if f.Revisar != "" {
		cond = append(cond, "activo = 1", "tipo IN ('NORMAL', 'PESABLE')")
		switch f.Revisar {
		case servicio.RevisarPorVencer:
			cond = append(cond, "vence_el <= ?")
			args = append(args, f.VenceHasta)
			if f.OcultarAgotados {
				// Sin ningún movimiento todavía no se contó: el 0 no dice nada y el aviso queda.
				cond = append(cond, `NOT (stock_milesimas <= 0
					AND (controla_stock = 1 OR (stock_excluido = 0 AND categoria_id IN (SELECT id FROM categoria WHERE controla_stock = 1)))
					AND EXISTS (SELECT 1 FROM movimiento_stock m WHERE m.producto_id = producto.id))`)
			}
		case servicio.RevisarSinCosto:
			cond = append(cond, "costo_centavos = 0")
		case servicio.RevisarSinFoto:
			cond = append(cond, "foto_path IS NULL")
		case servicio.RevisarPrecioViejo:
			cond = append(cond, "precio_actualizado_en < ?")
			args = append(args, db.Fecha(f.PrecioAntes))
		}
	}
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
	if f.RubroID != 0 {
		cond = append(cond, "categoria_id IN (SELECT id FROM categoria WHERE rubro_id = ?)")
		args = append(args, f.RubroID)
	}
	if f.ProveedorID != 0 {
		cond = append(cond, "proveedor_id = ?")
		args = append(args, f.ProveedorID)
	}
	if !f.PrecioDesde.IsZero() {
		cond = append(cond, "precio_actualizado_en >= ?")
		args = append(args, db.Fecha(f.PrecioDesde))
	}
	if len(f.IDs) > 0 {
		cond = append(cond, "id IN ("+strings.Repeat("?,", len(f.IDs)-1)+"?)")
		for _, id := range f.IDs {
			args = append(args, id)
		}
	}
	if m := strings.TrimSpace(f.Marca); m != "" {
		cond = append(cond, "lower(trim(marca)) = lower(?)")
		args = append(args, m)
	}
	if t := strings.TrimSpace(f.Texto); t != "" {
		patron := "%" + escaparLike(t) + "%"
		cond = append(cond, `(nombre LIKE ? ESCAPE '\' OR referencia LIKE ? ESCAPE '\' OR marca LIKE ? ESCAPE '\'
			OR EXISTS (SELECT 1 FROM codigo_barra cb WHERE cb.producto_id = producto.id AND cb.codigo = ?))`)
		args = append(args, patron, patron, patron, t)
	}
	return cond, args
}

// ListarProductos lista en orden de id según el filtro.
func (*Repositorio) ListarProductos(ctx context.Context, q db.Ejecutor, f servicio.FiltroProductos) ([]dominio.Producto, error) {
	cond, args := condicionesProductos(f)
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

// ContarProductos cuenta los productos del filtro sin la paginación (DesdeID y Limite no cuentan).
func (*Repositorio) ContarProductos(ctx context.Context, q db.Ejecutor, f servicio.FiltroProductos) (int, error) {
	cond, args := condicionesProductos(f)
	consulta := "SELECT count(*) FROM producto"
	if len(cond) > 0 {
		consulta += " WHERE " + strings.Join(cond, " AND ")
	}
	var n int
	if err := q.QueryRowContext(ctx, consulta, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar productos: %w", err)
	}
	return n, nil
}

// ListarCandidatosLista devuelve lo que la búsqueda mira de cada producto del filtro (sin Buscar, DesdeID ni Limite).
func (*Repositorio) ListarCandidatosLista(ctx context.Context, q db.Ejecutor, f servicio.FiltroProductos) ([]servicio.CandidatoLista, error) {
	cond, args := condicionesProductos(f)
	consulta := "SELECT id, nombre, marca, categoria_id, referencia FROM producto"
	if len(cond) > 0 {
		consulta += " WHERE " + strings.Join(cond, " AND ")
	}
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar candidatos de la lista: %w", err)
	}
	defer filas.Close()
	out := []servicio.CandidatoLista{}
	for filas.Next() {
		var (
			c          servicio.CandidatoLista
			marca, ref sql.NullString
		)
		if err := filas.Scan(&c.ProductoID, &c.Nombre, &marca, &c.CategoriaID, &ref); err != nil {
			return nil, fmt.Errorf("leer candidato de la lista: %w", err)
		}
		c.Marca, c.Referencia = textoNulo(marca), textoNulo(ref)
		out = append(out, c)
	}
	return out, filas.Err()
}

// ProductosPorPrefijoBarra devuelve los productos con un CODIGO_BARRA que empieza con prefijo (1 a 20 dígitos; si no,
// vacío) y si alguno de sus códigos es igual al prefijo. Usa la PK de codigo_barra (rango del GLOB).
func (*Repositorio) ProductosPorPrefijoBarra(ctx context.Context, q db.Ejecutor, prefijo string) (map[int64]bool, error) {
	out := map[int64]bool{}
	if !prefijoValido(prefijo) {
		return out, nil
	}
	filas, err := q.QueryContext(ctx, `SELECT producto_id, max(codigo = ?1) FROM codigo_barra WHERE codigo GLOB ?2 GROUP BY producto_id`,
		prefijo, prefijo+"*")
	if err != nil {
		return nil, fmt.Errorf("buscar productos por código: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var id, exacto int64
		if err := filas.Scan(&id, &exacto); err != nil {
			return nil, fmt.Errorf("leer producto por código: %w", err)
		}
		out[id] = exacto == 1
	}
	return out, filas.Err()
}

// CodigosPrincipales devuelve, en una sola consulta, el código principal de cada producto pedido: el menor código de
// unidad (unidades_por_pack = 1) o, si solo tiene packs, el menor código de pack. Los productos sin códigos no vuelven.
func (*Repositorio) CodigosPrincipales(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	marcas := strings.Repeat("?,", len(ids)-1) + "?"
	filas, err := q.QueryContext(ctx, `SELECT producto_id, codigo FROM (
			SELECT producto_id, codigo, row_number() OVER (PARTITION BY producto_id
				ORDER BY unidades_por_pack <> 1, codigo) AS orden
			FROM codigo_barra WHERE producto_id IN (`+marcas+`))
		WHERE orden = 1`, args...)
	if err != nil {
		return nil, fmt.Errorf("leer códigos principales: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			id  int64
			cod string
		)
		if err := filas.Scan(&id, &cod); err != nil {
			return nil, fmt.Errorf("leer código principal: %w", err)
		}
		out[id] = cod
	}
	return out, filas.Err()
}

// escaparLike escapa los comodines de LIKE con la barra invertida.
func escaparLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s)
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

// marcaStock es controla_stock de un alta: nil = 0.
func marcaStock(b *bool) int64 { return bit(b != nil && *b) }

// marcaStockNula es controla_stock de una modificación: nil = conserva (COALESCE en la consulta).
func marcaStockNula(b *bool) any {
	if b == nil {
		return nil
	}
	return bit(*b)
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
		margen_estimado_pb, precio_actualizado_en, activo, created_at, updated_at, deleted_at, controla_stock,
		contenido_milesimas, unidad_contenido, costo_neto_centavos, costo_impuestos_ids,
		costo_iva_pb, costo_otros_pb, stock_excluido)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		texto(p.Referencia), p.Nombre, texto(p.Marca), p.CategoriaID, entero(p.ProveedorID), string(p.Tipo),
		texto(p.CodigoGenerico), entero(p.PLU), int64(p.CostoCentavos), bit(p.CostoReal),
		entero(p.PrecioVentaCentavos), entero(p.PrecioKgCentavos), entero(p.MargenEstimadoPB),
		db.Fecha(p.PrecioActualizadoEn), bit(p.Activo), db.Fecha(p.CreatedAt), db.Fecha(p.UpdatedAt),
		fechaNula(p.DeletedAt), marcaStock(p.DatosProducto.ControlaStock),
		contenidoPedido(p.DatosProducto, p.ContenidoMilesimas), contenidoPedido(p.DatosProducto, p.UnidadContenido),
		entero(p.CostoNetoCentavos), idsJSON(p.CostoImpuestosIDs), ivaDe(p.CostoPorcentajes), otrosDe(p.CostoPorcentajes),
		marcaStock(p.DatosProducto.StockExcluido))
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
		precio_actualizado_en = ?, updated_at = ?, controla_stock = COALESCE(?, controla_stock),
		stock_excluido = COALESCE(?, stock_excluido),
		contenido_milesimas = CASE WHEN ? THEN ? ELSE contenido_milesimas END,
		unidad_contenido = CASE WHEN ? THEN ? ELSE unidad_contenido END,
		costo_neto_centavos = ?, costo_impuestos_ids = ?, costo_iva_pb = ?, costo_otros_pb = ? WHERE id = ?`,
		texto(p.Referencia), p.Nombre, texto(p.Marca), p.CategoriaID, entero(p.ProveedorID), string(p.Tipo),
		texto(p.CodigoGenerico), entero(p.PLU), int64(p.CostoCentavos), bit(p.CostoReal),
		entero(p.PrecioVentaCentavos), entero(p.PrecioKgCentavos), entero(p.MargenEstimadoPB),
		db.Fecha(p.PrecioActualizadoEn), db.Fecha(p.UpdatedAt), marcaStockNula(p.DatosProducto.ControlaStock),
		marcaStockNula(p.DatosProducto.StockExcluido),
		p.ContenidoEnPedido, entero(p.ContenidoMilesimas), p.ContenidoEnPedido, texto(p.UnidadContenido),
		entero(p.CostoNetoCentavos), idsJSON(p.CostoImpuestosIDs), ivaDe(p.CostoPorcentajes), otrosDe(p.CostoPorcentajes), p.ID))
}

// contenidoPedido es el contenido neto de un alta: solo si el pedido lo trae (si no, NULL).
func contenidoPedido[T any](d dominio.DatosProducto, v *T) any {
	if !d.ContenidoEnPedido || v == nil {
		return nil
	}
	return *v
}

// FijarBajaProducto da de baja (baja no nil) o reactiva (nil).
func (*Repositorio) FijarBajaProducto(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE producto SET activo = ?, deleted_at = ?, updated_at = ? WHERE id = ?",
		bit(baja == nil), fechaNula(baja), db.Fecha(ahora), id))
}

// ActivosDeCategoria lee de una vez los productos activos de la categoría, por nombre.
func (*Repositorio) ActivosDeCategoria(ctx context.Context, q db.Ejecutor, categoriaID int64) ([]servicio.ProductoParaVenta, error) {
	return activosDonde(ctx, q, "p.categoria_id = ?", categoriaID)
}

// Activos lee de una vez todos los productos activos, por nombre.
func (*Repositorio) Activos(ctx context.Context, q db.Ejecutor) ([]servicio.ProductoParaVenta, error) {
	return activosDonde(ctx, q, "1 = ?", 1)
}

// ActivosPorID lee de una vez los productos activos de esos ids, por nombre.
func (*Repositorio) ActivosPorID(ctx context.Context, q db.Ejecutor, ids []int64) ([]servicio.ProductoParaVenta, error) {
	lista, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	return activosDonde(ctx, q, "p.id IN (SELECT value FROM json_each(?))", string(lista))
}

func activosDonde(ctx context.Context, q db.Ejecutor, condicion string, valor any) ([]servicio.ProductoParaVenta, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+columnasProductoPrefijo("p.")+`, c.rubro_id, r.nombre, c.nombre
		FROM producto p
		JOIN categoria c ON c.id = p.categoria_id
		JOIN rubro r ON r.id = c.rubro_id
		WHERE `+condicion+` AND p.activo = 1 AND p.deleted_at IS NULL AND c.deleted_at IS NULL AND r.deleted_at IS NULL
		ORDER BY p.nombre, p.id`, valor)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []servicio.ProductoParaVenta
	for rows.Next() {
		v := servicio.ProductoParaVenta{UnidadesPorPack: 1}
		if v.Producto, err = leerProductoConExtras(rows, &v.RubroID, &v.RubroNombre, &v.CategoriaNombre); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func buscarActivoPor(ctx context.Context, q db.Ejecutor, condicion string, valor any) (servicio.ProductoParaVenta, bool, error) {
	var (
		rubroID         int64
		rubroNombre     string
		categoriaNombre string
	)
	p, err := leerProductoConExtras(q.QueryRowContext(ctx, `SELECT `+columnasProductoPrefijo("p.")+`, c.rubro_id, r.nombre, c.nombre
		FROM producto p
		JOIN categoria c ON c.id = p.categoria_id
		JOIN rubro r ON r.id = c.rubro_id
		WHERE `+condicion+` AND p.activo = 1 AND p.deleted_at IS NULL AND c.deleted_at IS NULL AND r.deleted_at IS NULL`, valor),
		&rubroID, &rubroNombre, &categoriaNombre)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.ProductoParaVenta{}, false, nil
	}
	if err != nil {
		return servicio.ProductoParaVenta{}, false, err
	}
	return servicio.ProductoParaVenta{
		Producto:        p,
		RubroID:         rubroID,
		RubroNombre:     rubroNombre,
		CategoriaNombre: categoriaNombre,
		UnidadesPorPack: 1,
	}, true, nil
}

// BuscarActivoPorReferencia busca un producto activo por referencia con su rubro y categoría.
func (*Repositorio) BuscarActivoPorReferencia(ctx context.Context, q db.Ejecutor, ref string) (servicio.ProductoParaVenta, bool, error) {
	return buscarActivoPor(ctx, q, "p.referencia = ?", ref)
}

// BuscarActivoPorGenerico busca un producto activo por código genérico con su rubro y categoría.
func (*Repositorio) BuscarActivoPorGenerico(ctx context.Context, q db.Ejecutor, codigo string) (servicio.ProductoParaVenta, bool, error) {
	return buscarActivoPor(ctx, q, "p.codigo_generico = ?", codigo)
}

// BuscarActivoPorPLU busca un producto activo por PLU con su rubro y categoría.
func (*Repositorio) BuscarActivoPorPLU(ctx context.Context, q db.Ejecutor, plu int64) (servicio.ProductoParaVenta, bool, error) {
	return buscarActivoPor(ctx, q, "p.plu = ?", plu)
}

// BuscarActivoPorID busca un producto activo por id con su rubro y categoría.
func (*Repositorio) BuscarActivoPorID(ctx context.Context, q db.Ejecutor, id int64) (servicio.ProductoParaVenta, bool, error) {
	return buscarActivoPor(ctx, q, "p.id = ?", id)
}

const selectProductoPanel = `SELECT p.id, p.nombre, p.tipo, p.codigo_generico, p.plu,
	p.precio_venta_centavos, p.precio_kg_centavos,
	p.categoria_id, c.nombre, c.rubro_id, r.nombre,
	(p.activo = 1 AND p.deleted_at IS NULL AND c.deleted_at IS NULL AND r.deleted_at IS NULL),
	p.foto_path, r.boton_en_caja
	FROM producto p
	JOIN categoria c ON c.id = p.categoria_id
	JOIN rubro r ON r.id = c.rubro_id`

func leerProductoPanel(f escaneable) (servicio.ProductoPanel, error) {
	var (
		p         servicio.ProductoPanel
		tipo      string
		gen       sql.NullString
		plu       sql.NullInt64
		precioVta sql.NullInt64
		precioKg  sql.NullInt64
		activo    int64
		foto      sql.NullString
		boton     int64
	)
	if err := f.Scan(
		&p.ProductoID, &p.Nombre, &tipo, &gen, &plu,
		&precioVta, &precioKg,
		&p.CategoriaID, &p.CategoriaNombre, &p.RubroID, &p.RubroNombre,
		&activo, &foto, &boton,
	); err != nil {
		return p, err
	}
	p.FotoPath = textoNulo(foto)
	p.SinBotonEnCaja = boton == 0
	p.Tipo = dominio.Tipo(tipo)
	p.CodigoGenerico = textoNulo(gen)
	p.PLU = enteroNulo[int64](plu)
	p.PrecioVentaCentavos = enteroNulo[dinero.Centavos](precioVta)
	p.PrecioKgCentavos = enteroNulo[dinero.Centavos](precioKg)
	p.Activo = activo == 1
	return p, nil
}

func leerListaPanel(filas *sql.Rows) ([]servicio.ProductoPanel, error) {
	defer filas.Close()
	out := []servicio.ProductoPanel{}
	for filas.Next() {
		p, err := leerProductoPanel(filas)
		if err != nil {
			return nil, fmt.Errorf("leer producto panel: %w", err)
		}
		out = append(out, p)
	}
	return out, filas.Err()
}

// ListarProductosPanel lista los genéricos y pesables activos con categoría y rubro activos.
func (*Repositorio) ListarProductosPanel(ctx context.Context, q db.Ejecutor) ([]servicio.ProductoPanel, error) {
	filas, err := q.QueryContext(ctx, selectProductoPanel+`
		WHERE p.activo = 1 AND p.deleted_at IS NULL AND c.deleted_at IS NULL AND r.deleted_at IS NULL
		  AND p.tipo IN ('PRECIO_LIBRE', 'PESABLE')
		ORDER BY p.id`)
	if err != nil {
		return nil, fmt.Errorf("listar productos del panel: %w", err)
	}
	return leerListaPanel(filas)
}

// LeerProductosPanelPorIDs lee los datos de panel de los productos indicados, conservando dados de baja.
func (*Repositorio) LeerProductosPanelPorIDs(ctx context.Context, q db.Ejecutor, ids []int64) ([]servicio.ProductoPanel, error) {
	vistos := make(map[int64]bool, len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !vistos[id] {
			vistos[id] = true
			args = append(args, id)
		}
	}
	if len(args) == 0 {
		return []servicio.ProductoPanel{}, nil
	}
	marcas := strings.Repeat("?,", len(args)-1) + "?"
	filas, err := q.QueryContext(ctx, selectProductoPanel+` WHERE p.id IN (`+marcas+`) ORDER BY p.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("leer productos del panel por IDs: %w", err)
	}
	return leerListaPanel(filas)
}

// AsignarProveedorSiFalta pone el proveedor solo si el producto no tiene (RF-65).
func (*Repositorio) AsignarProveedorSiFalta(ctx context.Context, q db.Ejecutor, productoID, proveedorID int64, ahora time.Time) error {
	_, err := q.ExecContext(ctx, `UPDATE producto SET proveedor_id = ?, updated_at = ?
		WHERE id = ? AND proveedor_id IS NULL`, proveedorID, db.Fecha(ahora), productoID)
	if err != nil {
		return fmt.Errorf("asignar proveedor al producto %d: %w", productoID, err)
	}
	return nil
}

// FijarFoto cambia foto_path solo si sigue valiendo anterior (CAS; nil = sin
// foto). Devuelve false si otra escritura la cambió o el producto no existe.
func (*Repositorio) FijarFoto(ctx context.Context, q db.Ejecutor, id int64, anterior, nuevo *string) (bool, error) {
	res, err := q.ExecContext(ctx, "UPDATE producto SET foto_path = ? WHERE id = ? AND foto_path IS ?", texto(nuevo), id, texto(anterior))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// FijarVenceEl guarda el vencimiento (nil = sin fecha) y marca
// updated_at (sincronización por diferencias, RF-24); no toca precios ni la
// fecha del precio (RF-36).
func (*Repositorio) FijarVenceEl(ctx context.Context, q db.Ejecutor, id int64, fecha *string, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE producto SET vence_el = ?, updated_at = ? WHERE id = ?", texto(fecha), db.Fecha(ahora), id))
}

const condicionDesactualizados = `FROM producto p
	JOIN categoria c ON c.id = p.categoria_id
	JOIN rubro r ON r.id = c.rubro_id
	WHERE p.activo = 1 AND p.tipo IN ('NORMAL','PESABLE') AND p.precio_actualizado_en < ?`

// ListarDesactualizados devuelve los productos activos vendibles cuyo precio se
// actualizó antes de desde: el más viejo primero (RF-45).
func (*Repositorio) ListarDesactualizados(ctx context.Context, q db.Ejecutor, desde time.Time, offset, limite int) ([]servicio.ProductoDesactualizado, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.nombre, p.marca, p.referencia, p.tipo, p.categoria_id, c.nombre, r.nombre,
		p.precio_venta_centavos, p.precio_kg_centavos, p.precio_actualizado_en, p.costo_centavos,
		COALESCE((SELECT h.valor_anterior_centavos FROM historial_precio h WHERE h.producto_id = p.id AND h.campo = 'COSTO'
			AND h.fecha_hora > p.precio_actualizado_en ORDER BY h.id LIMIT 1), p.costo_centavos),
		EXISTS (SELECT 1 FROM producto x JOIN compra_item ci ON ci.producto_id = x.id
			WHERE (x.id = p.id OR x.grupo_precio_id = p.grupo_precio_id)
			AND NOT EXISTS (SELECT 1 FROM compra_anulacion ca WHERE ca.compra_id = ci.compra_id)) `+condicionDesactualizados+`
		ORDER BY p.precio_actualizado_en, p.id LIMIT ? OFFSET ?`, db.Fecha(desde), limite, offset)
	if err != nil {
		return nil, fmt.Errorf("listar desactualizados: %w", err)
	}
	defer filas.Close()
	out := []servicio.ProductoDesactualizado{}
	for filas.Next() {
		var (
			d             servicio.ProductoDesactualizado
			marca, ref    sql.NullString
			tipo, actualz string
			precio, kg    sql.NullInt64

			costo, costoEntonces int64
			conCompras           bool
		)
		if err := filas.Scan(&d.ProductoID, &d.Nombre, &marca, &ref, &tipo, &d.CategoriaID, &d.CategoriaNombre,
			&d.RubroNombre, &precio, &kg, &actualz, &costo, &costoEntonces, &conCompras); err != nil {
			return nil, fmt.Errorf("leer desactualizado: %w", err)
		}
		d.Marca, d.Referencia = textoNulo(marca), textoNulo(ref)
		d.Tipo = dominio.Tipo(tipo)
		d.PrecioVentaCentavos = enteroNulo[dinero.Centavos](precio)
		d.PrecioKgCentavos = enteroNulo[dinero.Centavos](kg)
		d.CostoVariacionPB = dominio.VariacionDeCosto(dinero.Centavos(costoEntonces), dinero.Centavos(costo), conCompras)
		if d.PrecioActualizadoEn, err = db.LeerFecha(actualz); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, filas.Err()
}

// ContarDesactualizados cuenta todos los desactualizados (sin paginar).
func (*Repositorio) ContarDesactualizados(ctx context.Context, q db.Ejecutor, desde time.Time) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, "SELECT count(*) "+condicionDesactualizados, db.Fecha(desde)).Scan(&n)
	return n, err
}

// idsJSON guarda los ids de impuesto como JSON; sin ids, NULL.
func idsJSON(ids []int64) any {
	if len(ids) == 0 {
		return nil
	}
	b, _ := json.Marshal(ids)
	return string(b)
}

// FijarCostoNeto guarda (o limpia, con nil) el costo sin impuestos y sus impuestos; no toca nada más.
func (*Repositorio) FijarCostoNeto(ctx context.Context, q db.Ejecutor, id int64, neto *dinero.Centavos, ids []int64, pct *dominio.PorcentajesCosto) error {
	if neto == nil || (len(ids) == 0 && pct == nil) {
		neto, ids, pct = nil, nil, nil
	}
	return unaFila(q.ExecContext(ctx, `UPDATE producto SET costo_neto_centavos = ?, costo_impuestos_ids = ?,
		costo_iva_pb = ?, costo_otros_pb = ? WHERE id = ?`,
		entero(neto), idsJSON(ids), ivaDe(pct), otrosDe(pct), id))
}

func ivaDe(p *dominio.PorcentajesCosto) any {
	if p == nil {
		return nil
	}
	return int64(p.IVAPB)
}

func otrosDe(p *dominio.PorcentajesCosto) any {
	if p == nil {
		return nil
	}
	return int64(p.OtrosPB)
}

// ListarImpuestosCompra devuelve los activos: primero los de IVA, después por id.
func (*Repositorio) ListarImpuestosCompra(ctx context.Context, q db.Ejecutor) ([]dominio.ImpuestoCompra, error) {
	filas, err := q.QueryContext(ctx, "SELECT id, nombre, pb, es_iva FROM impuesto_compra WHERE activo = 1 ORDER BY es_iva DESC, id")
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var out []dominio.ImpuestoCompra
	for filas.Next() {
		var i dominio.ImpuestoCompra
		var pb, iva int64
		if err := filas.Scan(&i.ID, &i.Nombre, &pb, &iva); err != nil {
			return nil, err
		}
		i.PB, i.EsIVA = dinero.PuntosBasicos(pb), iva == 1
		out = append(out, i)
	}
	return out, filas.Err()
}

// ListarIVAQuitados devuelve los renglones de IVA que no están en la lista.
func (*Repositorio) ListarIVAQuitados(ctx context.Context, q db.Ejecutor) ([]dominio.ImpuestoCompra, error) {
	filas, err := q.QueryContext(ctx, "SELECT id, nombre, pb FROM impuesto_compra WHERE activo = 0 AND es_iva = 1 ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar el IVA quitado: %w", err)
	}
	defer filas.Close()
	out := []dominio.ImpuestoCompra{}
	for filas.Next() {
		i := dominio.ImpuestoCompra{EsIVA: true}
		var pb int64
		if err := filas.Scan(&i.ID, &i.Nombre, &pb); err != nil {
			return nil, fmt.Errorf("leer el IVA quitado: %w", err)
		}
		i.PB = dinero.PuntosBasicos(pb)
		out = append(out, i)
	}
	return out, filas.Err()
}

// BajarIVA saca de la lista un renglón de IVA (nunca se borra).
func (*Repositorio) BajarIVA(ctx context.Context, tx db.Ejecutor, id int64) error {
	return unaFila(tx.ExecContext(ctx, "UPDATE impuesto_compra SET activo = 0 WHERE id = ? AND es_iva = 1 AND activo = 1", id))
}

// ReponerIVA vuelve a ofrecer el renglón de IVA de esa alícuota.
func (*Repositorio) ReponerIVA(ctx context.Context, tx db.Ejecutor, pb dinero.PuntosBasicos) error {
	return unaFila(tx.ExecContext(ctx, "UPDATE impuesto_compra SET activo = 1 WHERE pb = ? AND es_iva = 1 AND activo = 0", int64(pb)))
}

// InsertarImpuestoCompra crea un impuesto que no es de IVA.
func (*Repositorio) InsertarImpuestoCompra(ctx context.Context, q db.Ejecutor, nombre string, pb dinero.PuntosBasicos) (int64, error) {
	r, err := q.ExecContext(ctx, "INSERT INTO impuesto_compra (nombre, pb, es_iva, activo) VALUES (?, ?, 0, 1)", nombre, int64(pb))
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// ActualizarImpuestoCompra cambia nombre y porcentaje de un impuesto activo que no es de IVA.
func (*Repositorio) ActualizarImpuestoCompra(ctx context.Context, q db.Ejecutor, id int64, nombre string, pb dinero.PuntosBasicos) error {
	return unaFila(q.ExecContext(ctx, "UPDATE impuesto_compra SET nombre = ?, pb = ? WHERE id = ? AND es_iva = 0 AND activo = 1", nombre, int64(pb), id))
}

// BajarImpuestoCompra da de baja (activo = 0) un impuesto que no es de IVA.
func (*Repositorio) BajarImpuestoCompra(ctx context.Context, q db.Ejecutor, id int64) error {
	return unaFila(q.ExecContext(ctx, "UPDATE impuesto_compra SET activo = 0 WHERE id = ? AND es_iva = 0", id))
}
