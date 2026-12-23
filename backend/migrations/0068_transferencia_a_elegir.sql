-- 0068_transferencia_a_elegir: pagos por transferencia hechos a mano que pueden ser más de un cobro recibido ya facturado
-- (T-PC6-22, RN-23.3, RN-04, ADR 0084, propuesta 0071). Mientras no se elige, su factura espera.
-- Se resuelve al vincular un cobro (pago.id_externo) o al decir que no es ninguno (ninguna_en).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE transferencia_a_elegir (
	pago_id    INTEGER PRIMARY KEY REFERENCES pago (id),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	ninguna_en TEXT    CHECK (ninguna_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- De solo agregado: lo único que cambia es ninguna_en, una vez.
CREATE TRIGGER transferencia_a_elegir_alta BEFORE INSERT ON transferencia_a_elegir
WHEN NEW.ninguna_en IS NOT NULL OR EXISTS (SELECT 1 FROM transferencia_a_elegir WHERE pago_id = NEW.pago_id)
BEGIN
	SELECT RAISE(ABORT, 'transferencia_a_elegir es de solo agregado');
END;

CREATE TRIGGER transferencia_a_elegir_cambio BEFORE UPDATE ON transferencia_a_elegir
WHEN OLD.ninguna_en IS NOT NULL OR NEW.ninguna_en IS NULL OR NEW.pago_id IS NOT OLD.pago_id OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'transferencia_a_elegir: solo se resuelve una vez');
END;

CREATE TRIGGER transferencia_a_elegir_sin_delete BEFORE DELETE ON transferencia_a_elegir
BEGIN
	SELECT RAISE(ABORT, 'transferencia_a_elegir es de solo agregado');
END;
