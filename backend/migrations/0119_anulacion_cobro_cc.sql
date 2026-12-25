-- 0119_anulacion_cobro_cc: anular un cobro de cuenta corriente (T-NUE-123, RF-21, RF-89, RN-01, RN-12, RN-21, RN-22, ADR 0126).
-- Solo agregado: el cobro, sus imputaciones y la marca facturado de las compras no se tocan; dejan de contar.
-- imputacion_cc se rehace porque una deuda que vuelve a quedar abierta puede recibir otra parte del mismo abono, y SQLite
-- no deja quitar un UNIQUE. Las filas se copian tal cual.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE anulacion_cobro_cc (
	id               INTEGER PRIMARY KEY CHECK (id > 0),
	pago_id          INTEGER NOT NULL UNIQUE REFERENCES pago (id),
	-- AJUSTE positivo que devuelve la deuda.
	movimiento_cc_id INTEGER NOT NULL UNIQUE REFERENCES movimiento_cc (id),
	-- Turno abierto al anular: el descuento cuenta en este, aunque el cobro sea de otro (RN-22).
	turno_id         INTEGER NOT NULL REFERENCES caja_turno (id),
	monto_centavos   INTEGER NOT NULL CHECK (monto_centavos > 0),
	motivo           TEXT    NOT NULL CHECK (length(motivo) BETWEEN 1 AND 120),
	usuario_id       INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por   INTEGER NOT NULL REFERENCES usuario (id),
	clave_solicitud  TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	created_at       TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
CREATE INDEX anulacion_cobro_cc_turno ON anulacion_cobro_cc (turno_id);
CREATE INDEX anulacion_cobro_cc_fecha ON anulacion_cobro_cc (created_at);

CREATE TRIGGER anulacion_cobro_cc_alta BEFORE INSERT ON anulacion_cobro_cc
BEGIN
	SELECT RAISE(ABORT, 'anulacion_cobro_cc es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM anulacion_cobro_cc WHERE id = NEW.id OR pago_id = NEW.pago_id
		OR movimiento_cc_id = NEW.movimiento_cc_id OR clave_solicitud = NEW.clave_solicitud);
	SELECT RAISE(ABORT, 'anulacion_cobro_cc: tiene que ser un cobro de cuenta aprobado y un AJUSTE del cliente, sin venta, por el mismo monto')
	WHERE NOT EXISTS (
		SELECT 1 FROM pago p JOIN movimiento_cc c ON c.id = p.movimiento_cc_id, movimiento_cc a
		WHERE p.id = NEW.pago_id AND p.estado = 'APROBADO' AND p.monto_centavos = NEW.monto_centavos
			AND a.id = NEW.movimiento_cc_id AND a.cliente_id = c.cliente_id AND a.tipo = 'AJUSTE' AND a.venta_id IS NULL
			AND a.monto_centavos = NEW.monto_centavos);
	SELECT RAISE(ABORT, 'anulacion_cobro_cc: el turno tiene que estar abierto')
	WHERE NOT EXISTS (SELECT 1 FROM caja_turno WHERE id = NEW.turno_id AND estado = 'ABIERTO');
END;
CREATE TRIGGER anulacion_cobro_cc_sin_update BEFORE UPDATE ON anulacion_cobro_cc
BEGIN
	SELECT RAISE(ABORT, 'anulacion_cobro_cc es de solo agregado');
END;
CREATE TRIGGER anulacion_cobro_cc_sin_delete BEFORE DELETE ON anulacion_cobro_cc
BEGIN
	SELECT RAISE(ABORT, 'anulacion_cobro_cc es de solo agregado');
END;

-- El cobro anulado y el AJUSTE que lo anula: se compensan entre sí y no se imputan ni cuentan para la antigüedad (RN-01).
CREATE VIEW movimiento_cc_anulado AS
	SELECT movimiento_cc_id AS movimiento_id FROM anulacion_cobro_cc
	UNION ALL
	SELECT p.movimiento_cc_id FROM anulacion_cobro_cc a JOIN pago p ON p.id = a.pago_id;

-- imputacion_cc sin UNIQUE.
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
	created_at           TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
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
CREATE INDEX imputacion_cc_abono ON imputacion_cc (abono_movimiento_id, cargo_movimiento_id, facturable);

-- Imputaciones de un cobro anulado: la fila original no se toca y deja de contar.
CREATE TABLE imputacion_cc_anulada (
	imputacion_id INTEGER PRIMARY KEY REFERENCES imputacion_cc (id),
	anulacion_id  INTEGER NOT NULL REFERENCES anulacion_cobro_cc (id),
	created_at    TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER imputacion_cc_anulada_alta BEFORE INSERT ON imputacion_cc_anulada
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc_anulada es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM imputacion_cc_anulada WHERE imputacion_id = NEW.imputacion_id);
	SELECT RAISE(ABORT, 'imputacion_cc_anulada: la imputación no es del cobro anulado')
	WHERE NOT EXISTS (SELECT 1 FROM imputacion_cc i JOIN pago p ON p.movimiento_cc_id = i.abono_movimiento_id
		JOIN anulacion_cobro_cc a ON a.pago_id = p.id WHERE i.id = NEW.imputacion_id AND a.id = NEW.anulacion_id);
END;
CREATE TRIGGER imputacion_cc_anulada_sin_update BEFORE UPDATE ON imputacion_cc_anulada
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc_anulada es de solo agregado');
END;
CREATE TRIGGER imputacion_cc_anulada_sin_delete BEFORE DELETE ON imputacion_cc_anulada
BEGIN
	SELECT RAISE(ABORT, 'imputacion_cc_anulada es de solo agregado');
END;

-- Las imputaciones que cuentan. Todo lo que suma imputaciones lee de acá.
CREATE VIEW imputacion_cc_vigente AS
	SELECT i.id, i.abono_movimiento_id, i.cargo_movimiento_id, i.monto_centavos, i.facturable, i.created_at
	FROM imputacion_cc i WHERE NOT EXISTS (SELECT 1 FROM imputacion_cc_anulada x WHERE x.imputacion_id = i.id);

CREATE TRIGGER imputacion_cc_alta BEFORE INSERT ON imputacion_cc
BEGIN
	-- Un abono cubre una deuda una sola vez por tipo, salvo que esa deuda se haya vuelto a abrir al anular un cobro.
	SELECT RAISE(ABORT, 'imputacion_cc es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM imputacion_cc WHERE id = NEW.id
		OR (abono_movimiento_id = NEW.abono_movimiento_id AND cargo_movimiento_id = NEW.cargo_movimiento_id
			AND facturable = NEW.facturable
			AND NOT EXISTS (SELECT 1 FROM imputacion_cc_anulada x JOIN imputacion_cc y ON y.id = x.imputacion_id
				WHERE y.cargo_movimiento_id = NEW.cargo_movimiento_id)));

	SELECT RAISE(ABORT, 'imputacion_cc: un cobro anulado y su ajuste no se imputan')
	WHERE EXISTS (SELECT 1 FROM movimiento_cc_anulado WHERE movimiento_id IN (NEW.abono_movimiento_id, NEW.cargo_movimiento_id));

	SELECT RAISE(ABORT, 'imputacion_cc: abono y deuda tienen que ser del mismo cliente, con abono negativo y deuda positiva')
	WHERE NOT EXISTS (
		SELECT 1 FROM movimiento_cc a, movimiento_cc d
		WHERE a.id = NEW.abono_movimiento_id AND d.id = NEW.cargo_movimiento_id
		  AND a.cliente_id = d.cliente_id AND a.monto_centavos < 0 AND d.monto_centavos > 0);

	SELECT RAISE(ABORT, 'imputacion_cc: lo imputado a la deuda supera su monto')
	WHERE COALESCE((SELECT SUM(monto_centavos) FROM imputacion_cc_vigente WHERE cargo_movimiento_id = NEW.cargo_movimiento_id), 0) + NEW.monto_centavos
		> (SELECT monto_centavos FROM movimiento_cc WHERE id = NEW.cargo_movimiento_id);

	SELECT RAISE(ABORT, 'imputacion_cc: lo imputado desde el abono supera su monto')
	WHERE COALESCE((SELECT SUM(monto_centavos) FROM imputacion_cc_vigente WHERE abono_movimiento_id = NEW.abono_movimiento_id), 0) + NEW.monto_centavos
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

-- Lo que cada abono tiene de facturable (0103), sin lo anulado.
CREATE VIEW imputacion_facturable AS
	SELECT abono_movimiento_id, cargo_movimiento_id, monto_centavos, created_at FROM imputacion_cc_vigente WHERE facturable = 1
	UNION ALL
	SELECT i.abono_movimiento_id, i.cargo_movimiento_id, r.monto_centavos, r.created_at
	FROM imputacion_cc_refacturada r JOIN imputacion_cc_vigente i ON i.id = r.imputacion_id;

-- Lo que factura un cobro de cuenta: lo facturable que cubrió al anotarse más lo que sobró, si salió en su factura. Lo que
-- ese sobrante cubre después ya está contado. Un cobro anulado no factura nada.
CREATE VIEW cobro_cc_facturable AS
	SELECT p.id AS pago_id, CASE WHEN EXISTS (SELECT 1 FROM anulacion_cobro_cc n WHERE n.pago_id = p.id) THEN 0 ELSE
		COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_facturable i WHERE i.abono_movimiento_id = p.movimiento_cc_id
			AND NOT ((i.cargo_movimiento_id > i.abono_movimiento_id OR i.created_at > m.created_at)
				AND EXISTS (SELECT 1 FROM cobro_cc_excedente e WHERE e.pago_id = p.id AND e.facturado = 1))), 0)
		+ COALESCE((SELECT e.excedente_centavos FROM cobro_cc_excedente e WHERE e.pago_id = p.id AND e.facturado = 1), 0)
		END AS monto_centavos
	FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id;

