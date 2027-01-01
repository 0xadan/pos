-- 0153_oferta_costo_autorizado: el costo que el Dueño aprobó con su PIN al guardar o activar una oferta por debajo del
-- piso (RN-25, propuesta 0193, ADR 0153). Si después el costo sube y la oferta queda bajo el costo, se apaga sola.
-- Costo de una unidad (o de 1 kg), real o el estimado de ese día. Es un dato de la oferta, no un registro: cada
-- autorización reemplaza a la anterior, y la auditoría (OFERTA_BAJO_PISO) conserva todas.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE oferta_costo_autorizado (
	oferta_id      INTEGER NOT NULL REFERENCES oferta (id),
	producto_id    INTEGER NOT NULL REFERENCES producto (id),
	costo_centavos INTEGER NOT NULL CHECK (costo_centavos >= 0),
	PRIMARY KEY (oferta_id, producto_id)
) STRICT;

-- Las ya autorizadas: el costo del día de la última autorización, que es el anterior del primer cambio de costo que vino
-- después; sin cambios posteriores, el de hoy. Un costo que ese día era estimado queda como está en la base (en general
-- 0): ante la duda, la oferta se apaga.
INSERT INTO oferta_costo_autorizado (oferta_id, producto_id, costo_centavos)
SELECT i.oferta_id, i.producto_id, COALESCE((
	SELECT h.valor_anterior_centavos FROM historial_precio h
	WHERE h.producto_id = i.producto_id AND h.campo = 'COSTO' AND h.fecha_hora > (
		SELECT l.fecha_hora FROM log_auditoria l
		WHERE l.accion = 'OFERTA_BAJO_PISO' AND l.entidad = 'oferta' AND l.entidad_id = i.oferta_id
		ORDER BY l.id DESC LIMIT 1)
	ORDER BY h.id LIMIT 1), p.costo_centavos)
FROM oferta_item i
JOIN oferta o ON o.id = i.oferta_id
JOIN producto p ON p.id = i.producto_id
WHERE o.bajo_piso_autorizada = 1 AND o.estado <> 'FINALIZADA'
GROUP BY i.oferta_id, i.producto_id;
