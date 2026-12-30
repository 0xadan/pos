-- 0137_encargado_vista_simple: rol ENCARGADO y vista simple (RF-99, RN-30, ADR 0147). Autor y clave de solicitud de las
-- ofertas y pedidos que se arman en el celular.
-- usuario se rehace con el mismo nombre (nunca RENAME): las claves foráneas de las hijas se controlan al COMMIT.
PRAGMA defer_foreign_keys = ON;

CREATE TABLE usuario_0137 AS SELECT * FROM usuario;
DROP TABLE usuario;

CREATE TABLE usuario (
	id                INTEGER PRIMARY KEY,
	nombre            TEXT    NOT NULL,
	rol               TEXT    NOT NULL CHECK (rol IN ('DUENO', 'CAJERO', 'ENCARGADO')),
	pin_hash          TEXT,
	intentos_fallidos INTEGER NOT NULL DEFAULT 0 CHECK (intentos_fallidos >= 0),
	bloqueado_hasta   TEXT CHECK (bloqueado_hasta GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	activo            INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at        TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at        TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at        TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	puede_descuentos   INTEGER NOT NULL DEFAULT 0 CHECK (puede_descuentos IN (0, 1)),
	puede_abrir_cajon  INTEGER NOT NULL DEFAULT 0 CHECK (puede_abrir_cajon IN (0, 1)),
	puede_devoluciones INTEGER NOT NULL DEFAULT 0 CHECK (puede_devoluciones IN (0, 1)),
	ultimo_ingreso     TEXT,
	vista_simple       INTEGER NOT NULL DEFAULT 0 CHECK (vista_simple IN (0, 1)),
	CHECK (rol <> 'ENCARGADO' OR (puede_descuentos = 0 AND puede_abrir_cajon = 0 AND puede_devoluciones = 0))
) STRICT;

INSERT INTO usuario (id, nombre, rol, pin_hash, intentos_fallidos, bloqueado_hasta, activo, created_at, updated_at, deleted_at,
	puede_descuentos, puede_abrir_cajon, puede_devoluciones, ultimo_ingreso)
SELECT id, nombre, rol, pin_hash, intentos_fallidos, bloqueado_hasta, activo, created_at, updated_at, deleted_at,
	puede_descuentos, puede_abrir_cajon, puede_devoluciones, ultimo_ingreso FROM usuario_0137;

DROP TABLE usuario_0137;

ALTER TABLE oferta ADD COLUMN armada_por_usuario_id INTEGER REFERENCES usuario (id);
ALTER TABLE oferta ADD COLUMN clave_solicitud TEXT CHECK (length(clave_solicitud) BETWEEN 1 AND 100);
ALTER TABLE oferta ADD COLUMN huella_solicitud TEXT CHECK (length(huella_solicitud) = 64);
CREATE UNIQUE INDEX oferta_clave_solicitud ON oferta (clave_solicitud) WHERE clave_solicitud IS NOT NULL;

ALTER TABLE pedido_proveedor ADD COLUMN clave_solicitud TEXT CHECK (length(clave_solicitud) BETWEEN 1 AND 100);
ALTER TABLE pedido_proveedor ADD COLUMN huella_solicitud TEXT CHECK (length(huella_solicitud) = 64);
CREATE UNIQUE INDEX pedido_proveedor_clave_solicitud ON pedido_proveedor (clave_solicitud) WHERE clave_solicitud IS NOT NULL;
