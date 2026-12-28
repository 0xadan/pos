-- 0120_item_por_importe: qué líneas por peso se cargaron por importe o con una etiqueta que ya trae el importe
-- (propuesta 0130, RN-06, RN-18, ADR 0125). Esas valen lo que dicen: una oferta por kilo nunca les descuenta nada. Las
-- líneas anteriores quedan en 0. No cambia después de guardada.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE item_venta ADD COLUMN por_importe INTEGER NOT NULL DEFAULT 0
	CHECK (por_importe IN (0, 1) AND (por_importe = 0 OR tipo = 'PESABLE'));

CREATE TRIGGER item_venta_por_importe_fijo BEFORE UPDATE OF por_importe ON item_venta
WHEN NEW.por_importe IS NOT OLD.por_importe
BEGIN
	SELECT RAISE(ABORT, 'item_venta: por_importe no cambia');
END;
