-- 0024_comprobante_fiscal_venta: índice por venta para listar los comprobantes de una venta (T-PC3-06, RF-55).
-- Alt+T y el ticket leen `WHERE venta_id = ?`; los índices de 0019 y 0020 no sirven para esa consulta. Solo hacia adelante.
CREATE INDEX comprobante_fiscal_venta ON comprobante_fiscal (venta_id) WHERE venta_id IS NOT NULL;

-- El alta tampoco puede traer entrega sin CAE (0023 solo cubría el UPDATE).
CREATE TRIGGER comprobante_fiscal_entrega_alta BEFORE INSERT ON comprobante_fiscal
WHEN NEW.entrega IS NOT NULL AND NEW.cae IS NULL
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: la entrega solo existe con CAE');
END;
