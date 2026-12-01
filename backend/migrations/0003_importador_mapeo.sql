-- 0003_importador_mapeo: tabla auxiliar para identificar en reimportaciones los
-- productos renumerados sin código de barras válido (T-PC1-06, ADR 0008).
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z.

CREATE TABLE importacion_mapeo (
	origen       TEXT    NOT NULL CHECK (length(origen) > 0),
	clave_origen TEXT    NOT NULL CHECK (length(clave_origen) > 0),
	producto_id  INTEGER NOT NULL REFERENCES producto (id),
	created_at   TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	PRIMARY KEY (origen, clave_origen)
) STRICT;

CREATE INDEX importacion_mapeo_producto ON importacion_mapeo (producto_id);
