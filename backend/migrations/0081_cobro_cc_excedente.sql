-- 0081_cobro_cc_excedente: pagar de más deja saldo a favor (T-NUE-44, RF-21, ADR 0097). Solo agregado: cuánto sobró de
-- un cobro de cuenta y si ya salió en su factura (para no facturarlo de nuevo cuando cubra un fiado).

CREATE TABLE cobro_cc_excedente (
	pago_id            INTEGER PRIMARY KEY REFERENCES pago (id),
	excedente_centavos INTEGER NOT NULL CHECK (excedente_centavos > 0),
	facturado          INTEGER NOT NULL CHECK (facturado IN (0, 1)),
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER cobro_cc_excedente_alta BEFORE INSERT ON cobro_cc_excedente
WHEN EXISTS (SELECT 1 FROM cobro_cc_excedente WHERE pago_id = NEW.pago_id)
BEGIN
	SELECT RAISE(ABORT, 'cobro_cc_excedente es de solo agregado');
END;

CREATE TRIGGER cobro_cc_excedente_sin_update BEFORE UPDATE ON cobro_cc_excedente
BEGIN
	SELECT RAISE(ABORT, 'cobro_cc_excedente es de solo agregado');
END;

CREATE TRIGGER cobro_cc_excedente_sin_delete BEFORE DELETE ON cobro_cc_excedente
BEGIN
	SELECT RAISE(ABORT, 'cobro_cc_excedente es de solo agregado');
END;
