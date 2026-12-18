-- 0059_modelo_etiqueta: modelos de etiqueta del Dueño (T-PC6-21, RF-15, CP-76).
-- Tabla modelo_etiqueta (7.2): la clásica (id 1, svg NULL) viene sembrada; los modelos
-- subidos guardan el SVG ya validado y re-serializado por el servidor. Solo agregado:
-- sin DELETE, y nombre, svg, alto_px, para_pesables y created_at no cambian. Dar de baja
-- (activo 1 -> 0) es final. La clásica no se da de baja. cola_etiqueta no cambia (D1).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE modelo_etiqueta (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	nombre         TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 60),
	svg            TEXT    CHECK (length(CAST(svg AS BLOB)) <= 262144),
	alto_px        INTEGER CHECK (alto_px BETWEEN 1 AND 4000),
	para_pesables  INTEGER NOT NULL CHECK (para_pesables IN (0, 1)),
	predeterminado INTEGER NOT NULL CHECK (predeterminado IN (0, 1)),
	activo         INTEGER NOT NULL CHECK (activo IN (0, 1)),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at     TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((svg IS NULL) = (alto_px IS NULL)),
	CHECK (predeterminado = 0 OR activo = 1)
) STRICT;

-- Una sola clásica, un solo predeterminado y un nombre por modelo activo (sin distinguir
-- mayúsculas, tildadas incluidas: lower() de SQLite solo conoce ASCII).
CREATE UNIQUE INDEX modelo_etiqueta_una_clasica ON modelo_etiqueta ((svg IS NULL)) WHERE svg IS NULL;
CREATE UNIQUE INDEX modelo_etiqueta_un_predeterminado ON modelo_etiqueta (predeterminado) WHERE predeterminado = 1;
CREATE UNIQUE INDEX modelo_etiqueta_nombre_activo ON modelo_etiqueta (
	lower(replace(replace(replace(replace(replace(replace(replace(nombre,
	'Á', 'á'), 'É', 'é'), 'Í', 'í'), 'Ó', 'ó'), 'Ú', 'ú'), 'Ñ', 'ñ'), 'Ü', 'ü'))
) WHERE activo = 1;

INSERT INTO modelo_etiqueta (id, nombre, svg, alto_px, para_pesables, predeterminado, activo, created_at, updated_at)
VALUES (1, 'Etiqueta clásica', NULL, NULL, 1, 1, 1, '2026-12-18T00:00:00.000Z', '2026-12-18T00:00:00.000Z');

-- Solo INSERT: un INSERT OR REPLACE no puede pisar una fila.
CREATE TRIGGER modelo_etiqueta_sin_reemplazo BEFORE INSERT ON modelo_etiqueta
WHEN EXISTS (SELECT 1 FROM modelo_etiqueta WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta no se reemplaza');
END;

-- Respaldo del tope de 20 modelos subidos activos (el servicio cuenta en la misma transacción).
CREATE TRIGGER modelo_etiqueta_tope BEFORE INSERT ON modelo_etiqueta
WHEN NEW.svg IS NOT NULL AND NEW.activo = 1
  AND (SELECT count(*) FROM modelo_etiqueta WHERE svg IS NOT NULL AND activo = 1) >= 20
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta: hay 20 modelos activos');
END;

CREATE TRIGGER modelo_etiqueta_sin_delete BEFORE DELETE ON modelo_etiqueta
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta no se borra');
END;

CREATE TRIGGER modelo_etiqueta_inmutable BEFORE UPDATE ON modelo_etiqueta
WHEN NEW.id IS NOT OLD.id
  OR NEW.nombre IS NOT OLD.nombre
  OR NEW.svg IS NOT OLD.svg
  OR NEW.alto_px IS NOT OLD.alto_px
  OR NEW.para_pesables IS NOT OLD.para_pesables
  OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta: el modelo no se edita, se sube otro');
END;

-- La baja es final y la clásica no se da de baja.
CREATE TRIGGER modelo_etiqueta_baja_final BEFORE UPDATE ON modelo_etiqueta
WHEN (OLD.activo = 0 AND NEW.activo = 1) OR (OLD.svg IS NULL AND NEW.activo = 0)
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta: la baja es final y la clásica no se da de baja');
END;
