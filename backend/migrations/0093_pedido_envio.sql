-- T-NUE-38 (RF-90): al enviar el pedido quedan el último costo de cada renglón, el total estimado, a quién y
-- por dónde se mandó y cuándo llega. «piezas» es para pedir pesables por pieza («2 piezas · 9 kg»).
ALTER TABLE pedido_proveedor ADD COLUMN total_estimado_centavos INTEGER CHECK (total_estimado_centavos >= 0);
ALTER TABLE pedido_proveedor ADD COLUMN contacto_envio TEXT;
ALTER TABLE pedido_proveedor ADD COLUMN medio_envio TEXT CHECK (medio_envio IN ('WHATSAPP', 'COPIADO'));
ALTER TABLE pedido_proveedor ADD COLUMN llega TEXT CHECK (llega GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]');
ALTER TABLE pedido_proveedor_item ADD COLUMN ultimo_costo_centavos INTEGER CHECK (ultimo_costo_centavos >= 0);
ALTER TABLE pedido_proveedor_item ADD COLUMN piezas INTEGER CHECK (piezas BETWEEN 1 AND 9999);

CREATE TRIGGER pedido_proveedor_envio_fijo BEFORE UPDATE ON pedido_proveedor
WHEN OLD.estado <> 'BORRADOR' AND (NEW.total_estimado_centavos IS NOT OLD.total_estimado_centavos
	OR NEW.contacto_envio IS NOT OLD.contacto_envio OR NEW.medio_envio IS NOT OLD.medio_envio OR NEW.llega IS NOT OLD.llega)
BEGIN
	SELECT RAISE(ABORT, 'pedido_proveedor: los datos del envío no cambian');
END;
