-- RF-04, 11.1 (T-NUE-02): nota corta del ticket, que sale impresa al pie. Solo cambia con la venta EnCurso.
ALTER TABLE venta ADD COLUMN nota TEXT CHECK (nota IS NULL OR length(nota) BETWEEN 1 AND 120);

CREATE TRIGGER venta_nota_solo_curso BEFORE UPDATE OF nota ON venta
WHEN NEW.nota IS NOT OLD.nota AND OLD.estado <> 'EnCurso'
BEGIN
	SELECT RAISE(ABORT, 'venta: la nota solo se cambia con la venta EnCurso');
END;
