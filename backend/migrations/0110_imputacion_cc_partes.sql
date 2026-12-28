-- 0110_imputacion_cc_partes: un mismo saldo a favor puede cubrir una deuda en dos partes, lo que ya estaba facturado y
-- lo que no (T-NUE-111, RF-21, RN-01, ADR 0109). La unicidad de imputacion_cc suma facturable. Se rehacen la tabla y
-- imputacion_cc_refacturada, que la referencia, porque SQLite no deja cambiar un UNIQUE; las filas se copian tal cual
-- y el índice, los triggers y las vistas son los de 0020 y 0103.

DROP VIEW venta_refacturable;
DROP VIEW imputacion_facturable;

CREATE TABLE imputacion_cc_copia AS SELECT * FROM imputacion_cc;
CREATE TABLE imputacion_cc_refacturada_copia AS SELECT * FROM imputacion_cc_refacturada;
DROP TABLE imputacion_cc_refacturada;
DROP TABLE imputacion_cc;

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
	-- Facturable: la parte ya facturada y la que no de un mismo saldo a favor van en filas distintas.
	UNIQUE (abono_movimiento_id, cargo_movimiento_id, facturable)
) STRICT;

INSERT INTO imputacion_cc (id, abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at)
	SELECT id, abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at FROM imputacion_cc_copia ORDER BY id;

CREATE TABLE imputacion_cc_refacturada (
	imputacion_id  INTEGER PRIMARY KEY REFERENCES imputacion_cc (id),
	monto_centavos INTEGER NOT NULL CHECK (monto_centavos > 0),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

INSERT INTO imputacion_cc_refacturada (imputacion_id, monto_centavos, created_at)
	SELECT imputacion_id, monto_centavos, created_at FROM imputacion_cc_refacturada_copia ORDER BY imputacion_id;

DROP TABLE imputacion_cc_refacturada_copia;
DROP TABLE imputacion_cc_copia;

CREATE INDEX imputacion_cc_cargo ON imputacion_cc (cargo_movimiento_id);

CREATE TRIGGER imputacion_cc_alta BEFORE INSERT ON imputacion_cc
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM imputacion_cc WHERE id = NEW.id
		OR (abono_movimiento_id = NEW.abono_movimiento_id AND cargo_movimiento_id = NEW.cargo_movimiento_id
			AND facturable = NEW.facturable));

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
		  AND d.tipo = 'CARGO'
		  AND (a.tipo = 'PAGO' OR EXISTS (SELECT 1 FROM ajuste_cc_facturado x WHERE x.movimiento_id = a.id)));
END;

CREATE TRIGGER imputacion_cc_sin_update BEFORE UPDATE ON imputacion_cc
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc es de solo agregado');
END;

CREATE TRIGGER imputacion_cc_sin_delete BEFORE DELETE ON imputacion_cc
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc es de solo agregado');
END;

CREATE TRIGGER imputacion_cc_refacturada_alta BEFORE INSERT ON imputacion_cc_refacturada
WHEN EXISTS (SELECT 1 FROM imputacion_cc_refacturada WHERE imputacion_id = NEW.imputacion_id)
	OR NEW.monto_centavos > (SELECT monto_centavos FROM imputacion_cc WHERE id = NEW.imputacion_id AND facturable = 0)
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc_refacturada: alta inválida');
END;

CREATE TRIGGER imputacion_cc_refacturada_sin_update BEFORE UPDATE ON imputacion_cc_refacturada
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc_refacturada es de solo agregado');
END;

CREATE TRIGGER imputacion_cc_refacturada_sin_delete BEFORE DELETE ON imputacion_cc_refacturada
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc_refacturada es de solo agregado');
END;

-- Lo que cada abono tiene de facturable.
CREATE VIEW imputacion_facturable AS
	SELECT abono_movimiento_id, cargo_movimiento_id, monto_centavos FROM imputacion_cc WHERE facturable = 1
	UNION ALL
	SELECT i.abono_movimiento_id, i.cargo_movimiento_id, r.monto_centavos
	FROM imputacion_cc_refacturada r JOIN imputacion_cc i ON i.id = r.imputacion_id;

-- Lo anulado con Nota de Crédito que todavía no se volvió a facturar, por venta (0103).
CREATE VIEW venta_refacturable AS
	SELECT a.venta_id, a.anulado
		- COALESCE((SELECT SUM(x.monto_centavos) FROM comprobante_fiscal x WHERE x.venta_id = a.venta_id AND x.tipo_cbte = 11
			AND x.pago_id IS NULL AND x.cobro_recibido_id IS NULL AND x.estado <> 'Descartado' AND x.id > a.primera), 0)
		- COALESCE((SELECT SUM(r.monto_centavos) FROM imputacion_cc_refacturada r JOIN imputacion_cc i ON i.id = r.imputacion_id
			JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id WHERE m.venta_id = a.venta_id), 0) AS monto_centavos
	FROM (SELECT s.venta_id, SUM(s.monto_centavos) AS anulado, MIN(c.id) AS primera
		FROM nota_credito_venta s
		JOIN comprobante_fiscal n ON n.id = s.nota_credito_id AND n.estado = 'FacturadaCAE'
		JOIN comprobante_fiscal c ON c.id = s.comprobante_id AND c.pago_id IS NULL AND c.cobro_recibido_id IS NULL
		GROUP BY s.venta_id) a;
