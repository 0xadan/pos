-- 0083_cobro_cc_factura: «Hacer factura por este pago» en un cobro de cuenta en efectivo (T-NUE-42, RF-21, ADR 0096).
-- Solo agregado: que se pidió la factura y con qué CUIT (el efectivo no tiene cuenta de cobro que lo diga).

CREATE TABLE cobro_cc_factura (
	pago_id      INTEGER PRIMARY KEY REFERENCES pago (id),
	cuit_factura TEXT    NOT NULL CHECK (length(cuit_factura) = 11 AND cuit_factura NOT GLOB '*[^0-9]*'),
	created_at   TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER cobro_cc_factura_alta BEFORE INSERT ON cobro_cc_factura
WHEN EXISTS (SELECT 1 FROM cobro_cc_factura WHERE pago_id = NEW.pago_id)
BEGIN
	SELECT RAISE(ABORT, 'cobro_cc_factura es de solo agregado');
END;

CREATE TRIGGER cobro_cc_factura_sin_update BEFORE UPDATE ON cobro_cc_factura
BEGIN
	SELECT RAISE(ABORT, 'cobro_cc_factura es de solo agregado');
END;

CREATE TRIGGER cobro_cc_factura_sin_delete BEFORE DELETE ON cobro_cc_factura
BEGIN
	SELECT RAISE(ABORT, 'cobro_cc_factura es de solo agregado');
END;
