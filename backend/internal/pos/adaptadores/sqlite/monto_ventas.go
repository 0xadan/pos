package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Lo que la oferta por monto lee de todas las ventas (RF-14), sin tope y sin leerlas de a una.

// renglonesDeMonto son, de la venta iv.venta_id, las filas que cuentan para el monto, como en netosParaMonto del
// dominio (líneas de producto con sus descuentos, sin el recargo a mano ni los ajustes al total), más las del propio
// descuento por monto, que no suman a la base.
const (
	unionRenglonesDeMonto = ` LEFT JOIN item_venta l ON l.id = iv.item_ajustado_id `
	renglonesDeMonto      = `iv.cantidad_milesimas > 0 AND (iv.tipo IN ('PRODUCTO', 'PESABLE', 'GENERICO')
		OR (iv.tipo = 'AJUSTE' AND (iv.monto_minimo_centavos IS NOT NULL
			OR (l.tipo IN ('PRODUCTO', 'PESABLE', 'GENERICO') AND l.cantidad_milesimas > 0
				AND (iv.oferta_id IS NOT NULL OR iv.importe_centavos <= 0)))))`
	baseDeMonto = `SUM(CASE WHEN iv.monto_minimo_centavos IS NULL THEN iv.importe_centavos ELSE 0 END)`
)

// ResumenPorMonto cuenta, en las ventas confirmadas de esos períodos (que no se pisan), las que llegaron al monto, las
// que tuvieron el descuento de la oferta y cuánto se descontó, en una sola consulta.
func (*Repositorio) ResumenPorMonto(ctx context.Context, q db.Ejecutor, ofertaID int64, minimo dinero.Centavos,
	periodos []servicio.Periodo) (servicio.ResumenPorMonto, error) {
	var out servicio.ResumenPorMonto
	rangos := make([][2]string, 0, len(periodos))
	for _, p := range periodos {
		rangos = append(rangos, [2]string{db.Fecha(p.Desde), db.Fecha(p.Hasta)})
	}
	texto, err := json.Marshal(rangos)
	if err != nil {
		return out, err
	}
	// CROSS JOIN fija el orden: por cada período, el índice venta_estado_fecha.
	err = q.QueryRowContext(ctx, `WITH t AS (
		SELECT `+baseDeMonto+` AS base,
			-SUM(CASE WHEN iv.monto_minimo_centavos IS NOT NULL AND iv.oferta_id = ? THEN iv.importe_centavos ELSE 0 END) AS descontado
		FROM json_each(?) d
		CROSS JOIN venta v ON v.estado IN ('Confirmada', 'DevueltaParcial')
			AND v.fecha_hora >= json_extract(d.value, '$[0]') AND v.fecha_hora < json_extract(d.value, '$[1]')
		CROSS JOIN item_venta iv ON iv.venta_id = v.id`+unionRenglonesDeMonto+`
		WHERE `+renglonesDeMonto+`
		GROUP BY v.id)
		SELECT COALESCE(SUM(base >= ?), 0), COALESCE(SUM(descontado > 0), 0),
			COALESCE(SUM(CASE WHEN descontado > 0 THEN descontado ELSE 0 END), 0) FROM t`,
		ofertaID, string(texto), int64(minimo)).Scan(&out.Llegaron, &out.ConDescuento, &out.Descontado)
	if err != nil {
		return out, fmt.Errorf("resumir ventas de la oferta por monto %d: %w", ofertaID, err)
	}
	return out, nil
}

// UltimaVentaDeMonto es la venta confirmada más nueva cuya mercadería llega al monto. Va por estado para recorrer el
// índice de la más nueva a la más vieja y cortar en la primera.
func (*Repositorio) UltimaVentaDeMonto(ctx context.Context, q db.Ejecutor, minimo dinero.Centavos) (int64, bool, error) {
	porEstado := func(estado string) string {
		return `SELECT * FROM (SELECT v.id AS id, v.fecha_hora AS fecha_hora FROM venta v
			WHERE v.estado = '` + estado + `' AND (SELECT ` + baseDeMonto + ` FROM item_venta iv` + unionRenglonesDeMonto + `
				WHERE iv.venta_id = v.id AND ` + renglonesDeMonto + `) >= ?
			ORDER BY v.fecha_hora DESC, v.id DESC LIMIT 1)`
	}
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM (`+porEstado("Confirmada")+` UNION ALL `+porEstado("DevueltaParcial")+`)
		ORDER BY fecha_hora DESC, id DESC LIMIT 1`, int64(minimo), int64(minimo)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("buscar la última venta que llega a %d: %w", minimo, err)
	}
	return id, true, nil
}
