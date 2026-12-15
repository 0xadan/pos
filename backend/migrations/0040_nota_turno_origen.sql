-- 0040_nota_turno_origen: turno abierto al escribir la nota (T-PC4-08, RF-91; maestro 7.2,
-- CAJA_TURNO ||--o{ NOTA_TURNO). NULL si no había turno abierto. Las notas anteriores
-- quedan en NULL. Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE nota_turno ADD COLUMN turno_origen_id INTEGER REFERENCES caja_turno (id);

-- El origen tampoco cambia: se reemplaza el disparador de 0037 sumándolo.
DROP TRIGGER nota_turno_inmutable;
CREATE TRIGGER nota_turno_inmutable BEFORE UPDATE ON nota_turno
WHEN NEW.id IS NOT OLD.id
  OR NEW.texto IS NOT OLD.texto
  OR NEW.creada_por IS NOT OLD.creada_por
  OR NEW.dispositivo_id IS NOT OLD.dispositivo_id
  OR NEW.turno_origen_id IS NOT OLD.turno_origen_id
  OR NEW.creada_en IS NOT OLD.creada_en
  OR OLD.hecha_por IS NOT NULL
BEGIN
	SELECT RAISE(ABORT, 'nota_turno: solo se marca hecha, una vez');
END;
