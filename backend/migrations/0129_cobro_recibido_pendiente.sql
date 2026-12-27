-- 0129_cobro_recibido_pendiente: buscar los cobros recibidos que esperan una decisión (sueltos, Recibido o ARevisar) sin
-- recorrer los ya resueltos ni los unidos a una venta, que se acumulan con los meses (auditoría 2026-12-26, B-006).
-- Lo usan la lista de Cobros recibidos y el Cierre Z. No cambia ningún resultado.
CREATE INDEX cobro_recibido_pendiente ON cobro_recibido (fecha_pago, id) WHERE pago_id IS NULL AND estado IN ('Recibido', 'ARevisar');

-- La primera página de la pantalla (los 50 más nuevos, de cualquier cuenta y estado) sale ya ordenada de este índice;
-- sin él se ordenaba toda la tabla después de cada cobro de la caja.
CREATE INDEX cobro_recibido_fecha ON cobro_recibido (fecha_pago, id);
