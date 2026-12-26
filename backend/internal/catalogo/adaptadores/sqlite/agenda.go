package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// Agenda de proveedores (T-PC6-03, RF-90, RF-43): pedido contra recibido y pagos pendientes.

// LeerEstadoPedido devuelve el proveedor y el estado de un pedido.
func (*Repositorio) LeerEstadoPedido(ctx context.Context, q db.Ejecutor, id int64) (int64, dominio.EstadoPedido, error) {
	var (
		prov   int64
		estado string
	)
	if err := q.QueryRowContext(ctx, "SELECT proveedor_id, estado FROM pedido_proveedor WHERE id = ?", id).Scan(&prov, &estado); err != nil {
		return 0, "", noExiste(err)
	}
	return prov, dominio.EstadoPedido(estado), nil
}

// delPedido filtra las compras que hoy corresponden a un pedido (nunca compra.pedido_id: es el elegido al cargarla);
// la tabla compra va con el alias c.
const delPedido = "c.id IN (SELECT v.compra_id FROM compra_pedido_vigente v WHERE v.pedido_id = ?)"

// ContarComprasDePedido cuenta las compras vinculadas al pedido.
func (*Repositorio) ContarComprasDePedido(ctx context.Context, q db.Ejecutor, id int64) (int64, error) {
	var n int64
	if err := q.QueryRowContext(ctx, "SELECT count(*) FROM compra c WHERE "+delPedido+sinAnular, id).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar compras del pedido: %w", err)
	}
	return n, nil
}

// CerrarPedido pasa un ENVIADO a RECIBIDO o ANULADO con la fecha de cierre.
func (*Repositorio) CerrarPedido(ctx context.Context, q db.Ejecutor, id int64, destino dominio.EstadoPedido, ahora time.Time) (bool, error) {
	r, err := q.ExecContext(ctx, `UPDATE pedido_proveedor SET estado = ?, cerrado_en = ?, updated_at = ?
		WHERE id = ? AND estado = 'ENVIADO'`, string(destino), db.Fecha(ahora), db.Fecha(ahora), id)
	if err != nil {
		return false, fmt.Errorf("cerrar pedido: %w", err)
	}
	n, _ := r.RowsAffected()
	return n == 1, nil
}

// ReabrirPedido vuelve un RECIBIDO a ENVIADO.
func (*Repositorio) ReabrirPedido(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `UPDATE pedido_proveedor SET estado = 'ENVIADO', cerrado_en = NULL, updated_at = ?
		WHERE id = ? AND estado = 'RECIBIDO'`, db.Fecha(ahora), id); err != nil {
		return fmt.Errorf("reabrir pedido: %w", err)
	}
	return nil
}

// InsertarCambioPedidoCompra anota a qué pedido pasa la compra.
func (*Repositorio) InsertarCambioPedidoCompra(ctx context.Context, q db.Ejecutor, compraID int64, pedidoID *int64, usuarioID int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, "INSERT INTO compra_pedido_cambio (compra_id, pedido_id, usuario_id, created_at) VALUES (?, ?, ?, ?)",
		compraID, entero(pedidoID), usuarioID, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("cambiar el pedido de la compra: %w", err)
	}
	return nil
}

// ComprasDePedido lista las compras vinculadas al pedido, sin ítems.
func (*Repositorio) ComprasDePedido(ctx context.Context, q db.Ejecutor, id int64) ([]dominio.Compra, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasCompra+" FROM compra WHERE id IN (SELECT c.id FROM compra c WHERE "+delPedido+sinAnular+") ORDER BY id", id)
	if err != nil {
		return nil, fmt.Errorf("listar compras del pedido: %w", err)
	}
	defer filas.Close()
	cs := []dominio.Compra{}
	for filas.Next() {
		c, err := leerCompra(filas)
		if err != nil {
			return nil, fmt.Errorf("leer compra del pedido: %w", err)
		}
		cs = append(cs, c)
	}
	return cs, filas.Err()
}

