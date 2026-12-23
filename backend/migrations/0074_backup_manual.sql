-- 0074_backup_manual: «Hacer copia ahora» (RF-25, RN-07) es una copia sin turno. Se rehacen las dos tablas porque
-- SQLite no deja cambiar un CHECK ni un NOT NULL; las filas se copian tal cual (mismos ids) y no se pierde nada.
-- La hija se copia y se borra antes que la madre; al renombrar, SQLite actualiza la referencia sola.

CREATE TABLE backup_nueva (
	id          INTEGER PRIMARY KEY,
	turno_id    INTEGER UNIQUE REFERENCES caja_turno (id),
	origen      TEXT NOT NULL CHECK (origen IN ('CIERRE_Z', 'MANUAL')),
	estado      TEXT NOT NULL CHECK (estado IN ('CREADO', 'FALLIDO', 'SIN_FRASE')),
	archivo     TEXT CHECK (archivo IS NULL OR (length(archivo) BETWEEN 1 AND 255 AND archivo NOT GLOB '*/*')),
	tamano_bytes INTEGER CHECK (tamano_bytes IS NULL OR tamano_bytes >= 0),
	sha256      TEXT CHECK (sha256 IS NULL OR (length(sha256) = 64 AND sha256 NOT GLOB '*[^0-9a-f]*')),
	error       TEXT CHECK (error IS NULL OR error IN ('fallo_crear', 'sin_frase')),
	created_at  TEXT NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((estado = 'CREADO') = (archivo IS NOT NULL AND tamano_bytes IS NOT NULL AND sha256 IS NOT NULL)),
	CHECK (estado = 'CREADO' OR (archivo IS NULL AND tamano_bytes IS NULL AND sha256 IS NULL)),
	CHECK ((origen = 'CIERRE_Z') = (turno_id IS NOT NULL))
) STRICT;

INSERT INTO backup_nueva (id, turno_id, origen, estado, archivo, tamano_bytes, sha256, error, created_at)
	SELECT id, turno_id, origen, estado, archivo, tamano_bytes, sha256, error, created_at FROM backup;

CREATE TABLE backup_subida_nueva (
	backup_id         INTEGER NOT NULL PRIMARY KEY REFERENCES backup_nueva (id),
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

INSERT INTO backup_subida_nueva (backup_id, estado, drive_file_id, intentos, proximo_intento, ultimo_intento_en, ultimo_error,
	subido_en, created_at, updated_at)
	SELECT backup_id, estado, drive_file_id, intentos, proximo_intento, ultimo_intento_en, ultimo_error, subido_en,
		created_at, updated_at FROM backup_subida;

DROP TABLE backup_subida;
DROP TABLE backup;
ALTER TABLE backup_nueva RENAME TO backup;
ALTER TABLE backup_subida_nueva RENAME TO backup_subida;

-- Los mismos índice y triggers de 0033 y 0034.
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

CREATE INDEX backup_subida_pendiente ON backup_subida (proximo_intento) WHERE estado = 'PENDIENTE';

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
WHEN OLD.drive_file_id IS NOT NULL AND (
	(NEW.drive_file_id IS NOT NULL AND NEW.drive_file_id <> OLD.drive_file_id)
	OR (NEW.drive_file_id IS NULL AND OLD.estado NOT IN ('PENDIENTE', 'ERROR')))
BEGIN
	SELECT RAISE(ABORT, 'backup_subida: drive_file_id no cambia una vez puesto (solo vuelve a NULL en PENDIENTE o ERROR)');
END;
