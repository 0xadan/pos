-- 0132_boleta_de_compra_anulada: una compra anulada no ocupa la foto de su boleta (RF-65): la misma se vuelve a
-- cargar bien. Sigue habiendo una sola compra vigente por foto. El índice único de 0044 no puede mirar
-- compra_anulacion, así que la regla pasa a un trigger (compra es de solo agregado: alcanza con el alta).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

DROP INDEX compra_archivo_unico;

CREATE INDEX compra_archivo ON compra (archivo_path) WHERE archivo_path IS NOT NULL;

CREATE TRIGGER compra_archivo_unico BEFORE INSERT ON compra
WHEN NEW.archivo_path IS NOT NULL AND EXISTS (
	SELECT 1 FROM compra c WHERE c.archivo_path = NEW.archivo_path
	  AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = c.id))
BEGIN
	SELECT RAISE(ABORT, 'UNIQUE constraint failed: compra.archivo_path');
END;
