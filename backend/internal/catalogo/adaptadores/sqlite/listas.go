package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// Listas de precios de corredores (T-PC6-01, RF-17; migración 0049). Solo agregado.

const columnasCargaLista = `c.id, c.lista_token, c.proveedor_id, p.nombre, c.usuario_id, c.dispositivo_id,
	c.vigencia_desde, c.precios_con_iva, c.costo_visto, c.items_guardados, c.created_at`

func leerCargaLista(r interface{ Scan(...any) error }) (dominio.CargaLista, error) {
	var (
		c      dominio.CargaLista
		creada string
		conIVA sql.NullBool
	)
	if err := r.Scan(&c.ID, &c.ListaToken, &c.ProveedorID, &c.ProveedorNombre, &c.UsuarioID, &c.DispositivoID,
		&c.VigenciaDesde, &conIVA, &c.CostoVisto, &c.ItemsGuardados, &creada); err != nil {
		return c, err
	}
	t, err := db.LeerFecha(creada)
	if err != nil {
		return c, fmt.Errorf("fecha de la carga de lista: %w", err)
	}
	c.CreatedAt = t
	c.PreciosConIVA = boolNulo(conIVA)
	return c, nil
}

// LeerCargaLista trae la carga con sus ítems; dominio.ErrNoExiste si no está.
func (*Repositorio) LeerCargaLista(ctx context.Context, q db.Ejecutor, id int64) (dominio.CargaLista, error) {
	c, err := leerCargaLista(q.QueryRowContext(ctx, `SELECT `+columnasCargaLista+`
		FROM lista_proveedor_carga c JOIN proveedor p ON p.id = c.proveedor_id WHERE c.id = ?`, id))
	if err != nil {
		return c, noExiste(err)
	}
	filas, err := q.QueryContext(ctx, `SELECT i.id, i.producto_id, pr.nombre, pr.tipo, i.codigo_proveedor, i.descripcion,
		i.unidades_por_pack, i.precio_costo_centavos, i.vigencia_desde, i.confianza_pb
		FROM lista_proveedor_item i JOIN producto pr ON pr.id = i.producto_id
		WHERE i.carga_id = ? ORDER BY i.id`, id)
	if err != nil {
		return c, fmt.Errorf("leer ítems de la carga de lista: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var it dominio.ItemLista
		if err := filas.Scan(&it.ID, &it.ProductoID, &it.ProductoNombre, &it.ProductoTipo, &it.CodigoProveedor,
			&it.Descripcion, &it.UnidadesPorPack, &it.PrecioCostoCentavos, &it.VigenciaDesde, &it.ConfianzaPB); err != nil {
			return c, err
		}
		it.CostoUnitarioCentavos, err = dominio.CostoUnitarioLista(it.PrecioCostoCentavos, it.UnidadesPorPack)
		if err != nil {
			return c, fmt.Errorf("costo unitario del ítem %d: %w", it.ID, err)
		}
		c.Items = append(c.Items, it)
	}
	return c, filas.Err()
}

// LeerCargaListaPorClave busca la carga de una clave de solicitud.
func (r *Repositorio) LeerCargaListaPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.CargaLista, string, bool, error) {
	var (
		id   int64
		hash string
	)
	err := q.QueryRowContext(ctx, "SELECT id, hash_solicitud FROM lista_proveedor_carga WHERE clave_solicitud = ?", clave).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CargaLista{}, "", false, nil
	}
	if err != nil {
		return dominio.CargaLista{}, "", false, fmt.Errorf("buscar carga de lista por clave: %w", err)
	}
	c, err := r.LeerCargaLista(ctx, q, id)
	return c, hash, err == nil, err
}

// LeerCargaListaPorToken busca la carga de una lectura; ok es false si esa lista no se guardó.
func (r *Repositorio) LeerCargaListaPorToken(ctx context.Context, q db.Ejecutor, token string) (dominio.CargaLista, bool, error) {
	var id int64
	err := q.QueryRowContext(ctx, "SELECT id FROM lista_proveedor_carga WHERE lista_token = ?", token).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CargaLista{}, false, nil
	}
	if err != nil {
		return dominio.CargaLista{}, false, fmt.Errorf("buscar carga de lista por token: %w", err)
	}
	c, err := r.LeerCargaLista(ctx, q, id)
	return c, err == nil, err
}

// ExisteCargaListaPorToken dice si la lectura ya se guardó.
func (*Repositorio) ExisteCargaListaPorToken(ctx context.Context, q db.Ejecutor, token string) (bool, error) {
	var n int
	if err := q.QueryRowContext(ctx, "SELECT count(*) FROM lista_proveedor_carga WHERE lista_token = ?", token).Scan(&n); err != nil {
		return false, fmt.Errorf("buscar carga de lista por token: %w", err)
	}
	return n > 0, nil
}

// InsertarCargaLista guarda la cabecera y los ítems (la transacción es de quien llama).
func (*Repositorio) InsertarCargaLista(ctx context.Context, q db.Ejecutor, c dominio.CargaLista, clave, hash string) (int64, error) {
	f := db.Fecha(c.CreatedAt)
	r, err := q.ExecContext(ctx, `INSERT INTO lista_proveedor_carga (lista_token, clave_solicitud, hash_solicitud,
		proveedor_id, usuario_id, dispositivo_id, vigencia_desde, items_guardados, created_at, precios_con_iva, costo_visto)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ListaToken, clave, hash, c.ProveedorID, c.UsuarioID, c.DispositivoID, c.VigenciaDesde, c.ItemsGuardados, f, c.PreciosConIVA, c.CostoVisto)
	if err != nil {
		return 0, fmt.Errorf("insertar carga de lista: %w", err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, err
	}
	for _, it := range c.Items {
		if _, err := q.ExecContext(ctx, `INSERT INTO lista_proveedor_item (carga_id, proveedor_id, producto_id,
			codigo_proveedor, descripcion, unidades_por_pack, precio_costo_centavos, vigencia_desde, confianza_pb, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, c.ProveedorID, it.ProductoID, it.CodigoProveedor, it.Descripcion, it.UnidadesPorPack,
			it.PrecioCostoCentavos, c.VigenciaDesde, it.ConfianzaPB, f); err != nil {
			return 0, fmt.Errorf("insertar ítem de lista: %w", err)
		}
	}
	return id, nil
}