// RecibidoDePedido devuelve los ítems de las compras vinculadas, en el orden en que se cargaron.
func (*Repositorio) RecibidoDePedido(ctx context.Context, q db.Ejecutor, id int64) ([]dominio.CantidadProducto, error) {
	filas, err := q.QueryContext(ctx, `SELECT ci.producto_id, ci.descripcion, ci.cantidad_milesimas
		FROM compra_item ci JOIN compra c ON c.id = ci.compra_id WHERE `+delPedido+sinAnular+` ORDER BY ci.id`, id)
	if err != nil {
		return nil, fmt.Errorf("listar lo recibido del pedido: %w", err)
	}
	defer filas.Close()
	var out []dominio.CantidadProducto
	for filas.Next() {
		var x dominio.CantidadProducto
		if err := filas.Scan(&x.ProductoID, &x.Descripcion, &x.Milesimas); err != nil {
			return nil, fmt.Errorf("leer lo recibido del pedido: %w", err)
		}
		out = append(out, x)
	}
	return out, filas.Err()
}

const columnasPago = `p.id, p.proveedor_id, pr.nombre, p.concepto, p.monto_centavos, p.vence, p.estado, p.clave_solicitud,
	p.usuario_id, u.nombre, p.cerrado_por_usuario_id, p.cerrado_en, p.created_at, p.repite_dia,
	p.compra_id, p.reabre_pago_id, (SELECT r.id FROM pago_pendiente_proveedor r WHERE r.reabre_pago_id = p.id),
	(SELECT c.nombre FROM usuario c WHERE c.id = p.cerrado_por_usuario_id)`

// pagoVigente deja afuera los pagos que se volvieron a pendiente (T-NUE-08).
const pagoVigente = " AND NOT EXISTS (SELECT 1 FROM pago_pendiente_proveedor r WHERE r.reabre_pago_id = p.id)"

const joinsPago = ` FROM pago_pendiente_proveedor p JOIN proveedor pr ON pr.id = p.proveedor_id JOIN usuario u ON u.id = p.usuario_id`

func leerPago(f escaneable) (servicio.PagoFila, error) {
	var (
		p        servicio.PagoFila
		nombre   sql.NullString
		cerrador sql.NullInt64
		cerrado  sql.NullString
		creado   string
		repite   sql.NullInt64

		compra, reabre, reabierto sql.NullInt64
	)
	if err := f.Scan(&p.ID, &p.ProveedorID, &p.ProveedorNombre, &p.Concepto, &p.Monto, &p.Vence, &p.Estado,
		&p.ClaveSolicitud, &p.UsuarioID, &p.UsuarioNombre, &cerrador, &cerrado, &creado, &repite, &compra, &reabre, &reabierto, &nombre); err != nil {
		return p, err
	}
	p.CerradoPorID, p.CerradoPorNombre = enteroNulo[int64](cerrador), nombre.String
	p.RepiteDia = int(repite.Int64)
	p.CompraID, p.ReabrePagoID, p.ReabiertoComoID = enteroNulo[int64](compra), enteroNulo[int64](reabre), enteroNulo[int64](reabierto)
	var err error
	if p.CerradoEn, err = leerFechaNula(cerrado); err != nil {
		return p, err
	}
	p.CreatedAt, err = db.LeerFecha(creado)
	return p, err
}

// InsertarPago guarda un pago PENDIENTE.
func (*Repositorio) InsertarPago(ctx context.Context, q db.Ejecutor, n servicio.NuevoPago) (int64, error) {
	r, err := q.ExecContext(ctx, `INSERT INTO pago_pendiente_proveedor (proveedor_id, usuario_id, concepto, monto_centavos,
		vence, estado, clave_solicitud, created_at, compra_id, repite_dia, origen_id, reabre_pago_id)
		VALUES (?, ?, ?, ?, ?, 'PENDIENTE', ?, ?, ?, NULLIF(?, 0), ?, ?)`,
		n.ProveedorID, n.UsuarioID, n.Concepto, n.Monto, n.Vence, n.Clave, db.Fecha(n.Ahora), entero(n.CompraID),
		n.RepiteDia, entero(n.OrigenID), entero(n.ReabrePagoID))
	if err != nil {
		return 0, fmt.Errorf("insertar pago pendiente: %w", err)
	}
	return r.LastInsertId()
}

