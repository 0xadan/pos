package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// CuentaCobroParaCC lee la cuenta de cobro de Alt+W (solo lectura; el alta vive en pagos).
func (*Repositorio) CuentaCobroParaCC(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobroCC, bool, error) {
	var c dominio.CuentaCobroCC
	var activa, tr, qr, ta, point int
	err := q.QueryRowContext(ctx, `SELECT cuit, activo, admite_transferencia, admite_qr,
		admite_tarjeta AND COALESCE(admite_tarjeta_manual, 1), admite_tarjeta AND COALESCE(admite_point, 1)
		FROM cuenta_cobro WHERE id = ?`, id).Scan(&c.CUIT, &activa, &tr, &qr, &ta, &point)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CuentaCobroCC{}, false, nil
	}
	if err != nil {
		return dominio.CuentaCobroCC{}, false, fmt.Errorf("leer la cuenta de cobro %d: %w", id, err)
	}
	c.Activa, c.AdmiteTransferencia, c.AdmiteQR, c.AdmiteTarjeta, c.AdmitePoint = activa == 1, tr == 1, qr == 1, ta == 1, point == 1
	return c, true, nil
}

// DeudasConSaldo devuelve los movimientos con monto > 0 del cliente en orden fecha_hora, id, con lo imputado. Lo de un
// cobro anulado no cuenta, y el AJUSTE que lo anula no es una deuda (ADR 0126).
func (*Repositorio) DeudasConSaldo(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.DeudaCC, error) {
	filas, err := q.QueryContext(ctx, `SELECT m.id, m.tipo, m.monto_centavos, COALESCE((SELECT g.facturado FROM cargo_cc_facturacion g WHERE g.movimiento_id = m.id), 0),
			COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc_vigente i WHERE i.cargo_movimiento_id = m.id), 0),
			COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc_vigente i WHERE i.cargo_movimiento_id = m.id AND i.facturable = 1), 0),
			COALESCE((SELECT g.refacturable_centavos FROM cargo_cc_facturacion g WHERE g.movimiento_id = m.id), 0),
			m.tipo = 'SALDO_INICIAL' OR EXISTS (SELECT 1 FROM correccion_deuda_inicial k WHERE k.movimiento_id = m.id)
		FROM movimiento_cc m
		WHERE m.cliente_id = ? AND m.monto_centavos > 0 AND NOT EXISTS (SELECT 1 FROM anulacion_cobro_cc n WHERE n.movimiento_cc_id = m.id)
		ORDER BY m.fecha_hora, m.id`, clienteID)
	if err != nil {
		return nil, fmt.Errorf("leer las deudas del cliente %d: %w", clienteID, err)
	}
	defer filas.Close()
	var out []dominio.DeudaCC
	for filas.Next() {
		var d dominio.DeudaCC
		var tipo string
		var monto, imp, impFact, refact int64
		var fact int
		if err := filas.Scan(&d.MovimientoID, &tipo, &monto, &fact, &imp, &impFact, &refact, &d.Inicial); err != nil {
			return nil, err
		}
		d.Tipo, d.MontoCentavos, d.Facturado = dominio.TipoMovimientoCC(tipo), dinero.Centavos(monto), fact == 1
		d.ImputadoCentavos, d.ImputadoFacturableCentavos = dinero.Centavos(imp), dinero.Centavos(impFact)
		d.RefacturableCentavos = dinero.Centavos(refact)
		out = append(out, d)
	}
	return out, filas.Err()
}

// AbonosConRemanente devuelve los abonos (monto < 0) con parte sin imputar, en orden fecha_hora, id. El saldo a
// favor de una devolución de fiado puede salir en dos: primero lo que ya se había facturado (y sigue facturado: lo de un
// cobro anulado no) y después el resto. Un cobro anulado no tiene remanente.
func (*Repositorio) AbonosConRemanente(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.AbonoPendienteCC, error) {
	filas, err := q.QueryContext(ctx, `SELECT * FROM (SELECT m.id, -m.monto_centavos
				- COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc_vigente i WHERE i.abono_movimiento_id = m.id), 0) AS resto,
			EXISTS (SELECT 1 FROM pago p JOIN cobro_cc_excedente x ON x.pago_id = p.id WHERE p.movimiento_cc_id = m.id AND x.facturado = 1
				-- anulada entera con Nota de Crédito, esa factura ya no cubre nada
				AND NOT EXISTS (SELECT 1 FROM comprobante_fiscal c WHERE c.pago_id = p.id AND c.tipo_cbte = 11 AND c.estado = 'AnuladaConNC')),
			COALESCE((SELECT min(a.monto_centavos, max(0,
					COALESCE((SELECT SUM(g.monto_centavos) FROM imputacion_facturable g WHERE g.cargo_movimiento_id = a.cargo_movimiento_id), 0)
					- COALESCE((SELECT SUM(o.monto_centavos) FROM ajuste_cc_facturado o WHERE o.cargo_movimiento_id = a.cargo_movimiento_id AND o.movimiento_id < a.movimiento_id), 0)))
				FROM ajuste_cc_facturado a WHERE a.movimiento_id = m.id), 0)
				- COALESCE((SELECT SUM(f.monto_centavos) FROM imputacion_cc_vigente f WHERE f.abono_movimiento_id = m.id AND f.facturable = 1), 0)
		FROM movimiento_cc m
		WHERE m.cliente_id = ? AND m.monto_centavos < 0
			AND NOT EXISTS (SELECT 1 FROM pago p JOIN anulacion_cobro_cc n ON n.pago_id = p.id WHERE p.movimiento_cc_id = m.id)
		ORDER BY m.fecha_hora, m.id) WHERE resto > 0`, clienteID)
	if err != nil {
		return nil, fmt.Errorf("leer los abonos del cliente %d: %w", clienteID, err)
	}
	defer filas.Close()
	var out []dominio.AbonoPendienteCC
	for filas.Next() {
		var a dominio.AbonoPendienteCC
		var r, deAjuste int64
		if err := filas.Scan(&a.MovimientoID, &r, &a.YaFacturado, &deAjuste); err != nil {
			return nil, err
		}
		if facturado := min(r, deAjuste); facturado > 0 {
			out = append(out, dominio.AbonoPendienteCC{MovimientoID: a.MovimientoID, RemanenteCentavos: dinero.Centavos(facturado), YaFacturado: true})
			r -= facturado
		}
		if r > 0 {
			a.RemanenteCentavos = dinero.Centavos(r)
			out = append(out, a)
		}
	}
	return out, filas.Err()
}

