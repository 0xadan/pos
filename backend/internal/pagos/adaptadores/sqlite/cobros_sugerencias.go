package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// DatosPagoAnotado lee cuándo, de quién y cuánto es un pago anotado a mano.
func (*Repositorio) DatosPagoAnotado(ctx context.Context, q db.Ejecutor, pagoID int64) (dominio.PagoAnotado, error) {
	var (
		p      dominio.PagoAnotado
		creado string
		monto  int64
	)
	err := q.QueryRowContext(ctx, `SELECT p.created_at, p.monto_centavos, COALESCE(c.nombre, '')
		FROM pago p
		LEFT JOIN movimiento_cc m ON m.id = p.movimiento_cc_id
		LEFT JOIN venta v ON v.id = p.venta_id
		LEFT JOIN cliente c ON c.id = COALESCE(m.cliente_id, v.cliente_id)
		WHERE p.id = ?`, pagoID).Scan(&creado, &monto, &p.Cliente)
	if err != nil {
		return p, fmt.Errorf("leer el pago anotado: %w", err)
	}
	p.Monto = dinero.Centavos(monto)
	p.Fecha, err = db.LeerFecha(creado)
	return p, err
}

// VentaConOtroMonto dice si hay ventas cobradas a mano (QR o transferencia, sin cobro unido) por la cuenta dentro de
// [desde, hasta] con un monto distinto: con una o varias, el cobro puede ser esa plata. El ticket va solo si es una.
// El «+» delante de la cuenta le saca ese índice a SQLite: así busca por la hora con pago_anotado_a_mano (unas pocas
// filas) y no recorre todos los pagos de la cuenta, de todos los años (auditoría 2026-12-26, B-005).
func (*Repositorio) VentaConOtroMonto(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) (bool, *int64, error) {
	var n, ticket sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT count(*), min(v.numero_ticket) FROM pago p
		JOIN venta v ON v.id = p.venta_id
		WHERE +p.cuenta_cobro_id = ? AND p.medio IN ('QR', 'TRANSFERENCIA') AND p.estado = 'APROBADO' AND p.devolucion_id IS NULL
			AND p.aprobado_manual = 1 AND p.id_externo IS NULL AND p.intento_cobro_id IS NULL
			AND p.created_at BETWEEN ? AND ? AND p.monto_centavos <> ?
			AND NOT EXISTS (SELECT 1 FROM cobro_recibido r WHERE r.pago_id = p.id)`,
		cuentaID, db.Fecha(desde), db.Fecha(hasta), int64(monto)).Scan(&n, &ticket)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, nil, fmt.Errorf("buscar una venta con otro monto: %w", err)
	}
	if n.Int64 != 1 {
		return n.Int64 > 0, nil, nil
	}
	return true, &ticket.Int64, nil
}
