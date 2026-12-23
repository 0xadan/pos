package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const columnasProveedor = `id, nombre, cuit, telefono, contacto, dias_visita, notas, activo,
	created_at, updated_at, deleted_at, costo_sin_impuestos, iva_pb, otros_impuestos_pb, pedido_minimo_centavos, rubro`

func leerProveedor(f escaneable) (dominio.Proveedor, error) {
	var (
		p                                     dominio.Proveedor
		cuit, tel, contacto, dias, notas, baj sql.NullString
		activo                                int64
		creado, modi                          string
		sinImp, iva, otros                    int64
		minimo                                sql.NullInt64
		rubro                                 sql.NullString
	)
	if err := f.Scan(&p.ID, &p.Nombre, &cuit, &tel, &contacto, &dias, &notas, &activo,
		&creado, &modi, &baj, &sinImp, &iva, &otros, &minimo, &rubro); err != nil {
		return p, err
	}
	p.CUIT = textoNulo(cuit)
	p.Telefono = textoNulo(tel)
	p.Contacto = textoNulo(contacto)
	p.DiasVisita = textoNulo(dias)
	p.Notas = textoNulo(notas)
	p.Rubro = textoNulo(rubro)
	p.Activo = activo == 1
	p.Impuestos = &dominio.PreferenciaImpuestos{CostoSinImpuestos: sinImp == 1,
		IVAPB: dinero.PuntosBasicos(iva), OtrosPB: dinero.PuntosBasicos(otros)}
	p.PedidoMinimo = enteroNulo[dinero.Centavos](minimo)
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
	pref := dominio.PreferenciaPorDefecto()
	if d.Impuestos != nil {
		pref = *d.Impuestos
	}
	r, err := q.ExecContext(ctx, `INSERT INTO proveedor (nombre, cuit, telefono, contacto, dias_visita,
		notas, activo, created_at, updated_at, costo_sin_impuestos, iva_pb, otros_impuestos_pb, pedido_minimo_centavos, rubro)
		VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, ?)`,
		d.Nombre, texto(d.CUIT), texto(d.Telefono), texto(d.Contacto), texto(d.DiasVisita), texto(d.Notas), f, f,
		bit(pref.CostoSinImpuestos), int64(pref.IVAPB), int64(pref.OtrosPB), entero(d.PedidoMinimo), texto(d.Rubro))
	if err != nil {
		return 0, traducirUnico(err)
	}
	return r.LastInsertId()
}

// ActualizarProveedor reemplaza los datos (no toca activo, deleted_at ni created_at).
// La preferencia de impuestos se escribe solo si viene (nil la conserva).
func (*Repositorio) ActualizarProveedor(ctx context.Context, q db.Ejecutor, id int64, d dominio.DatosProveedor, ahora time.Time) error {
	consulta := `UPDATE proveedor SET nombre = ?, cuit = ?, telefono = ?, contacto = ?, dias_visita = ?, notas = ?, updated_at = ?`
	args := []any{d.Nombre, texto(d.CUIT), texto(d.Telefono), texto(d.Contacto), texto(d.DiasVisita), texto(d.Notas), db.Fecha(ahora)}
	if d.Impuestos != nil {
		consulta += ", costo_sin_impuestos = ?, iva_pb = ?, otros_impuestos_pb = ?"
		args = append(args, bit(d.Impuestos.CostoSinImpuestos), int64(d.Impuestos.IVAPB), int64(d.Impuestos.OtrosPB))
	}
	if d.TocaPedidoMinimo {
		consulta += ", pedido_minimo_centavos = ?"
		args = append(args, entero(d.PedidoMinimo))
	}
	if d.TocaRubro {
		consulta += ", rubro = ?"
		args = append(args, texto(d.Rubro))
	}
	return unaFila(q.ExecContext(ctx, consulta+" WHERE id = ?", append(args, id)...))
}

// FijarBajaProveedor da de baja (baja no nil) o reactiva (nil).
func (*Repositorio) FijarBajaProveedor(ctx context.Context, q db.Ejecutor, id int64, baja *time.Time, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE proveedor SET activo = ?, deleted_at = ?, updated_at = ? WHERE id = ?",
		bit(baja == nil), fechaNula(baja), db.Fecha(ahora), id))
}

