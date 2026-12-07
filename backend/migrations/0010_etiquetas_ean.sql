-- 0010_etiquetas_ean: caché de la API de códigos y cola de etiquetas (T-PC1-20).
-- Documento maestro 7.2 (CACHE_EAN, COLA_ETIQUETA), RF-12, RF-13, RF-15,
-- RNF-14, RNF-15, ADR 0021.
-- cache_ean es una caché (admite upsert; no es tabla de registro).
-- cola_etiqueta no se borra: PENDIENTE -> IMPRESA | DESCARTADA (finales).
-- created_at/updated_at de cola_etiqueta siguen la convención de las
-- migraciones previas (ADR 0021).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE cache_ean (
	codigo         TEXT NOT NULL PRIMARY KEY CHECK (length(codigo) BETWEEN 1 AND 20),
	fuente         TEXT NOT NULL CHECK (length(fuente) BETWEEN 1 AND 40),
	respuesta_json TEXT NOT NULL CHECK (json_valid(respuesta_json) AND length(CAST(respuesta_json AS BLOB)) <= 16384),
	consultado_en  TEXT NOT NULL CHECK (consultado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TABLE cola_etiqueta (
	id          INTEGER PRIMARY KEY CHECK (id > 0),
	producto_id INTEGER NOT NULL REFERENCES producto (id),
	motivo      TEXT    NOT NULL CHECK (motivo IN ('AUMENTO_MASIVO', 'PRECIO_MANUAL', 'MANUAL')),
	estado      TEXT    NOT NULL CHECK (estado IN ('PENDIENTE', 'IMPRESA', 'DESCARTADA')),
	impresa_en  TEXT    CHECK (impresa_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at  TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((estado = 'IMPRESA') = (impresa_en IS NOT NULL))
) STRICT;

-- Una sola etiqueta PENDIENTE por producto (hueco 14).
CREATE UNIQUE INDEX cola_etiqueta_pendiente ON cola_etiqueta (producto_id) WHERE estado = 'PENDIENTE';
CREATE INDEX cola_etiqueta_estado ON cola_etiqueta (estado, created_at, id);

-- REPLACE borra antes de insertar (y sin recursive_triggers no dispara el
-- trigger de DELETE): se rechaza antes del INSERT.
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
