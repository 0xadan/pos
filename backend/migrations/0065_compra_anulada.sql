-- 0065_compra_anulada: anular una compra mal cargada (RF-65, propuesta 0067).
-- 1) compra_anulacion: una fila por compra anulada. compra y compra_item siguen siendo de solo agregado: la
--    compra no se toca, y las lecturas saltean o marcan las que tienen su fila acá. No se deshace.
-- 2) pedido_proveedor_anular_sin_compras: una compra anulada ya no impide anular el pedido.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE compra_anulacion (
	compra_id  INTEGER PRIMARY KEY REFERENCES compra (id),
	usuario_id INTEGER NOT NULL REFERENCES usuario (id),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER compra_anulacion_sin_reemplazo BEFORE INSERT ON compra_anulacion
WHEN EXISTS (SELECT 1 FROM compra_anulacion WHERE compra_id = NEW.compra_id)
BEGIN
	SELECT RAISE(ABORT, 'compra_anulacion es de solo agregado');
END;

CREATE TRIGGER compra_anulacion_sin_update BEFORE UPDATE ON compra_anulacion
BEGIN
	SELECT RAISE(ABORT, 'compra_anulacion es de solo agregado');
END;

CREATE TRIGGER compra_anulacion_sin_delete BEFORE DELETE ON compra_anulacion
BEGIN
	SELECT RAISE(ABORT, 'compra_anulacion es de solo agregado');
END;

DROP TRIGGER pedido_proveedor_anular_sin_compras;

CREATE TRIGGER pedido_proveedor_anular_sin_compras BEFORE UPDATE ON pedido_proveedor
WHEN NEW.estado = 'ANULADO' AND EXISTS (SELECT 1 FROM compra c WHERE c.pedido_id = OLD.id
	AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = c.id))
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor: con compras vinculadas solo se marca recibido');
END;
