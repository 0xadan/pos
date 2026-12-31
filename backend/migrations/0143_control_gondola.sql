-- 0143_control_gondola: cada vez que alguien miró con el celular si el cartel de un producto dice el precio del sistema
-- (T-AND3-04, RF-96, propuesta 0184). El último de cada producto dice hace cuánto no se mira.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE control_gondola (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	producto_id     INTEGER NOT NULL REFERENCES producto (id),
	-- 1: el cartel decía ese precio. 0: estaba mal, y se mandó a hacer la etiqueta.
	coincide        INTEGER NOT NULL CHECK (coincide IN (0, 1)),
	-- El que mostró el celular; por kilo en un pesable. Sin conexión puede ser uno viejo.
	precio_centavos INTEGER NOT NULL CHECK (precio_centavos > 0),
	usuario_id      INTEGER NOT NULL REFERENCES usuario (id),
	controlado_en   TEXT    NOT NULL CHECK (controlado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX control_gondola_producto ON control_gondola (producto_id, controlado_en);

-- REPLACE borra antes de insertar (y sin recursive_triggers no dispara el trigger de DELETE): se rechaza antes del INSERT.
CREATE TRIGGER control_gondola_alta BEFORE INSERT ON control_gondola
BEGIN
	SELECT RAISE(ABORT, 'control_gondola es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM control_gondola WHERE id = NEW.id);
END;
CREATE TRIGGER control_gondola_sin_update BEFORE UPDATE ON control_gondola
BEGIN
	SELECT RAISE(ABORT, 'control_gondola es de solo agregado');
END;
CREATE TRIGGER control_gondola_sin_delete BEFORE DELETE ON control_gondola
BEGIN
	SELECT RAISE(ABORT, 'control_gondola es de solo agregado');
END;
