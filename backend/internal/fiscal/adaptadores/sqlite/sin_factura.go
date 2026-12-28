package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

var _ servicio.RepoSinFactura = (*Repositorio)(nil)

// nombreMedio traduce el pago (p) y su intento (i) a como se muestra.
const nombreMedio = `CASE p.medio WHEN 'EFECTIVO' THEN 'Efectivo' WHEN 'TRANSFERENCIA' THEN 'Transferencia' WHEN 'QR' THEN 'QR'
	WHEN 'FIADO' THEN 'Fiado' ELSE CASE WHEN i.medio = 'POINT' THEN 'Tarjeta con Point' WHEN i.medio IS NULL THEN 'Tarjeta a mano'
	ELSE 'Tarjeta' END END`

// SinFactura junta los pagos aprobados sin Factura C vigente. Sin ninguno, devuelve el valor vacío.
// La cuenta es la que cobró (RN-16): la del cobro recibido unido al pago, si tiene.
func (*Repositorio) SinFactura(ctx context.Context, q db.Ejecutor, ventaID, pagoID int64, manual bool) (servicio.DatosSinFactura, error) {
	var (
		d                     servicio.DatosSinFactura
		medios, cuentas, sinC int
		medio, cuenta         sql.NullString
		monto                 sql.NullInt64
	)
	err := q.QueryRowContext(ctx, `SELECT count(DISTINCT `+nombreMedio+`), min(`+nombreMedio+`),
			count(DISTINCT cc.id), min(cc.nombre), COALESCE(sum(cc.id IS NULL), 0), sum(p.monto_centavos)
		FROM pago p
		LEFT JOIN intento_cobro i ON i.id = p.intento_cobro_id
		LEFT JOIN cobro_recibido cr ON cr.pago_id = p.id
		LEFT JOIN cuenta_cobro cc ON cc.id = COALESCE(cr.cuenta_cobro_id, p.cuenta_cobro_id)
		WHERE (CASE WHEN ?1 > 0 THEN p.id = ?1 ELSE p.venta_id = ?2 END) AND p.devolucion_id IS NULL AND p.estado = 'APROBADO'
			AND (?3 OR p.medio IN ('TRANSFERENCIA', 'QR', 'TARJETA'))
			AND NOT EXISTS (SELECT 1 FROM comprobante_fiscal c WHERE c.pago_id = p.id AND c.tipo_cbte = 11 AND c.estado <> 'Descartado')
			AND NOT (p.medio IN ('EFECTIVO', 'FIADO') AND EXISTS (SELECT 1 FROM comprobante_fiscal c
				WHERE c.venta_id = p.venta_id AND c.pago_id IS NULL AND c.tipo_cbte = 11 AND c.estado <> 'Descartado'))`,
		pagoID, ventaID, manual).Scan(&medios, &medio, &cuentas, &cuenta, &sinC, &monto)
	if err != nil {
		return d, fmt.Errorf("fiscal: leer lo cobrado sin factura: %w", err)
	}
	d.MontoCentavos = monto.Int64
	switch {
	case medios == 1:
		d.Medio = medio.String
	case medios > 1:
		d.Medio = "Varios"
	}
	if cuentas == 1 && sinC == 0 {
		d.CuentaNombre = &cuenta.String
	}
	if ventaID > 0 {
		var n int64
		switch err := q.QueryRowContext(ctx, `SELECT numero_ticket FROM venta WHERE id = ?`, ventaID).Scan(&n); {
		case err == nil:
			d.NumeroTicket = &n
		case !errors.Is(err, sql.ErrNoRows):
			return d, fmt.Errorf("fiscal: leer el número de ticket: %w", err)
		}
	}
	return d, nil
}

