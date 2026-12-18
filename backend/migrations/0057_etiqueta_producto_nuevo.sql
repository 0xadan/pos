-- 0057_etiqueta_producto_nuevo: motivo PRODUCTO_NUEVO en la cola de etiquetas (T-PC6-19).
-- RF-13, CP-74, propuesta 0049: el alta de un producto con precio, también la rápida
-- desde la caja, deja su etiqueta pendiente con motivo PRODUCTO_NUEVO.
-- SQLite no cambia un CHECK en el lugar: se rearma cola_etiqueta con el mismo contenido
-- (ids, estados y fechas intactos), los mismos índices y los mismos triggers de la 0010 y
-- la 0053. Ninguna tabla apunta a cola_etiqueta. DROP TABLE no dispara los triggers de
-- borrado y no se pierde ninguna fila.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE cola_etiqueta_nueva (
	id                INTEGER PRIMARY KEY CHECK (id > 0),
	producto_id       INTEGER NOT NULL REFERENCES producto (id),
	motivo            TEXT    NOT NULL CHECK (motivo IN ('AUMENTO_MASIVO', 'PRECIO_MANUAL', 'PRODUCTO_NUEVO', 'MANUAL')),
	estado            TEXT    NOT NULL CHECK (estado IN ('PENDIENTE', 'IMPRESA', 'DESCARTADA')),
	impresa_en        TEXT    CHECK (impresa_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at        TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at        TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	origen            TEXT    NOT NULL DEFAULT 'MANUAL' CHECK (origen IN ('MANUAL', 'ASISTENTE')),
	asistente_paso_id INTEGER REFERENCES asistente_paso (id),
	CHECK ((estado = 'IMPRESA') = (impresa_en IS NOT NULL))
) STRICT;

INSERT INTO cola_etiqueta_nueva (id, producto_id, motivo, estado, impresa_en, created_at, updated_at, origen, asistente_paso_id)
SELECT id, producto_id, motivo, estado, impresa_en, created_at, updated_at, origen, asistente_paso_id FROM cola_etiqueta;

DROP TABLE cola_etiqueta;
ALTER TABLE cola_etiqueta_nueva RENAME TO cola_etiqueta;

CREATE UNIQUE INDEX cola_etiqueta_pendiente ON cola_etiqueta (producto_id) WHERE estado = 'PENDIENTE';
CREATE INDEX cola_etiqueta_estado ON cola_etiqueta (estado, created_at, id);

CREATE TRIGGER cola_etiqueta_sin_reemplazo BEFORE INSERT ON cola_etiqueta
WHEN EXISTS (SELECT 1 FROM cola_etiqueta WHERE id = NEW.id)
  OR (NEW.estado = 'PENDIENTE' AND EXISTS (SELECT 1 FROM cola_etiqueta
	WHERE producto_id = NEW.producto_id AND estado = 'PENDIENTE'))
BEGIN
	SELECT RAISE(ABORT, 'cola_etiqueta no se reemplaza');
END;

CREATE TRIGGER cola_etiqueta_sin_delete BEFORE DELETE ON cola_etiqueta
BEGIN
	SELECT RAISE(ABORT, 'cola_etiqueta no se borra');
END;

CREATE TRIGGER cola_etiqueta_inmutable BEFORE UPDATE ON cola_etiqueta
WHEN NEW.id IS NOT OLD.id
  OR NEW.producto_id IS NOT OLD.producto_id
  OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'cola_etiqueta: id, producto y alta no cambian');
END;

CREATE TRIGGER cola_etiqueta_final BEFORE UPDATE ON cola_etiqueta
WHEN OLD.estado IN ('IMPRESA', 'DESCARTADA')
BEGIN
	SELECT RAISE(ABORT, 'cola_etiqueta: IMPRESA y DESCARTADA son finales');
END;

CREATE TRIGGER cola_etiqueta_origen_coherente BEFORE INSERT ON cola_etiqueta
WHEN (NEW.origen = 'ASISTENTE') <> (NEW.asistente_paso_id IS NOT NULL)
BEGIN
	SELECT RAISE(ABORT, 'cola_etiqueta: origen ASISTENTE y paso van juntos');
END;

CREATE TRIGGER cola_etiqueta_origen_inmutable BEFORE UPDATE ON cola_etiqueta
WHEN NOT ((NEW.origen IS OLD.origen AND NEW.asistente_paso_id IS OLD.asistente_paso_id)
	OR (OLD.origen = 'MANUAL' AND OLD.asistente_paso_id IS NULL
		AND NEW.origen = 'ASISTENTE' AND NEW.asistente_paso_id IS NOT NULL))
BEGIN
	SELECT RAISE(ABORT, 'cola_etiqueta: origen y paso no cambian');
END;
