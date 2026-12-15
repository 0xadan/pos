-- 0045_asistente: asistente IA de consultas (T-PC5-10, tanda 1).
-- Documento maestro 7.2 (ASISTENTE_CONVERSACION, ASISTENTE_MENSAJE, ASISTENTE_PASO),
-- RF-82, RN-24, ADR 0058.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z, controlado con CHECK.
-- Las tres tablas son de registro: no se modifican, no se borran ni se reemplazan.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- Una conversación del Dueño con el asistente, en un dispositivo.
CREATE TABLE asistente_conversacion (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- Pedido del Dueño (sin estado) o respuesta del asistente (con el resultado del pedido).
-- length() cuenta caracteres; el servicio acota el texto del pedido a 1000 y la respuesta a 4000.
CREATE TABLE asistente_mensaje (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	conversacion_id INTEGER NOT NULL REFERENCES asistente_conversacion (id),
	rol             TEXT    NOT NULL CHECK (rol IN ('DUENO', 'ASISTENTE')),
	texto           TEXT    NOT NULL CHECK (length(texto) BETWEEN 1 AND 20000),
	estado          TEXT    CHECK (estado IN ('RESPONDIDO', 'CORTADO_PASOS', 'CORTADO_TIEMPO', 'CANCELADO', 'SIN_CONEXION', 'CLAVE_RECHAZADA', 'RESPUESTA_INVALIDA')),
	modelo          TEXT    CHECK (modelo IS NULL OR length(modelo) BETWEEN 1 AND 64),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((rol = 'ASISTENTE') = (estado IS NOT NULL))
) STRICT;

CREATE INDEX asistente_mensaje_conversacion ON asistente_mensaje (conversacion_id, id);
-- El cupo diario cuenta pedidos por día local: (rol, created_at).
CREATE INDEX asistente_mensaje_rol_fecha ON asistente_mensaje (rol, created_at);

-- Cada función que pidió el modelo en un pedido: argumentos validados y resultado recortado.
CREATE TABLE asistente_paso (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	conversacion_id INTEGER NOT NULL REFERENCES asistente_conversacion (id),
	mensaje_id      INTEGER NOT NULL REFERENCES asistente_mensaje (id),
	numero          INTEGER NOT NULL CHECK (numero BETWEEN 1 AND 6),
	herramienta     TEXT    NOT NULL CHECK (length(herramienta) BETWEEN 1 AND 64),
	argumentos_json TEXT    NOT NULL CHECK (length(argumentos_json) <= 2048),
	estado          TEXT    NOT NULL CHECK (estado IN ('OK', 'RECHAZADA', 'ARGUMENTOS_INVALIDOS', 'ERROR')),
	resultado_json  TEXT    NOT NULL,
	filas           INTEGER NOT NULL CHECK (filas >= 0),
	recortado       INTEGER NOT NULL CHECK (recortado IN (0, 1)),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX asistente_paso_mensaje ON asistente_paso (mensaje_id, numero);

-- Solo agregado. El trigger de reemplazo frena INSERT OR REPLACE aunque la
-- conexión no tenga recursive_triggers.
CREATE TRIGGER asistente_conversacion_sin_reemplazo BEFORE INSERT ON asistente_conversacion
WHEN EXISTS (SELECT 1 FROM asistente_conversacion WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'asistente_conversacion es de solo agregado');
END;
CREATE TRIGGER asistente_conversacion_sin_update BEFORE UPDATE ON asistente_conversacion
BEGIN
	SELECT RAISE(ABORT, 'asistente_conversacion es de solo agregado');
END;
CREATE TRIGGER asistente_conversacion_sin_delete BEFORE DELETE ON asistente_conversacion
BEGIN
	SELECT RAISE(ABORT, 'asistente_conversacion es de solo agregado');
END;

CREATE TRIGGER asistente_mensaje_sin_reemplazo BEFORE INSERT ON asistente_mensaje
WHEN EXISTS (SELECT 1 FROM asistente_mensaje WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'asistente_mensaje es de solo agregado');
END;
CREATE TRIGGER asistente_mensaje_sin_update BEFORE UPDATE ON asistente_mensaje
BEGIN
	SELECT RAISE(ABORT, 'asistente_mensaje es de solo agregado');
END;
CREATE TRIGGER asistente_mensaje_sin_delete BEFORE DELETE ON asistente_mensaje
BEGIN
	SELECT RAISE(ABORT, 'asistente_mensaje es de solo agregado');
END;

CREATE TRIGGER asistente_paso_sin_reemplazo BEFORE INSERT ON asistente_paso
WHEN EXISTS (SELECT 1 FROM asistente_paso WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'asistente_paso es de solo agregado');
END;
CREATE TRIGGER asistente_paso_sin_update BEFORE UPDATE ON asistente_paso
BEGIN
	SELECT RAISE(ABORT, 'asistente_paso es de solo agregado');
END;
CREATE TRIGGER asistente_paso_sin_delete BEFORE DELETE ON asistente_paso
BEGIN
	SELECT RAISE(ABORT, 'asistente_paso es de solo agregado');
END;
