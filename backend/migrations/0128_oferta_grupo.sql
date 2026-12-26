-- 0128_oferta_grupo: ofertas para todo un grupo de precio (RF-14, RF-93, RN-18, propuesta 0144). Solo las de precio y
-- por cantidad. oferta_item sigue teniendo un renglón por producto, así la caja, los solapes y los informes no cambian;
-- los triggers lo mantienen igual al grupo mientras la oferta no esté terminada. Una terminada conserva los que tuvo.
-- Sin REFERENCES: un grupo vacío se borra y su id no se reutiliza (0061, AUTOINCREMENT).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE oferta ADD COLUMN grupo_precio_id INTEGER CHECK (grupo_precio_id IS NULL OR (grupo_precio_id > 0 AND tipo IN ('PRECIO', 'CANTIDAD')));

CREATE INDEX oferta_grupo_precio ON oferta (grupo_precio_id) WHERE grupo_precio_id IS NOT NULL;

-- Sale del grupo: sale de sus ofertas. El último se queda, para que la oferta nunca quede sin productos.
CREATE TRIGGER producto_sale_oferta_grupo AFTER UPDATE OF grupo_precio_id ON producto
WHEN OLD.grupo_precio_id IS NOT NULL AND NEW.grupo_precio_id IS NOT OLD.grupo_precio_id
BEGIN
	DELETE FROM oferta_item
	WHERE producto_id = NEW.id
	  AND oferta_id IN (SELECT id FROM oferta WHERE grupo_precio_id = OLD.grupo_precio_id AND estado <> 'FINALIZADA')
	  AND EXISTS (SELECT 1 FROM oferta_item otro WHERE otro.oferta_id = oferta_item.oferta_id AND otro.producto_id <> NEW.id);
END;

-- Entra al grupo: entra en sus ofertas, y se va el que había quedado último sin ser ya del grupo.
CREATE TRIGGER producto_entra_oferta_grupo AFTER UPDATE OF grupo_precio_id ON producto
WHEN NEW.grupo_precio_id IS NOT NULL AND NEW.grupo_precio_id IS NOT OLD.grupo_precio_id
BEGIN
	INSERT OR IGNORE INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol)
	SELECT id, NEW.id, 1000, 'ITEM' FROM oferta WHERE grupo_precio_id = NEW.grupo_precio_id AND estado <> 'FINALIZADA';
	DELETE FROM oferta_item
	WHERE oferta_id IN (SELECT id FROM oferta WHERE grupo_precio_id = NEW.grupo_precio_id AND estado <> 'FINALIZADA')
	  AND producto_id NOT IN (SELECT id FROM producto WHERE grupo_precio_id = NEW.grupo_precio_id);
END;
