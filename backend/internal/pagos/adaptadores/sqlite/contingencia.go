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

// MarcarNoSeUneSolo deja el pago fuera de la unión sola: su cobro lo elige el Dueño. Su factura sigue esperando.
func (*Repositorio) MarcarNoSeUneSolo(ctx context.Context, tx db.Ejecutor, pagoID int64, motivo string, ahora time.Time) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO pago_sin_union (pago_id, motivo, created_at) VALUES (?, ?, ?)", pagoID, motivo, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("dejar el pago %d para el Dueño: %w", pagoID, err)
	}
	return nil
}

// CobroSeguroSinSistema es el cobro al que se uniría sola una venta que todavía no se pasó, con las mismas reglas que al
// pasarla; 0 si ninguno. lote son las claves que se están mirando: no se disputan un cobro con ellas mismas.
func (r *Repositorio) CobroSeguroSinSistema(ctx context.Context, q db.Ejecutor, p dominio.PagoTransferenciaManual, lote []string, v dominio.VentanaVinculo) (int64, error) {
	p.ID, p.SinSistema, p.Esperando = -1, true, true // no choca con ningún pago guardado
	pagos, err := r.PagosTransferenciaManualPendientes(ctx, q, p.CuentaCobroID)
	if err != nil {
		return 0, err
	}
	pagos = append(pagos, p)
	cobros, err := r.cobrosSinVinculo(ctx, q, p.CuentaCobroID, pagos, v)
	if err != nil {
		return 0, err
	}
	porID := make(map[int64]dominio.CobroRecibido, len(cobros))
	for _, c := range cobros {
		porID[c.ID] = c
	}
	pares := slices.DeleteFunc(dominio.EmparejarTransferenciaManual(pagos, cobros, v).Pares, func(par dominio.ParVinculo) bool { return par.PagoID != p.ID })
	if pares, err = r.sinLosQueOtroEspera(ctx, q, pares, v); err != nil {
		return 0, err
	}
	if pares, err = r.sinLosDisputados(ctx, q, pares, pagos, porID, v, lote); err != nil || len(pares) == 0 {
		return 0, err
	}
	return pares[0].CobroID, nil
}

// sinLosDisputados quita los pares de ventas sin sistema cuyo cobro puede ser de otro: un ticket sin cobrar por ese monto, un
// cobro abierto en la caja, un pago anotado a mano por la misma cuenta a esa hora, o una venta igual que sigue en un celular
// (sin contar las de lote). Esos se preguntan.
func (r *Repositorio) sinLosDisputados(ctx context.Context, q db.Ejecutor, pares []dominio.ParVinculo, pagos []dominio.PagoTransferenciaManual,
	cobros map[int64]dominio.CobroRecibido, v dominio.VentanaVinculo, lote []string) ([]dominio.ParVinculo, error) {
	out := pares[:0]
	for _, par := range pares {
		i := slices.IndexFunc(pagos, func(p dominio.PagoTransferenciaManual) bool { return p.ID == par.PagoID })
		if i < 0 || !pagos[i].SinSistema {
			out = append(out, par)
			continue
		}
		disputado, err := r.disputado(ctx, q, cobros[par.CobroID], v, lote)
		if err != nil {
			return nil, err
		}
		if !disputado {
			out = append(out, par)
		}
	}
	return out, nil
}

