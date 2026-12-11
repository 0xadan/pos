-- 0020_imputacion_cc: imputación FIFO de abonos a deudas de cuenta corriente y comprobante C único por venta
-- (T-PC3-04, RN-01, RF-86, propuesta 0029, ADR 0040). Registro de solo agregado: sin UPDATE, DELETE ni REPLACE.
-- Las restricciones son red de seguridad de datos; la política vive en el servicio.

CREATE TABLE imputacion_cc (
	id                   INTEGER PRIMARY KEY CHECK (id > 0),
	-- Movimiento con monto < 0 (PAGO o AJUSTE negativo) que paga.
	abono_movimiento_id  INTEGER NOT NULL REFERENCES movimiento_cc (id),
	-- Movimiento con monto > 0 (CARGO, SALDO_INICIAL o AJUSTE positivo) que se paga.
	cargo_movimiento_id  INTEGER NOT NULL REFERENCES movimiento_cc (id),
	monto_centavos       INTEGER NOT NULL CHECK (monto_centavos > 0 AND monto_centavos <= 10000000000),
	-- 1 = parte de un abono digital imputada a un CARGO: es lo que se factura.
	facturable           INTEGER NOT NULL CHECK (facturable IN (0, 1)),
	created_at           TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (abono_movimiento_id, cargo_movimiento_id)
) STRICT;

CREATE INDEX imputacion_cc_cargo ON imputacion_cc (cargo_movimiento_id);

-- Alta: sin pisar un par existente, mismo cliente, signos, sumas y facturable solo PAGO sobre CARGO.
CREATE TRIGGER imputacion_cc_alta BEFORE INSERT ON imputacion_cc
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM imputacion_cc WHERE id = NEW.id
		OR (abono_movimiento_id = NEW.abono_movimiento_id AND cargo_movimiento_id = NEW.cargo_movimiento_id));

	SELECT RAISE(ABORT, 'imputacion_cc: abono y deuda tienen que ser del mismo cliente, con abono negativo y deuda positiva')
	WHERE NOT EXISTS (
		SELECT 1 FROM movimiento_cc a, movimiento_cc d
		WHERE a.id = NEW.abono_movimiento_id AND d.id = NEW.cargo_movimiento_id
		  AND a.cliente_id = d.cliente_id AND a.monto_centavos < 0 AND d.monto_centavos > 0);

	SELECT RAISE(ABORT, 'imputacion_cc: lo imputado a la deuda supera su monto')
	WHERE COALESCE((SELECT SUM(monto_centavos) FROM imputacion_cc WHERE cargo_movimiento_id = NEW.cargo_movimiento_id), 0) + NEW.monto_centavos
		> (SELECT monto_centavos FROM movimiento_cc WHERE id = NEW.cargo_movimiento_id);

	SELECT RAISE(ABORT, 'imputacion_cc: lo imputado desde el abono supera su monto')
	WHERE COALESCE((SELECT SUM(monto_centavos) FROM imputacion_cc WHERE abono_movimiento_id = NEW.abono_movimiento_id), 0) + NEW.monto_centavos
		> -(SELECT monto_centavos FROM movimiento_cc WHERE id = NEW.abono_movimiento_id);

	SELECT RAISE(ABORT, 'imputacion_cc: solo es facturable un PAGO imputado a un CARGO')
	WHERE NEW.facturable = 1 AND NOT EXISTS (
		SELECT 1 FROM movimiento_cc a, movimiento_cc d
		WHERE a.id = NEW.abono_movimiento_id AND d.id = NEW.cargo_movimiento_id
		  AND a.tipo = 'PAGO' AND d.tipo = 'CARGO');
END;

CREATE TRIGGER imputacion_cc_sin_update BEFORE UPDATE ON imputacion_cc
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc es de solo agregado');
END;

CREATE TRIGGER imputacion_cc_sin_delete BEFORE DELETE ON imputacion_cc
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc es de solo agregado');
END;

-- Un comprobante C (tipo 11, sin pago ni cobro recibido) por venta, no descartado. Lleva el filtro de tipo: las
-- Notas de Crédito (tipo 13) también tienen pago_id NULL y puede haber varias sobre la misma venta (T-PC3-07).
CREATE UNIQUE INDEX comprobante_fiscal_c_venta ON comprobante_fiscal (venta_id)
	WHERE tipo_cbte = 11 AND pago_id IS NULL AND cobro_recibido_id IS NULL AND venta_id IS NOT NULL AND estado <> 'Descartado';
