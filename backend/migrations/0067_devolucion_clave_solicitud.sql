-- 0067_devolucion_clave_solicitud: clave por envío de una devolución (T-PC6-22, RF-33, RF-35, ADR 0084, propuesta 0070).
-- Repetir el mismo envío encuentra la clave y no crea otra devolución. NULL = devolución anterior a esta migración.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE devolucion ADD COLUMN clave_solicitud TEXT
	CHECK (clave_solicitud IS NULL OR length(clave_solicitud) BETWEEN 1 AND 100);

CREATE UNIQUE INDEX devolucion_clave_solicitud ON devolucion (clave_solicitud) WHERE clave_solicitud IS NOT NULL;

-- Una clave usada no se pisa: INSERT OR REPLACE borraría la devolución en silencio. UPDATE ya está cerrado por 0009.
CREATE TRIGGER devolucion_clave_solicitud_alta BEFORE INSERT ON devolucion
WHEN NEW.clave_solicitud IS NOT NULL AND EXISTS (SELECT 1 FROM devolucion WHERE clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'devolucion: clave de solicitud repetida');
END;
