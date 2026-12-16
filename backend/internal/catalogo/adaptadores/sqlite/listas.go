package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// Listas de precios de corredores (T-PC6-01, RF-17; migración 0048). Solo agregado.

const columnasCargaLista = `c.id, c.lista_token, c.proveedor_id, p.nombre, c.usuario_id, c.dispositivo_id,
	c.vigencia_desde, c.items_guardados, c.created_at`

func leerCargaLista(r interface{ Scan(...any) error }) (dominio.CargaLista, error) {
	var (
		c      dominio.CargaLista
		creada string
	)
	if err := r.Scan(&c.ID, &c.ListaToken, &c.ProveedorID, &c.ProveedorNombre, &c.UsuarioID, &c.DispositivoID,
		&c.VigenciaDesde, &c.ItemsGuardados, &creada); err != nil {
		return c, err
	}
	t, err := db.LeerFecha(creada)
	if err != nil {
		return c, fmt.Errorf("fecha de la carga de lista: %w", err)
	}
	c.CreatedAt = t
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
		proveedor_id, usuario_id, dispositivo_id, vigencia_desde, items_guardados, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ListaToken, clave, hash, c.ProveedorID, c.UsuarioID, c.DispositivoID, c.VigenciaDesde, c.ItemsGuardados, f)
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

// ListarUltimasCotizaciones usa el índice (producto_id, proveedor_id, vigencia_desde DESC, id DESC)
// para quedarse con la última cotización de cada (producto, proveedor).
func (*Repositorio) ListarUltimasCotizaciones(ctx context.Context, q db.Ejecutor, f servicio.FiltroComparacion) ([]servicio.FilaCotizacion, error) {
	consulta := `
SELECT pr.id, pr.nombre, pr.tipo, pr.costo_centavos, pr.costo_real,
       i.id, i.proveedor_id, pv.nombre, i.codigo_proveedor, i.descripcion, i.unidades_por_pack,
       i.precio_costo_centavos, i.vigencia_desde, i.confianza_pb
FROM lista_proveedor_item i
JOIN producto pr ON pr.id = i.producto_id AND pr.activo = 1
JOIN proveedor pv ON pv.id = i.proveedor_id AND pv.activo = 1
WHERE i.id = (SELECT i2.id FROM lista_proveedor_item i2
              WHERE i2.producto_id = i.producto_id AND i2.proveedor_id = i.proveedor_id
              ORDER BY i2.vigencia_desde DESC, i2.id DESC LIMIT 1)`
	var args []any
	if f.ProductoID > 0 {
		consulta += " AND i.producto_id = ?"
		args = append(args, f.ProductoID)
	}
	if f.Texto != "" {
		consulta += ` AND pr.nombre LIKE ? ESCAPE '\'`
		args = append(args, "%"+escaparLike(f.Texto)+"%")
	}
	consulta += " ORDER BY pr.nombre COLLATE NOCASE, pr.id, i.id"
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar últimas cotizaciones: %w", err)
	}
	defer filas.Close()
	var out []servicio.FilaCotizacion
	for filas.Next() {
		var (
			x    servicio.FilaCotizacion
			real int
		)
		if err := filas.Scan(&x.ProductoID, &x.ProductoNombre, &x.ProductoTipo, &x.CostoActualCentavos, &real,
			&x.ID, &x.ProveedorID, &x.ProveedorNombre, &x.CodigoProveedor, &x.Descripcion, &x.UnidadesPorPack,
			&x.PrecioCostoCentavos, &x.VigenciaDesde, &x.ConfianzaPB); err != nil {
			return nil, err
		}
		x.CostoActualReal = real == 1
		out = append(out, x)
	}
	return out, filas.Err()
}