// LeerPago devuelve un pago por id; dominio.ErrNoExiste si no está.
func (*Repositorio) LeerPago(ctx context.Context, q db.Ejecutor, id int64) (servicio.PagoFila, error) {
	p, err := leerPago(q.QueryRowContext(ctx, "SELECT "+columnasPago+joinsPago+" WHERE p.id = ?", id))
	if err != nil {
		return p, noExiste(err)
	}
	return p, nil
}

// LeerPagoPorClave busca el pago de una clave de solicitud.
func (*Repositorio) LeerPagoPorClave(ctx context.Context, q db.Ejecutor, clave string) (servicio.PagoFila, bool, error) {
	p, err := leerPago(q.QueryRowContext(ctx, "SELECT "+columnasPago+joinsPago+" WHERE p.clave_solicitud = ?", clave))
	if err == sql.ErrNoRows {
		return p, false, nil
	}
	if err != nil {
		return p, false, fmt.Errorf("buscar pago por clave: %w", err)
	}
	return p, true, nil
}

// ListarPagos lista por estado: PENDIENTE por vence e id; los finales por cierre, del más nuevo al más viejo.
func (*Repositorio) ListarPagos(ctx context.Context, q db.Ejecutor, f servicio.FiltroPagos) ([]servicio.PagoFila, error) {
	consulta := "SELECT " + columnasPago + joinsPago + " WHERE p.estado = ?" + pagoVigente
	args := []any{f.Estado}
	if f.ProveedorID != 0 {
		consulta += " AND p.proveedor_id = ?"
		args = append(args, f.ProveedorID)
	}
	if f.Estado == dominio.EstadoPagoPendiente {
		consulta += " ORDER BY p.vence, p.id"
	} else {
		consulta += " ORDER BY p.cerrado_en DESC, p.id DESC"
	}
	if f.Limite > 0 {
		consulta += " LIMIT ?"
		args = append(args, f.Limite)
	}
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar pagos pendientes: %w", err)
	}
	defer filas.Close()
	out := []servicio.PagoFila{}
	for filas.Next() {
		p, err := leerPago(filas)
		if err != nil {
			return nil, fmt.Errorf("leer pago pendiente: %w", err)
		}
		out = append(out, p)
	}
	return out, filas.Err()
}

// TieneSiguiente dice si el pago, o alguno de los que reemplaza, ya anotó el del mes siguiente.
func (*Repositorio) TieneSiguiente(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, `WITH RECURSIVE cadena(id) AS (
			SELECT ?
			UNION SELECT p.reabre_pago_id FROM pago_pendiente_proveedor p JOIN cadena c ON p.id = c.id
			WHERE p.reabre_pago_id IS NOT NULL)
		SELECT EXISTS (SELECT 1 FROM pago_pendiente_proveedor WHERE origen_id IN (SELECT id FROM cadena))`, id).Scan(&hay)
	if err != nil {
		return false, fmt.Errorf("buscar el pago del mes siguiente: %w", err)
	}
	return hay, nil
}

// CerrarPago pasa un PENDIENTE a PAGADO o ANULADO.
func (*Repositorio) CerrarPago(ctx context.Context, q db.Ejecutor, id int64, destino string, usuarioID int64, ahora time.Time) (bool, error) {
	r, err := q.ExecContext(ctx, `UPDATE pago_pendiente_proveedor SET estado = ?, cerrado_por_usuario_id = ?, cerrado_en = ?
		WHERE id = ? AND estado = 'PENDIENTE'`, destino, usuarioID, db.Fecha(ahora), id)
	if err != nil {
		return false, fmt.Errorf("cerrar pago pendiente: %w", err)
	}
	n, _ := r.RowsAffected()
	return n == 1, nil
}
