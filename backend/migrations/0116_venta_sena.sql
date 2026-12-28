-- RF-02 (propuesta 0138): seña corta para reconocer un ticket en espera. No sale impresa. Solo cambia con el ticket
-- abierto o en espera.
ALTER TABLE venta ADD COLUMN sena TEXT CHECK (sena IS NULL OR length(sena) BETWEEN 1 AND 30);

CREATE TRIGGER venta_sena_abierta BEFORE UPDATE OF sena ON venta
WHEN NEW.sena IS NOT OLD.sena AND OLD.estado NOT IN ('EnCurso', 'Pausada')
BEGIN
	SELECT RAISE(ABORT, 'venta: la seña solo se cambia con el ticket abierto o en espera');
END;
