-- 0060_modelo_cartel: modelos de cartel de oferta del Dueño para la Epson 80 mm (T-DIS-14, RF-16,
-- propuesta 0060, ADR 0078). Tabla aparte de modelo_etiqueta (ADR 0078: no se toca la tabla, los
-- índices ni los triggers de 0059). Guarda el SVG ya validado y re-serializado por el servidor.
-- Solo agregado: sin DELETE; nombre, svg, alto_px y created_at no cambian; la baja (activo 1 -> 0)
-- es final. cola_cartel suma el modelo con el que se armó el cartel (NULL = modelo fijo), que no
-- cambia, y solo va con una oferta (la lista de ofertas no usa modelos subidos).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE modelo_cartel (
	id         INTEGER PRIMARY KEY CHECK (id > 0),
	nombre     TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 60),
	svg        TEXT    NOT NULL CHECK (length(CAST(svg AS BLOB)) BETWEEN 1 AND 262144),
	alto_px    INTEGER NOT NULL CHECK (alto_px BETWEEN 1 AND 4000),
	activo     INTEGER NOT NULL CHECK (activo IN (0, 1)),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- Un nombre por modelo activo (sin distinguir mayúsculas, tildadas incluidas, como modelo_etiqueta).
CREATE UNIQUE INDEX modelo_cartel_nombre_activo ON modelo_cartel (
	lower(replace(replace(replace(replace(replace(replace(replace(nombre,
	'Á', 'á'), 'É', 'é'), 'Í', 'í'), 'Ó', 'ó'), 'Ú', 'ú'), 'Ñ', 'ñ'), 'Ü', 'ü'))
) WHERE activo = 1;

-- Solo INSERT: un INSERT OR REPLACE no puede pisar una fila.
CREATE TRIGGER modelo_cartel_sin_reemplazo BEFORE INSERT ON modelo_cartel
WHEN EXISTS (SELECT 1 FROM modelo_cartel WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'modelo_cartel no se reemplaza');
END;

-- Respaldo del tope de 20 modelos activos (el servicio cuenta en la misma transacción).
CREATE TRIGGER modelo_cartel_tope BEFORE INSERT ON modelo_cartel
WHEN NEW.activo = 1 AND (SELECT count(*) FROM modelo_cartel WHERE activo = 1) >= 20
BEGIN
	SELECT RAISE(ABORT, 'modelo_cartel: hay 20 modelos activos');
END;

CREATE TRIGGER modelo_cartel_sin_delete BEFORE DELETE ON modelo_cartel
BEGIN
	SELECT RAISE(ABORT, 'modelo_cartel no se borra');
END;

CREATE TRIGGER modelo_cartel_inmutable BEFORE UPDATE ON modelo_cartel
WHEN NEW.id IS NOT OLD.id
  OR NEW.nombre IS NOT OLD.nombre
  OR NEW.svg IS NOT OLD.svg
  OR NEW.alto_px IS NOT OLD.alto_px
  OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'modelo_cartel: el modelo no se edita, se sube otro');
END;

CREATE TRIGGER modelo_cartel_baja_final BEFORE UPDATE ON modelo_cartel
WHEN OLD.activo = 0 AND NEW.activo = 1
BEGIN
	SELECT RAISE(ABORT, 'modelo_cartel: la baja es final');
END;

-- El cartel de la cola recuerda su modelo subido (entra en la versión, ADR 0078).
ALTER TABLE cola_cartel ADD COLUMN modelo_cartel_id INTEGER REFERENCES modelo_cartel (id);

CREATE TRIGGER cola_cartel_modelo_inmutable BEFORE UPDATE ON cola_cartel
WHEN NEW.modelo_cartel_id IS NOT OLD.modelo_cartel_id
BEGIN
	SELECT RAISE(ABORT, 'cola_cartel: el modelo del cartel no cambia');
END;

CREATE TRIGGER cola_cartel_modelo_con_oferta BEFORE INSERT ON cola_cartel
WHEN NEW.modelo_cartel_id IS NOT NULL AND NEW.oferta_id IS NULL
BEGIN
	SELECT RAISE(ABORT, 'cola_cartel: un modelo subido va solo con una oferta');
END;