// ActualizarImpuestosProveedor guarda la preferencia de impuestos (RF-92).
func (*Repositorio) ActualizarImpuestosProveedor(ctx context.Context, q db.Ejecutor, id int64, p dominio.PreferenciaImpuestos, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, `UPDATE proveedor SET costo_sin_impuestos = ?, iva_pb = ?,
		otros_impuestos_pb = ?, updated_at = ? WHERE id = ?`,
		bit(p.CostoSinImpuestos), int64(p.IVAPB), int64(p.OtrosPB), db.Fecha(ahora), id))
}

// ActualizarPedidoMinimoProveedor guarda (o borra, con nil) el pedido mínimo del proveedor (RF-66).
func (*Repositorio) ActualizarPedidoMinimoProveedor(ctx context.Context, q db.Ejecutor, id int64, minimo *dinero.Centavos, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE proveedor SET pedido_minimo_centavos = ?, updated_at = ? WHERE id = ?",
		entero(minimo), db.Fecha(ahora), id))
}

// ListarProductosComprados devuelve los productos activos con compras a ese proveedor, con sus compras de la
// más vieja a la más nueva, y lo vendido en [desde, hasta) (misma cuenta que la reposición, RF-18).
func (*Repositorio) ListarProductosComprados(ctx context.Context, q db.Ejecutor, proveedorID int64, desde, hasta time.Time) ([]servicio.ProductoComprado, error) {
	filas, err := q.QueryContext(ctx, `SELECT ci.producto_id, p.nombre, p.tipo, p.controla_stock, cat.controla_stock AND p.stock_excluido = 0,
		p.stock_milesimas, c.fecha, ci.costo_unitario_centavos
		FROM compra_item ci
		JOIN compra c ON c.id = ci.compra_id
		JOIN producto p ON p.id = ci.producto_id
		JOIN categoria cat ON cat.id = p.categoria_id
		WHERE c.proveedor_id = ? AND p.activo = 1`+sinAnular+`
		ORDER BY ci.producto_id, c.fecha, ci.id`, proveedorID)
	if err != nil {
		return nil, fmt.Errorf("listar productos comprados: %w", err)
	}
	defer filas.Close()
	var out []servicio.ProductoComprado
	indice := map[int64]int{}
	for filas.Next() {
		var (
			id, pStock, cStock, saldo, costo int64
			nombre, tipo, fecha              string
		)
		if err := filas.Scan(&id, &nombre, &tipo, &pStock, &cStock, &saldo, &fecha, &costo); err != nil {
			return nil, fmt.Errorf("leer producto comprado: %w", err)
		}
		i, ok := indice[id]
		if !ok {
			i = len(out)
			indice[id] = i
			out = append(out, servicio.ProductoComprado{ProductoID: id, Nombre: nombre, Tipo: dominio.Tipo(tipo),
				ProductoControlaStock: pStock == 1, CategoriaControlaStock: cStock == 1, Saldo: dinero.Milesimas(saldo)})
		}
		out[i].Compras = append(out[i].Compras, dominio.CompraDeProducto{Fecha: fecha, CostoUnitario: dinero.Centavos(costo)})
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	filas.Close()
	ventas, err := q.QueryContext(ctx, `SELECT iv.producto_id,
		SUM((iv.cantidad_milesimas - iv.devuelto_milesimas) * iv.unidades_por_pack)
		FROM venta ve JOIN item_venta iv ON iv.venta_id = ve.id
		WHERE ve.estado IN ('Confirmada', 'DevueltaParcial') AND ve.fecha_hora >= ? AND ve.fecha_hora < ?
		  AND iv.producto_id IN (SELECT ci.producto_id FROM compra_item ci JOIN compra c ON c.id = ci.compra_id WHERE c.proveedor_id = ?)
		  AND iv.tipo IN ('PRODUCTO', 'PESABLE')
		GROUP BY iv.producto_id`, db.Fecha(desde), db.Fecha(hasta), proveedorID)
	if err != nil {
		return nil, fmt.Errorf("sumar ventas de productos comprados: %w", err)
	}
	defer ventas.Close()
	for ventas.Next() {
		var id, vendido int64
		if err := ventas.Scan(&id, &vendido); err != nil {
			return nil, fmt.Errorf("leer ventas de producto comprado: %w", err)
		}
		if i, ok := indice[id]; ok {
			out[i].Vendido = dinero.Milesimas(vendido)
		}
	}
	return out, ventas.Err()
}
