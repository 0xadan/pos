-- 0113_modelo_cartel_estante: la tira de estante «Estante», para cualquier oferta de precio (RF-16, propuesta 0134,
-- ADR 0119). Se rehacen las dos tablas de 0066 porque SQLite no deja cambiar un CHECK; las filas se copian tal cual (los
-- modelos eliminados y el que se usa siempre no cambian) y «Estante» entra activo.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE modelo_cartel_fijo_nueva (
	clave      TEXT    PRIMARY KEY NOT NULL CHECK (clave IN ('precio_gigante', 'semana', 'estrella', 'antes_ahora', 'cinta',
		'estante', 'verduleria', 'dos_por_uno', 'combo', 'precio', 'porcentaje', 'pesable', 'segunda_al_50', 'fiambreria', 'solo_hoy', 'condicion')),
	activo     INTEGER NOT NULL CHECK (activo IN (0, 1)),
	updated_at TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

INSERT INTO modelo_cartel_fijo_nueva (clave, activo, updated_at) SELECT clave, activo, updated_at FROM modelo_cartel_fijo;
INSERT INTO modelo_cartel_fijo_nueva (clave, activo, updated_at) VALUES ('estante', 1, strftime('%Y-%m-%dT%H:%M:%fZ', 'now'));

CREATE TABLE modelo_cartel_predeterminado_nueva (
	id               INTEGER PRIMARY KEY CHECK (id = 1),
	clave            TEXT    REFERENCES modelo_cartel_fijo_nueva (clave),
	modelo_cartel_id INTEGER REFERENCES modelo_cartel (id),
	updated_at       TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (clave IS NULL OR modelo_cartel_id IS NULL)
) STRICT;

INSERT INTO modelo_cartel_predeterminado_nueva (id, clave, modelo_cartel_id, updated_at)
	SELECT id, clave, modelo_cartel_id, updated_at FROM modelo_cartel_predeterminado;

DROP TABLE modelo_cartel_predeterminado;
DROP TABLE modelo_cartel_fijo;
ALTER TABLE modelo_cartel_fijo_nueva RENAME TO modelo_cartel_fijo;
ALTER TABLE modelo_cartel_predeterminado_nueva RENAME TO modelo_cartel_predeterminado;

-- El mismo trigger de 0066.
CREATE TRIGGER modelo_cartel_fijo_sin_delete BEFORE DELETE ON modelo_cartel_fijo
BEGIN
	SELECT RAISE(ABORT, 'modelo_cartel_fijo no se borra');
END;
