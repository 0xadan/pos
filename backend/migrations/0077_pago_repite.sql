-- 0077_pago_repite: pagos de la agenda que se repiten todos los meses (T-NUE-07, RF-43).
-- 1) repite_dia: NULL = no se repite; si no, el día del mes en que vence (se guarda para que un 31 no quede
--    en 28 después de febrero).
-- 2) origen_id: el pago mensual del que nació este; a lo sumo uno por origen.
-- Las dos columnas se fijan al insertar y no cambian.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE pago_pendiente_proveedor ADD COLUMN repite_dia INTEGER
	CHECK (repite_dia IS NULL OR repite_dia BETWEEN 1 AND 31);

ALTER TABLE pago_pendiente_proveedor ADD COLUMN origen_id INTEGER REFERENCES pago_pendiente_proveedor (id);

CREATE UNIQUE INDEX pago_pendiente_proveedor_origen ON pago_pendiente_proveedor (origen_id) WHERE origen_id IS NOT NULL;

CREATE TRIGGER pago_pendiente_proveedor_repite_fijo BEFORE UPDATE ON pago_pendiente_proveedor
WHEN NEW.repite_dia IS NOT OLD.repite_dia OR NEW.origen_id IS NOT OLD.origen_id
BEGIN
	SELECT RAISE(ABORT, 'pago_pendiente_proveedor: la repetición no cambia');
END;
