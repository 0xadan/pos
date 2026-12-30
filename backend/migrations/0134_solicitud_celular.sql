-- 0134_solicitud_celular: claves de los pedidos de precio y de alta que hace un celular (T-AND1-02, RF-23). El corte de
-- señal hace que el celular repita el pedido: la clave hace que se aplique una sola vez. Solo agregado.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE solicitud_celular (
	id                    INTEGER PRIMARY KEY CHECK (id > 0),
	clave_solicitud       TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	tipo                  TEXT    NOT NULL CHECK (tipo IN ('PRECIO', 'ALTA')),
	producto_id           INTEGER NOT NULL REFERENCES producto (id),
	-- SHA-256 en hexadecimal de los datos pedidos: la misma clave con otros datos se rechaza.
	huella                TEXT    NOT NULL CHECK (length(huella) = 64),
	-- NULL en un alta.
	precio_antes_centavos INTEGER CHECK (precio_antes_centavos >= 0),
	precio_centavos       INTEGER NOT NULL CHECK (precio_centavos >= 0),
	etiqueta_id           INTEGER REFERENCES cola_etiqueta (id),
	usuario_id            INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id        INTEGER NOT NULL REFERENCES dispositivo (id),
	created_at            TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (tipo = 'PRECIO' OR precio_antes_centavos IS NULL)
) STRICT;

-- REPLACE borra antes de insertar (y sin recursive_triggers no dispara el trigger de DELETE): se rechaza antes del INSERT.
CREATE TRIGGER solicitud_celular_alta BEFORE INSERT ON solicitud_celular
BEGIN
	SELECT RAISE(ABORT, 'solicitud_celular es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM solicitud_celular WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud);
END;
CREATE TRIGGER solicitud_celular_sin_update BEFORE UPDATE ON solicitud_celular
BEGIN
	SELECT RAISE(ABORT, 'solicitud_celular es de solo agregado');
END;
CREATE TRIGGER solicitud_celular_sin_delete BEFORE DELETE ON solicitud_celular
BEGIN
	SELECT RAISE(ABORT, 'solicitud_celular es de solo agregado');
END;
