-- 0117_faltante_anotado: «Se acabó», lo que alguien anotó que falta (T-NUE-136, RF-18, propuesta 0129, ADR 0118).
-- La marca no guarda si sigue vigente: se calcula (sin quitar, menos de 30 días y sin una compra posterior sin anular
-- con ese producto). No se borra: el único cambio permitido es quitarla, una sola vez.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE faltante_anotado (
	id          INTEGER PRIMARY KEY CHECK (id > 0),
	producto_id INTEGER NOT NULL REFERENCES producto (id),
	usuario_id  INTEGER NOT NULL REFERENCES usuario (id),
	quitado_por INTEGER REFERENCES usuario (id),
	quitado_en  TEXT CHECK (quitado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((quitado_por IS NULL) = (quitado_en IS NULL))
) STRICT;

-- Las que nadie quitó, por fecha: se leen al buscar, en la consulta de precio y en Reposición.
CREATE INDEX faltante_anotado_sin_quitar ON faltante_anotado (created_at) WHERE quitado_en IS NULL;

CREATE TRIGGER faltante_anotado_sin_reemplazo BEFORE INSERT ON faltante_anotado
WHEN EXISTS (SELECT 1 FROM faltante_anotado WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'faltante_anotado no se reemplaza');
END;

CREATE TRIGGER faltante_anotado_sin_delete BEFORE DELETE ON faltante_anotado
BEGIN
	SELECT RAISE(ABORT, 'faltante_anotado no se borra');
END;

CREATE TRIGGER faltante_anotado_inmutable BEFORE UPDATE ON faltante_anotado
WHEN NEW.id IS NOT OLD.id
  OR NEW.producto_id IS NOT OLD.producto_id
  OR NEW.usuario_id IS NOT OLD.usuario_id
  OR NEW.created_at IS NOT OLD.created_at
  OR OLD.quitado_en IS NOT NULL
BEGIN
	SELECT RAISE(ABORT, 'faltante_anotado: solo se quita, una vez');
END;