-- Lo anulado con Nota de Crédito que todavía no se volvió a facturar, por venta (0103). Suma lo que la «C» no llevó porque
-- lo había facturado un cobro que después se anuló.
CREATE VIEW venta_refacturable AS
	SELECT a.venta_id, a.anulado
		+ COALESCE((SELECT SUM(i.monto_centavos) FROM movimiento_cc m JOIN imputacion_cc i ON i.cargo_movimiento_id = m.id AND i.facturable = 1
			JOIN imputacion_cc_anulada x ON x.imputacion_id = i.id WHERE m.venta_id = a.venta_id AND m.tipo = 'CARGO'), 0)
		- COALESCE((SELECT SUM(x.monto_centavos) FROM comprobante_fiscal x WHERE x.venta_id = a.venta_id AND x.tipo_cbte = 11
			AND x.pago_id IS NULL AND x.cobro_recibido_id IS NULL AND x.estado <> 'Descartado' AND x.id > a.primera), 0)
		- COALESCE((SELECT SUM(r.monto_centavos) FROM imputacion_cc_refacturada r JOIN imputacion_cc_vigente i ON i.id = r.imputacion_id
			JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id WHERE m.venta_id = a.venta_id), 0) AS monto_centavos
	FROM (SELECT s.venta_id, SUM(s.monto_centavos) AS anulado, MIN(c.id) AS primera
		FROM nota_credito_venta s
		JOIN comprobante_fiscal n ON n.id = s.nota_credito_id AND n.estado = 'FacturadaCAE'
		JOIN comprobante_fiscal c ON c.id = s.comprobante_id AND c.pago_id IS NULL AND c.cobro_recibido_id IS NULL
		GROUP BY s.venta_id) a;

