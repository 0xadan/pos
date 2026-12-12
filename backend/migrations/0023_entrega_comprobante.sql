-- 0023_entrega_comprobante: red de seguridad para la entrega del comprobante (T-PC3-06, RF-55, RN-13, ADR 0043).
-- La entrega (IMPRESO, DIGITAL, RECHAZADO) solo existe con CAE y, una vez puesta, nunca vuelve a NULL: se sobrescribe.
-- No se toca 0019: comprobante_fiscal_inmutable no menciona `entrega` ni `updated_at`. Solo hacia adelante.
CREATE TRIGGER comprobante_fiscal_entrega BEFORE UPDATE OF entrega ON comprobante_fiscal
WHEN (NEW.entrega IS NOT NULL AND NEW.cae IS NULL)
  OR (OLD.entrega IS NOT NULL AND NEW.entrega IS NULL)
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: la entrega solo existe con CAE y no vuelve a vacía');
END;
