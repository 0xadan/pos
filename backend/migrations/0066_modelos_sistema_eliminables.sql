-- 0066_modelos_sistema_eliminables: los modelos que trae el sistema se pueden eliminar y volver a poner (RF-15, RF-16,
-- ADR 0082, propuesta 0068). Etiquetas: los de fábrica (0064) admiten la baja y la vuelta; la clásica y los subidos
-- siguen igual (la clásica no se da de baja; la baja de un subido es final). Carteles: los modelos fijos se dibujan en la
-- pantalla, así que acá solo se guarda cuáles están eliminados y cuál se usa siempre.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

DROP TRIGGER modelo_etiqueta_fabrica_fija;
CREATE TRIGGER modelo_etiqueta_fabrica_fija BEFORE UPDATE ON modelo_etiqueta
WHEN NEW.fabrica IS NOT OLD.fabrica
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta: la clave de fábrica no cambia');
END;

DROP TRIGGER modelo_etiqueta_baja_final;
CREATE TRIGGER modelo_etiqueta_baja_final BEFORE UPDATE ON modelo_etiqueta
WHEN (OLD.activo = 0 AND NEW.activo = 1 AND OLD.fabrica IS NULL) OR (OLD.svg IS NULL AND NEW.activo = 0)
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta: la baja es final y la clásica no se da de baja');
END;

CREATE TABLE modelo_cartel_fijo (
	clave      TEXT    PRIMARY KEY NOT NULL CHECK (clave IN ('precio_gigante', 'semana', 'estrella', 'antes_ahora', 'cinta',
		'verduleria', 'dos_por_uno', 'combo', 'precio', 'porcentaje', 'pesable', 'segunda_al_50', 'fiambreria', 'solo_hoy', 'condicion')),
	activo     INTEGER NOT NULL CHECK (activo IN (0, 1)),
	updated_at TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

INSERT INTO modelo_cartel_fijo (clave, activo, updated_at)
SELECT value, 1, strftime('%Y-%m-%dT%H:%M:%fZ', 'now') FROM json_each('["precio_gigante","semana","estrella","antes_ahora","cinta","verduleria","dos_por_uno","combo","precio","porcentaje","pesable","segunda_al_50","fiambreria","solo_hoy","condicion"]');

CREATE TRIGGER modelo_cartel_fijo_sin_delete BEFORE DELETE ON modelo_cartel_fijo
BEGIN
	SELECT RAISE(ABORT, 'modelo_cartel_fijo no se borra');
END;

-- El modelo de cartel que se usa siempre: una sola fila, con uno fijo, uno subido o ninguno (el último usado).
CREATE TABLE modelo_cartel_predeterminado (
	id               INTEGER PRIMARY KEY CHECK (id = 1),
	clave            TEXT    REFERENCES modelo_cartel_fijo (clave),
	modelo_cartel_id INTEGER REFERENCES modelo_cartel (id),
	updated_at       TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (clave IS NULL OR modelo_cartel_id IS NULL)
) STRICT;

INSERT INTO modelo_cartel_predeterminado (id, updated_at) VALUES (1, strftime('%Y-%m-%dT%H:%M:%fZ', 'now'));
