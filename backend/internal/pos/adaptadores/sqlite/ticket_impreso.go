package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// UltimaConfirmada devuelve la última venta Confirmada del dispositivo, de
// cualquier turno, sin ítems; nil si no hay ninguna (RF-47).
func (*Repositorio) UltimaConfirmada(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error) {
	v, err := escanearVenta(q.QueryRowContext(ctx, `SELECT `+columnasVenta+` FROM venta
		WHERE dispositivo_id = ? AND estado = 'Confirmada'
		ORDER BY fecha_hora DESC, id DESC LIMIT 1`, dispositivoID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar la última venta confirmada: %w", err)
	}
	return &v, nil
}

// consultaPedidosDeImpresion lleva los eventos escritos, no como parámetros: así SQLite usa el índice parcial
// idx_outbox_impresion_venta (migración 0136) y no recorre el outbox dentro de una escritura.
const consultaPedidosDeImpresion = `SELECT count(*) FILTER (WHERE evento = '` + servicio.EventoTicketImpresionPedida + `'
		AND COALESCE(json_extract(payload_json, '$.comprobante_id'), 0) = 0),
	COALESCE(max(id) FILTER (WHERE evento = '` + servicio.EventoVentaFacturacionPedida + `'), 0)
	FROM outbox WHERE evento IN ('TicketImpresionPedida', 'VentaFacturacionPedida')
		AND json_extract(payload_json, '$.venta_id') = ?`

// PedidosDeImpresion mira el outbox, que nunca se borra: si ya se pidió el ticket de la venta (la factura sola no
// cuenta) y cuál es su VentaFacturacionPedida.
func (*Repositorio) PedidosDeImpresion(ctx context.Context, q db.Ejecutor, ventaID int64) (bool, int64, error) {
	var pedidos, facturacionID int64
	err := q.QueryRowContext(ctx, consultaPedidosDeImpresion, ventaID).Scan(&pedidos, &facturacionID)
	if err != nil {
		return false, 0, fmt.Errorf("leer los pedidos de impresión de la venta %d: %w", ventaID, err)
	}
	return pedidos > 0, facturacionID, nil
}

// VentaParaTicket lee la venta con sus ítems activos, el nombre del operador y
// sus pagos APROBADO en orden; nil si la venta no existe (RF-04, 11.1).
func (r *Repositorio) VentaParaTicket(ctx context.Context, q db.Ejecutor, ventaID int64) (*servicio.VentaTicket, error) {
	v, err := r.leerVenta(ctx, q, `SELECT `+columnasVenta+` FROM venta WHERE id = ?`, ventaID)
	if err != nil || v == nil {
		return nil, err
	}
	out := &servicio.VentaTicket{Venta: *v}
	err = q.QueryRowContext(ctx, "SELECT nombre FROM usuario WHERE id = ?", v.UsuarioID).Scan(&out.Operador)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("leer el operador de la venta %d: %w", ventaID, err)
	}

	filas, err := q.QueryContext(ctx, `SELECT id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado,
		marca_tarjeta, ultimos4, cuotas, lote, cupon
		FROM pago WHERE venta_id = ? AND estado = 'APROBADO' ORDER BY id`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("leer los pagos de la venta %d: %w", ventaID, err)
	}
	defer filas.Close()
	out.Pagos = []servicio.PagoRegistrado{}
	for filas.Next() {
		var (
			p                      servicio.PagoRegistrado
			cbID, cuotas           sql.NullInt64
			medio                  string
			monto, vuelto          int64
			marca, u4, lote, cupon sql.NullString
		)
		if err := filas.Scan(&p.ID, &p.TurnoID, &cbID, &medio, &monto, &vuelto, &p.Estado,
			&marca, &u4, &cuotas, &lote, &cupon); err != nil {
			return nil, fmt.Errorf("leer un pago de la venta %d: %w", ventaID, err)
		}
		p.VentaID = ventaID
		if cbID.Valid {
			v := cbID.Int64
			p.CuentaCobroID = &v
		}
		p.Medio = dominio.MedioPago(medio)
		p.MontoCentavos = dinero.Centavos(monto)
		p.VueltoCentavos = dinero.Centavos(vuelto)
		if marca.Valid {
			v := marca.String
			p.MarcaTarjeta = &v
		}
		if u4.Valid {
			v := u4.String
			p.Ultimos4 = &v
		}
		if cuotas.Valid {
			v := int(cuotas.Int64)
			p.Cuotas = &v
		}
		if lote.Valid {
			v := lote.String
			p.Lote = &v
		}
		if cupon.Valid {
			v := cupon.String
			p.Cupon = &v
		}
		out.Pagos = append(out.Pagos, p)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer los pagos de la venta %d: %w", ventaID, err)
	}
	return out, nil
}
