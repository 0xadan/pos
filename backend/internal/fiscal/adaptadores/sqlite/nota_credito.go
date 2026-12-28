package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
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
			COALESCE((SELECT SUM(n.monto_centavos) FROM comprobante_fiscal n
				WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')
				AND NOT EXISTS (SELECT 1 FROM devolucion_nc d WHERE d.nota_credito_id = n.id)), 0) -- sin devolución
				+ CASE WHEN c.pago_id IS NULL AND c.cobro_recibido_id IS NULL THEN COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc i
					JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id WHERE m.venta_id = c.venta_id AND m.tipo = 'CARGO'
					AND i.facturable = 1 AND i.abono_movimiento_id < i.cargo_movimiento_id
					AND (EXISTS (SELECT 1 FROM pago a JOIN cobro_cc_excedente e ON e.pago_id = a.id WHERE a.movimiento_cc_id = i.abono_movimiento_id AND e.facturado = 1)
						OR EXISTS (SELECT 1 FROM ajuste_cc_facturado x WHERE x.movimiento_id = i.abono_movimiento_id))), 0) ELSE 0 END
		FROM comprobante_fiscal c LEFT JOIN cobro_recibido cr ON cr.id = c.cobro_recibido_id
		LEFT JOIN pago p ON p.id = COALESCE(c.pago_id, cr.pago_id)
		-- Las de la venta y las de un cobro recibido unido a uno de sus pagos: dos búsquedas por índice. Con un OR entre
		-- las dos tablas se recorrían todos los comprobantes (auditoría 2026-12-26, B-018).
		WHERE c.id IN (SELECT x.id FROM comprobante_fiscal x WHERE x.venta_id = ?1
			UNION SELECT y.id FROM comprobante_fiscal y JOIN cobro_recibido r ON r.id = y.cobro_recibido_id
				WHERE r.pago_id IN (SELECT id FROM pago WHERE venta_id = ?1))
		AND c.tipo_cbte = 11 AND c.estado <> 'Descartado' ORDER BY c.id`, ventaID)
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
	r, err := tx.ExecContext(ctx, `INSERT INTO comprobante_fiscal (pago_id, venta_id, cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
		SELECT CASE WHEN venta_id IS NULL AND cobro_recibido_id IS NULL THEN pago_id END, venta_id, cobro_recibido_id, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, ?, id, 'PendienteCAE', 0, ?, ?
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

// RegistrarNCVenta guarda el pedido de una Nota de Crédito sin devolución (solo agregado, 0082).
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

// LeerNCCuenta lee la factura de un cobro de cuenta, la suya o la del cobro recibido unido a él (RN-23.3), con su saldo y
// sus NC.
func (*Repositorio) LeerNCCuenta(ctx context.Context, q db.Ejecutor, comprobanteID int64) (servicio.DatosNCCobro, error) {
	var out servicio.DatosNCCobro
	err := q.QueryRowContext(ctx, `SELECT c.id, c.estado, c.monto_centavos,
			c.monto_centavos - COALESCE((SELECT SUM(n.monto_centavos) FROM comprobante_fiscal n
				WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0),
			(SELECT count(*) FROM comprobante_fiscal n WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado = 'PendienteCAE'),
			(SELECT count(*) FROM comprobante_fiscal n WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado = 'RechazadaARCA')
		FROM comprobante_fiscal c WHERE c.id = ? AND c.tipo_cbte = 11 AND c.estado <> 'Descartado'
			AND c.venta_id IS NULL AND ((c.cobro_recibido_id IS NULL AND c.pago_id IS NOT NULL)
				OR c.cobro_recibido_id IN (SELECT r.id FROM cobro_recibido r JOIN pago p ON p.id = r.pago_id WHERE p.movimiento_cc_id IS NOT NULL))`, comprobanteID).
		Scan(&out.FacturaID, &out.Estado, &out.MontoCentavos, &out.SaldoCentavos, &out.NCPendientes, &out.NCRechazadas)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("fiscal: leer la factura del cobro de cuenta: %w", err)
	}
	out.Existe, out.TieneFactura = true, true
	return out, nil
}

