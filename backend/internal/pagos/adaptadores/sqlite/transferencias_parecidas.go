package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

// TransferenciasParecidas lista los cobros por transferencia que pueden ser la misma plata (RN-03): los de una venta o de
// una deuda sin anular y los tramos ya aprobados de una venta que todavía no se cerró. El más nuevo primero.
func (*Repositorio) TransferenciasParecidas(ctx context.Context, q db.Ejecutor, b dominio.BusquedaParecidas) ([]dominio.TransferenciaParecida, error) {
	filas, err := q.QueryContext(ctx, `SELECT 'pago-' || p.id, v.numero_ticket, p.created_at AS creado, p.aprobado_manual
		FROM pago p LEFT JOIN venta v ON v.id = p.venta_id
		WHERE p.cuenta_cobro_id = ?1 AND p.monto_centavos = ?2 AND p.medio = 'TRANSFERENCIA' AND p.estado = 'APROBADO'
			AND p.created_at >= ?3 AND (p.venta_id IS NOT NULL OR p.movimiento_cc_id IS NOT NULL) AND p.devolucion_id IS NULL
			AND (?4 = 0 OR p.id_externo IS NULL)
			AND NOT EXISTS (SELECT 1 FROM anulacion_cobro_cc n WHERE n.pago_id = p.id)
		UNION ALL
		SELECT 'intento-' || i.id, v.numero_ticket, i.created_at, 0
		FROM intento_cobro i JOIN venta v ON v.id = i.venta_id
		WHERE ?4 = 0 AND i.cuenta_cobro_id = ?1 AND i.monto_centavos = ?2 AND i.medio = 'TRANSFERENCIA' AND i.estado = 'Aprobado'
			AND i.created_at >= ?3 AND v.estado = 'EsperandoPago'
		ORDER BY creado DESC`, b.CuentaCobroID, int64(b.Monto), db.Fecha(b.Desde), boolInt(b.SinIDExterno))
	if err != nil {
		return nil, fmt.Errorf("buscar transferencias parecidas: %w", err)
	}
	defer filas.Close()
	var out []dominio.TransferenciaParecida
	for filas.Next() {
		var (
			t      dominio.TransferenciaParecida
			ticket sql.NullInt64
			creado string
		)
		if err := filas.Scan(&t.Clave, &ticket, &creado, &t.AMano); err != nil {
			return nil, fmt.Errorf("leer transferencia parecida: %w", err)
		}
		if ticket.Valid {
			t.NumeroTicket = &ticket.Int64
		}
		if t.CreadoEn, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, filas.Err()
}
