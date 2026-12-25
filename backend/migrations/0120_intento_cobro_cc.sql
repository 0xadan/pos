-- 0120_intento_cobro_cc: cobro de cuenta corriente con QR o Point (T-NUE-124, propuesta 0131, RN-03, 7.2, 7.4).
-- Los estados y pasos son los de intento_cobro; va aparte porque no tiene venta. Registro de solo agregado.
CREATE TABLE intento_cobro_cc (
	id                     INTEGER PRIMARY KEY CHECK (id > 0),
	cliente_id             INTEGER NOT NULL REFERENCES cliente (id),
	cuenta_cobro_id        INTEGER NOT NULL REFERENCES cuenta_cobro (id),
	medio                  TEXT    NOT NULL CHECK (medio IN ('QR', 'POINT')),
	monto_centavos         INTEGER NOT NULL CHECK (monto_centavos > 0),
	clave_solicitud        TEXT    NOT NULL UNIQUE,
	idempotency_key        TEXT    NOT NULL UNIQUE,
	external_reference     TEXT    NOT NULL UNIQUE CHECK (external_reference = 'cuenta-' || id),
	mp_order_id            TEXT,
	estado                 TEXT    NOT NULL CHECK (estado IN ('Creado', 'EsperandoPago', 'Aprobado', 'Rechazado', 'Vencido', 'Cancelado', 'Timeout')),
	vence_en               TEXT    NOT NULL CHECK (vence_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	respuesta_json         TEXT    CHECK (json_valid(respuesta_json)),
	nota                   TEXT,
	receptor_doc_tipo      INTEGER,
	receptor_doc_nro       TEXT,
	receptor_condicion_iva INTEGER,
	tope_centavos          INTEGER NOT NULL CHECK (tope_centavos >= 0),
	a_favor                INTEGER NOT NULL CHECK (a_favor IN (0, 1)),
	imprimir               INTEGER NOT NULL CHECK (imprimir IN (0, 1)),
	usuario_id             INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id         INTEGER NOT NULL REFERENCES dispositivo (id),
	pago_id                INTEGER UNIQUE REFERENCES pago (id),
	-- Un pago aprobado que llegó tarde: espera que una persona lo anote o lo marque devuelto.
	tardio                 TEXT    CHECK (tardio IN ('PENDIENTE', 'ANOTADO', 'DEVUELTO')),
	-- «Entendido» del aviso de un cobro cancelado que no se pudo confirmar (igual que intento_cobro).
	visto_en               TEXT    CHECK (visto_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at             TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	-- Aprobado = registrado (con su pago) o tardío sin anotar.
	CHECK ((estado = 'Aprobado') = (pago_id IS NOT NULL OR tardio IS NOT NULL)),
	CHECK (tardio IS NULL OR (tardio = 'ANOTADO') = (pago_id IS NOT NULL))
) STRICT;

-- Un intento abierto por cuenta de cobro, contando los de intento_cobro (los dos triggers de abajo).
CREATE UNIQUE INDEX intento_cc_abierto_cuenta ON intento_cobro_cc (cuenta_cobro_id) WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout');
CREATE INDEX intento_cc_cliente ON intento_cobro_cc (cliente_id);
CREATE INDEX intento_cc_order ON intento_cobro_cc (mp_order_id);
CREATE INDEX intento_cc_tardio ON intento_cobro_cc (id) WHERE tardio = 'PENDIENTE';
CREATE INDEX intento_cc_id_externo ON intento_cobro_cc (CAST(json_extract(respuesta_json, '$.id_externo') AS TEXT)) WHERE estado = 'Aprobado';

CREATE TRIGGER intento_cc_sin_reemplazo BEFORE INSERT ON intento_cobro_cc
WHEN EXISTS (SELECT 1 FROM intento_cobro_cc WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud
	OR idempotency_key = NEW.idempotency_key OR external_reference = NEW.external_reference
	OR (NEW.pago_id IS NOT NULL AND pago_id = NEW.pago_id)
	OR (NEW.estado IN ('Creado', 'EsperandoPago', 'Timeout') AND estado IN ('Creado', 'EsperandoPago', 'Timeout')
		AND cuenta_cobro_id = NEW.cuenta_cobro_id))
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro_cc es de solo agregado');
END;

CREATE TRIGGER intento_cc_cuenta_ocupada BEFORE INSERT ON intento_cobro_cc
WHEN NEW.estado IN ('Creado', 'EsperandoPago', 'Timeout') AND EXISTS (SELECT 1 FROM intento_cobro
	WHERE cuenta_cobro_id = NEW.cuenta_cobro_id AND estado IN ('Creado', 'EsperandoPago', 'Timeout'))
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro_cc: esa cuenta ya tiene un cobro abierto');
END;

CREATE TRIGGER intento_cobro_cuenta_ocupada_cc BEFORE INSERT ON intento_cobro
WHEN NEW.estado IN ('Creado', 'EsperandoPago', 'Timeout') AND EXISTS (SELECT 1 FROM intento_cobro_cc
	WHERE cuenta_cobro_id = NEW.cuenta_cobro_id AND estado IN ('Creado', 'EsperandoPago', 'Timeout'))
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro: esa cuenta ya tiene un cobro abierto');
END;

CREATE TRIGGER intento_cc_sin_borrado BEFORE DELETE ON intento_cobro_cc
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro_cc es de solo agregado');
END;

CREATE TRIGGER intento_cc_inmutable BEFORE UPDATE ON intento_cobro_cc
WHEN NEW.id IS NOT OLD.id OR NEW.cliente_id IS NOT OLD.cliente_id OR NEW.cuenta_cobro_id IS NOT OLD.cuenta_cobro_id
  OR NEW.medio IS NOT OLD.medio OR NEW.monto_centavos IS NOT OLD.monto_centavos
  OR NEW.clave_solicitud IS NOT OLD.clave_solicitud OR NEW.idempotency_key IS NOT OLD.idempotency_key
  OR NEW.external_reference IS NOT OLD.external_reference OR NEW.vence_en IS NOT OLD.vence_en
  OR NEW.nota IS NOT OLD.nota OR NEW.receptor_doc_tipo IS NOT OLD.receptor_doc_tipo
  OR NEW.receptor_doc_nro IS NOT OLD.receptor_doc_nro OR NEW.receptor_condicion_iva IS NOT OLD.receptor_condicion_iva
  OR NEW.tope_centavos IS NOT OLD.tope_centavos OR NEW.a_favor IS NOT OLD.a_favor OR NEW.imprimir IS NOT OLD.imprimir
  OR NEW.usuario_id IS NOT OLD.usuario_id OR NEW.dispositivo_id IS NOT OLD.dispositivo_id
  OR NEW.created_at IS NOT OLD.created_at
  OR (OLD.mp_order_id IS NOT NULL AND NEW.mp_order_id IS NOT OLD.mp_order_id)
  -- Un intento cerrado solo admite resolver el pago tardío, y anotar una vez que el aviso se vio.
  OR (OLD.estado IN ('Aprobado', 'Rechazado', 'Vencido', 'Cancelado')
	AND (NEW.estado IS NOT OLD.estado OR NEW.respuesta_json IS NOT OLD.respuesta_json OR NEW.mp_order_id IS NOT OLD.mp_order_id))
  OR (OLD.pago_id IS NOT NULL AND NEW.pago_id IS NOT OLD.pago_id)
  OR (OLD.tardio IS NOT NULL AND NEW.tardio IS NOT OLD.tardio AND (OLD.tardio <> 'PENDIENTE' OR NEW.tardio IS NULL))
  OR (OLD.estado = 'Aprobado' AND OLD.tardio IS NULL AND NEW.tardio IS NOT NULL)
  OR (OLD.visto_en IS NOT NULL AND NEW.visto_en IS NOT OLD.visto_en)
  OR (NEW.visto_en IS NOT NULL AND OLD.estado IN ('Creado', 'EsperandoPago', 'Timeout'))
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro_cc: ese dato no cambia');
END;

CREATE TRIGGER intento_cc_transicion BEFORE UPDATE OF estado ON intento_cobro_cc
WHEN NEW.estado IS NOT OLD.estado AND NOT (
	(OLD.estado = 'Creado' AND NEW.estado IN ('EsperandoPago', 'Rechazado', 'Timeout'))
	OR (OLD.estado = 'EsperandoPago' AND NEW.estado IN ('Aprobado', 'Vencido', 'Cancelado', 'Rechazado', 'Timeout'))
	OR (OLD.estado = 'Timeout' AND NEW.estado IN ('Aprobado', 'Cancelado')))
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro_cc: transición no permitida');
END;

-- El pago es de ese cliente, esa cuenta y ese medio.
CREATE TRIGGER intento_cc_pago_propio BEFORE UPDATE OF pago_id ON intento_cobro_cc
WHEN NEW.pago_id IS NOT NULL AND OLD.pago_id IS NULL AND NOT EXISTS (
	SELECT 1 FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id
	WHERE p.id = NEW.pago_id AND m.cliente_id = NEW.cliente_id AND p.cuenta_cobro_id = NEW.cuenta_cobro_id
		AND p.id_externo IS NOT NULL AND p.medio = CASE NEW.medio WHEN 'QR' THEN 'QR' ELSE 'TARJETA' END)
BEGIN
	SELECT RAISE(ABORT, 'intento_cobro_cc: el pago es de otro cobro');
END;