func (r *Repositorio) disputado(ctx context.Context, q db.Ejecutor, c dominio.CobroRecibido, v dominio.VentanaVinculo, lote []string) (bool, error) {
	if tickets, err := r.TicketsPorCobrar(ctx, q, c.Monto, c.FechaPago); err != nil || len(tickets) > 0 {
		return err == nil, err
	}
	if abierto, err := r.CobroAbiertoPara(ctx, q, c.CuentaCobroID, c.Monto, c.FechaPago, v.Antes, dominio.TopeEsperaTransferenciaCC); err != nil || abierto {
		return err == nil, err
	}
	otros, err := pagosDigitalesAMano(ctx, q, "p.cuenta_cobro_id = ?", c.CuentaCobroID)
	if err != nil {
		return false, err
	}
	cerca := max(v.Antes, dominio.TicketMaxPorDefecto)
	if slices.ContainsFunc(otros, func(o dominio.PagoTransferenciaManual) bool {
		return !o.SinSistema && o.Monto == c.Monto && c.FechaPago.Sub(o.CreadoEn).Abs() <= cerca
	}) {
		return true, nil
	}
	claves, err := json.Marshal(append([]string{}, lote...))
	if err != nil {
		return false, err
	}
	var hay bool
	err = q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM intento_cobro_cc WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout')
				AND cuenta_cobro_id = ?1 AND monto_centavos = ?2 AND created_at <= ?4)
		OR EXISTS (SELECT 1 FROM ventas_en_celular e, json_each(e.ventas_json) j
			WHERE json_extract(j.value, '$.cuenta_cobro_id') = ?1 AND json_extract(j.value, '$.total_centavos') = ?2
				AND json_extract(j.value, '$.hora') BETWEEN ?3 AND ?4
				AND json_extract(j.value, '$.clave') NOT IN (SELECT value FROM json_each(?5))
				AND NOT EXISTS (SELECT 1 FROM venta s WHERE s.clave_contingencia = json_extract(j.value, '$.clave')))`,
		c.CuentaCobroID, int64(c.Monto), db.Fecha(c.FechaPago.Add(-margenSinSistema)), db.Fecha(c.FechaPago.Add(margenSinSistema)), string(claves)).Scan(&hay)
	if err != nil {
		return false, fmt.Errorf("buscar quién más puede ser el cobro %d: %w", c.ID, err)
	}
	return hay, nil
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
// espera su cobro o que sigue en un celular, a esa hora, o una que espera por el mismo monto en cualquier cuenta (pudo anotarse
// mal). Una ya resuelta, o la tarjeta de otra terminal que se facturó al pasar, no frena por acá: la ve la duda pago_anotado.
func (*Repositorio) VentaSinSistemaPara(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, fecha time.Time) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, consultaVentaSinSistemaPara,
		cuentaID, int64(monto), db.Fecha(fecha.Add(-margenSinSistema)), db.Fecha(fecha.Add(margenSinSistema)),
		db.Fecha(fecha.Add(-dominio.AntesParaElegir)), db.Fecha(fecha.Add(dominio.AntesParaElegir))).Scan(&hay)
	if err != nil {
		return false, fmt.Errorf("buscar ventas sin sistema de la cuenta %d: %w", cuentaID, err)
	}
	return hay, nil
}

// Parte de las ventas sin sistema, que son pocas, y no de la tabla de pagos: corre por cada cobro del Cierre Z.
const consultaVentaSinSistemaPara = `SELECT EXISTS (SELECT 1 FROM venta v INDEXED BY venta_sin_sistema
			CROSS JOIN pago p ON p.venta_id = v.id
			CROSS JOIN transferencia_a_elegir t ON t.pago_id = p.id
		WHERE v.origen = 'CONTINGENCIA' AND v.fecha_hora BETWEEN ?5 AND ?6 AND t.ninguna_en IS NULL
			AND p.medio IN ('TRANSFERENCIA', 'QR', 'TARJETA') AND p.id_externo IS NULL AND p.estado = 'APROBADO'
			AND (p.monto_centavos = ?2 OR (p.cuenta_cobro_id = ?1 AND v.fecha_hora BETWEEN ?3 AND ?4)))
	OR EXISTS (SELECT 1 FROM ventas_en_celular e, json_each(e.ventas_json) j
		WHERE json_extract(j.value, '$.cuenta_cobro_id') = ?1 AND json_extract(j.value, '$.hora') <= ?4 AND e.avisado_en >= ?3
			AND NOT EXISTS (SELECT 1 FROM venta v WHERE v.clave_contingencia = json_extract(j.value, '$.clave')))`
