package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Tickets sin cobrar y transferencias que llegan antes de cobrarlos (T-NUE-103, ADR 0113).

const columnasTicket = `v.id, v.numero_ticket, v.created_at, v.total_final_centavos, v.estado`

// TicketsSinCobrar son los tickets en espera o abiertos en la caja con ese total, creados en [desde, antesDe). Sin los que
// ya esperan una transferencia: si es en esta cuenta la confirma ese cobro, y si es en otra, esta plata no es suya.
func (*Repositorio) TicketsSinCobrar(ctx context.Context, q db.Ejecutor, monto dinero.Centavos, desde, antesDe time.Time) ([]dominio.TicketEsperando, error) {
	return ticketsAbiertos(ctx, q, `v.total_final_centavos = ?1
		AND NOT EXISTS (SELECT 1 FROM intento_cobro i WHERE i.venta_id = v.id AND i.medio = 'TRANSFERENCIA'
			AND i.estado IN ('Creado', 'EsperandoPago'))`, monto, desde, antesDe)
}

// TicketsPorCobrar suma a los de TicketsSinCobrar los que tienen una parte paga y les falta justo ese monto, y los que
// esperan una transferencia: para facturar solo, cualquiera de ellos es una duda (ADR 0114).
func (*Repositorio) TicketsPorCobrar(ctx context.Context, q db.Ejecutor, monto dinero.Centavos, antesDe time.Time) ([]dominio.TicketEsperando, error) {
	return ticketsAbiertos(ctx, q, `(v.total_final_centavos = ?1 OR v.total_final_centavos - (SELECT COALESCE(SUM(a.monto_centavos), 0)
		FROM intento_cobro a WHERE a.venta_id = v.id AND a.estado = 'Aprobado'
		AND NOT EXISTS (SELECT 1 FROM devolucion_tramo d WHERE d.intento_id = a.id)) = ?1)`, monto, time.Time{}, antesDe)
}

func ticketsAbiertos(ctx context.Context, q db.Ejecutor, porMonto string, monto dinero.Centavos, desde, antesDe time.Time) ([]dominio.TicketEsperando, error) {
	return leerTickets(q.QueryContext(ctx, `SELECT `+columnasTicket+` FROM venta v
		WHERE v.estado IN ('EnCurso', 'Pausada', 'EsperandoPago') AND `+porMonto+`
		AND v.created_at >= ?2 AND v.created_at < ?3
		ORDER BY v.created_at, v.id`, int64(monto), db.Fecha(desde), db.Fecha(antesDe)))
}

// RetenerPorTicket anota que el cobro no se factura solo por esos tickets y lo pasa a ARevisar.
func (r *Repositorio) RetenerPorTicket(ctx context.Context, tx db.Ejecutor, cobroID int64, tickets []dominio.TicketEsperando, ahora time.Time) error {
	for _, t := range tickets {
		if _, err := tx.ExecContext(ctx, `INSERT INTO cobro_ticket_espera (cobro_recibido_id, venta_id, created_at) VALUES (?, ?, ?)`,
			cobroID, t.VentaID, db.Fecha(ahora)); err != nil {
			return fmt.Errorf("retener el cobro %d: %w", cobroID, err)
		}
	}
	return r.MarcarCobrosARevisar(ctx, tx, []int64{cobroID})
}

// TicketsDelCobro son los tickets por los que se frenó el cobro, con su total y estado de ahora.
func (*Repositorio) TicketsDelCobro(ctx context.Context, q db.Ejecutor, cobroID int64) ([]dominio.TicketEsperando, error) {
	return leerTickets(q.QueryContext(ctx, `SELECT `+columnasTicket+` FROM cobro_ticket_espera e JOIN venta v ON v.id = e.venta_id
		WHERE e.cobro_recibido_id = ? ORDER BY v.created_at, v.id`, cobroID))
}

func leerTickets(filas *sql.Rows, err error) ([]dominio.TicketEsperando, error) {
	if err != nil {
		return nil, fmt.Errorf("listar tickets sin cobrar: %w", err)
	}
	defer filas.Close()
	var out []dominio.TicketEsperando
	for filas.Next() {
		var (
			t     dominio.TicketEsperando
			hora  string
			total int64
		)
		if err := filas.Scan(&t.VentaID, &t.NumeroTicket, &hora, &total, &t.Estado); err != nil {
			return nil, fmt.Errorf("leer ticket sin cobrar: %w", err)
		}
		if t.Hora, err = db.LeerFecha(hora); err != nil {
			return nil, err
		}
		t.Total, t.EnEspera = dinero.Centavos(total), t.Estado == "Pausada"
		out = append(out, t)
	}
	return out, filas.Err()
}

// CobrosParaLaCaja son los cobros recibidos sin pago que la caja puede ofrecer como transferencia: misma cuenta y monto,
// pagados en [desde, hasta] y no marcados «No es venta».
func (*Repositorio) CobrosParaLaCaja(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) ([]dominio.CobroRecibido, error) {
	return listarCobros(ctx, q, []string{"cr.cuenta_cobro_id = ?", "cr.monto_centavos = ?", "cr.fecha_pago BETWEEN ? AND ?",
		"cr.pago_id IS NULL", "cr.estado <> 'NoEsVenta'", "cr.monto_devuelto_centavos = 0", "cr.tipo IN ('TRANSFERENCIA_CVU', 'ENVIO_MP')"},
		[]any{cuentaID, int64(monto), db.Fecha(desde), db.Fecha(hasta)}, 50)
}

// UltimaRestauracion es cuándo se recuperó una copia por última vez, según la auditoría; false si nunca.
func (*Repositorio) UltimaRestauracion(ctx context.Context, q db.Ejecutor) (time.Time, bool, error) {
	var f sql.NullString
	if err := q.QueryRowContext(ctx, `SELECT max(created_at) FROM log_auditoria
		WHERE accion IN ('RESTAURAR_BACKUP', 'VOLVER_ATRAS')`).Scan(&f); err != nil {
		return time.Time{}, false, fmt.Errorf("leer la última recuperación: %w", err)
	}
	if !f.Valid {
		return time.Time{}, false, nil
	}
	t, err := db.LeerFecha(f.String)
	return t, err == nil, err
}

// CobroPorIDExterno devuelve el cobro de ese pago de Mercado Pago, con su factura y si tiene una pedida.
func (r *Repositorio) CobroPorIDExterno(ctx context.Context, q db.Ejecutor, idExterno string) (dominio.CobroRecibido, bool, error) {
	c, ok, err := r.cobroRecibidoPorWhere(ctx, q, "cr.id_externo = ?", idExterno)
	if err != nil || !ok {
		return c, ok, err
	}
	pedidas, err := facturasPedidas(ctx, q)
	if err != nil {
		return c, false, err
	}
	manual, pedida := pedidas[c.ID]
	c.FacturaPedida = pedida && manual
	c.FacturaEnCola = pedida && c.Estado == dominio.CobroRecibidoRecibido
	return c, true, nil
}
