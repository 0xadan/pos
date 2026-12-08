-- 0013_cuentas_cobro_manual: CUITs de monotributo, cuentas de cobro Manual y conciliación por lote (T-PC1-23).
-- Documento maestro 7.2 (CUIT_MONOTRIBUTO, CUENTA_COBRO, CONCILIACION_LOTE), RF-07, RF-20, RF-53, RN-12, RN-22.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z, controlado con CHECK.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- CUIT_MONOTRIBUTO (7.2): titulares habilitados para asociar cuentas de cobro.
CREATE TABLE cuit_monotributo (
	cuit                  TEXT    PRIMARY KEY CHECK (length(cuit) = 11 AND cuit NOT GLOB '*[^0-9]*'),
	razon_social          TEXT    NOT NULL CHECK (length(trim(razon_social)) >= 1 AND length(razon_social) <= 100),
	domicilio             TEXT,
	inicio_actividades    TEXT,
	iibb                  TEXT,
	punto_venta           INTEGER,
	categoria             TEXT,
	cert_cifrado          TEXT,
	clave_privada_cifrada TEXT,
	cert_vence            TEXT,
	ta_cifrado            TEXT,
	activo                INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at            TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at            TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at            TEXT    CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((activo = 1) = (deleted_at IS NULL))
) STRICT;

CREATE TRIGGER cuit_monotributo_sin_reemplazo BEFORE INSERT ON cuit_monotributo
WHEN EXISTS (SELECT 1 FROM cuit_monotributo WHERE cuit = NEW.cuit)
BEGIN
	SELECT RAISE(ABORT, 'cuit_monotributo: cuit duplicado');
END;

CREATE TRIGGER cuit_monotributo_sin_delete BEFORE DELETE ON cuit_monotributo
BEGIN
	SELECT RAISE(ABORT, 'cuit_monotributo no se borra');
END;

CREATE TRIGGER cuit_monotributo_inmutable BEFORE UPDATE ON cuit_monotributo
WHEN NEW.cuit IS NOT OLD.cuit OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'cuit_monotributo: cuit y created_at no cambian');
END;

-- CUENTA_COBRO (7.2 + ADR 0024): medios digitales habilitados por cuenta.
CREATE TABLE cuenta_cobro (
	id                   INTEGER PRIMARY KEY CHECK (id > 0),
	cuit                 TEXT    NOT NULL REFERENCES cuit_monotributo (cuit),
	tipo                 TEXT    NOT NULL CHECK (tipo IN ('MP', 'POINT', 'PAYWAY', 'MANUAL')),
	nombre               TEXT    NOT NULL CHECK (length(trim(nombre)) >= 1 AND length(nombre) <= 100),
	alias                TEXT    CHECK (alias IS NULL OR length(alias) <= 100),
	cvu                  TEXT    CHECK (cvu IS NULL OR length(cvu) <= 100),
	mp_user_id           TEXT,
	mp_store_id          TEXT,
	mp_external_pos_id   TEXT,
	terminal_id          TEXT    CHECK (terminal_id IS NULL OR length(terminal_id) <= 100),
	token_cifrado        TEXT,
	admite_transferencia INTEGER NOT NULL DEFAULT 0 CHECK (admite_transferencia IN (0, 1)),
	admite_qr            INTEGER NOT NULL DEFAULT 0 CHECK (admite_qr IN (0, 1)),
	admite_tarjeta       INTEGER NOT NULL DEFAULT 0 CHECK (admite_tarjeta IN (0, 1)),
	activo               INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at           TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at           TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at           TEXT    CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (admite_transferencia + admite_qr + admite_tarjeta >= 1),
	CHECK ((activo = 1) = (deleted_at IS NULL))
) STRICT;

CREATE UNIQUE INDEX cuenta_cobro_nombre_activo ON cuenta_cobro (nombre) WHERE activo = 1;
CREATE INDEX cuenta_cobro_cuit ON cuenta_cobro (cuit);

CREATE TRIGGER cuit_monotributo_baja_con_cuentas BEFORE UPDATE OF activo ON cuit_monotributo
WHEN OLD.activo = 1 AND NEW.activo = 0
  AND EXISTS (SELECT 1 FROM cuenta_cobro WHERE cuit = OLD.cuit AND activo = 1)
BEGIN
	SELECT RAISE(ABORT, 'cuit_monotributo: no se puede dar de baja con cuentas activas');
END;

CREATE TRIGGER cuenta_cobro_sin_reemplazo BEFORE INSERT ON cuenta_cobro
WHEN EXISTS (SELECT 1 FROM cuenta_cobro WHERE id = NEW.id)
  OR (NEW.activo = 1 AND EXISTS (SELECT 1 FROM cuenta_cobro WHERE nombre = NEW.nombre AND activo = 1))
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: id o nombre activo repetido');
END;

CREATE TRIGGER cuenta_cobro_cuit_activo_insert BEFORE INSERT ON cuenta_cobro
WHEN NEW.activo = 1
  AND NOT EXISTS (SELECT 1 FROM cuit_monotributo WHERE cuit = NEW.cuit AND activo = 1)
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: requiere un CUIT activo');
END;

