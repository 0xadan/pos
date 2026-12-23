-- 0069_diseno_publicacion: diseños guardados de la pieza de WhatsApp (T-PC6-22, RF-57, ADR 0089).
-- Es configuración del Dueño: se dan de baja (activo = 0), nunca se borran. nombre_clave es el nombre en
-- minúsculas, único entre los activos. producto_ids es la lista JSON de las fotos extra del catálogo.
CREATE TABLE diseno_publicacion (
	id           INTEGER PRIMARY KEY CHECK (id > 0),
	nombre       TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 40),
	nombre_clave TEXT    NOT NULL,
	plantilla    TEXT    NOT NULL CHECK (length(plantilla) BETWEEN 1 AND 40),
	colores      TEXT    NOT NULL DEFAULT '' CHECK (length(colores) <= 60),
	formato      TEXT    NOT NULL DEFAULT '' CHECK (length(formato) <= 20),
	texto        TEXT    NOT NULL DEFAULT '' CHECK (length(texto) <= 1000),
	producto_ids TEXT    NOT NULL DEFAULT '[]' CHECK (json_valid(producto_ids)),
	activo       INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at   TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at   TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE UNIQUE INDEX diseno_publicacion_nombre ON diseno_publicacion (nombre_clave) WHERE activo = 1;

CREATE TRIGGER diseno_publicacion_sin_delete BEFORE DELETE ON diseno_publicacion
BEGIN
	SELECT RAISE(ABORT, 'diseno_publicacion no se borra: se da de baja');
END;
