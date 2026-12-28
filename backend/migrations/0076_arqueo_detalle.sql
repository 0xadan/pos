-- RF-20 (T-NUE-05): el conteo billete por billete del Cierre Z. Solo agregado.
CREATE TABLE arqueo_detalle (
	turno_id     INTEGER PRIMARY KEY REFERENCES caja_turno (id),
	detalle_json TEXT    NOT NULL CHECK (json_valid(detalle_json)),
	created_at   TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER arqueo_detalle_sin_reemplazo BEFORE INSERT ON arqueo_detalle
WHEN EXISTS (SELECT 1 FROM arqueo_detalle WHERE turno_id = NEW.turno_id)
BEGIN
	SELECT RAISE(ABORT, 'arqueo_detalle es de solo agregado');
END;

CREATE TRIGGER arqueo_detalle_sin_update BEFORE UPDATE ON arqueo_detalle
BEGIN
	SELECT RAISE(ABORT, 'arqueo_detalle es de solo agregado');
END;

CREATE TRIGGER arqueo_detalle_sin_delete BEFORE DELETE ON arqueo_detalle
BEGIN
	SELECT RAISE(ABORT, 'arqueo_detalle es de solo agregado');
END;
