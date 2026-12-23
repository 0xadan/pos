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

// columnasCompra incluye el pago de la compra (RF-65, RF-43), que se deduce del dato guardado y del pago
// de la agenda ligado: PAGADA si se dijo «ya la pagué» o el pago ligado se marcó PAGADO; PENDIENTE (con su
// vence) mientras el pago ligado sigue pendiente; sin dato si no hay o si el pago ligado se anuló.
const columnasCompra = `id, proveedor_id, usuario_id, fecha, numero_comprobante,
	total_centavos, origen, archivo_path, pedido_id, created_at,
	CASE compra.pago_estado WHEN 'PAGADA' THEN 'PAGADA' WHEN 'PENDIENTE' THEN
		(SELECT CASE p.estado WHEN 'PENDIENTE' THEN 'PENDIENTE' WHEN 'PAGADO' THEN 'PAGADA' END
		 FROM pago_pendiente_proveedor p WHERE p.compra_id = compra.id
		 AND NOT EXISTS (SELECT 1 FROM pago_pendiente_proveedor r WHERE r.reabre_pago_id = p.id)) END,
	CASE WHEN compra.pago_estado = 'PENDIENTE' THEN
		(SELECT p.vence FROM pago_pendiente_proveedor p WHERE p.compra_id = compra.id AND p.estado = 'PENDIENTE') END,
	EXISTS (SELECT 1 FROM compra_anulacion ca WHERE ca.compra_id = compra.id)`

func leerCompra(f escaneable) (dominio.Compra, error) {
	var (
		c       dominio.Compra
		numero  sql.NullString
		archivo sql.NullString
		pedido  sql.NullInt64
		creado  string
		pago    sql.NullString
		vence   sql.NullString
	)
	if err := f.Scan(&c.ID, &c.ProveedorID, &c.UsuarioID, &c.Fecha, &numero,
		&c.TotalCentavos, &c.Origen, &archivo, &pedido, &creado, &pago, &vence, &c.Anulada); err != nil {
		return c, err
	}
	c.NumeroComprobante = textoNulo(numero)
	c.ArchivoPath = textoNulo(archivo)
	c.PedidoID = enteroNulo[int64](pedido)
	if pago.Valid {
		c.Pago = &dominio.PagoCompra{Estado: pago.String, Vence: textoNulo(vence)}
	}
	var err error
	c.CreatedAt, err = db.LeerFecha(creado)
	return c, err
}

// itemsDeCompra devuelve los ítems en el orden en que se cargaron.
func itemsDeCompra(ctx context.Context, q db.Ejecutor, compraID int64) ([]dominio.ItemCompra, error) {
	filas, err := q.QueryContext(ctx, `SELECT producto_id, descripcion, cantidad_milesimas,
		unidades_por_pack, costo_unitario_centavos FROM compra_item WHERE compra_id = ? ORDER BY id`, compraID)
	if err != nil {
		return nil, fmt.Errorf("listar ítems de compra: %w", err)
	}
	defer filas.Close()
	var items []dominio.ItemCompra
	for filas.Next() {
		var it dominio.ItemCompra
		if err := filas.Scan(&it.ProductoID, &it.Descripcion, &it.Cantidad,
			&it.UnidadesPorPack, &it.CostoUnitario); err != nil {
			return nil, fmt.Errorf("leer ítem de compra: %w", err)
		}
		items = append(items, it)
	}
	return items, filas.Err()
}

// LeerCompra devuelve una compra por id, con sus ítems.
func (*Repositorio) LeerCompra(ctx context.Context, q db.Ejecutor, id int64) (dominio.Compra, error) {
	c, err := leerCompra(q.QueryRowContext(ctx, "SELECT "+columnasCompra+" FROM compra WHERE id = ?", id))
	if err != nil {
		return c, noExiste(err)
	}
	c.Items, err = itemsDeCompra(ctx, q, id)
	return c, err
}

// LeerCompraPorClave busca la compra de una clave de solicitud.
func (r *Repositorio) LeerCompraPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.Compra, bool, error) {
	var id int64
	err := q.QueryRowContext(ctx, "SELECT id FROM compra WHERE clave_solicitud = ?", clave).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.Compra{}, false, nil
	}
	if err != nil {
		return dominio.Compra{}, false, fmt.Errorf("buscar compra por clave: %w", err)
	}
	c, err := r.LeerCompra(ctx, q, id)
	return c, err == nil, err
}

