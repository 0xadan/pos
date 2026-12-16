-- 0054_stock_opcional: stock opcional por producto o categoría (T-PC6-04).
-- Documento maestro RF-19, RN-05, RNF-14, 7.2. Cantidades en milésimas (1000 = 1 unidad o 1 kg).
-- 1) producto.controla_stock, producto.stock_milesimas y categoria.controla_stock (por defecto 0).
-- 2) movimiento_stock: tabla de registro de solo agregado (propuesta 0046, ADR 0071).
-- 3) El saldo (producto.stock_milesimas) solo lo mueve un movimiento: saldo = Σ delta.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE producto ADD COLUMN controla_stock INTEGER NOT NULL DEFAULT 0 CHECK (controla_stock IN (0, 1));
ALTER TABLE producto ADD COLUMN stock_milesimas INTEGER NOT NULL DEFAULT 0
	CHECK (stock_milesimas BETWEEN -1000000000000000 AND 1000000000000000);
ALTER TABLE categoria ADD COLUMN controla_stock INTEGER NOT NULL DEFAULT 0 CHECK (controla_stock IN (0, 1));

CREATE TABLE movimiento_stock (
	id                       INTEGER PRIMARY KEY CHECK (id > 0),
	producto_id              INTEGER NOT NULL REFERENCES producto (id),
	tipo                     TEXT    NOT NULL CHECK (tipo IN ('VENTA', 'DEVOLUCION', 'COMPRA', 'AJUSTE')),
	item_venta_id            INTEGER REFERENCES item_venta (id),
	devolucion_id            INTEGER REFERENCES devolucion (id),
	compra_id                INTEGER REFERENCES compra (id),
	delta_milesimas          INTEGER NOT NULL CHECK (delta_milesimas <> 0),
	stock_anterior_milesimas INTEGER NOT NULL
		CHECK (stock_anterior_milesimas BETWEEN -1000000000000000 AND 1000000000000000),
	stock_nuevo_milesimas    INTEGER NOT NULL
		CHECK (stock_nuevo_milesimas BETWEEN -1000000000000000 AND 1000000000000000),
	usuario_id               INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id           INTEGER REFERENCES dispositivo (id),
	motivo                   TEXT,
	clave_solicitud          TEXT,
	created_at               TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (stock_nuevo_milesimas = stock_anterior_milesimas + delta_milesimas),
	CHECK (
		(tipo = 'VENTA' AND item_venta_id IS NOT NULL AND devolucion_id IS NULL AND compra_id IS NULL
			AND motivo IS NULL AND clave_solicitud IS NULL)
		OR (tipo = 'DEVOLUCION' AND item_venta_id IS NOT NULL AND devolucion_id IS NOT NULL AND compra_id IS NULL
			AND motivo IS NULL AND clave_solicitud IS NULL)
		OR (tipo = 'COMPRA' AND item_venta_id IS NULL AND devolucion_id IS NULL AND compra_id IS NOT NULL
			AND motivo IS NULL AND clave_solicitud IS NULL)
		OR (tipo = 'AJUSTE' AND item_venta_id IS NULL AND devolucion_id IS NULL AND compra_id IS NULL
			AND motivo IS NOT NULL AND length(motivo) BETWEEN 1 AND 200
			AND clave_solicitud IS NOT NULL AND length(clave_solicitud) >= 1)
	)
) STRICT;

CREATE INDEX movimiento_stock_producto ON movimiento_stock (producto_id, id);

-- Idempotencia por origen.
CREATE UNIQUE INDEX movimiento_stock_venta ON movimiento_stock (item_venta_id) WHERE tipo = 'VENTA';
CREATE UNIQUE INDEX movimiento_stock_devolucion ON movimiento_stock (devolucion_id, item_venta_id) WHERE tipo = 'DEVOLUCION';
CREATE UNIQUE INDEX movimiento_stock_compra ON movimiento_stock (compra_id, producto_id) WHERE tipo = 'COMPRA';
CREATE UNIQUE INDEX movimiento_stock_ajuste ON movimiento_stock (clave_solicitud) WHERE tipo = 'AJUSTE';

-- Solo agregado.
CREATE TRIGGER movimiento_stock_sin_reemplazo BEFORE INSERT ON movimiento_stock
WHEN EXISTS (SELECT 1 FROM movimiento_stock WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'movimiento_stock: no se reemplaza');
END;

CREATE TRIGGER movimiento_stock_sin_update BEFORE UPDATE ON movimiento_stock
BEGIN
	SELECT RAISE(ABORT, 'movimiento_stock: solo agregado');
END;

CREATE TRIGGER movimiento_stock_sin_delete BEFORE DELETE ON movimiento_stock
BEGIN
	SELECT RAISE(ABORT, 'movimiento_stock: solo agregado');
END;

-- Saldo = Σ movimientos: el anterior tiene que ser el saldo actual y el nuevo lo reemplaza.
CREATE TRIGGER movimiento_stock_encadenado BEFORE INSERT ON movimiento_stock
WHEN NEW.stock_anterior_milesimas IS NOT (SELECT stock_milesimas FROM producto WHERE id = NEW.producto_id)
BEGIN
	SELECT RAISE(ABORT, 'movimiento_stock: el saldo anterior no coincide con el del producto');
END;

CREATE TRIGGER movimiento_stock_saldo AFTER INSERT ON movimiento_stock
BEGIN
	UPDATE producto SET stock_milesimas = NEW.stock_nuevo_milesimas WHERE id = NEW.producto_id;
END;

-- Guardia: un UPDATE directo del saldo, sin un movimiento que lo respalde, aborta.
CREATE TRIGGER producto_stock_solo_por_movimiento BEFORE UPDATE OF stock_milesimas ON producto
WHEN NEW.stock_milesimas IS NOT OLD.stock_milesimas
  AND NOT EXISTS (SELECT 1 FROM (SELECT stock_anterior_milesimas AS ant, stock_nuevo_milesimas AS nue
                                 FROM movimiento_stock WHERE producto_id = OLD.id ORDER BY id DESC LIMIT 1)
                  WHERE ant = OLD.stock_milesimas AND nue = NEW.stock_milesimas)
BEGIN
	SELECT RAISE(ABORT, 'producto: el stock solo se mueve con un movimiento');
END;

CREATE TRIGGER producto_sin_stock_inicial BEFORE INSERT ON producto
WHEN NEW.stock_milesimas <> 0
BEGIN
	SELECT RAISE(ABORT, 'producto: nace sin stock');
END;