// AnotarAjusteFacturado guarda cuánto del saldo a favor que deja la devolución de un fiado ya estaba facturado: lo
// facturable que tenía el cargo devuelto, sin contar lo de devoluciones anteriores, hasta libre.
func (*Repositorio) AnotarAjusteFacturado(ctx context.Context, tx db.Ejecutor, ajusteID, cargoID int64, libre dinero.Centavos, ahora time.Time) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO ajuste_cc_facturado (movimiento_id, cargo_movimiento_id, monto_centavos, created_at)
		SELECT ?1, ?2, min(?3, f.monto), ?4 FROM (SELECT
			COALESCE((SELECT SUM(monto_centavos) FROM imputacion_facturable WHERE cargo_movimiento_id = ?2), 0)
			- COALESCE((SELECT SUM(monto_centavos) FROM ajuste_cc_facturado WHERE cargo_movimiento_id = ?2), 0) AS monto) f
		WHERE min(?3, f.monto) > 0`, ajusteID, cargoID, int64(libre), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("guardar lo ya facturado del ajuste %d: %w", ajusteID, err)
	}
	return nil
}

// InsertarImputacion agrega una fila de imputacion_cc (solo agregado, 0020).
func (*Repositorio) InsertarImputacion(ctx context.Context, tx db.Ejecutor, i dominio.Imputacion, ahora time.Time) error {
	fact := 0
	if i.Facturable {
		fact = 1
	}
	r, err := tx.ExecContext(ctx, `INSERT INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at)
		VALUES (?, ?, ?, ?, ?)`, i.AbonoID, i.CargoID, int64(i.MontoCentavos), fact, db.Fecha(ahora))
	if err != nil {
		return fmt.Errorf("guardar la imputación: %w", err)
	}
	if i.RefacturadoCentavos > 0 {
		id, err := r.LastInsertId()
		if err != nil {
			return fmt.Errorf("guardar la imputación: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO imputacion_cc_refacturada (imputacion_id, monto_centavos, created_at)
			VALUES (?, ?, ?)`, id, int64(i.RefacturadoCentavos), db.Fecha(ahora)); err != nil {
			return fmt.Errorf("guardar lo que se vuelve a facturar: %w", err)
		}
	}
	return nil
}

// MarcarCargoFacturado deja el CARGO en facturado = 1 (el trigger de 0007 solo permite pasar de 0 a 1). Puede estar en 1 si
// se anuló el cobro que lo había facturado: ahí no cambia nada (ADR 0126).
func (*Repositorio) MarcarCargoFacturado(ctx context.Context, tx db.Ejecutor, movimientoID int64) error {
	r, err := tx.ExecContext(ctx, `UPDATE movimiento_cc SET facturado = 1 WHERE id = ? AND tipo = 'CARGO'`, movimientoID)
	if err != nil {
		return fmt.Errorf("marcar el cargo %d como facturado: %w", movimientoID, err)
	}
	if n, err := r.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("marcar el cargo %d como facturado: no hay un cargo con ese id", movimientoID)
	}
	return nil
}

// CargoDeVenta devuelve el CARGO de la venta con lo que le queda sin imputar (monto − Σ imputado); ok=false si no hay.
func (*Repositorio) CargoDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (int64, dinero.Centavos, bool, error) {
	var id, libre int64
	err := q.QueryRowContext(ctx, `SELECT m.id, m.monto_centavos - COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc_vigente i
			WHERE i.cargo_movimiento_id = m.id), 0)
		FROM movimiento_cc m WHERE m.venta_id = ? AND m.tipo = 'CARGO' ORDER BY m.id LIMIT 1`, ventaID).Scan(&id, &libre)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, false, nil
	}
	if err != nil {
		return 0, 0, false, fmt.Errorf("leer el cargo de la venta %d: %w", ventaID, err)
	}
	return id, dinero.Centavos(libre), true, nil
}
