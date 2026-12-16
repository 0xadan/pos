-- 0052_asistente_borradores: asistente IA, borradores (T-PC6-09, tanda 1).
-- Documento maestro 7.2, RF-83, RN-24, ADR 0058.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z, controlado con CHECK.
-- asistente_adjunto y lectura_boleta_revision son tablas de registro: solo agregado.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- Foto de boleta adjunta a un pedido del Dueño: un adjunto por mensaje (los bytes viven en disco).
CREATE TABLE asistente_adjunto (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	conversacion_id INTEGER NOT NULL REFERENCES asistente_conversacion (id),
	mensaje_id      INTEGER NOT NULL UNIQUE REFERENCES asistente_mensaje (id),
	tipo            TEXT    NOT NULL CHECK (tipo IN ('BOLETA')),
	proveedor_id    INTEGER NOT NULL REFERENCES proveedor (id),
	mime            TEXT    NOT NULL CHECK (mime IN ('image/jpeg', 'image/png')),
	bytes           INTEGER NOT NULL CHECK (bytes BETWEEN 1 AND 10485760),
	sha256          TEXT    NOT NULL CHECK (length(sha256) = 64 AND sha256 NOT GLOB '*[^0-9a-f]*'),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER asistente_adjunto_sin_reemplazo BEFORE INSERT ON asistente_adjunto
WHEN EXISTS (SELECT 1 FROM asistente_adjunto WHERE id = NEW.id OR mensaje_id = NEW.mensaje_id)
BEGIN
	SELECT RAISE(ABORT, 'asistente_adjunto es de solo agregado');
END;
CREATE TRIGGER asistente_adjunto_sin_update BEFORE UPDATE ON asistente_adjunto
BEGIN
	SELECT RAISE(ABORT, 'asistente_adjunto es de solo agregado');
END;
CREATE TRIGGER asistente_adjunto_sin_delete BEFORE DELETE ON asistente_adjunto
BEGIN
	SELECT RAISE(ABORT, 'asistente_adjunto es de solo agregado');
END;

-- Un paso por número y por mensaje (el gancho y el bucle pueden cruzarse).
CREATE UNIQUE INDEX asistente_paso_mensaje_numero ON asistente_paso (mensaje_id, numero);

-- Etiquetas encoladas por el asistente: origen y paso van juntos.
ALTER TABLE cola_etiqueta ADD COLUMN origen TEXT NOT NULL DEFAULT 'MANUAL' CHECK (origen IN ('MANUAL', 'ASISTENTE'));
ALTER TABLE cola_etiqueta ADD COLUMN asistente_paso_id INTEGER REFERENCES asistente_paso (id);

CREATE TRIGGER cola_etiqueta_origen_coherente BEFORE INSERT ON cola_etiqueta
WHEN (NEW.origen = 'ASISTENTE') <> (NEW.asistente_paso_id IS NOT NULL)
BEGIN
	SELECT RAISE(ABORT, 'cola_etiqueta: origen ASISTENTE y paso van juntos');
END;

-- Única transición: (MANUAL, sin paso) -> (ASISTENTE, con paso); después no cambia.
CREATE TRIGGER cola_etiqueta_origen_inmutable BEFORE UPDATE ON cola_etiqueta
WHEN NOT ((NEW.origen IS OLD.origen AND NEW.asistente_paso_id IS OLD.asistente_paso_id)
	OR (OLD.origen = 'MANUAL' AND OLD.asistente_paso_id IS NULL
		AND NEW.origen = 'ASISTENTE' AND NEW.asistente_paso_id IS NOT NULL))
BEGIN
	SELECT RAISE(ABORT, 'cola_etiqueta: origen y paso no cambian');
END;

-- oferta.asistente_paso_id (0039) no tiene REFERENCES: se guarda con triggers.
CREATE TRIGGER oferta_paso_insert BEFORE INSERT ON oferta
WHEN NEW.asistente_paso_id IS NOT NULL
  AND (NEW.origen <> 'ASISTENTE' OR NOT EXISTS (SELECT 1 FROM asistente_paso WHERE id = NEW.asistente_paso_id))
BEGIN
	SELECT RAISE(ABORT, 'oferta: paso del asistente inválido');
END;

-- El paso se fija una sola vez, en una oferta ASISTENTE y con un paso existente.
CREATE TRIGGER oferta_paso_update BEFORE UPDATE ON oferta
WHEN NEW.asistente_paso_id IS NOT OLD.asistente_paso_id
  AND (OLD.asistente_paso_id IS NOT NULL OR NEW.origen <> 'ASISTENTE'
	OR NOT EXISTS (SELECT 1 FROM asistente_paso WHERE id = NEW.asistente_paso_id))
BEGIN
	SELECT RAISE(ABORT, 'oferta: paso del asistente inválido');
END;

CREATE TRIGGER oferta_origen_inmutable BEFORE UPDATE ON oferta
WHEN NEW.origen IS NOT OLD.origen
BEGIN
	SELECT RAISE(ABORT, 'oferta: el origen no cambia');
END;

-- Lectura de boleta nacida de un adjunto del asistente (lectura_boleta ya es de solo agregado).
ALTER TABLE lectura_boleta ADD COLUMN asistente_adjunto_id INTEGER REFERENCES asistente_adjunto (id);

-- Líneas (JSON, hasta 512 KiB) que el Dueño revisa antes de cargar la compra.
CREATE TABLE lectura_boleta_revision (
	lectura_id  INTEGER PRIMARY KEY REFERENCES lectura_boleta (id),
	lineas_json TEXT    NOT NULL CHECK (json_valid(lineas_json) AND length(CAST(lineas_json AS BLOB)) <= 524288),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER lectura_boleta_revision_sin_reemplazo BEFORE INSERT ON lectura_boleta_revision
WHEN EXISTS (SELECT 1 FROM lectura_boleta_revision WHERE lectura_id = NEW.lectura_id)
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta_revision es de solo agregado');
END;
CREATE TRIGGER lectura_boleta_revision_sin_update BEFORE UPDATE ON lectura_boleta_revision
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta_revision es de solo agregado');
END;
CREATE TRIGGER lectura_boleta_revision_sin_delete BEFORE DELETE ON lectura_boleta_revision
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta_revision es de solo agregado');
END;
