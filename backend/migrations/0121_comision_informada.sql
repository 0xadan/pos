-- 0121_comision_informada: la comisión que Mercado Pago informa de cada pago que ve (T-NUE-132, RF-22, RN-26, 7.2, ADR 0127).
-- Solo agregado: no se toca ninguna fila existente.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE comision_informada (
	id                INTEGER PRIMARY KEY CHECK (id > 0),
	cuenta_cobro_id   INTEGER NOT NULL REFERENCES cuenta_cobro (id),
	id_externo        TEXT    NOT NULL UNIQUE CHECK (length(id_externo) BETWEEN 1 AND 100),
	-- La orden de la caja, si el pago es de una: con ella se sabe si después se devolvió (ADR 0127).
	intento_cobro_id  INTEGER REFERENCES intento_cobro (id),
	medio             TEXT    NOT NULL CHECK (medio IN ('TRANSFERENCIA', 'QR', 'TARJETA')),
	cuotas            INTEGER CHECK (cuotas IS NULL OR (medio = 'TARJETA' AND cuotas BETWEEN 1 AND 99)),
	monto_centavos    INTEGER NOT NULL CHECK (monto_centavos BETWEEN 1 AND 10000000000),
	comision_centavos INTEGER NOT NULL CHECK (comision_centavos BETWEEN 0 AND monto_centavos),
	fecha_pago        TEXT    NOT NULL CHECK (fecha_pago GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at        TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX comision_informada_fecha ON comision_informada (fecha_pago);

CREATE TRIGGER comision_informada_sin_reemplazo BEFORE INSERT ON comision_informada
WHEN EXISTS (SELECT 1 FROM comision_informada WHERE id = NEW.id OR id_externo = NEW.id_externo)
BEGIN
	SELECT RAISE(ABORT, 'comision_informada es de solo agregado');
END;

CREATE TRIGGER comision_informada_sin_update BEFORE UPDATE ON comision_informada
BEGIN
	SELECT RAISE(ABORT, 'comision_informada es de solo agregado');
END;

CREATE TRIGGER comision_informada_sin_delete BEFORE DELETE ON comision_informada
BEGIN
	SELECT RAISE(ABORT, 'comision_informada es de solo agregado');
END;
