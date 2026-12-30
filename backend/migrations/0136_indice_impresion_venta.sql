-- 0136_indice_impresion_venta: «¿ya se pidió el ticket de esta venta?» se pregunta dentro de una escritura y el outbox
-- nunca se borra (T-AND1-02, RF-23). El índice es parcial: solo los dos eventos que mira esa consulta, escritos igual.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE INDEX idx_outbox_impresion_venta ON outbox (json_extract(payload_json, '$.venta_id'))
	WHERE evento IN ('TicketImpresionPedida', 'VentaFacturacionPedida');
