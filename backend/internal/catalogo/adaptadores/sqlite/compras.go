package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// columnasCompra incluye el pago de la compra (RF-65, RF-43), que se deduce del dato guardado y del pago
// de la agenda ligado: PAGADA si se dijo «ya la pagué» o el pago ligado se marcó PAGADO; PENDIENTE (con su
// vence) mientras el pago ligado sigue pendiente; sin dato si no hay o si el pago ligado se anuló.
const columnasCompra = `id, proveedor_id, usuario_id, fecha, numero_comprobante,
	total_centavos, origen, archivo_path, pedido_id,
	(SELECT v.pedido_id FROM compra_pedido_vigente v WHERE v.compra_id = compra.id), created_at,
	CASE compra.pago_estado WHEN 'PAGADA' THEN 'PAGADA' WHEN 'PENDIENTE' THEN
		(SELECT CASE p.estado WHEN 'PENDIENTE' THEN 'PENDIENTE' WHEN 'PAGADO' THEN 'PAGADA' END
		 FROM pago_pendiente_proveedor p WHERE p.compra_id = compra.id
		 AND NOT EXISTS (SELECT 1 FROM pago_pendiente_proveedor r WHERE r.reabre_pago_id = p.id)) END,
	CASE WHEN compra.pago_estado = 'PENDIENTE' THEN
		(SELECT p.vence FROM pago_pendiente_proveedor p WHERE p.compra_id = compra.id AND p.estado = 'PENDIENTE') END,
	EXISTS (SELECT 1 FROM compra_anulacion ca WHERE ca.compra_id = compra.id),
	compra.iva_centavos, compra.percepciones_centavos, compra.descuento_centavos,
	(SELECT u.nombre FROM usuario u WHERE u.id = compra.usuario_id),
	(SELECT u.nombre FROM compra_anulacion ca JOIN usuario u ON u.id = ca.usuario_id WHERE ca.compra_id = compra.id),
	(SELECT ca.created_at FROM compra_anulacion ca WHERE ca.compra_id = compra.id)`

func leerCompra(f escaneable) (dominio.Compra, error) {
	var (
		c       dominio.Compra
		numero  sql.NullString
		archivo sql.NullString
		elegido sql.NullInt64
		pedido  sql.NullInt64
		creado  string
		pago    sql.NullString
		vence   sql.NullString
		iva     sql.NullInt64
		desc    sql.NullInt64
		percep  sql.NullInt64
		por, en sql.NullString
	)
	if err := f.Scan(&c.ID, &c.ProveedorID, &c.UsuarioID, &c.Fecha, &numero,
		&c.TotalCentavos, &c.Origen, &archivo, &elegido, &pedido, &creado, &pago, &vence, &c.Anulada, &iva, &percep, &desc, &c.UsuarioNombre, &por, &en); err != nil {
		return c, err
	}
	c.DescuentoCentavos = enteroNulo[dinero.Centavos](desc)
	c.IVACentavos, c.PercepcionesCentavos = enteroNulo[dinero.Centavos](iva), enteroNulo[dinero.Centavos](percep)
	c.AnuladaPor = por.String
	if en.Valid {
		t, err := db.LeerFecha(en.String)
		if err != nil {
			return c, err
		}
		c.AnuladaEn = &t
	}
	c.NumeroComprobante = textoNulo(numero)
	c.ArchivoPath = textoNulo(archivo)
	c.PedidoOriginalID, c.PedidoID = enteroNulo[int64](elegido), enteroNulo[int64](pedido)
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
		unidades_por_pack, costo_unitario_centavos, costo_neto_unitario_centavos FROM compra_item WHERE compra_id = ? ORDER BY id`, compraID)
	if err != nil {
		return nil, fmt.Errorf("listar ítems de compra: %w", err)
	}
	defer filas.Close()
	var items []dominio.ItemCompra
	for filas.Next() {
		var it dominio.ItemCompra
		var neto sql.NullInt64
		if err := filas.Scan(&it.ProductoID, &it.Descripcion, &it.Cantidad,
			&it.UnidadesPorPack, &it.CostoUnitario, &neto); err != nil {
			return nil, fmt.Errorf("leer ítem de compra: %w", err)
		}
		it.CostoNetoUnitario = enteroNulo[dinero.Centavos](neto)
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

// LeerCompraPorArchivo busca la compra de una foto de boleta (archivo_path): la vigente y, si no hay, la anulada.
func (r *Repositorio) LeerCompraPorArchivo(ctx context.Context, q db.Ejecutor, archivoPath string) (dominio.Compra, bool, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM compra WHERE archivo_path = ?
		ORDER BY EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = compra.id), id DESC LIMIT 1`, archivoPath).Scan(&id)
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
		total_centavos, origen, archivo_path, pedido_id, clave_solicitud, created_at, pago_estado,
		iva_centavos, percepciones_centavos, descuento_centavos) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ProveedorID, c.UsuarioID, c.Fecha, texto(c.NumeroComprobante), c.TotalCentavos, c.Origen,
		texto(c.ArchivoPath), entero(c.PedidoID), clave, f, estadoPagoCompra(c.Pago),
		entero(c.IVACentavos), entero(c.PercepcionesCentavos), entero(c.DescuentoCentavos))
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
			cantidad_milesimas, unidades_por_pack, costo_unitario_centavos, costo_neto_unitario_centavos, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			id, it.ProductoID, it.Descripcion, it.Cantidad, it.UnidadesPorPack, it.CostoUnitario, entero(it.CostoNetoUnitario), f); err != nil {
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
