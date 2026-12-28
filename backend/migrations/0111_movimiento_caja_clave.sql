-- 0111_movimiento_caja_clave: clave por envío de un retiro, ingreso o pago a proveedor (T-NUE-111, RF-50, RF-69, ADR 0019).
-- Repetir el mismo envío encuentra la clave y no crea otro movimiento. NULL = movimiento anterior a esta migración.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE movimiento_caja ADD COLUMN clave_solicitud TEXT
	CHECK (clave_solicitud IS NULL OR length(clave_solicitud) BETWEEN 1 AND 100);

CREATE UNIQUE INDEX movimiento_caja_clave_solicitud ON movimiento_caja (clave_solicitud) WHERE clave_solicitud IS NOT NULL;

-- Una clave usada no se pisa: INSERT OR REPLACE borraría el movimiento en silencio. UPDATE ya está cerrado por 0008.
CREATE TRIGGER movimiento_caja_clave_solicitud_alta BEFORE INSERT ON movimiento_caja
WHEN NEW.clave_solicitud IS NOT NULL AND EXISTS (SELECT 1 FROM movimiento_caja WHERE clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'movimiento_caja: clave de solicitud repetida');
END;
