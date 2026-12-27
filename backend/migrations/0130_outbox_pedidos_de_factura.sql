-- 0130_outbox_pedidos_de_factura: encontrar el pedido de factura de un cobro de cuenta (por pago) o de un cobro recibido
-- sin recorrer todo el outbox, que no se borra nunca (auditoría 2026-12-26, B-018). Son índices parciales: solo guardan
-- los eventos de ese tipo. No cambia ningún resultado.
CREATE INDEX outbox_factura_pago ON outbox (json_extract(payload_json, '$.pago_id')) WHERE evento = 'CobroCCFacturacionPedida';
CREATE INDEX outbox_factura_cobro ON outbox (json_extract(payload_json, '$.cobro_recibido_id')) WHERE evento = 'CobroRecibidoFacturacionPedida';
