-- 0012_devolucion_items: líneas de cada devolución de venta (T-PC1-22).
-- RF-64, RN-08, RNF-12, RNF-15. Las devoluciones anteriores no se rellenan.
-- devolucion_item es una tabla de registro de solo agregado.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE devolucion_item (
	id                 INTEGER PRIMARY KEY CHECK (id > 0),
	devolucion_id      INTEGER NOT NULL REFERENCES devolucion (id),
	item_venta_id      INTEGER NOT NULL REFERENCES item_venta (id),
	cantidad_milesimas INTEGER NOT NULL CHECK (cantidad_milesimas > 0),
	monto_centavos     INTEGER NOT NULL CHECK (monto_centavos BETWEEN -10000000000 AND 10000000000),
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (devolucion_id, item_venta_id)
) STRICT;

CREATE INDEX devolucion_item_item ON devolucion_item (item_venta_id);

-- La consulta de ítems busca, por cada uno, si tiene un ajuste.
CREATE INDEX item_venta_ajustado ON item_venta (item_ajustado_id) WHERE item_ajustado_id IS NOT NULL;

CREATE TRIGGER devolucion_item_sin_reemplazo BEFORE INSERT ON devolucion_item
WHEN EXISTS (SELECT 1 FROM devolucion_item
	WHERE id = NEW.id OR (devolucion_id = NEW.devolucion_id AND item_venta_id = NEW.item_venta_id))
BEGIN
	SELECT RAISE(ABORT, 'devolucion_item es de solo agregado');
END;

CREATE TRIGGER devolucion_item_sin_update BEFORE UPDATE ON devolucion_item
BEGIN
	SELECT RAISE(ABORT, 'devolucion_item es de solo agregado');
END;

CREATE TRIGGER devolucion_item_sin_delete BEFORE DELETE ON devolucion_item
BEGIN
	SELECT RAISE(ABORT, 'devolucion_item es de solo agregado');
END;
