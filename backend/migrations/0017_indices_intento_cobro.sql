-- T-PC2-08, ADR 0036 (deuda de ADR 0035): índices para las consultas de vínculo manual y cobros
-- recibidos. Solo hacia adelante; no toca tablas ni triggers de solo agregado.

-- La expresión tiene que ser IDÉNTICA a la de las consultas (intentos.go, cobros_recibidos.go).
CREATE INDEX intento_cobro_id_externo ON intento_cobro (CAST(json_extract(respuesta_json, '$.id_externo') AS TEXT))
	WHERE estado = 'Aprobado';
