-- 0145_recepcion_pedido: lo que llegó de un pedido, anotado con el celular (T-AND3-06, RF-98, propuesta 0186).
-- No mueve stock, costos ni caja, y el pedido sigue ENVIADO: eso cambia al cargar la compra. Una corrección es otra
-- recepción; vale la última del pedido. Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE pedido_recepcion (
	id               INTEGER PRIMARY KEY CHECK (id > 0),
	pedido_id        INTEGER NOT NULL REFERENCES pedido_proveedor (id),
	usuario_id       INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id   INTEGER NOT NULL REFERENCES dispositivo (id),
	clave_solicitud  TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	huella_solicitud TEXT    NOT NULL CHECK (length(huella_solicitud) = 64),
	created_at       TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
CREATE INDEX pedido_recepcion_pedido ON pedido_recepcion (pedido_id, id);

CREATE TABLE pedido_recepcion_item (
	recepcion_id        INTEGER NOT NULL REFERENCES pedido_recepcion (id),
	item_id             INTEGER NOT NULL REFERENCES pedido_proveedor_item (id),
	-- Lo que faltaba recibir en ese momento: lo pedido menos lo ya cargado en compras.
	esperada_milesimas  INTEGER NOT NULL CHECK (esperada_milesimas > 0),
	-- 0: no llegó.
	recibida_milesimas  INTEGER NOT NULL CHECK (recibida_milesimas BETWEEN 0 AND 999999999),
	PRIMARY KEY (recepcion_id, item_id)
) STRICT, WITHOUT ROWID;

-- Fotos del remito. La imagen va con las de las boletas: <datos>/boletas-encargadas/<sha256>.<ext>, fuera de la copia.
CREATE TABLE pedido_recepcion_foto (
	id         INTEGER PRIMARY KEY CHECK (id > 0),
	pedido_id  INTEGER NOT NULL REFERENCES pedido_proveedor (id),
	sha256     TEXT    NOT NULL CHECK (length(sha256) = 64),
	extension  TEXT    NOT NULL CHECK (extension IN ('jpg', 'png')),
	usuario_id INTEGER NOT NULL REFERENCES usuario (id),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (pedido_id, sha256)
) STRICT;

-- Solo agregado, también contra REPLACE.
CREATE TRIGGER pedido_recepcion_alta BEFORE INSERT ON pedido_recepcion
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM pedido_recepcion WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud);
	SELECT RAISE(ABORT, 'pedido_recepcion: el pedido no está enviado')
	WHERE NOT EXISTS (SELECT 1 FROM pedido_proveedor WHERE id = NEW.pedido_id AND estado = 'ENVIADO');
END;
CREATE TRIGGER pedido_recepcion_sin_update BEFORE UPDATE ON pedido_recepcion
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion es de solo agregado');
END;
CREATE TRIGGER pedido_recepcion_sin_delete BEFORE DELETE ON pedido_recepcion
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion es de solo agregado');
END;

CREATE TRIGGER pedido_recepcion_item_alta BEFORE INSERT ON pedido_recepcion_item
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion_item es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM pedido_recepcion_item WHERE recepcion_id = NEW.recepcion_id AND item_id = NEW.item_id);
	SELECT RAISE(ABORT, 'pedido_recepcion_item: el renglón es de otro pedido')
	WHERE NOT EXISTS (SELECT 1 FROM pedido_recepcion r JOIN pedido_proveedor_item i ON i.pedido_id = r.pedido_id
		WHERE r.id = NEW.recepcion_id AND i.id = NEW.item_id);
END;
CREATE TRIGGER pedido_recepcion_item_sin_update BEFORE UPDATE ON pedido_recepcion_item
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion_item es de solo agregado');
END;
CREATE TRIGGER pedido_recepcion_item_sin_delete BEFORE DELETE ON pedido_recepcion_item
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion_item es de solo agregado');
END;

CREATE TRIGGER pedido_recepcion_foto_alta BEFORE INSERT ON pedido_recepcion_foto
WHEN EXISTS (SELECT 1 FROM pedido_recepcion_foto WHERE id = NEW.id OR (pedido_id = NEW.pedido_id AND sha256 = NEW.sha256))
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion_foto es de solo agregado');
END;
CREATE TRIGGER pedido_recepcion_foto_sin_update BEFORE UPDATE ON pedido_recepcion_foto
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion_foto es de solo agregado');
END;
CREATE TRIGGER pedido_recepcion_foto_sin_delete BEFORE DELETE ON pedido_recepcion_foto
BEGIN
	SELECT RAISE(ABORT, 'pedido_recepcion_foto es de solo agregado');
END;
