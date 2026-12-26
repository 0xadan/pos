package sqlite

import (
	"context"
	"fmt"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// FiadosFacturadosSinPagar son los fiados que ya tienen factura y todavía deben algo, del más viejo al más nuevo (RN-23.3).
// Lo que había facturado un cobro de cuenta anulado no cuenta (ADR 0126). La marca facturado no vuelve a 0, así que se mira también la «C»: no cuentan los que solo las tienen descartadas o anuladas
// enteras con Nota de Crédito. Sin ninguna «C» cuentan: está pedida y todavía no salió.
func (*Repositorio) FiadosFacturadosSinPagar(ctx context.Context, q db.Ejecutor) ([]dominio.FiadoFacturado, error) {
	filas, err := q.QueryContext(ctx, `SELECT f.cliente_id, c.nombre, f.falta,
			(SELECT SUM(s.monto_centavos) FROM movimiento_cc s WHERE s.cliente_id = f.cliente_id)
		FROM (SELECT m.id, m.cliente_id, m.fecha_hora, m.venta_id,
				m.monto_centavos - COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc_vigente i WHERE i.cargo_movimiento_id = m.id), 0) AS falta
			FROM movimiento_cc m JOIN cargo_cc_facturacion g ON g.movimiento_id = m.id AND g.facturado = 1 WHERE m.tipo = 'CARGO' AND m.facturado = 1) f
		JOIN cliente c ON c.id = f.cliente_id
		WHERE f.falta > 0 AND (
			EXISTS (SELECT 1 FROM comprobante_fiscal x WHERE x.venta_id = f.venta_id AND x.tipo_cbte = 11 AND x.pago_id IS NULL
				AND x.cobro_recibido_id IS NULL AND x.estado NOT IN ('Descartado', 'AnuladaConNC'))
			OR NOT EXISTS (SELECT 1 FROM comprobante_fiscal x WHERE x.venta_id = f.venta_id AND x.tipo_cbte = 11 AND x.pago_id IS NULL
				AND x.cobro_recibido_id IS NULL))
		ORDER BY f.fecha_hora, f.id`)
	if err != nil {
		return nil, fmt.Errorf("listar los fiados facturados sin pagar: %w", err)
	}
	defer filas.Close()
	var out []dominio.FiadoFacturado
	for filas.Next() {
		var f dominio.FiadoFacturado
		var falta, saldo int64
		if err := filas.Scan(&f.ClienteID, &f.Cliente, &falta, &saldo); err != nil {
			return nil, fmt.Errorf("leer un fiado facturado: %w", err)
		}
		f.Falta, f.Saldo = dinero.Centavos(falta), dinero.Centavos(saldo)
		out = append(out, f)
	}
	return out, filas.Err()
}
