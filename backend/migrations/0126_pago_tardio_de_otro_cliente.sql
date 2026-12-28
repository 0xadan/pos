-- 0126_pago_tardio_de_otro_cliente: un pago QR que llegó tarde se puede unir al cobro que ya se le anotó a mano a otro
-- cliente (RN-03, propuesta 0139, ADR 0128). Solo al resolver el tardío; lo demás sigue siendo del mismo cliente.
DROP TRIGGER intento_cc_pago_propio;
CREATE TRIGGER intento_cc_pago_propio BEFORE UPDATE OF pago_id ON intento_cobro_cc
WHEN NEW.pago_id IS NOT NULL AND OLD.pago_id IS NULL AND NOT EXISTS (
	SELECT 1 FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id
	WHERE p.id = NEW.pago_id AND p.cuenta_cobro_id = NEW.cuenta_cobro_id
		AND (m.cliente_id = NEW.cliente_id OR (OLD.tardio = 'PENDIENTE' AND NEW.tardio = 'ANOTADO' AND p.aprobado_manual = 1))
		AND p.id_externo IS NOT NULL AND p.medio = CASE NEW.medio WHEN 'QR' THEN 'QR' ELSE 'TARJETA' END)
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro_cc: el pago es de otro cobro');
END;
