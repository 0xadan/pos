-- 0144_conteo_stock: contar el stock con el celular y corregirlo todo junto (T-AND3-05, RF-97, propuesta 0185).
-- Mientras no se aplica, no mueve nada. Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE conteo_stock (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	-- NULL: abierto.
	cierre         TEXT             CHECK (cierre IN ('APLICADO', 'DESCARTADO')),
	cerrado_por    INTEGER          REFERENCES usuario (id),
	-- El Dueño que puso el PIN.
	autorizado_por INTEGER          REFERENCES usuario (id),
	cerrado_en     TEXT             CHECK (cerrado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((cierre IS NULL) = (cerrado_por IS NULL)),
	CHECK ((cierre IS NULL) = (cerrado_en IS NULL)),
	CHECK ((cierre IS 'APLICADO') = (autorizado_por IS NOT NULL))
) STRICT;

-- Uno solo abierto: con dos, el mismo producto se corregiría dos veces.
CREATE UNIQUE INDEX conteo_stock_abierto ON conteo_stock ((1)) WHERE cierre IS NULL;

CREATE TRIGGER conteo_stock_alta BEFORE INSERT ON conteo_stock
BEGIN
	SELECT RAISE(ABORT, 'conteo_stock: no se pisa un conteo')
	WHERE EXISTS (SELECT 1 FROM conteo_stock WHERE id = NEW.id OR (cierre IS NULL AND NEW.cierre IS NULL));
END;
-- Lo único que cambia es el cierre, una vez.
CREATE TRIGGER conteo_stock_update BEFORE UPDATE ON conteo_stock
WHEN OLD.cierre IS NOT NULL OR NEW.cierre IS NULL
	OR NEW.id <> OLD.id OR NEW.usuario_id <> OLD.usuario_id OR NEW.created_at <> OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'conteo_stock: solo se puede cerrar, una vez');
END;
CREATE TRIGGER conteo_stock_sin_delete BEFORE DELETE ON conteo_stock
BEGIN
	SELECT RAISE(ABORT, 'conteo_stock no se borra');
END;

-- Cada vez que se anotó un producto. Vale el último renglón de cada uno.
CREATE TABLE conteo_stock_renglon (
	id                 INTEGER PRIMARY KEY CHECK (id > 0),
	conteo_id          INTEGER NOT NULL REFERENCES conteo_stock (id),
	producto_id        INTEGER NOT NULL REFERENCES producto (id),
	clave_solicitud    TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	-- CONTAR: hay esto. SUMAR: hay esto más que lo ya contado (o menos). SACAR: no va en el conteo.
	modo               TEXT    NOT NULL CHECK (modo IN ('CONTAR', 'SUMAR', 'SACAR')),
	cantidad_milesimas INTEGER NOT NULL,
	-- Cuánto hay en total; NULL si se sacó.
	contado_milesimas  INTEGER          CHECK (contado_milesimas BETWEEN 0 AND 1000000000),
	-- Lo que decía el sistema al contarlo. SUMAR conserva el de antes: corrige la misma cuenta.
	sistema_milesimas  INTEGER NOT NULL,
	-- El último movimiento de stock del producto al contarlo; 0 si no tenía.
	tras_movimiento_id INTEGER NOT NULL CHECK (tras_movimiento_id >= 0),
	usuario_id         INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id     INTEGER NOT NULL REFERENCES dispositivo (id),
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((modo = 'SACAR') = (contado_milesimas IS NULL))
) STRICT;

CREATE INDEX conteo_stock_renglon_producto ON conteo_stock_renglon (conteo_id, producto_id, id);

CREATE TRIGGER conteo_stock_renglon_alta BEFORE INSERT ON conteo_stock_renglon
BEGIN
	SELECT RAISE(ABORT, 'conteo_stock_renglon es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM conteo_stock_renglon WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud);
	SELECT RAISE(ABORT, 'conteo_stock_renglon: el conteo está cerrado')
	WHERE EXISTS (SELECT 1 FROM conteo_stock WHERE id = NEW.conteo_id AND cierre IS NOT NULL);
END;
CREATE TRIGGER conteo_stock_renglon_sin_update BEFORE UPDATE ON conteo_stock_renglon
BEGIN
	SELECT RAISE(ABORT, 'conteo_stock_renglon es de solo agregado');
END;
CREATE TRIGGER conteo_stock_renglon_sin_delete BEFORE DELETE ON conteo_stock_renglon
BEGIN
	SELECT RAISE(ABORT, 'conteo_stock_renglon es de solo agregado');
END;