// SinFacturaCobro: lo mismo para un cobro recibido sin venta («Transferencia» o «Mercado Pago», como en Descartados).
func (*Repositorio) SinFacturaCobro(ctx context.Context, q db.Ejecutor, cobroID int64) (servicio.DatosSinFactura, error) {
	var d servicio.DatosSinFactura
	var cuenta string
	err := q.QueryRowContext(ctx, `SELECT CASE WHEN r.tipo = 'TRANSFERENCIA_CVU' THEN 'Transferencia' ELSE 'Mercado Pago' END,
			cc.nombre, MAX(r.monto_centavos - r.monto_devuelto_centavos, 0)
		FROM cobro_recibido r JOIN cuenta_cobro cc ON cc.id = r.cuenta_cobro_id WHERE r.id = ?`, cobroID).
		Scan(&d.Medio, &cuenta, &d.MontoCentavos)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.DatosSinFactura{}, nil
	}
	if err != nil {
		return d, fmt.Errorf("fiscal: leer el cobro recibido sin factura: %w", err)
	}
	d.CuentaNombre = &cuenta
	return d, nil
}

// Descartados: las facturas descartadas desde la fecha, de la más nueva a la más vieja, con su motivo de la auditoría.
func (*Repositorio) Descartados(ctx context.Context, q db.Ejecutor, desde time.Time) ([]servicio.Descartado, error) {
	filas, err := q.QueryContext(ctx, `SELECT c.id, c.venta_id, c.created_at, c.updated_at, c.monto_centavos, v.numero_ticket,
			COALESCE((SELECT json_extract(a.detalle_json, '$.motivo') FROM log_auditoria a WHERE a.accion = ?
				AND a.entidad = 'comprobante_fiscal' AND a.entidad_id = c.id ORDER BY a.id DESC LIMIT 1), ''),
			COALESCE(CASE WHEN p.id IS NOT NULL THEN `+nombreMedio+`
				WHEN r.tipo = 'TRANSFERENCIA_CVU' THEN 'Transferencia' WHEN r.id IS NOT NULL THEN 'Mercado Pago' END,
				(SELECT CASE WHEN count(DISTINCT p2.medio) > 1 THEN 'Varios' WHEN min(p2.medio) = 'EFECTIVO' THEN 'Efectivo'
					WHEN min(p2.medio) = 'FIADO' THEN 'Fiado' END
					FROM pago p2 WHERE p2.venta_id = c.venta_id AND p2.medio IN ('EFECTIVO', 'FIADO') AND p2.devolucion_id IS NULL), ''),
			cc.nombre
		FROM comprobante_fiscal c
		LEFT JOIN venta v ON v.id = c.venta_id
		LEFT JOIN pago p ON p.id = c.pago_id
		LEFT JOIN intento_cobro i ON i.id = p.intento_cobro_id
		LEFT JOIN cobro_recibido r ON r.id = c.cobro_recibido_id
		LEFT JOIN cuenta_cobro cc ON cc.id = COALESCE(p.cuenta_cobro_id, r.cuenta_cobro_id)
		WHERE c.estado = 'Descartado' AND c.updated_at >= ?
		ORDER BY c.updated_at DESC, c.id DESC`, servicio.AccionComprobanteDescartado, db.Fecha(desde))
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer las facturas descartadas: %w", err)
	}
	defer filas.Close()
	var out []servicio.Descartado
	for filas.Next() {
		var (
			d                   servicio.Descartado
			venta, ticket       sql.NullInt64
			creado, actualizado string
			cuenta              sql.NullString
		)
		if err := filas.Scan(&d.ComprobanteID, &venta, &creado, &actualizado, &d.MontoCentavos, &ticket, &d.Motivo, &d.Medio, &cuenta); err != nil {
			return nil, err
		}
		if d.Creado, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		if d.Descartado, err = db.LeerFecha(actualizado); err != nil {
			return nil, err
		}
		if venta.Valid {
			d.VentaID = &venta.Int64
		}
		if ticket.Valid {
			d.NumeroTicket = &ticket.Int64
		}
		if cuenta.Valid {
			d.CuentaNombre = &cuenta.String
		}
		out = append(out, d)
	}
	return out, filas.Err()
}