// NCCuentaPorClave lee la Nota de Crédito de un cobro de cuenta que ya se pidió con esa clave de envío.
func (*Repositorio) NCCuentaPorClave(ctx context.Context, q db.Ejecutor, clave string) (servicio.NCVentaGuardada, bool, error) {
	var g servicio.NCVentaGuardada
	var monto int64
	var total int
	err := q.QueryRowContext(ctx, `SELECT s.comprobante_id, s.nota_credito_id, s.monto_centavos, s.total, s.motivo, n.estado
		FROM nota_credito_cc s JOIN comprobante_fiscal n ON n.id = s.nota_credito_id WHERE s.clave_solicitud = ?`, clave).
		Scan(&g.ComprobanteID, &g.NCID, &monto, &total, &g.Motivo, &g.Estado)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.NCVentaGuardada{}, false, nil
	}
	if err != nil {
		return servicio.NCVentaGuardada{}, false, fmt.Errorf("fiscal: leer la nota de crédito por clave: %w", err)
	}
	g.MontoCentavos, g.Total = dinero.Centavos(monto), total == 1
	return g, true, nil
}

// RegistrarNCCuenta guarda el pedido de la Nota de Crédito de un cobro de cuenta (solo agregado, 0103).
func (*Repositorio) RegistrarNCCuenta(ctx context.Context, tx db.Ejecutor, g servicio.NCVentaGuardada, clave string, usuarioID, duenoID int64, ahora time.Time) error {
	total := 0
	if g.Total {
		total = 1
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO nota_credito_cc (comprobante_id, nota_credito_id, monto_centavos, total,
			motivo, clave_solicitud, usuario_id, autorizado_por, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.ComprobanteID, g.NCID, int64(g.MontoCentavos), total, g.Motivo, clave, usuarioID, duenoID, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("fiscal: registrar la nota de crédito: %w", err)
	}
	return nil
}

// LeerRefacturable dice cuánto de la «C» de la venta, anulada con Nota de Crédito, se puede volver a facturar.
func (*Repositorio) LeerRefacturable(ctx context.Context, q db.Ejecutor, ventaID int64) (servicio.Refacturable, error) {
	var r servicio.Refacturable
	var monto int64
	err := q.QueryRowContext(ctx, `SELECT v.estado = 'Confirmada',
			COALESCE((SELECT x.monto_centavos FROM venta_refacturable x WHERE x.venta_id = v.id), 0),
			COALESCE((SELECT c.id FROM comprobante_fiscal c WHERE c.venta_id = v.id AND c.tipo_cbte = 11 AND c.pago_id IS NULL
				AND c.cobro_recibido_id IS NULL AND c.estado <> 'Descartado' AND c.id > (SELECT min(y.id) FROM comprobante_fiscal y
					WHERE y.venta_id = v.id AND y.tipo_cbte = 11 AND y.pago_id IS NULL AND y.cobro_recibido_id IS NULL)
				ORDER BY c.id DESC LIMIT 1), 0)
		FROM venta v WHERE v.id = ?`, ventaID).Scan(&r.Confirmada, &monto, &r.UltimaNuevaID)
	if errors.Is(err, sql.ErrNoRows) {
		return r, nil
	}
	if err != nil {
		return r, fmt.Errorf("fiscal: leer lo que se puede volver a facturar: %w", err)
	}
	r.MontoCentavos = dinero.Centavos(monto)
	if r.MontoCentavos <= 0 {
		return r, nil
	}
	var doc string
	if err := q.QueryRowContext(ctx, `SELECT cuit, doc_tipo, doc_nro, condicion_iva_receptor FROM comprobante_fiscal
		WHERE venta_id = ? AND tipo_cbte = 11 AND pago_id IS NULL AND cobro_recibido_id IS NULL AND estado <> 'Descartado'
		ORDER BY id DESC LIMIT 1`, ventaID).
		Scan(&r.Ultima.CUIT, &r.Ultima.DocTipo, &doc, &r.Ultima.CondicionIVAReceptor); err != nil {
		return r, fmt.Errorf("fiscal: leer la última factura de la venta: %w", err)
	}
	if r.Ultima.DocNro, err = strconv.ParseInt(doc, 10, 64); err != nil {
		return r, fmt.Errorf("fiscal: documento del comprobante: %w", err)
	}
	r.Ultima.VentaID, r.Ultima.TipoCbte, r.Ultima.MontoCentavos = ventaID, 11, r.MontoCentavos
	return r, nil
}

// RubrosQueFaltan compara los rubros de los ítems que quedaron en la venta con los del CUIT (RF-54, RN-16).
func (*Repositorio) RubrosQueFaltan(ctx context.Context, q db.Ejecutor, ventaID int64, cuit string) ([]string, error) {
	filas, err := q.QueryContext(ctx, `SELECT r.nombre FROM item_venta i JOIN rubro r ON r.id = i.rubro_id
		WHERE i.venta_id = ?1
			AND EXISTS (SELECT 1 FROM cuit_rubro h JOIN rubro x ON x.id = h.rubro_id WHERE h.cuit = ?2 AND x.deleted_at IS NULL)
			AND NOT EXISTS (SELECT 1 FROM cuit_rubro h WHERE h.cuit = ?2 AND h.rubro_id = i.rubro_id)
		GROUP BY r.id HAVING SUM(i.cantidad_milesimas) > 0 ORDER BY r.nombre`, ventaID, cuit)
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer los rubros de la venta: %w", err)
	}
	defer filas.Close()
	var out []string
	for filas.Next() {
		var n string
		if err := filas.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, filas.Err()
}

// PagosConFactura: cada pago va con el CUIT de la cuenta donde entró la plata (RN-16, RN-23.5) y sus facturas, propias o
// de su cobro recibido (RN-23.3).
func (*Repositorio) PagosConFactura(ctx context.Context, q db.Ejecutor, ventaID int64) ([]servicio.PagoConFactura, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.medio, p.monto_centavos, COALESCE(cc.nombre, ''), COALESCE(cc.cuit, ''), v.estado = 'Confirmada',
			f.id, f.estado, f.monto_centavos, f.doc_tipo, f.doc_nro, f.condicion_iva_receptor,
			COALESCE((SELECT SUM(n.monto_centavos) FROM comprobante_fiscal n WHERE n.cbte_asociado_id = f.id AND n.tipo_cbte = 13), 0),
			(SELECT count(*) FROM comprobante_fiscal n WHERE n.cbte_asociado_id = f.id AND n.tipo_cbte = 13 AND n.estado = 'PendienteCAE'),
			(SELECT count(*) FROM comprobante_fiscal n WHERE n.cbte_asociado_id = f.id AND n.tipo_cbte = 13 AND n.estado = 'RechazadaARCA')
		FROM pago p JOIN venta v ON v.id = p.venta_id LEFT JOIN cuenta_cobro cc ON cc.id = `+cuentaQueCobro+`
		JOIN comprobante_fiscal f ON f.tipo_cbte = 11
			AND (f.pago_id = p.id OR f.cobro_recibido_id IN (SELECT r.id FROM cobro_recibido r WHERE r.pago_id = p.id))
		WHERE p.venta_id = ? AND p.devolucion_id IS NULL AND p.estado = 'APROBADO' AND p.medio IN `+digitales+` ORDER BY p.id, f.id`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer las facturas de los pagos: %w", err)
	}
	defer filas.Close()
	var out []servicio.PagoConFactura
	for filas.Next() {
		var p servicio.PagoConFactura
		var f servicio.FacturaDePago
		if err := filas.Scan(&p.Ultima.PagoID, &p.Medio, &p.MontoCentavos, &p.Cuenta, &p.Ultima.CUIT, &p.Confirmada, &f.ID, &f.Estado,
			&f.MontoCentavos, &f.DocTipo, &f.DocNro, &f.CondicionIVAReceptor, &f.Notas, &f.NotasPendientes, &f.Rechazadas); err != nil {
			return nil, fmt.Errorf("fiscal: leer la factura de un pago: %w", err)
		}
		if n := len(out); n == 0 || out[n-1].Ultima.PagoID != p.Ultima.PagoID {
			p.Ultima.VentaID, p.Ultima.TipoCbte, p.Ultima.MontoCentavos = ventaID, 11, p.MontoCentavos
			out = append(out, p)
		}
		u := &out[len(out)-1]
		u.Facturas = append(u.Facturas, f)
	}
	return out, filas.Err()
}

// InsertarCDeNuevo crea otra factura PendienteCAE de la venta (la «C» o la de un pago digital) con el CUIT y el receptor de c y el punto de venta vigente.
// 0 = al CUIT le falta el punto de venta.
func (*Repositorio) InsertarCDeNuevo(ctx context.Context, tx db.Ejecutor, c dominio.Comprobante, ahora time.Time) (int64, error) {
	f := db.Fecha(ahora)
	r, err := tx.ExecContext(ctx, `INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		SELECT ?, NULLIF(?, 0), cuit, punto_venta, 11, ?, ?, ?, ?, 'PendienteCAE', 0, ?, ?
		FROM cuit_monotributo WHERE cuit = ? AND punto_venta IS NOT NULL`,
		c.VentaID, c.PagoID, c.DocTipo, strconv.FormatInt(c.DocNro, 10), c.CondicionIVAReceptor, int64(c.MontoCentavos), f, f, c.CUIT)
	if err != nil {
		return 0, fmt.Errorf("fiscal: crear la factura de nuevo: %w", err)
	}
	if n, err := r.RowsAffected(); err != nil || n == 0 {
		return 0, err
	}
	return r.LastInsertId()
}
