-- 0015_intento_cobro: intentos de cobro integrado (T-PC2-03, RN-03, 7.2, 7.4).
-- Registro de solo agregado: cambia de estado, nunca se borra.

CREATE TABLE intento_cobro (
	id                 INTEGER PRIMARY KEY CHECK (id > 0),
	venta_id           INTEGER NOT NULL REFERENCES venta (id),
	numero             INTEGER NOT NULL CHECK (numero > 0),
	medio              TEXT    NOT NULL CHECK (medio IN ('QR', 'POINT', 'PAYWAY', 'TRANSFERENCIA')),
	cuenta_cobro_id    INTEGER NOT NULL REFERENCES cuenta_cobro (id),
	monto_centavos     INTEGER NOT NULL CHECK (monto_centavos > 0),
	idempotency_key    TEXT    NOT NULL UNIQUE,
	external_reference TEXT    NOT NULL UNIQUE,
	mp_order_id        TEXT,
	estado             TEXT    NOT NULL CHECK (estado IN ('Creado', 'EsperandoPago', 'Aprobado', 'Rechazado', 'Vencido', 'Cancelado', 'Timeout')),
	respuesta_json     TEXT,
	vence_en           TEXT    NOT NULL CHECK (vence_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	imprimir           INTEGER NOT NULL CHECK (imprimir IN (0, 1)),
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	-- "Entendido" del aviso que quedó en respuesta_json: lo único que se anota
	-- en un intento final.
	visto_en           TEXT    CHECK (visto_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (venta_id, numero)
) STRICT;

-- Un intento abierto por venta y uno por cuenta (la caja de MP).
CREATE UNIQUE INDEX intento_abierto_venta ON intento_cobro (venta_id) WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout');
CREATE UNIQUE INDEX intento_abierto_cuenta ON intento_cobro (cuenta_cobro_id) WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout');

CREATE TRIGGER intento_cobro_sin_reemplazo BEFORE INSERT ON intento_cobro
WHEN EXISTS (SELECT 1 FROM intento_cobro WHERE id = NEW.id
	OR (venta_id = NEW.venta_id AND numero = NEW.numero)
	OR idempotency_key = NEW.idempotency_key OR external_reference = NEW.external_reference
	OR (NEW.estado IN ('Creado', 'EsperandoPago', 'Timeout') AND estado IN ('Creado', 'EsperandoPago', 'Timeout')
		AND (venta_id = NEW.venta_id OR cuenta_cobro_id = NEW.cuenta_cobro_id)))
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro es de solo agregado');
END;

CREATE TRIGGER intento_cobro_sin_delete BEFORE DELETE ON intento_cobro
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro es de solo agregado');
END;

CREATE TRIGGER intento_cobro_inmutable BEFORE UPDATE ON intento_cobro
WHEN (OLD.estado IN ('Aprobado', 'Rechazado', 'Vencido', 'Cancelado')
	AND (OLD.visto_en IS NOT NULL OR NEW.visto_en IS NULL OR NEW.estado IS NOT OLD.estado
		OR NEW.respuesta_json IS NOT OLD.respuesta_json OR NEW.mp_order_id IS NOT OLD.mp_order_id))
  OR (OLD.estado IN ('Creado', 'EsperandoPago', 'Timeout') AND NEW.visto_en IS NOT NULL)
  OR NEW.id IS NOT OLD.id
  OR NEW.venta_id IS NOT OLD.venta_id
  OR NEW.numero IS NOT OLD.numero
  OR NEW.medio IS NOT OLD.medio
  OR NEW.cuenta_cobro_id IS NOT OLD.cuenta_cobro_id
  OR NEW.monto_centavos IS NOT OLD.monto_centavos
  OR NEW.idempotency_key IS NOT OLD.idempotency_key
  OR NEW.external_reference IS NOT OLD.external_reference
  OR NEW.vence_en IS NOT OLD.vence_en
  OR NEW.imprimir IS NOT OLD.imprimir
  OR NEW.created_at IS NOT OLD.created_at
  OR (OLD.mp_order_id IS NOT NULL AND NEW.mp_order_id IS NOT OLD.mp_order_id)
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro: ese dato no cambia');
END;

CREATE TRIGGER intento_cobro_transicion BEFORE UPDATE OF estado ON intento_cobro
WHEN NEW.estado IS NOT OLD.estado AND NOT (
	(OLD.estado = 'Creado' AND NEW.estado IN ('EsperandoPago', 'Rechazado', 'Timeout'))
	OR (OLD.estado = 'EsperandoPago' AND NEW.estado IN ('Aprobado', 'Vencido', 'Cancelado', 'Rechazado', 'Timeout'))
	OR (OLD.estado = 'Timeout' AND NEW.estado IN ('Aprobado', 'Cancelado')))
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro: transición no permitida');
END;

-- Un pago por intento.
CREATE UNIQUE INDEX pago_intento_cobro ON pago (intento_cobro_id) WHERE intento_cobro_id IS NOT NULL;

CREATE TRIGGER pago_intento_de_su_venta BEFORE INSERT ON pago
WHEN NEW.intento_cobro_id IS NOT NULL
  AND (NOT EXISTS (SELECT 1 FROM intento_cobro WHERE id = NEW.intento_cobro_id AND venta_id = NEW.venta_id)
	OR EXISTS (SELECT 1 FROM pago WHERE intento_cobro_id = NEW.intento_cobro_id))
BEGIN
	SELECT RAISE(ABORT, 'pago: el intento de cobro es de otra venta o ya tiene pago');
END;
