-- 0141_anotacion_celular: lo que un celular anotó sin conexión con el local y ya se aplicó (T-AND2-05, RN-29, ADR 0151).
-- La clave hace que cada anotación se aplique una sola vez. Lo rechazado no se guarda: se puede reintentar.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE anotacion_celular (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	clave          TEXT    NOT NULL UNIQUE CHECK (length(clave) BETWEEN 1 AND 100),
	-- FALTANTE, ETIQUETA, COSTO_VISTO o NOTA. Sin lista cerrada: la compra encargada suma los suyos y los valida la app.
	tipo           TEXT    NOT NULL CHECK (length(tipo) BETWEEN 1 AND 40),
	-- SHA-256 en hexadecimal de lo anotado: la misma clave con otros datos se rechaza.
	huella         TEXT    NOT NULL CHECK (length(huella) = 64),
	-- Quién la anotó, según el celular; subida_por, quien estaba adentro cuando subió.
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	subida_por     INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id),
	anotada_en     TEXT    NOT NULL CHECK (anotada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- REPLACE borra antes de insertar (y sin recursive_triggers no dispara el trigger de DELETE): se rechaza antes del INSERT.
CREATE TRIGGER anotacion_celular_alta BEFORE INSERT ON anotacion_celular
BEGIN
	SELECT RAISE(ABORT, 'anotacion_celular es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM anotacion_celular WHERE id = NEW.id OR clave = NEW.clave);
END;
CREATE TRIGGER anotacion_celular_sin_update BEFORE UPDATE ON anotacion_celular
BEGIN
	SELECT RAISE(ABORT, 'anotacion_celular es de solo agregado');
END;
CREATE TRIGGER anotacion_celular_sin_delete BEFORE DELETE ON anotacion_celular
BEGIN
	SELECT RAISE(ABORT, 'anotacion_celular es de solo agregado');
END;
