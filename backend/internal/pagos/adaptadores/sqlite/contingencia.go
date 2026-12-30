package sqlite

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Los cobros recibidos de las ventas hechas sin sistema (RN-28, RN-23.7, ADR 0149).

// RetenerPago deja la factura del pago esperando hasta que se sepa a qué cobro corresponde.
func (*Repositorio) RetenerPago(ctx context.Context, tx db.Ejecutor, pagoID int64, ahora time.Time) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO transferencia_a_elegir (pago_id, created_at) VALUES (?, ?)", pagoID, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("retener la factura del pago %d: %w", pagoID, err)
	}
	return nil
}

// CandidatosSinSistema son los cobros que pueden ser el pago de una venta que todavía no se pasó.
func (r *Repositorio) CandidatosSinSistema(ctx context.Context, q db.Ejecutor, p dominio.PagoTransferenciaManual, v dominio.VentanaVinculo) ([]dominio.CobroRecibido, error) {
	p.SinSistema = true
	cobros, err := r.cobrosSinVinculo(ctx, q, p.CuentaCobroID, []dominio.PagoTransferenciaManual{p}, v)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(cobros, func(c dominio.CobroRecibido) bool { return !p.EsCandidato(c, p.VentanaParaElegir(v)) }), nil
}

// sinLosDisputados quita los pares de ventas sin sistema cuyo cobro puede ser de otro: un ticket sin cobrar por ese monto, o un
// pago anotado a mano en la caja por la misma cuenta y a esa hora. Esos se preguntan.
func (r *Repositorio) sinLosDisputados(ctx context.Context, q db.Ejecutor, pares []dominio.ParVinculo, pagos []dominio.PagoTransferenciaManual,
	cobros map[int64]dominio.CobroRecibido, v dominio.VentanaVinculo) ([]dominio.ParVinculo, error) {
	out := pares[:0]
	for _, par := range pares {
		i := slices.IndexFunc(pagos, func(p dominio.PagoTransferenciaManual) bool { return p.ID == par.PagoID })
		if i < 0 || !pagos[i].SinSistema {
			out = append(out, par)
			continue
		}
		c := cobros[par.CobroID]
		tickets, err := r.TicketsPorCobrar(ctx, q, c.Monto, c.FechaPago)
		if err != nil {
			return nil, err
		}
		otros, err := pagosDigitalesAMano(ctx, q, "p.cuenta_cobro_id = ?", c.CuentaCobroID)
		if err != nil {
			return nil, err
		}
		cerca := max(v.Antes, dominio.TicketMaxPorDefecto)
		disputado := len(tickets) > 0 || slices.ContainsFunc(otros, func(o dominio.PagoTransferenciaManual) bool {
			return !o.SinSistema && o.Monto == c.Monto && c.FechaPago.Sub(o.CreadoEn).Abs() <= cerca
		})
		if !disputado {
			out = append(out, par)
		}
	}
	return out, nil
}

// EstadosSinSistema dice, por venta, si su pago digital ya tiene su cobro o si espera que se decida.
func (*Repositorio) EstadosSinSistema(ctx context.Context, q db.Ejecutor, ventas []int64) (unidas, esperando map[int64]bool, err error) {
	lista, err := json.Marshal(ventas)
	if err != nil {
		return nil, nil, err
	}
	filas, err := q.QueryContext(ctx, `SELECT p.venta_id, p.id_externo IS NOT NULL,
			p.id_externo IS NULL AND EXISTS (SELECT 1 FROM transferencia_a_elegir t WHERE t.pago_id = p.id AND t.ninguna_en IS NULL)
		FROM pago p WHERE p.venta_id IN (SELECT value FROM json_each(?)) AND p.devolucion_id IS NULL`, string(lista))
	if err != nil {
		return nil, nil, fmt.Errorf("leer los pagos de las ventas sin sistema: %w", err)
	}
	defer filas.Close()
	unidas, esperando = map[int64]bool{}, map[int64]bool{}
	for filas.Next() {
		var (
			id   int64
			u, e bool
		)
		if err := filas.Scan(&id, &u, &e); err != nil {
			return nil, nil, err
		}
		unidas[id], esperando[id] = unidas[id] || u, esperando[id] || e
	}
	return unidas, esperando, filas.Err()
}

// margenSinSistema es cuánto alrededor de las ventas sin sistema se frenan los cobros de su cuenta.
const margenSinSistema = dominio.TicketMaxPorDefecto

// VentaSinSistemaPara dice si facturar solo este cobro puede repetir la factura de una venta sin sistema: una de esa cuenta que
// espera su cobro o que sigue en un celular, a esa hora, o una sin unir por el mismo monto en cualquier cuenta (pudo anotarse mal).
func (*Repositorio) VentaSinSistemaPara(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, fecha time.Time) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM venta v JOIN pago p ON p.venta_id = v.id
				AND p.medio IN ('TRANSFERENCIA', 'QR', 'TARJETA') AND p.id_externo IS NULL AND p.estado = 'APROBADO'
			WHERE v.origen = 'CONTINGENCIA' AND (
				(p.cuenta_cobro_id = ?1 AND v.fecha_hora BETWEEN ?3 AND ?4
					AND EXISTS (SELECT 1 FROM transferencia_a_elegir t WHERE t.pago_id = p.id AND t.ninguna_en IS NULL))
				OR (p.monto_centavos = ?2 AND v.fecha_hora BETWEEN ?5 AND ?6)))
		OR EXISTS (SELECT 1 FROM ventas_en_celular e, json_each(e.ventas_json) j
			WHERE json_extract(j.value, '$.cuenta_cobro_id') = ?1 AND json_extract(j.value, '$.hora') <= ?4 AND e.avisado_en >= ?3
				AND NOT EXISTS (SELECT 1 FROM venta v WHERE v.clave_contingencia = json_extract(j.value, '$.clave')))`,
		cuentaID, int64(monto), db.Fecha(fecha.Add(-margenSinSistema)), db.Fecha(fecha.Add(margenSinSistema)),
		db.Fecha(fecha.Add(-dominio.AntesParaElegir)), db.Fecha(fecha.Add(dominio.AntesParaElegir))).Scan(&hay)
	if err != nil {
		return false, fmt.Errorf("buscar ventas sin sistema de la cuenta %d: %w", cuentaID, err)
	}
	return hay, nil
}
