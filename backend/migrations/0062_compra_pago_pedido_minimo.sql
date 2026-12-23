-- 0062_compra_pago_pedido_minimo: la compra recuerda cómo se paga y el proveedor su pedido mínimo
-- (RF-65, RF-43, RF-66). Importes en centavos.
-- 1) compra.pago_estado: NULL (compra sin el dato), 'PAGADA' («Ya la pagué») o 'PENDIENTE' («Queda a
--    pagar»). La compra es de solo agregado: el dato se fija al crearla y no cambia. El estado que se
--    muestra de una compra PENDIENTE sale del pago de la agenda ligado (PAGADO → PAGADA, ANULADO → sin dato).
-- 2) pago_pendiente_proveedor.compra_id: el pago de la agenda nacido de una compra (uno por compra).
--    Se fija al insertar y no cambia.
-- 3) proveedor.pedido_minimo_centavos: lo mínimo que acepta el proveedor por pedido; NULL = sin mínimo.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE compra ADD COLUMN pago_estado TEXT CHECK (pago_estado IS NULL OR pago_estado IN ('PAGADA', 'PENDIENTE'));

ALTER TABLE pago_pendiente_proveedor ADD COLUMN compra_id INTEGER REFERENCES compra (id);

CREATE UNIQUE INDEX pago_pendiente_proveedor_compra ON pago_pendiente_proveedor (compra_id) WHERE compra_id IS NOT NULL;

CREATE TRIGGER pago_pendiente_proveedor_compra_fija BEFORE UPDATE ON pago_pendiente_proveedor
WHEN NEW.compra_id IS NOT OLD.compra_id
BEGIN
	SELECT RAISE(ABORT, 'pago_pendiente_proveedor: la compra ligada no cambia');
END;

ALTER TABLE proveedor ADD COLUMN pedido_minimo_centavos INTEGER
	CHECK (pedido_minimo_centavos IS NULL OR pedido_minimo_centavos BETWEEN 1 AND 10000000000);