// LeerCompraPorArchivo busca la compra de una foto de boleta (archivo_path).
func (r *Repositorio) LeerCompraPorArchivo(ctx context.Context, q db.Ejecutor, archivoPath string) (dominio.Compra, bool, error) {
	var id int64
	err := q.QueryRowContext(ctx, "SELECT id FROM compra WHERE archivo_path = ?", archivoPath).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.Compra{}, false, nil
	}
	if err != nil {
		return dominio.Compra{}, false, fmt.Errorf("buscar compra por archivo: %w", err)
	}
	c, err := r.LeerCompra(ctx, q, id)
	return c, err == nil, err
}

// ListarCompras lista sin ítems, por fecha e id descendentes.
func (*Repositorio) ListarCompras(ctx context.Context, q db.Ejecutor, f servicio.FiltroCompras) ([]dominio.Compra, error) {
	consulta := "SELECT " + columnasCompra + " FROM compra WHERE 1 = 1"
	var args []any
	if f.Desde != "" {
		consulta += " AND fecha >= ?"
		args = append(args, f.Desde)
	}
	if f.Hasta != "" {
		consulta += " AND fecha <= ?"
		args = append(args, f.Hasta)
	}
	if f.ProveedorID != 0 {
		consulta += " AND proveedor_id = ?"
		args = append(args, f.ProveedorID)
	}
	filas, err := q.QueryContext(ctx, consulta+" ORDER BY fecha DESC, id DESC", args...)
	if err != nil {
		return nil, fmt.Errorf("listar compras: %w", err)
	}
	defer filas.Close()
	cs := []dominio.Compra{}
	for filas.Next() {
		c, err := leerCompra(filas)
		if err != nil {
			return nil, fmt.Errorf("leer compra: %w", err)
		}
		cs = append(cs, c)
	}
	return cs, filas.Err()
}

// ExisteNumeroCompra dice si el proveedor ya tiene una compra con ese número.
func (*Repositorio) ExisteNumeroCompra(ctx context.Context, q db.Ejecutor, proveedorID int64, numero string) (bool, error) {
	var existe bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM compra c
		WHERE c.proveedor_id = ? AND c.numero_comprobante = ?`+sinAnular+`)`, proveedorID, numero).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("buscar número de compra: %w", err)
	}
	return existe, nil
}

// InsertarCompra guarda la compra y sus ítems.
func (*Repositorio) InsertarCompra(ctx context.Context, q db.Ejecutor, c dominio.Compra, clave string) (int64, error) {
	f := db.Fecha(c.CreatedAt)
	r, err := q.ExecContext(ctx, `INSERT INTO compra (proveedor_id, usuario_id, fecha, numero_comprobante,
		total_centavos, origen, archivo_path, pedido_id, clave_solicitud, created_at, pago_estado) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ProveedorID, c.UsuarioID, c.Fecha, texto(c.NumeroComprobante), c.TotalCentavos, c.Origen,
		texto(c.ArchivoPath), entero(c.PedidoID), clave, f, estadoPagoCompra(c.Pago))
	if err != nil {
		if e := traducirUnico(err); errors.Is(e, dominio.ErrBoletaYaCargada) {
			return 0, e
		}
		return 0, fmt.Errorf("insertar compra: %w", err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, err
	}
	for _, it := range c.Items {
		if _, err := q.ExecContext(ctx, `INSERT INTO compra_item (compra_id, producto_id, descripcion,
			cantidad_milesimas, unidades_por_pack, costo_unitario_centavos, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			id, it.ProductoID, it.Descripcion, it.Cantidad, it.UnidadesPorPack, it.CostoUnitario, f); err != nil {
			return 0, fmt.Errorf("insertar ítem de compra: %w", err)
		}
	}
	return id, nil
}

// estadoPagoCompra es lo que se guarda en compra.pago_estado (NULL sin dato).
func estadoPagoCompra(p *dominio.PagoCompra) any {
	if p == nil {
		return nil
	}
	return p.Estado
}
