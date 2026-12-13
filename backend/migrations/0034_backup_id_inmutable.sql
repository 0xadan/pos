-- T-PC4-03: el drive_file_id de una subida solo vuelve a NULL en PENDIENTE o ERROR
-- (nunca con una subida en vuelo). Reemplaza el trigger de 0033 hacia adelante.
DROP TRIGGER backup_subida_id_inmutable;

CREATE TRIGGER backup_subida_id_inmutable BEFORE UPDATE OF drive_file_id ON backup_subida
WHEN OLD.drive_file_id IS NOT NULL AND (
	(NEW.drive_file_id IS NOT NULL AND NEW.drive_file_id <> OLD.drive_file_id)
	OR (NEW.drive_file_id IS NULL AND OLD.estado NOT IN ('PENDIENTE', 'ERROR')))
BEGIN
	SELECT RAISE(ABORT, 'backup_subida: drive_file_id no cambia una vez puesto (solo vuelve a NULL en PENDIENTE o ERROR)');
END;
