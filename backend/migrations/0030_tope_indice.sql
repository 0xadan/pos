-- T-PC3-09 (F4): índices que sirven a la consulta real del acumulado (FacturadoPorCuit): rango por fecha de comprobante
-- y, aparte, los pendientes sin número (fecha_cbte NULL), que entran por created_at.
DROP INDEX comprobante_fiscal_tope;

CREATE INDEX comprobante_fiscal_tope ON comprobante_fiscal (fecha_cbte, cuit)
	WHERE tipo_cbte IN (11, 13) AND estado NOT IN ('RechazadaARCA', 'Descartado') AND fecha_cbte IS NOT NULL;

CREATE INDEX comprobante_fiscal_tope_sin_fecha ON comprobante_fiscal (created_at)
	WHERE tipo_cbte IN (11, 13) AND estado NOT IN ('RechazadaARCA', 'Descartado') AND fecha_cbte IS NULL;