// ListarUltimasCotizaciones trae, para hasta limiteProductos productos (por nombre e id), la última
// cotización de cada proveedor activo. Primero elige los productos (con alguna cotización, buscada por el
// prefijo del índice) y después, por cada (producto, proveedor), una sola fila por el índice
// (producto_id, proveedor_id, vigencia_desde DESC, id DESC): nunca recorre la tabla entera.
func (*Repositorio) ListarUltimasCotizaciones(ctx context.Context, q db.Ejecutor, f servicio.FiltroComparacion, limiteProductos int) ([]servicio.FilaCotizacion, error) {
	consulta, args := consultaUltimasCotizaciones(f, limiteProductos)
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar últimas cotizaciones: %w", err)
	}
	defer filas.Close()
	var out []servicio.FilaCotizacion
	for filas.Next() {
		var (
			x      servicio.FilaCotizacion
			real   int
			conIVA sql.NullBool
		)
		if err := filas.Scan(&x.ProductoID, &x.ProductoNombre, &x.ProductoTipo, &x.CostoActualCentavos, &real,
			&x.ID, &x.ProveedorID, &x.ProveedorNombre, &x.CodigoProveedor, &x.Descripcion, &x.UnidadesPorPack,
			&x.PrecioCostoCentavos, &x.VigenciaDesde, &x.ConfianzaPB,
			&conIVA, &x.CostoVisto, &x.Impuestos.CostoSinImpuestos, &x.Impuestos.IVAPB, &x.Impuestos.OtrosPB); err != nil {
			return nil, err
		}
		x.CostoActualReal = real == 1
		x.PreciosConIVA = boolNulo(conIVA)
		out = append(out, x)
	}
	return out, filas.Err()
}

func consultaUltimasCotizaciones(f servicio.FiltroComparacion, limiteProductos int) (string, []any) {
	var (
		cond []string
		args []any
	)
	ids := slices.Clone(f.ProductoIDs)
	if f.ProductoID > 0 {
		ids = append(ids, f.ProductoID)
	}
	if len(ids) > 0 {
		cond = append(cond, "AND p.id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+")")
		for _, id := range ids {
			args = append(args, id)
		}
	}
	if f.Texto != "" {
		cond = append(cond, `AND p.nombre LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escaparLike(f.Texto)+"%")
	}
	args = append(args, limiteProductos)
	return `
WITH sel AS (
  SELECT p.id, p.nombre, p.tipo, p.costo_centavos, p.costo_real FROM producto p
  WHERE p.activo = 1 ` + strings.Join(cond, " ") + `
    AND EXISTS (SELECT 1 FROM lista_proveedor_item x JOIN proveedor v ON v.id = x.proveedor_id AND v.activo = 1
                WHERE x.producto_id = p.id)
  ORDER BY p.nombre COLLATE NOCASE, p.id LIMIT ?)
SELECT s.id, s.nombre, s.tipo, s.costo_centavos, s.costo_real,
       i.id, i.proveedor_id, pv.nombre, i.codigo_proveedor, i.descripcion, i.unidades_por_pack,
       i.precio_costo_centavos, i.vigencia_desde, i.confianza_pb,
       ca.precios_con_iva, ca.costo_visto, pv.costo_sin_impuestos, pv.iva_pb, pv.otros_impuestos_pb
FROM sel s
JOIN proveedor pv ON pv.activo = 1
JOIN lista_proveedor_item i ON i.id = (SELECT i2.id FROM lista_proveedor_item i2
                                       WHERE i2.producto_id = s.id AND i2.proveedor_id = pv.id
                                       ORDER BY i2.vigencia_desde DESC, i2.id DESC LIMIT 1)
JOIN lista_proveedor_carga ca ON ca.id = i.carga_id
ORDER BY s.nombre COLLATE NOCASE, s.id, i.id`, args
}

func boolNulo(v sql.NullBool) *bool {
	if !v.Valid {
		return nil
	}
	return &v.Bool
}

// ListarUltimasCargasLista trae la última lista de cada proveedor activo, sin sus ítems. Un costo visto no es una lista.
func (*Repositorio) ListarUltimasCargasLista(ctx context.Context, q db.Ejecutor) ([]dominio.CargaLista, error) {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasCargaLista+`
		FROM lista_proveedor_carga c JOIN proveedor p ON p.id = c.proveedor_id AND p.activo = 1
		WHERE c.id = (SELECT c2.id FROM lista_proveedor_carga c2 WHERE c2.proveedor_id = c.proveedor_id AND c2.costo_visto = 0
			ORDER BY c2.vigencia_desde DESC, c2.id DESC LIMIT 1)
		ORDER BY c.vigencia_desde DESC, c.id DESC`)
	if err != nil {
		return nil, fmt.Errorf("listar cargas de listas: %w", err)
	}
	defer filas.Close()
	var out []dominio.CargaLista
	for filas.Next() {
		c, err := leerCargaLista(filas)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, filas.Err()
}
