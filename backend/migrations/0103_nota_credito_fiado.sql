-- 0103_nota_credito_fiado: correcciones de facturación de la cuenta corriente (T-NUE-97, RF-38, RN-04, ADR 0109).
-- Solo agregado: registros nuevos; no se toca ninguna fila existente.

-- Lo del saldo a favor de una devolución de fiado que ya había salido en una factura: no se factura de nuevo.
CREATE TABLE ajuste_cc_facturado (
	movimiento_id       INTEGER PRIMARY KEY REFERENCES movimiento_cc (id),
	cargo_movimiento_id INTEGER NOT NULL REFERENCES movimiento_cc (id),
	monto_centavos      INTEGER NOT NULL CHECK (monto_centavos > 0),
	created_at          TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
CREATE INDEX ajuste_cc_facturado_cargo ON ajuste_cc_facturado (cargo_movimiento_id);

CREATE TRIGGER ajuste_cc_facturado_alta BEFORE INSERT ON ajuste_cc_facturado
WHEN EXISTS (SELECT 1 FROM ajuste_cc_facturado WHERE movimiento_id = NEW.movimiento_id)
BEGIN
	SELECT RAISE(ABORT, 'ajuste_cc_facturado es de solo agregado');
END;
CREATE TRIGGER ajuste_cc_facturado_sin_update BEFORE UPDATE ON ajuste_cc_facturado
BEGIN
	SELECT RAISE(ABORT, 'ajuste_cc_facturado es de solo agregado');
END;
CREATE TRIGGER ajuste_cc_facturado_sin_delete BEFORE DELETE ON ajuste_cc_facturado
BEGIN
	SELECT RAISE(ABORT, 'ajuste_cc_facturado es de solo agregado');
END;

-- El saldo a favor ya facturado, al cubrir un fiado nuevo, es facturable como el sobrante de un cobro.
DROP TRIGGER imputacion_cc_alta;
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
		  AND d.tipo = 'CARGO'
		  AND (a.tipo = 'PAGO' OR EXISTS (SELECT 1 FROM ajuste_cc_facturado x WHERE x.movimiento_id = a.id)));
END;

-- Lo de un pago que se factura aunque el cargo ya estuviera facturado, porque su «C» se anuló con Nota de Crédito.
CREATE TABLE imputacion_cc_refacturada (
	imputacion_id  INTEGER PRIMARY KEY REFERENCES imputacion_cc (id),
	monto_centavos INTEGER NOT NULL CHECK (monto_centavos > 0),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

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

-- Por venta: lo anulado de sus «C» con Nota de Crédito sin devolución (ya con CAE) que todavía no se volvió a
-- facturar, ni con otra «C» ni con un pago de la cuenta.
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

-- Una «C» anulada (entera o en parte) deja lugar a otra por lo anulado.
DROP INDEX comprobante_fiscal_c_venta;
CREATE UNIQUE INDEX comprobante_fiscal_c_venta ON comprobante_fiscal (venta_id)
	WHERE tipo_cbte = 11 AND pago_id IS NULL AND cobro_recibido_id IS NULL AND venta_id IS NOT NULL
		AND estado NOT IN ('Descartado', 'ConNCParcial', 'AnuladaConNC');

-- Nota de Crédito también de la factura de un cobro de cuenta (sin venta ni cobro recibido): lleva el mismo pago.
DROP TRIGGER comprobante_fiscal_nc_alta;
CREATE TRIGGER comprobante_fiscal_nc_alta BEFORE INSERT ON comprobante_fiscal
WHEN (NEW.tipo_cbte = 11 AND NEW.cbte_asociado_id IS NOT NULL)
  OR (NEW.tipo_cbte = 13 AND (
	NEW.cbte_asociado_id IS NULL
	OR NOT EXISTS (SELECT 1 FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id AND a.tipo_cbte = 11
		AND a.estado IN ('FacturadaCAE', 'ConNCParcial')
		AND a.cuit = NEW.cuit AND a.punto_venta = NEW.punto_venta
		AND ((a.venta_id IS NOT NULL AND a.venta_id IS NEW.venta_id AND NEW.cobro_recibido_id IS NULL AND NEW.pago_id IS NULL)
		  OR (a.venta_id IS NULL AND a.cobro_recibido_id IS NOT NULL AND a.cobro_recibido_id IS NEW.cobro_recibido_id
			AND NEW.venta_id IS NULL AND NEW.pago_id IS NULL)
		  OR (a.venta_id IS NULL AND a.cobro_recibido_id IS NULL AND a.pago_id IS NOT NULL AND a.pago_id IS NEW.pago_id
			AND NEW.venta_id IS NULL AND NEW.cobro_recibido_id IS NULL))
		AND a.doc_tipo IS NEW.doc_tipo AND a.doc_nro IS NEW.doc_nro
		AND a.condicion_iva_receptor IS NEW.condicion_iva_receptor)
	OR NEW.monto_centavos + COALESCE((SELECT sum(n.monto_centavos) FROM comprobante_fiscal n
		WHERE n.cbte_asociado_id = NEW.cbte_asociado_id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0)
		> (SELECT a.monto_centavos FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id)))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: nota de crédito inválida o por encima del saldo');
END;

-- Pedido de la Nota de Crédito de un cobro de cuenta (como nota_credito_venta, ADR 0093).
CREATE TABLE nota_credito_cc (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	comprobante_id  INTEGER NOT NULL REFERENCES comprobante_fiscal (id),
	nota_credito_id INTEGER NOT NULL UNIQUE REFERENCES comprobante_fiscal (id),
	monto_centavos  INTEGER NOT NULL CHECK (monto_centavos > 0),
	total           INTEGER NOT NULL CHECK (total IN (0, 1)),
	motivo          TEXT    NOT NULL CHECK (length(motivo) BETWEEN 1 AND 500),
	clave_solicitud TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	usuario_id      INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por  INTEGER NOT NULL REFERENCES usuario (id),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER nota_credito_cc_alta BEFORE INSERT ON nota_credito_cc
WHEN EXISTS (SELECT 1 FROM nota_credito_cc WHERE id = NEW.id OR nota_credito_id = NEW.nota_credito_id OR clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'nota_credito_cc es de solo agregado');
END;
CREATE TRIGGER nota_credito_cc_sin_update BEFORE UPDATE ON nota_credito_cc
BEGIN
	SELECT RAISE(ABORT, 'nota_credito_cc es de solo agregado');
END;
CREATE TRIGGER nota_credito_cc_sin_delete BEFORE DELETE ON nota_credito_cc
BEGIN
	SELECT RAISE(ABORT, 'nota_credito_cc es de solo agregado');
END;
