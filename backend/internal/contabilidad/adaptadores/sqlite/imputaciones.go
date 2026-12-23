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
	var activa, tr, qr, ta int
	err := q.QueryRowContext(ctx, `SELECT cuit, activo, admite_transferencia, admite_qr,
		admite_tarjeta AND COALESCE(admite_tarjeta_manual, 1) -- el cobro de cuenta con tarjeta es a mano
		FROM cuenta_cobro WHERE id = ?`, id).Scan(&c.CUIT, &activa, &tr, &qr, &ta)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CuentaCobroCC{}, false, nil
	}
	if err != nil {
		return dominio.CuentaCobroCC{}, false, fmt.Errorf("leer la cuenta de cobro %d: %w", id, err)
	}
	c.Activa, c.AdmiteTransferencia, c.AdmiteQR, c.AdmiteTarjeta = activa == 1, tr == 1, qr == 1, ta == 1
	return c, true, nil
}

// DeudasConSaldo devuelve los movimientos con monto > 0 del cliente en orden fecha_hora, id, con lo imputado.
func (*Repositorio) DeudasConSaldo(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.DeudaCC, error) {
	filas, err := q.QueryContext(ctx, `SELECT m.id, m.tipo, m.monto_centavos, m.facturado,
			COALESCE(SUM(i.monto_centavos), 0), COALESCE(SUM(CASE WHEN i.facturable = 1 THEN i.monto_centavos ELSE 0 END), 0)
		FROM movimiento_cc m LEFT JOIN imputacion_cc i ON i.cargo_movimiento_id = m.id
		WHERE m.cliente_id = ? AND m.monto_centavos > 0
		GROUP BY m.id ORDER BY m.fecha_hora, m.id`, clienteID)
	if err != nil {
		return nil, fmt.Errorf("leer las deudas del cliente %d: %w", clienteID, err)
	}
	defer filas.Close()
	var out []dominio.DeudaCC
	for filas.Next() {
		var d dominio.DeudaCC
		var tipo string
		var monto, imp, impFact int64
		var fact int
		if err := filas.Scan(&d.MovimientoID, &tipo, &monto, &fact, &imp, &impFact); err != nil {
			return nil, err
		}
		d.Tipo, d.MontoCentavos, d.Facturado = dominio.TipoMovimientoCC(tipo), dinero.Centavos(monto), fact == 1
		d.ImputadoCentavos, d.ImputadoFacturableCentavos = dinero.Centavos(imp), dinero.Centavos(impFact)
		out = append(out, d)
	}
	return out, filas.Err()
}

// AbonosConRemanente devuelve los abonos (monto < 0) con parte sin imputar, en orden fecha_hora, id.
func (*Repositorio) AbonosConRemanente(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.AbonoPendienteCC, error) {
	filas, err := q.QueryContext(ctx, `SELECT m.id, -m.monto_centavos - COALESCE(SUM(i.monto_centavos), 0),
			EXISTS (SELECT 1 FROM pago p JOIN cobro_cc_excedente x ON x.pago_id = p.id WHERE p.movimiento_cc_id = m.id AND x.facturado = 1)
		FROM movimiento_cc m LEFT JOIN imputacion_cc i ON i.abono_movimiento_id = m.id
		WHERE m.cliente_id = ? AND m.monto_centavos < 0
		GROUP BY m.id HAVING -m.monto_centavos - COALESCE(SUM(i.monto_centavos), 0) > 0
		ORDER BY m.fecha_hora, m.id`, clienteID)
	if err != nil {
		return nil, fmt.Errorf("leer los abonos del cliente %d: %w", clienteID, err)
	}
	defer filas.Close()
	var out []dominio.AbonoPendienteCC
	for filas.Next() {
		var a dominio.AbonoPendienteCC
		var r int64
		if err := filas.Scan(&a.MovimientoID, &r, &a.YaFacturado); err != nil {
			return nil, err
		}
		a.RemanenteCentavos = dinero.Centavos(r)
		out = append(out, a)
	}
	return out, filas.Err()
}

// InsertarImputacion agrega una fila de imputacion_cc (solo agregado, 0020).
func (*Repositorio) InsertarImputacion(ctx context.Context, tx db.Ejecutor, i dominio.Imputacion, ahora time.Time) error {
	fact := 0
	if i.Facturable {
		fact = 1
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at)
		VALUES (?, ?, ?, ?, ?)`, i.AbonoID, i.CargoID, int64(i.MontoCentavos), fact, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("guardar la imputación: %w", err)
	}
	return nil
}

// MarcarCargoFacturado pasa el CARGO de facturado 0 a 1 (el trigger de 0007 solo permite ese cambio).
func (*Repositorio) MarcarCargoFacturado(ctx context.Context, tx db.Ejecutor, movimientoID int64) error {
	r, err := tx.ExecContext(ctx, `UPDATE movimiento_cc SET facturado = 1 WHERE id = ? AND tipo = 'CARGO' AND facturado = 0`, movimientoID)
	if err != nil {
		return fmt.Errorf("marcar el cargo %d como facturado: %w", movimientoID, err)
	}
	if n, err := r.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("marcar el cargo %d como facturado: no hay un cargo sin facturar con ese id", movimientoID)
	}
	return nil
}

// CargoDeVenta devuelve el CARGO de la venta con lo que le queda sin imputar (monto − Σ imputado); ok=false si no hay.
func (*Repositorio) CargoDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (int64, dinero.Centavos, bool, error) {
	var id, libre int64
	err := q.QueryRowContext(ctx, `SELECT m.id, m.monto_centavos - COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc i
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
