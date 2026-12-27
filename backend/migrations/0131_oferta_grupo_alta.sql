-- 0131_oferta_grupo_alta: un producto que se da de alta ya dentro de un grupo entra en las ofertas del grupo (RF-93,
-- propuesta 0144). Los triggers de 0128 solo miran los cambios.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TRIGGER producto_alta_oferta_grupo AFTER INSERT ON producto
WHEN NEW.grupo_precio_id IS NOT NULL
BEGIN
	INSERT OR IGNORE INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol)
	SELECT id, NEW.id, 1000, 'ITEM' FROM oferta WHERE grupo_precio_id = NEW.grupo_precio_id AND estado <> 'FINALIZADA';
	DELETE FROM oferta_item
	WHERE oferta_id IN (SELECT id FROM oferta WHERE grupo_precio_id = NEW.grupo_precio_id AND estado <> 'FINALIZADA')
	  AND producto_id NOT IN (SELECT id FROM producto WHERE grupo_precio_id = NEW.grupo_precio_id);
END;
