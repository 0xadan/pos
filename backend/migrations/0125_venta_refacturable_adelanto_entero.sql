-- 0125_venta_refacturable_adelanto_entero: la «C» que se vuelve a facturar no suma el fiado que un adelanto anulado cubría entero
-- (T-NUE-140, RN-04, ADR 0126). Solo rehace la vista de la 0119; no toca datos.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- Lo anulado con Nota de Crédito que todavía no se volvió a facturar, por venta (0103). Suma lo que la «C» no llevó porque
-- lo había facturado un cobro que después se anuló, solo si ese fiado sigue facturado por la «C» (lo facturable imputado
-- nunca llegó a su monto, como en cargo_cc_facturacion). Cubierto entero, lo factura el cobro correcto como cualquier fiado.
DROP VIEW venta_refacturable;
CREATE VIEW venta_refacturable AS
	SELECT a.venta_id, a.anulado
		+ COALESCE((SELECT SUM(i.monto_centavos) FROM movimiento_cc m JOIN imputacion_cc i ON i.cargo_movimiento_id = m.id AND i.facturable = 1
			JOIN imputacion_cc_anulada x ON x.imputacion_id = i.id WHERE m.venta_id = a.venta_id AND m.tipo = 'CARGO'
				AND (SELECT SUM(t.monto_centavos) FROM imputacion_cc t WHERE t.cargo_movimiento_id = m.id AND t.facturable = 1) < m.monto_centavos), 0)
		- COALESCE((SELECT SUM(x.monto_centavos) FROM comprobante_fiscal x WHERE x.venta_id = a.venta_id AND x.tipo_cbte = 11
			AND x.pago_id IS NULL AND x.cobro_recibido_id IS NULL AND x.estado <> 'Descartado' AND x.id > a.primera), 0)
		- COALESCE((SELECT SUM(r.monto_centavos) FROM imputacion_cc_refacturada r JOIN imputacion_cc_vigente i ON i.id = r.imputacion_id
			JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id WHERE m.venta_id = a.venta_id), 0) AS monto_centavos
	FROM (SELECT s.venta_id, SUM(s.monto_centavos) AS anulado, MIN(c.id) AS primera
		FROM nota_credito_venta s
		JOIN comprobante_fiscal n ON n.id = s.nota_credito_id AND n.estado = 'FacturadaCAE'
		JOIN comprobante_fiscal c ON c.id = s.comprobante_id AND c.pago_id IS NULL AND c.cobro_recibido_id IS NULL
		GROUP BY s.venta_id) a;
