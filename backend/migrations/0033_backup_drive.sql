-- 0033_backup_drive: backup del Cierre Z en Google Drive (T-PC4-03, RF-25, RN-07, ADR 0051).
-- backup: registro inmutable (solo agregado) del backup local de cada Z.
-- backup_subida: cola técnica de la subida a Drive (no es una de las 4 máquinas de 7.4); sin DELETE.
-- drive_conexion: configuración, fila única. Los tokens viven cifrados en `secreto`.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z.

CREATE TABLE backup (
	id          INTEGER PRIMARY KEY,
	turno_id    INTEGER NOT NULL UNIQUE REFERENCES caja_turno (id),
	origen      TEXT NOT NULL CHECK (origen IN ('CIERRE_Z')),
	estado      TEXT NOT NULL CHECK (estado IN ('CREADO', 'FALLIDO', 'SIN_FRASE')),
	archivo     TEXT CHECK (archivo IS NULL OR (length(archivo) BETWEEN 1 AND 255 AND archivo NOT GLOB '*/*')),
	tamano_bytes INTEGER CHECK (tamano_bytes IS NULL OR tamano_bytes >= 0),
	sha256      TEXT CHECK (sha256 IS NULL OR (length(sha256) = 64 AND sha256 NOT GLOB '*[^0-9a-f]*')),
	error       TEXT CHECK (error IS NULL OR error IN ('fallo_crear', 'sin_frase')),
	created_at  TEXT NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((estado = 'CREADO') = (archivo IS NOT NULL AND tamano_bytes IS NOT NULL AND sha256 IS NOT NULL)),
	CHECK (estado = 'CREADO' OR (archivo IS NULL AND tamano_bytes IS NULL AND sha256 IS NULL))
) STRICT;

-- INSERT OR REPLACE no dispara los triggers de DELETE: se corta antes.
CREATE TRIGGER backup_sin_reemplazo BEFORE INSERT ON backup
WHEN EXISTS (SELECT 1 FROM backup WHERE id = NEW.id OR turno_id = NEW.turno_id)
BEGIN
	SELECT RAISE(ABORT, 'backup es de solo agregado');
END;

CREATE TRIGGER backup_sin_update BEFORE UPDATE ON backup
BEGIN
	SELECT RAISE(ABORT, 'backup es de solo agregado');
END;

CREATE TRIGGER backup_sin_delete BEFORE DELETE ON backup
BEGIN
	SELECT RAISE(ABORT, 'backup es de solo agregado');
END;

CREATE TABLE backup_subida (
	backup_id         INTEGER NOT NULL PRIMARY KEY REFERENCES backup (id),
	estado            TEXT NOT NULL CHECK (estado IN ('PENDIENTE', 'SUBIENDO', 'SUBIDO', 'ERROR')),
	drive_file_id     TEXT CHECK (drive_file_id IS NULL OR length(drive_file_id) BETWEEN 1 AND 256),
	intentos          INTEGER NOT NULL DEFAULT 0 CHECK (intentos >= 0),
	proximo_intento   TEXT CHECK (proximo_intento IS NULL OR proximo_intento GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	ultimo_intento_en TEXT CHECK (ultimo_intento_en IS NULL OR ultimo_intento_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	ultimo_error      TEXT CHECK (ultimo_error IS NULL OR ultimo_error IN
	                  ('sin_red', 'limite', 'servidor', 'drive_lleno', 'archivo_faltante', 'archivo_alterado', 'rechazado')),
	subido_en         TEXT CHECK (subido_en IS NULL OR subido_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at        TEXT NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at        TEXT NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((estado = 'SUBIDO') = (subido_en IS NOT NULL AND drive_file_id IS NOT NULL))
) STRICT;

CREATE INDEX backup_subida_pendiente ON backup_subida (proximo_intento) WHERE estado = 'PENDIENTE';

-- Solo se encola un backup CREADO.
CREATE TRIGGER backup_subida_solo_creado BEFORE INSERT ON backup_subida
WHEN NOT EXISTS (SELECT 1 FROM backup WHERE id = NEW.backup_id AND estado = 'CREADO')
BEGIN
	SELECT RAISE(ABORT, 'solo se encola un backup CREADO');
END;

CREATE TRIGGER backup_subida_sin_delete BEFORE DELETE ON backup_subida
BEGIN
	SELECT RAISE(ABORT, 'backup_subida es de solo agregado');
END;

CREATE TRIGGER backup_subida_sin_cambiar_backup BEFORE UPDATE OF backup_id ON backup_subida
WHEN NEW.backup_id <> OLD.backup_id
BEGIN
	SELECT RAISE(ABORT, 'backup_subida: backup_id no cambia');
END;

CREATE TRIGGER backup_subida_subido_final BEFORE UPDATE ON backup_subida
WHEN OLD.estado = 'SUBIDO'
BEGIN
	SELECT RAISE(ABORT, 'backup_subida: SUBIDO es final');
END;

CREATE TRIGGER backup_subida_id_inmutable BEFORE UPDATE OF drive_file_id ON backup_subida
WHEN OLD.drive_file_id IS NOT NULL AND NEW.drive_file_id IS NOT NULL AND NEW.drive_file_id <> OLD.drive_file_id
BEGIN
	SELECT RAISE(ABORT, 'backup_subida: drive_file_id no cambia una vez puesto');
END;

CREATE TABLE drive_conexion (
	id           INTEGER NOT NULL PRIMARY KEY CHECK (id = 1),
	estado       TEXT NOT NULL CHECK (estado IN ('DESCONECTADA', 'CONECTADA', 'REAUTORIZAR')),
	carpeta_id   TEXT CHECK (carpeta_id IS NULL OR length(carpeta_id) BETWEEN 1 AND 256),
	conectada_en TEXT CHECK (conectada_en IS NULL OR conectada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at   TEXT NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

INSERT INTO drive_conexion (id, estado, updated_at) VALUES (1, 'DESCONECTADA', strftime('%Y-%m-%dT%H:%M:%fZ', 'now'));
