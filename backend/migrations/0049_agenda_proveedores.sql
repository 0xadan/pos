-- 0049_agenda_proveedores: recepción contra pedido y pagos pendientes a proveedores (T-PC6-03).
-- Documento maestro RF-90, RF-43, CP-71, RNF-12, RNF-14. Importes en centavos.
-- 1) compra.pedido_id: vínculo opcional con un pedido ENVIADO del mismo proveedor, fijado al crear la compra.
--    ADD COLUMN no dispara compra_sin_update; después de guardada la compra, el vínculo no cambia.
-- 2) Un pedido con compras vinculadas no se anula (solo se marca RECIBIDO). ENVIADO→RECIBIDO|ANULADO ya
--    está abierto en pedido_proveedor_transiciones (0047).
-- 3) pago_pendiente_proveedor: PENDIENTE→PAGADO|ANULADO; no mueve caja. Sin DELETE ni REPLACE.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE compra ADD COLUMN pedido_id INTEGER REFERENCES pedido_proveedor (id);

CREATE INDEX compra_pedido ON compra (pedido_id) WHERE pedido_id IS NOT NULL;

CREATE TRIGGER compra_pedido_valido BEFORE INSERT ON compra
WHEN NEW.pedido_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM pedido_proveedor
                  WHERE id = NEW.pedido_id AND proveedor_id = NEW.proveedor_id AND estado = 'ENVIADO')
BEGIN
	SELECT RAISE(ABORT, 'compra: el pedido no existe, no está enviado o es de otro proveedor');
END;

CREATE TRIGGER pedido_proveedor_anular_sin_compras BEFORE UPDATE ON pedido_proveedor
WHEN NEW.estado = 'ANULADO' AND EXISTS (SELECT 1 FROM compra WHERE pedido_id = OLD.id)
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor: con compras vinculadas solo se marca recibido');
END;

CREATE TABLE pago_pendiente_proveedor (
	id                     INTEGER PRIMARY KEY CHECK (id > 0),
	proveedor_id           INTEGER NOT NULL REFERENCES proveedor (id),
	usuario_id             INTEGER NOT NULL REFERENCES usuario (id),
	concepto               TEXT    NOT NULL CHECK (length(concepto) BETWEEN 1 AND 120),
	monto_centavos         INTEGER NOT NULL CHECK (monto_centavos BETWEEN 1 AND 10000000000),
	vence                  TEXT    NOT NULL CHECK (vence GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
	estado                 TEXT    NOT NULL CHECK (estado IN ('PENDIENTE', 'PAGADO', 'ANULADO')),
	cerrado_por_usuario_id INTEGER REFERENCES usuario (id),
	cerrado_en             TEXT CHECK (cerrado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	clave_solicitud        TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) >= 1),
	created_at             TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (
		(estado = 'PENDIENTE' AND cerrado_por_usuario_id IS NULL AND cerrado_en IS NULL)
		OR (estado IN ('PAGADO', 'ANULADO') AND cerrado_por_usuario_id IS NOT NULL AND cerrado_en IS NOT NULL)
	)
) STRICT;

CREATE INDEX pago_pendiente_proveedor_estado ON pago_pendiente_proveedor (estado, vence, id);

CREATE TRIGGER pago_pendiente_proveedor_sin_reemplazo BEFORE INSERT ON pago_pendiente_proveedor
WHEN EXISTS (SELECT 1 FROM pago_pendiente_proveedor WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'pago_pendiente_proveedor: no se reemplaza');
END;

CREATE TRIGGER pago_pendiente_proveedor_sin_delete BEFORE DELETE ON pago_pendiente_proveedor
BEGIN
	SELECT RAISE(ABORT, 'pago_pendiente_proveedor: solo agregado');
END;

CREATE TRIGGER pago_pendiente_proveedor_transiciones BEFORE UPDATE ON pago_pendiente_proveedor
WHEN NEW.id IS NOT OLD.id
  OR NEW.proveedor_id IS NOT OLD.proveedor_id
  OR NEW.usuario_id IS NOT OLD.usuario_id
  OR NEW.concepto IS NOT OLD.concepto
  OR NEW.monto_centavos IS NOT OLD.monto_centavos
  OR NEW.vence IS NOT OLD.vence
  OR NEW.clave_solicitud IS NOT OLD.clave_solicitud
  OR NEW.created_at IS NOT OLD.created_at
  OR OLD.estado <> 'PENDIENTE'
  OR NEW.estado NOT IN ('PAGADO', 'ANULADO')
BEGIN
	SELECT RAISE(ABORT, 'pago_pendiente_proveedor: transición o cambio no permitido');
END;
