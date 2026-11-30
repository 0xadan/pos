-- 0001_inicial: usuarios, dispositivos, outbox y auditoría (T-PC1-03).
-- Documento maestro 7.2, RN-21, RF-46, RNF-08, RNF-14.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z, controlado con CHECK
-- (en las columnas que admiten NULL, el CHECK deja pasar el NULL).
-- Solo agregado: los triggers *_sin_reemplazo frenan INSERT OR REPLACE aunque la
-- conexión no tenga recursive_triggers.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- USUARIO (solo esquema; el Dueño y el PIN llegan en T-PC1-04). Maestro: borrado lógico.
CREATE TABLE usuario (
	id                INTEGER PRIMARY KEY,
	nombre            TEXT    NOT NULL,
	rol               TEXT    NOT NULL CHECK (rol IN ('DUENO', 'CAJERO')),
	pin_hash          TEXT,
	intentos_fallidos INTEGER NOT NULL DEFAULT 0 CHECK (intentos_fallidos >= 0),
	bloqueado_hasta   TEXT CHECK (bloqueado_hasta GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	activo            INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at        TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at        TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at        TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- DISPOSITIVO: la caja de la PC, el visor y, más adelante, la PWA. Maestro: borrado lógico.
CREATE TABLE dispositivo (
	id         INTEGER PRIMARY KEY,
	nombre     TEXT    NOT NULL,
	tipo       TEXT    NOT NULL CHECK (tipo IN ('CAJA', 'VISOR', 'PWA')),
	token_hash TEXT,
	ultimo_uso TEXT CHECK (ultimo_uso GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	activo     INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE UNIQUE INDEX dispositivo_token_hash ON dispositivo (token_hash) WHERE token_hash IS NOT NULL;

INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
VALUES ('Caja PC', 'CAJA', 1,
	strftime('%Y-%m-%dT%H:%M:%fZ', 'now'),
	strftime('%Y-%m-%dT%H:%M:%fZ', 'now'));

-- OUTBOX (RNF-08): registro; cambia de estado, nunca se borra.
CREATE TABLE outbox (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	evento          TEXT    NOT NULL,
	payload_json    TEXT    NOT NULL CHECK (json_valid(payload_json)),
	estado          TEXT    NOT NULL DEFAULT 'PENDIENTE'
	                        CHECK (estado IN ('PENDIENTE', 'EN_PROCESO', 'PROCESADO', 'ERROR')),
	intentos        INTEGER NOT NULL DEFAULT 0 CHECK (intentos >= 0),
	proximo_intento TEXT    NOT NULL CHECK (proximo_intento GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	ultimo_error    TEXT,
	procesado_en    TEXT CHECK (procesado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((estado = 'PROCESADO') = (procesado_en IS NOT NULL))
) STRICT;

CREATE INDEX outbox_pendientes ON outbox (proximo_intento, id) WHERE estado = 'PENDIENTE';

CREATE TRIGGER outbox_sin_reemplazo BEFORE INSERT ON outbox
WHEN EXISTS (SELECT 1 FROM outbox WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'outbox es de solo agregado');
END;

CREATE TRIGGER outbox_sin_delete BEFORE DELETE ON outbox
BEGIN
	SELECT RAISE(ABORT, 'outbox es de solo agregado');
END;

CREATE TRIGGER outbox_inmutable BEFORE UPDATE ON outbox
WHEN NEW.id IS NOT OLD.id
  OR NEW.evento IS NOT OLD.evento
  OR NEW.payload_json IS NOT OLD.payload_json
  OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'outbox: id, evento, payload y created_at no cambian');
END;

CREATE TRIGGER outbox_procesado_final BEFORE UPDATE ON outbox
WHEN OLD.estado = 'PROCESADO'
BEGIN
	SELECT RAISE(ABORT, 'outbox: un evento PROCESADO no cambia');
END;

-- LOG_AUDITORIA (RN-21, RF-46): solo agregado, ni UPDATE ni DELETE.
CREATE TABLE log_auditoria (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por INTEGER REFERENCES usuario (id),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id),
	accion         TEXT    NOT NULL,
	entidad        TEXT    NOT NULL,
	entidad_id     INTEGER,
	detalle_json   TEXT    NOT NULL DEFAULT '{}' CHECK (json_valid(detalle_json)),
	fecha_hora     TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER log_auditoria_sin_reemplazo BEFORE INSERT ON log_auditoria
WHEN EXISTS (SELECT 1 FROM log_auditoria WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'log_auditoria es de solo agregado');
END;

CREATE TRIGGER log_auditoria_sin_update BEFORE UPDATE ON log_auditoria
BEGIN
	SELECT RAISE(ABORT, 'log_auditoria es de solo agregado');
END;

CREATE TRIGGER log_auditoria_sin_delete BEFORE DELETE ON log_auditoria
BEGIN
	SELECT RAISE(ABORT, 'log_auditoria es de solo agregado');
END;
