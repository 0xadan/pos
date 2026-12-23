package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

var _ servicio.RepoNC = (*Repositorio)(nil)

// LeerNC lee lo que necesita el reparto y los bloqueos de una devolución: las facturas tipo 11 de la venta con su saldo
// reservable (monto − NC en PendienteCAE o FacturadaCAE), las NC esperando o rechazadas y los pagos digitales aprobados
// por medio (RF-38, E4).
func (*Repositorio) LeerNC(ctx context.Context, q db.Ejecutor, ventaID int64) (servicio.DatosNC, error) {
	var out servicio.DatosNC
	filas, err := q.QueryContext(ctx, `SELECT c.id, COALESCE(c.pago_id, cr.pago_id, 0), COALESCE(p.medio, ''), c.cuit, c.estado, c.monto_centavos,
			c.monto_centavos - COALESCE((SELECT SUM(n.monto_centavos) FROM comprobante_fiscal n
				WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0),
			COALESCE((SELECT SUM(s.monto_centavos) FROM nota_credito_venta s JOIN comprobante_fiscal n ON n.id = s.nota_credito_id
				WHERE s.comprobante_id = c.id AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0)
				+ CASE WHEN c.pago_id IS NULL AND c.cobro_recibido_id IS NULL THEN COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc i
					JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id WHERE m.venta_id = c.venta_id AND m.tipo = 'CARGO'
					AND i.facturable = 1 AND i.abono_movimiento_id < i.cargo_movimiento_id
					AND EXISTS (SELECT 1 FROM pago a JOIN cobro_cc_excedente e ON e.pago_id = a.id WHERE a.movimiento_cc_id = i.abono_movimiento_id AND e.facturado = 1)), 0) ELSE 0 END
		FROM comprobante_fiscal c LEFT JOIN cobro_recibido cr ON cr.id = c.cobro_recibido_id
		LEFT JOIN pago p ON p.id = COALESCE(c.pago_id, cr.pago_id)
		WHERE (c.venta_id = ? OR cr.pago_id IN (SELECT id FROM pago WHERE venta_id = ?))
		AND c.tipo_cbte = 11 AND c.estado <> 'Descartado' ORDER BY c.id`, ventaID, ventaID)
	if err != nil {
		return out, fmt.Errorf("fiscal: leer las facturas de la venta: %w", err)
	}
	for filas.Next() {
		var f dominio.FacturaNC
		var estado string
		var monto, saldo, absorbido int64
		if err := filas.Scan(&f.ComprobanteID, &f.PagoID, &f.Medio, &f.CUIT, &estado, &monto, &saldo, &absorbido); err != nil {
			filas.Close()
			return out, err
		}
		f.Estado, f.MontoCentavos, f.SaldoReservable = dominio.EstadoComprobante(estado), dinero.Centavos(monto), dinero.Centavos(saldo)
		f.Absorbido = dinero.Centavos(absorbido)
		out.Facturas = append(out.Facturas, f)
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return out, err
	}
	filas.Close()

	// P1: las NC de las facturas de cobros vinculados a un pago de la venta cuentan igual (llevan cobro_recibido_id, no venta_id).
	filas, err = q.QueryContext(ctx, `SELECT n.estado FROM comprobante_fiscal n
		LEFT JOIN cobro_recibido cr ON cr.id = n.cobro_recibido_id
		WHERE (n.venta_id = ? OR cr.pago_id IN (SELECT id FROM pago WHERE venta_id = ?))
		AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'RechazadaARCA')`, ventaID, ventaID)
	if err != nil {
		return out, fmt.Errorf("fiscal: leer las notas de crédito de la venta: %w", err)
	}
	for filas.Next() {
		var e string
		if err := filas.Scan(&e); err != nil {
			filas.Close()
			return out, err
		}
		if dominio.EstadoComprobante(e) == dominio.PendienteCAE {
			out.NCPendientes++
		} else {
			out.NCRechazadas++
		}
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return out, err
	}
	filas.Close()

	out.PagosAprobados = map[string]int{}
	filas, err = q.QueryContext(ctx, `SELECT medio, count(*) FROM pago
		WHERE venta_id = ? AND devolucion_id IS NULL AND estado = 'APROBADO' AND medio NOT IN ('EFECTIVO', 'FIADO') GROUP BY medio`, ventaID)
	if err != nil {
		return out, fmt.Errorf("fiscal: leer los pagos de la venta: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var m string
		var n int
		if err := filas.Scan(&m, &n); err != nil {
			return out, err
		}
		out.PagosAprobados[m] = n
	}
	return out, filas.Err()
}

// InsertarNC crea la NC PendienteCAE contra la factura copiando CUIT, punto de venta, venta, receptor y condición IVA
// de ella (RN-16, decisión 8). Sin número ni fecha: los pone el Emisor. El trigger de 0025 es la red del tope.
func (*Repositorio) InsertarNC(ctx context.Context, tx db.Ejecutor, asociadoID int64, monto dinero.Centavos, ahora time.Time) (int64, error) {
	f := db.Fecha(ahora)
	r, err := tx.ExecContext(ctx, `INSERT INTO comprobante_fiscal (venta_id, cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
		SELECT venta_id, cobro_recibido_id, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, ?, id, 'PendienteCAE', 0, ?, ?
		FROM comprobante_fiscal WHERE id = ?`, int64(monto), f, f, asociadoID)
	if err != nil {
		return 0, fmt.Errorf("fiscal: crear la nota de crédito: %w", err)
	}
	return r.LastInsertId()
}

// VincularNC guarda el vínculo devolución ↔ NC (tabla devolucion_nc, de solo agregado).
func (*Repositorio) VincularNC(ctx context.Context, tx db.Ejecutor, devolucionID, comprobanteID, ncID int64, monto dinero.Centavos, ahora time.Time) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO devolucion_nc (devolucion_id, comprobante_id, nota_credito_id, monto_centavos, created_at)
		VALUES (?, ?, ?, ?, ?)`, devolucionID, comprobanteID, ncID, int64(monto), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("fiscal: vincular la nota de crédito: %w", err)
	}
	return nil
}

// LeerNCCobro lee, para un cobro recibido, la factura tipo 11 vigente (no Descartada) con su saldo reservable y las NC
// esperando o rechazadas; si no hay factura propia dice si el cobro está vinculado a una venta ya facturada.
func (*Repositorio) LeerNCCobro(ctx context.Context, q db.Ejecutor, cobroID int64) (servicio.DatosNCCobro, error) {
	var out servicio.DatosNCCobro
	var pago sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT pago_id FROM cobro_recibido WHERE id = ?`, cobroID).Scan(&pago)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("fiscal: leer el cobro recibido: %w", err)
	}
	out.Existe = true
	err = q.QueryRowContext(ctx, `SELECT c.id, c.estado, c.monto_centavos,
			c.monto_centavos - COALESCE((SELECT SUM(n.monto_centavos) FROM comprobante_fiscal n
				WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0),
			(SELECT count(*) FROM comprobante_fiscal n WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado = 'PendienteCAE'),
			(SELECT count(*) FROM comprobante_fiscal n WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado = 'RechazadaARCA')
		FROM comprobante_fiscal c WHERE c.cobro_recibido_id = ? AND c.tipo_cbte = 11 AND c.estado <> 'Descartado'
		ORDER BY c.id DESC LIMIT 1`, cobroID).
		Scan(&out.FacturaID, &out.Estado, &out.MontoCentavos, &out.SaldoCentavos, &out.NCPendientes, &out.NCRechazadas)
	switch {
	case err == nil:
		out.TieneFactura = true
	case errors.Is(err, sql.ErrNoRows):
		if pago.Valid {
			if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM comprobante_fiscal WHERE pago_id = ? AND tipo_cbte = 11 AND estado <> 'Descartado')`,
				pago.Int64).Scan(&out.FacturaDeVenta); err != nil {
				return out, fmt.Errorf("fiscal: leer la factura de la venta del cobro: %w", err)
			}
		}
	default:
		return out, fmt.Errorf("fiscal: leer la factura del cobro: %w", err)
	}
	return out, nil
}

// NCVentaPorClave lee la Nota de Crédito sin devolución que ya se pidió con esa clave de envío.
func (*Repositorio) NCVentaPorClave(ctx context.Context, q db.Ejecutor, clave string) (servicio.NCVentaGuardada, bool, error) {
	var g servicio.NCVentaGuardada
	var monto int64
	var total int
	var estado string
	err := q.QueryRowContext(ctx, `SELECT s.venta_id, s.comprobante_id, s.nota_credito_id, s.monto_centavos, s.total, s.motivo, n.estado
		FROM nota_credito_venta s JOIN comprobante_fiscal n ON n.id = s.nota_credito_id WHERE s.clave_solicitud = ?`, clave).
		Scan(&g.VentaID, &g.ComprobanteID, &g.NCID, &monto, &total, &g.Motivo, &estado)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.NCVentaGuardada{}, false, nil
	}
	if err != nil {
		return servicio.NCVentaGuardada{}, false, fmt.Errorf("fiscal: leer la nota de crédito por clave: %w", err)
	}
	g.MontoCentavos, g.Total, g.Estado = dinero.Centavos(monto), total == 1, estado
	return g, true, nil
}

// RegistrarNCVenta guarda el pedido de una Nota de Crédito sin devolución (solo agregado, 0079).
func (*Repositorio) RegistrarNCVenta(ctx context.Context, tx db.Ejecutor, g servicio.NCVentaGuardada, clave string, usuarioID, duenoID int64, ahora time.Time) error {
	total := 0
	if g.Total {
		total = 1
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO nota_credito_venta (venta_id, comprobante_id, nota_credito_id, monto_centavos, total,
			motivo, clave_solicitud, usuario_id, autorizado_por, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.VentaID, g.ComprobanteID, g.NCID, int64(g.MontoCentavos), total, g.Motivo, clave, usuarioID, duenoID, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("fiscal: registrar la nota de crédito: %w", err)
	}
	return nil
}
