-- 0121_compra_pedido_cambio: cambiar el pedido al que quedó unida una compra (T-NUE-138, RF-90, RN-21, CP-97, ADR 0129).
-- 1) compra_pedido_cambio: solo agregado; la compra no se toca (compra_sin_update) y vale el último cambio.
-- 2) compra_pedido_vigente: la única definición de a qué pedido corresponde hoy una compra. compra.pedido_id queda
--    como el elegido al cargarla: solo lo usa la repetición del alta.
-- 3) pedido_proveedor_anular_sin_compras mira el pedido vigente.
-- 4) pedido_proveedor_transiciones admite RECIBIDO → ENVIADO, solo si se le sacó una compra y le faltan productos.
--    ANULADO sigue siendo final.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE compra_pedido_cambio (
	id         INTEGER PRIMARY KEY CHECK (id > 0),
	compra_id  INTEGER NOT NULL REFERENCES compra (id),
	-- El nuevo; NULL = sin pedido.
	pedido_id  INTEGER REFERENCES pedido_proveedor (id),
	usuario_id INTEGER NOT NULL REFERENCES usuario (id),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
CREATE INDEX compra_pedido_cambio_compra ON compra_pedido_cambio (compra_id, id);
CREATE INDEX compra_pedido_cambio_pedido ON compra_pedido_cambio (pedido_id) WHERE pedido_id IS NOT NULL;

CREATE VIEW compra_pedido_vigente AS
	SELECT c.id AS compra_id, c.pedido_id FROM compra c
	WHERE NOT EXISTS (SELECT 1 FROM compra_pedido_cambio x WHERE x.compra_id = c.id)
	UNION ALL
	SELECT x.compra_id, x.pedido_id FROM compra_pedido_cambio x
	WHERE NOT EXISTS (SELECT 1 FROM compra_pedido_cambio y WHERE y.compra_id = x.compra_id AND y.id > x.id);

CREATE TRIGGER compra_pedido_cambio_alta BEFORE INSERT ON compra_pedido_cambio
BEGIN
	SELECT RAISE(ABORT, 'compra_pedido_cambio es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM compra_pedido_cambio WHERE id = NEW.id);
	SELECT RAISE(ABORT, 'compra_pedido_cambio: la compra está anulada')
	WHERE EXISTS (SELECT 1 FROM compra_anulacion WHERE compra_id = NEW.compra_id);
	SELECT RAISE(ABORT, 'compra_pedido_cambio: la compra ya está en ese pedido')
	WHERE EXISTS (SELECT 1 FROM compra_pedido_vigente WHERE compra_id = NEW.compra_id AND pedido_id IS NEW.pedido_id);
	SELECT RAISE(ABORT, 'compra_pedido_cambio: el pedido no existe, no está enviado o es de otro proveedor')
	WHERE NEW.pedido_id IS NOT NULL AND NOT EXISTS (
		SELECT 1 FROM pedido_proveedor p JOIN compra c ON c.proveedor_id = p.proveedor_id
		WHERE p.id = NEW.pedido_id AND c.id = NEW.compra_id AND p.estado = 'ENVIADO');
END;
CREATE TRIGGER compra_pedido_cambio_sin_update BEFORE UPDATE ON compra_pedido_cambio
BEGIN
	SELECT RAISE(ABORT, 'compra_pedido_cambio es de solo agregado');
END;
CREATE TRIGGER compra_pedido_cambio_sin_delete BEFORE DELETE ON compra_pedido_cambio
BEGIN
	SELECT RAISE(ABORT, 'compra_pedido_cambio es de solo agregado');
END;

DROP TRIGGER pedido_proveedor_anular_sin_compras;
CREATE TRIGGER pedido_proveedor_anular_sin_compras BEFORE UPDATE ON pedido_proveedor
WHEN NEW.estado = 'ANULADO' AND EXISTS (SELECT 1 FROM compra_pedido_vigente v WHERE v.pedido_id = OLD.id
	AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = v.compra_id))
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor: con compras vinculadas solo se marca recibido');
END;

DROP TRIGGER pedido_proveedor_transiciones;
CREATE TRIGGER pedido_proveedor_transiciones BEFORE UPDATE ON pedido_proveedor
WHEN NEW.id IS NOT OLD.id
  OR NEW.proveedor_id IS NOT OLD.proveedor_id
  OR NEW.created_at IS NOT OLD.created_at
  OR (OLD.estado = 'BORRADOR' AND NEW.estado NOT IN ('BORRADOR', 'ENVIADO'))
  OR (OLD.estado <> 'BORRADOR' AND (
        NEW.usuario_id IS NOT OLD.usuario_id
        OR NEW.incluye_costos IS NOT OLD.incluye_costos
        OR NEW.texto_enviado IS NOT OLD.texto_enviado
        OR NEW.enviado_en IS NOT OLD.enviado_en))
  OR (OLD.estado = 'ENVIADO' AND NEW.estado NOT IN ('RECIBIDO', 'ANULADO'))
  OR (OLD.estado = 'RECIBIDO' AND (
        NEW.estado <> 'ENVIADO'
        -- Alguna compra que tuvo ya no es suya.
        OR NOT EXISTS (
          SELECT 1 FROM compra c
          WHERE (c.pedido_id = OLD.id OR c.id IN (SELECT compra_id FROM compra_pedido_cambio WHERE pedido_id = OLD.id))
            AND NOT EXISTS (SELECT 1 FROM compra_pedido_vigente v WHERE v.compra_id = c.id AND v.pedido_id = OLD.id))
        -- Le falta algún producto.
        OR NOT EXISTS (
          SELECT 1 FROM pedido_proveedor_item i
          WHERE i.pedido_id = OLD.id AND i.cantidad_milesimas > (
            SELECT COALESCE(SUM(ci.cantidad_milesimas), 0)
            FROM compra_pedido_vigente v JOIN compra_item ci ON ci.compra_id = v.compra_id
            WHERE v.pedido_id = OLD.id AND ci.producto_id = i.producto_id
              AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = v.compra_id)))))
  OR OLD.estado = 'ANULADO'
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor: transición o cambio no permitido');
END;