-- Si una compra fiada está facturada, sin contar los cobros anulados. movimiento_cc.facturado no vuelve de 1 a 0: esta vista
-- es lo que se lee. La marca la puso la «C» de la venta (lo facturable imputado nunca llegó al monto) o los cobros que la
-- cubrieron enteros; en este caso vale mientras los que quedan la cubran.
-- refacturable: hasta cuánto de una compra facturada con «C» se puede volver a facturar con un cobro.
CREATE VIEW cargo_cc_facturacion AS
	SELECT f.id AS movimiento_id,
		f.facturado = 1 AND (f.total < f.monto_centavos OR f.vigente >= f.monto_centavos) AS facturado,
		CASE WHEN f.facturado = 1 AND f.total < f.monto_centavos THEN max(0, COALESCE(
			(SELECT v.monto_centavos FROM venta_refacturable v WHERE v.venta_id = f.venta_id),
			f.total - f.vigente - COALESCE((SELECT SUM(r.monto_centavos) FROM imputacion_cc_refacturada r
				JOIN imputacion_cc_vigente i ON i.id = r.imputacion_id WHERE i.cargo_movimiento_id = f.id), 0))) ELSE 0 END AS refacturable_centavos
	FROM (SELECT m.id, m.venta_id, m.monto_centavos, m.facturado,
			COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc i WHERE i.cargo_movimiento_id = m.id AND i.facturable = 1), 0) AS total,
			COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc_vigente i WHERE i.cargo_movimiento_id = m.id AND i.facturable = 1), 0) AS vigente
		FROM movimiento_cc m WHERE m.tipo = 'CARGO') f;

-- RN-12: en tarjeta a mano, el cupón de un cobro de cuenta anulado se puede volver a cargar. Un índice único no puede mirar
-- otra tabla: el control queda en el trigger, que ya existía, y el índice sirve para buscar.
DROP INDEX pago_cupon_manual;
CREATE INDEX pago_cupon_manual ON pago (cuenta_cobro_id, lote, cupon) WHERE lote IS NOT NULL AND cupon IS NOT NULL;
DROP TRIGGER pago_sin_reemplazo;
CREATE TRIGGER pago_sin_reemplazo BEFORE INSERT ON pago
WHEN EXISTS (SELECT 1 FROM pago WHERE id = NEW.id)
  OR (NEW.id_externo IS NOT NULL AND EXISTS (SELECT 1 FROM pago WHERE id_externo = NEW.id_externo))
  OR (NEW.cuenta_cobro_id IS NOT NULL AND NEW.lote IS NOT NULL AND NEW.cupon IS NOT NULL AND EXISTS (
      SELECT 1 FROM pago p WHERE p.cuenta_cobro_id = NEW.cuenta_cobro_id AND p.lote = NEW.lote AND p.cupon = NEW.cupon
        AND NOT EXISTS (SELECT 1 FROM anulacion_cobro_cc a WHERE a.pago_id = p.id)
  ))
BEGIN
	SELECT RAISE(ABORT, 'pago es de solo agregado');
END;
