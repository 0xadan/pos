-- 0078_pago_reapertura: volver a pendiente un pago de la agenda marcado pagado por error (T-NUE-08, RF-43).
-- El pago PAGADO no se toca (sigue valiendo el candado de 0051): se anota un PENDIENTE nuevo que lo
-- reemplaza, con reabre_pago_id. El reemplazado deja de listarse y de contar.
-- La compra sigue teniendo un solo pago propio; las reaperturas heredan su compra_id.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE pago_pendiente_proveedor ADD COLUMN reabre_pago_id INTEGER REFERENCES pago_pendiente_proveedor (id);

CREATE UNIQUE INDEX pago_pendiente_proveedor_reabre ON pago_pendiente_proveedor (reabre_pago_id)
	WHERE reabre_pago_id IS NOT NULL;

DROP INDEX pago_pendiente_proveedor_compra;

CREATE UNIQUE INDEX pago_pendiente_proveedor_compra ON pago_pendiente_proveedor (compra_id)
	WHERE compra_id IS NOT NULL AND reabre_pago_id IS NULL;

CREATE INDEX pago_pendiente_proveedor_de_compra ON pago_pendiente_proveedor (compra_id) WHERE compra_id IS NOT NULL;

CREATE TRIGGER pago_pendiente_proveedor_reabre_valido BEFORE INSERT ON pago_pendiente_proveedor
WHEN NEW.reabre_pago_id IS NOT NULL
  AND (NEW.estado <> 'PENDIENTE' OR NEW.origen_id IS NOT NULL
    OR NOT EXISTS (SELECT 1 FROM pago_pendiente_proveedor
                   WHERE id = NEW.reabre_pago_id AND estado = 'PAGADO' AND proveedor_id = NEW.proveedor_id
                     AND concepto = NEW.concepto AND monto_centavos = NEW.monto_centavos AND vence = NEW.vence
                     AND compra_id IS NEW.compra_id))
BEGIN
	SELECT RAISE(ABORT, 'pago_pendiente_proveedor: solo se reabre un pagado, con sus mismos datos');
END;

CREATE TRIGGER pago_pendiente_proveedor_reabre_fijo BEFORE UPDATE ON pago_pendiente_proveedor
WHEN NEW.reabre_pago_id IS NOT OLD.reabre_pago_id
BEGIN
	SELECT RAISE(ABORT, 'pago_pendiente_proveedor: la reapertura no cambia');
END;