CREATE TRIGGER cuenta_cobro_cuit_activo_update BEFORE UPDATE OF cuit, activo ON cuenta_cobro
WHEN NEW.activo = 1
  AND NOT EXISTS (SELECT 1 FROM cuit_monotributo WHERE cuit = NEW.cuit AND activo = 1)
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: requiere un CUIT activo');
END;

CREATE TRIGGER cuenta_cobro_sin_delete BEFORE DELETE ON cuenta_cobro
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro no se borra');
END;

CREATE TRIGGER cuenta_cobro_inmutable BEFORE UPDATE ON cuenta_cobro
WHEN NEW.id IS NOT OLD.id OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: id y created_at no cambian');
END;

CREATE TRIGGER cuenta_cobro_nombre_unico_update BEFORE UPDATE OF nombre, activo ON cuenta_cobro
WHEN (NEW.activo = 1 OR NEW.nombre IS NOT OLD.nombre)
  AND EXISTS (SELECT 1 FROM cuenta_cobro WHERE nombre = NEW.nombre AND activo = 1 AND id <> OLD.id)
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: nombre activo repetido');
END;

-- Integridad referencial para pago.cuenta_cobro_id sin editar 0007_clientes_cc_pagos.sql.
CREATE INDEX pago_cuenta_cobro ON pago (cuenta_cobro_id) WHERE cuenta_cobro_id IS NOT NULL;

CREATE TRIGGER pago_cuenta_cobro_insert BEFORE INSERT ON pago
WHEN NEW.cuenta_cobro_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM cuenta_cobro WHERE id = NEW.cuenta_cobro_id)
BEGIN
	SELECT RAISE(ABORT, 'pago: cuenta_cobro_id inexistente');
END;

CREATE TRIGGER pago_cuenta_cobro_update BEFORE UPDATE OF cuenta_cobro_id ON pago
WHEN NEW.cuenta_cobro_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM cuenta_cobro WHERE id = NEW.cuenta_cobro_id)
BEGIN
	SELECT RAISE(ABORT, 'pago: cuenta_cobro_id inexistente');
END;

-- CONCILIACION_LOTE (ADR 0024): registro de solo agregado por turno, cuenta y lote.
CREATE TABLE conciliacion_lote (
	id                  INTEGER PRIMARY KEY CHECK (id > 0),
	turno_id            INTEGER NOT NULL REFERENCES caja_turno (id),
	cuenta_cobro_id     INTEGER NOT NULL REFERENCES cuenta_cobro (id),
	lote                TEXT    NOT NULL CHECK (length(trim(lote)) >= 1 AND length(lote) <= 40),
	esperado_centavos   INTEGER NOT NULL CHECK (esperado_centavos BETWEEN 0 AND 10000000000),
	declarado_centavos  INTEGER CHECK (declarado_centavos IS NULL OR declarado_centavos BETWEEN 0 AND 10000000000),
	diferencia_centavos INTEGER CHECK (diferencia_centavos IS NULL OR diferencia_centavos BETWEEN -10000000000 AND 10000000000),
	conciliado          INTEGER NOT NULL DEFAULT 0 CHECK (conciliado IN (0, 1)),
	usuario_id          INTEGER NOT NULL REFERENCES usuario (id),
	created_at          TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (turno_id, cuenta_cobro_id, lote),
	CHECK ((declarado_centavos IS NULL) = (diferencia_centavos IS NULL)),
	CHECK (conciliado = 0 OR declarado_centavos IS NOT NULL)
) STRICT;

CREATE INDEX conciliacion_lote_turno ON conciliacion_lote (turno_id);

CREATE TRIGGER conciliacion_lote_sin_reemplazo BEFORE INSERT ON conciliacion_lote
WHEN EXISTS (SELECT 1 FROM conciliacion_lote
	WHERE id = NEW.id OR (turno_id = NEW.turno_id AND cuenta_cobro_id = NEW.cuenta_cobro_id AND lote = NEW.lote))
BEGIN
	SELECT RAISE(ABORT, 'conciliacion_lote es de solo agregado');
END;

CREATE TRIGGER conciliacion_lote_sin_update BEFORE UPDATE ON conciliacion_lote
BEGIN
	SELECT RAISE(ABORT, 'conciliacion_lote es de solo agregado');
END;

CREATE TRIGGER conciliacion_lote_sin_delete BEFORE DELETE ON conciliacion_lote
BEGIN
	SELECT RAISE(ABORT, 'conciliacion_lote es de solo agregado');
END;

CREATE TRIGGER conciliacion_lote_turno_abierto BEFORE INSERT ON conciliacion_lote
WHEN NOT EXISTS (SELECT 1 FROM caja_turno WHERE id = NEW.turno_id AND estado = 'ABIERTO')
BEGIN
	SELECT RAISE(ABORT, 'conciliacion_lote: el turno debe estar ABIERTO');
END;
