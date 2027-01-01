-- 0152_merma_clave_solicitud: clave por envío de una baja de mercadería (FIX-20270101, F-044, RF-51).
-- Repetir el mismo envío encuentra la clave y no crea otra baja ni descuenta stock otra vez. NULL = baja sin clave
-- (las anteriores a esta migración y el premio de un sorteo).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE merma_consumo ADD COLUMN clave_solicitud TEXT
	CHECK (clave_solicitud IS NULL OR length(clave_solicitud) BETWEEN 1 AND 100);

CREATE UNIQUE INDEX merma_consumo_clave_solicitud ON merma_consumo (clave_solicitud) WHERE clave_solicitud IS NOT NULL;

-- Una clave usada no se pisa: INSERT OR REPLACE borraría la baja en silencio. UPDATE ya está cerrado por 0043.
CREATE TRIGGER merma_consumo_clave_solicitud_alta BEFORE INSERT ON merma_consumo
WHEN NEW.clave_solicitud IS NOT NULL AND EXISTS (SELECT 1 FROM merma_consumo WHERE clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'merma_consumo: clave de solicitud repetida');
END;
