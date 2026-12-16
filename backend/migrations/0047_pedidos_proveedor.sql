-- 0047_pedidos_proveedor: pedidos al proveedor armados desde la lista de reposición (T-PC6-02).
-- Documento maestro 7.2 (PEDIDO_PROVEEDOR, PEDIDO_PROVEEDOR_ITEM), RF-18, RF-90, CP-70, RNF-12, RNF-14.
-- ADR 0064. Cantidades en milésimas, importes nunca (el costo se lee del producto al armar el texto).
-- estado es una columna simple (no es una de las cuatro máquinas de 7.4):
--   BORRADOR: se edita y se descarta (único estado con DELETE físico).
--   ENVIADO: inmutable (texto, fecha y usuario); solo puede pasar a RECIBIDO o ANULADO (T-PC6-03).
--   RECIBIDO y ANULADO: finales, inmutables.
-- Sin recursive_triggers: *_sin_reemplazo rechaza antes el INSERT OR REPLACE sobre un id existente.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE pedido_proveedor (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	proveedor_id   INTEGER NOT NULL REFERENCES proveedor (id),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	estado         TEXT    NOT NULL CHECK (estado IN ('BORRADOR', 'ENVIADO', 'RECIBIDO', 'ANULADO')),
	incluye_costos INTEGER NOT NULL DEFAULT 0 CHECK (incluye_costos IN (0, 1)),
	texto_enviado  TEXT CHECK (texto_enviado IS NULL OR length(texto_enviado) >= 1),
	enviado_en     TEXT CHECK (enviado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	cerrado_en     TEXT CHECK (cerrado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at     TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (
		(estado = 'BORRADOR' AND texto_enviado IS NULL AND enviado_en IS NULL AND cerrado_en IS NULL)
		OR (estado = 'ENVIADO' AND texto_enviado IS NOT NULL AND enviado_en IS NOT NULL AND cerrado_en IS NULL)
		OR (estado IN ('RECIBIDO', 'ANULADO') AND texto_enviado IS NOT NULL AND enviado_en IS NOT NULL AND cerrado_en IS NOT NULL)
	)
) STRICT;

CREATE INDEX pedido_proveedor_proveedor ON pedido_proveedor (proveedor_id, id);
CREATE INDEX pedido_proveedor_estado ON pedido_proveedor (estado, id);

CREATE TRIGGER pedido_proveedor_sin_reemplazo BEFORE INSERT ON pedido_proveedor
WHEN EXISTS (SELECT 1 FROM pedido_proveedor WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor: no se reemplaza');
END;

CREATE TRIGGER pedido_proveedor_sin_delete BEFORE DELETE ON pedido_proveedor
WHEN OLD.estado <> 'BORRADOR'
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor: solo se descarta un borrador');
END;

CREATE TRIGGER pedido_proveedor_transiciones BEFORE UPDATE ON pedido_proveedor
WHEN NEW.id IS NOT OLD.id
  OR NEW.proveedor_id IS NOT OLD.proveedor_id
  OR NEW.created_at IS NOT OLD.created_at
  OR (OLD.estado = 'BORRADOR' AND NEW.estado NOT IN ('BORRADOR', 'ENVIADO'))
  OR (OLD.estado = 'ENVIADO' AND (
        NEW.estado NOT IN ('RECIBIDO', 'ANULADO')
        OR NEW.usuario_id IS NOT OLD.usuario_id
        OR NEW.incluye_costos IS NOT OLD.incluye_costos
        OR NEW.texto_enviado IS NOT OLD.texto_enviado
        OR NEW.enviado_en IS NOT OLD.enviado_en))
  OR OLD.estado IN ('RECIBIDO', 'ANULADO')
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor: transición o cambio no permitido');
END;

CREATE TABLE pedido_proveedor_item (
	id                          INTEGER PRIMARY KEY CHECK (id > 0),
	pedido_id                   INTEGER NOT NULL REFERENCES pedido_proveedor (id),
	producto_id                 INTEGER NOT NULL REFERENCES producto (id),
	descripcion                 TEXT    NOT NULL CHECK (length(descripcion) >= 1),
	cantidad_milesimas          INTEGER NOT NULL CHECK (cantidad_milesimas BETWEEN 1 AND 999999999),
	unidades_por_pack           INTEGER NOT NULL CHECK (unidades_por_pack BETWEEN 1 AND 9999),
	cantidad_sugerida_milesimas INTEGER CHECK (cantidad_sugerida_milesimas IS NULL OR cantidad_sugerida_milesimas > 0),
	created_at                  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (pedido_id, producto_id)
) STRICT;

CREATE INDEX pedido_proveedor_item_producto ON pedido_proveedor_item (producto_id);

CREATE TRIGGER pedido_proveedor_item_sin_reemplazo BEFORE INSERT ON pedido_proveedor_item
WHEN EXISTS (SELECT 1 FROM pedido_proveedor_item WHERE id = NEW.id)
  OR EXISTS (SELECT 1 FROM pedido_proveedor_item WHERE pedido_id = NEW.pedido_id AND producto_id = NEW.producto_id)
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor_item: no se reemplaza');
END;

CREATE TRIGGER pedido_proveedor_item_solo_borrador_insert BEFORE INSERT ON pedido_proveedor_item
WHEN (SELECT estado FROM pedido_proveedor WHERE id = NEW.pedido_id) <> 'BORRADOR'
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor_item: el pedido ya no es un borrador');
END;

CREATE TRIGGER pedido_proveedor_item_solo_borrador_update BEFORE UPDATE ON pedido_proveedor_item
WHEN (SELECT estado FROM pedido_proveedor WHERE id = OLD.pedido_id) <> 'BORRADOR'
  OR (SELECT estado FROM pedido_proveedor WHERE id = NEW.pedido_id) <> 'BORRADOR'
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor_item: el pedido ya no es un borrador');
END;

CREATE TRIGGER pedido_proveedor_item_solo_borrador_delete BEFORE DELETE ON pedido_proveedor_item
WHEN (SELECT estado FROM pedido_proveedor WHERE id = OLD.pedido_id) <> 'BORRADOR'
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor_item: el pedido ya no es un borrador');
END;

-- La reposición busca el último pack de compra de cada producto (RF-18): compra_item no tenía índice por producto.
CREATE INDEX compra_item_producto ON compra_item (producto_id, id);
