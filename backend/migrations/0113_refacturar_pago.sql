-- 0113_refacturar_pago: la factura de un pago anulada entera con Nota de Crédito deja lugar a otra del mismo pago
-- (T-NUE-127, RF-38, RN-04, propuesta 0125, ADR 0124). Sigue habiendo una sola que no esté anulada ni descartada.
-- El trigger es el de 0019 con esa única diferencia.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

DROP INDEX comprobante_fiscal_pago;
CREATE UNIQUE INDEX comprobante_fiscal_pago ON comprobante_fiscal (pago_id)
	WHERE pago_id IS NOT NULL AND tipo_cbte = 11 AND estado NOT IN ('Descartado', 'AnuladaConNC');
-- Las búsquedas por pago que también miran las anuladas no pueden usar el índice de arriba.
CREATE INDEX comprobante_fiscal_pago_id ON comprobante_fiscal (pago_id) WHERE pago_id IS NOT NULL;

DROP TRIGGER comprobante_fiscal_alta;
CREATE TRIGGER comprobante_fiscal_alta BEFORE INSERT ON comprobante_fiscal
WHEN NEW.estado <> 'PendienteCAE'
  OR EXISTS (SELECT 1 FROM comprobante_fiscal WHERE id = NEW.id
	OR (NEW.numero IS NOT NULL AND cuit = NEW.cuit AND punto_venta = NEW.punto_venta AND tipo_cbte = NEW.tipo_cbte AND numero = NEW.numero)
	OR (NEW.numero IS NOT NULL AND cuit = NEW.cuit AND punto_venta = NEW.punto_venta AND tipo_cbte = NEW.tipo_cbte
		AND numero IS NOT NULL AND cae IS NULL AND estado = 'PendienteCAE')
	OR (NEW.pago_id IS NOT NULL AND NEW.tipo_cbte = 11 AND pago_id = NEW.pago_id AND tipo_cbte = 11
		AND estado NOT IN ('Descartado', 'AnuladaConNC')))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal es de solo agregado');
END;
