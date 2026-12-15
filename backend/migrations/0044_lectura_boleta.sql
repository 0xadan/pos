-- 0044_lectura_boleta: registro de las lecturas de boletas con IA (T-PC5-09, RN-24, RF-41;
-- ADR 0057, propuesta 0038: tablas fuera del documento maestro 7.2).
-- lectura_boleta guarda cada pedido antes de llamar al LLM; lectura_boleta_resultado, su resultado.
-- Las dos son de solo agregado (sin UPDATE, DELETE ni REPLACE). Fechas: TEXT en UTC
-- 2006-01-02T15:04:05.000Z.
-- Además, un índice único parcial sobre compra(archivo_path): una foto de boleta alimenta una
-- sola compra (el token es de un solo uso).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE lectura_boleta (
	id            INTEGER PRIMARY KEY CHECK (id > 0),
	boleta_token  TEXT    NOT NULL UNIQUE CHECK (length(boleta_token) > 0),
	proveedor_id  INTEGER NOT NULL REFERENCES proveedor (id),
	usuario_id    INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id),
	sha256_imagen TEXT    NOT NULL CHECK (length(sha256_imagen) = 64),
	funcion       TEXT    NOT NULL CHECK (length(funcion) > 0),
	modelo        TEXT    NOT NULL CHECK (length(modelo) > 0),
	fecha_hora    TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at    TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX lectura_boleta_fecha ON lectura_boleta (fecha_hora);
CREATE INDEX lectura_boleta_sha ON lectura_boleta (sha256_imagen);

CREATE TABLE lectura_boleta_resultado (
	lectura_id  INTEGER PRIMARY KEY REFERENCES lectura_boleta (id),
	codigo      TEXT    NOT NULL CHECK (length(codigo) > 0),
	lineas      INTEGER NOT NULL CHECK (lineas >= 0),
	descartadas INTEGER NOT NULL CHECK (descartadas >= 0),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- REPLACE borra antes de insertar (y sin recursive_triggers no dispara el trigger de DELETE):
-- se rechaza antes del INSERT.
CREATE TRIGGER lectura_boleta_sin_reemplazo BEFORE INSERT ON lectura_boleta
WHEN EXISTS (SELECT 1 FROM lectura_boleta WHERE id = NEW.id OR boleta_token = NEW.boleta_token)
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta es de solo agregado');
END;

CREATE TRIGGER lectura_boleta_sin_update BEFORE UPDATE ON lectura_boleta
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta es de solo agregado');
END;

CREATE TRIGGER lectura_boleta_sin_delete BEFORE DELETE ON lectura_boleta
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta es de solo agregado');
END;

CREATE TRIGGER lectura_boleta_resultado_sin_reemplazo BEFORE INSERT ON lectura_boleta_resultado
WHEN EXISTS (SELECT 1 FROM lectura_boleta_resultado WHERE lectura_id = NEW.lectura_id)
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta_resultado es de solo agregado');
END;

CREATE TRIGGER lectura_boleta_resultado_sin_update BEFORE UPDATE ON lectura_boleta_resultado
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta_resultado es de solo agregado');
END;

CREATE TRIGGER lectura_boleta_resultado_sin_delete BEFORE DELETE ON lectura_boleta_resultado
BEGIN
	SELECT RAISE(ABORT, 'lectura_boleta_resultado es de solo agregado');
END;

CREATE UNIQUE INDEX compra_archivo_unico ON compra (archivo_path) WHERE archivo_path IS NOT NULL;
