-- 0037_nota_turno: notas para el turno siguiente (T-PC4-08, RF-91, CP-72).
-- Una nota es un texto corto (hasta 200 caracteres) que ve quien abre el turno.
-- Sigue apareciendo hasta que alguien la marca hecha; ahí quedan su usuario y la
-- hora. Las notas no se borran: el único cambio permitido es marcarla hecha, una
-- sola vez. Fechas: TEXT en UTC 2006-01-02T15:04:05.000Z.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE nota_turno (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	texto          TEXT    NOT NULL CHECK (length(texto) BETWEEN 1 AND 200),
	creada_por     INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id INTEGER REFERENCES dispositivo (id),
	creada_en      TEXT    NOT NULL CHECK (creada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	hecha_por      INTEGER REFERENCES usuario (id),
	hecha_en       TEXT CHECK (hecha_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((hecha_por IS NULL) = (hecha_en IS NULL))
) STRICT;

-- Las pendientes se leen en cada apertura de turno.
CREATE INDEX nota_turno_pendientes ON nota_turno (id) WHERE hecha_por IS NULL;

CREATE TRIGGER nota_turno_sin_reemplazo BEFORE INSERT ON nota_turno
WHEN EXISTS (SELECT 1 FROM nota_turno WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'nota_turno no se reemplaza');
END;

CREATE TRIGGER nota_turno_sin_delete BEFORE DELETE ON nota_turno
BEGIN
	SELECT RAISE(ABORT, 'nota_turno no se borra');
END;

-- Solo se puede pasar de pendiente a hecha; el texto y el origen no cambian.
CREATE TRIGGER nota_turno_inmutable BEFORE UPDATE ON nota_turno
WHEN NEW.id IS NOT OLD.id
  OR NEW.texto IS NOT OLD.texto
  OR NEW.creada_por IS NOT OLD.creada_por
  OR NEW.dispositivo_id IS NOT OLD.dispositivo_id
  OR NEW.creada_en IS NOT OLD.creada_en
  OR OLD.hecha_por IS NOT NULL
BEGIN
	SELECT RAISE(ABORT, 'nota_turno: solo se marca hecha, una vez');
END;
