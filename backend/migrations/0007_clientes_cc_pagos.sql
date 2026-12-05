-- 0007_clientes_cc_pagos: clientes, cuenta corriente, pagos e integridad de venta.cliente_id (T-PC1-15).
-- Documento maestro 7.2 (CLIENTE, MOVIMIENTO_CC, PAGO), RF-21, RF-71, RN-22, RNF-12, RNF-14, RNF-15.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z, controlado con CHECK.
-- movimiento_cc y pago son tablas de registro de solo agregado (sin DELETE físico, sin REPLACE/UPSERT).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- CLIENTE (7.2): maestro con borrado lógico (activo = 1 <=> deleted_at IS NULL).
CREATE TABLE cliente (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	nombre          TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 100),
	telefono        TEXT    CHECK (telefono IS NULL OR length(telefono) BETWEEN 1 AND 40),
	doc_nro         TEXT    CHECK (doc_nro IS NULL OR (length(doc_nro) IN (7, 8, 11) AND doc_nro NOT GLOB '*[^0-9]*')),
	limite_centavos INTEGER NOT NULL DEFAULT 0 CHECK (limite_centavos BETWEEN 0 AND 10000000000),
	activo          INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at      TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at      TEXT    CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((activo = 1) = (deleted_at IS NULL))
) STRICT;

-- doc_nro único solo entre clientes activos cuando se informa.
CREATE UNIQUE INDEX cliente_doc_nro_activo ON cliente (doc_nro) WHERE doc_nro IS NOT NULL AND activo = 1;
CREATE INDEX cliente_activo_nombre ON cliente (activo, nombre COLLATE NOCASE);

-- Evita INSERT OR REPLACE / REPLACE tanto por id como por doc_nro activo (aunque recursive_triggers esté en 0).
CREATE TRIGGER cliente_sin_reemplazo BEFORE INSERT ON cliente
WHEN EXISTS (SELECT 1 FROM cliente WHERE id = NEW.id)
  OR (NEW.doc_nro IS NOT NULL AND NEW.activo = 1 AND EXISTS (
      SELECT 1 FROM cliente WHERE doc_nro = NEW.doc_nro AND activo = 1
  ))
BEGIN
	SELECT RAISE(ABORT, 'cliente es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM cliente WHERE id = NEW.id);
	SELECT RAISE(ABORT, 'cliente: doc_nro repetido');
END;

CREATE TRIGGER cliente_sin_delete BEFORE DELETE ON cliente
BEGIN
	SELECT RAISE(ABORT, 'cliente es de solo agregado');
END;

CREATE TRIGGER cliente_id_inmutable BEFORE UPDATE ON cliente
WHEN NEW.id IS NOT OLD.id OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'cliente: id y created_at no cambian');
END;

-- Evita UPDATE OR REPLACE sobre doc_nro o reactivación chocando con otro cliente activo (sin recursive_triggers).
CREATE TRIGGER cliente_doc_unico_update
BEFORE UPDATE OF doc_nro, activo ON cliente
WHEN NEW.doc_nro IS NOT NULL
  AND NEW.activo = 1
  AND EXISTS (SELECT 1 FROM cliente WHERE doc_nro = NEW.doc_nro AND activo = 1 AND id <> OLD.id)
BEGIN
	SELECT RAISE(ABORT, 'cliente: doc_nro repetido');
END;

-- Impide dar de baja un cliente si su saldo actual en cuenta corriente es distinto de cero.
CREATE TRIGGER cliente_baja_con_saldo BEFORE UPDATE ON cliente
WHEN OLD.activo = 1 AND NEW.activo = 0
  AND COALESCE((SELECT SUM(monto_centavos) FROM movimiento_cc WHERE cliente_id = OLD.id), 0) <> 0
BEGIN
	SELECT RAISE(ABORT, 'cliente: no se puede dar de baja con saldo distinto de cero');
END;

-- MOVIMIENTO_CC (7.2): registro de solo agregado; el saldo es SUM(monto_centavos).
CREATE TABLE movimiento_cc (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	cliente_id     INTEGER NOT NULL REFERENCES cliente (id),
	venta_id       INTEGER REFERENCES venta (id),
	turno_id       INTEGER REFERENCES caja_turno (id),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	tipo           TEXT    NOT NULL CHECK (tipo IN ('CARGO', 'PAGO', 'AJUSTE', 'SALDO_INICIAL')),
	monto_centavos INTEGER NOT NULL CHECK (monto_centavos <> 0 AND monto_centavos BETWEEN -10000000000 AND 10000000000),
	facturado      INTEGER NOT NULL DEFAULT 0 CHECK (facturado IN (0, 1)),
	nota           TEXT    CHECK (nota IS NULL OR length(nota) <= 500),
	fecha_hora     TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (tipo = 'CARGO' OR facturado = 0),
	CHECK (tipo NOT IN ('CARGO', 'PAGO') OR turno_id IS NOT NULL),
	CHECK (tipo <> 'CARGO' OR monto_centavos > 0),
	CHECK (tipo <> 'PAGO' OR monto_centavos < 0)
) STRICT;

CREATE INDEX movimiento_cc_cliente_fecha ON movimiento_cc (cliente_id, fecha_hora, id);
CREATE INDEX movimiento_cc_venta ON movimiento_cc (venta_id) WHERE venta_id IS NOT NULL;
CREATE INDEX movimiento_cc_turno ON movimiento_cc (turno_id) WHERE turno_id IS NOT NULL;
CREATE INDEX movimiento_cc_cargos_pendientes ON movimiento_cc (cliente_id, fecha_hora, id) WHERE tipo = 'CARGO' AND facturado = 0;

CREATE TRIGGER movimiento_cc_sin_reemplazo BEFORE INSERT ON movimiento_cc
WHEN EXISTS (SELECT 1 FROM movimiento_cc WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'movimiento_cc es de solo agregado');
END;

CREATE TRIGGER movimiento_cc_sin_delete BEFORE DELETE ON movimiento_cc
BEGIN
	SELECT RAISE(ABORT, 'movimiento_cc es de solo agregado');
END;

CREATE TRIGGER movimiento_cc_inmutable BEFORE UPDATE ON movimiento_cc
WHEN NEW.id IS NOT OLD.id
  OR NEW.cliente_id IS NOT OLD.cliente_id
  OR NEW.venta_id IS NOT OLD.venta_id
  OR NEW.turno_id IS NOT OLD.turno_id
  OR NEW.usuario_id IS NOT OLD.usuario_id
  OR NEW.tipo IS NOT OLD.tipo
  OR NEW.monto_centavos IS NOT OLD.monto_centavos
  OR NEW.nota IS NOT OLD.nota
  OR NEW.fecha_hora IS NOT OLD.fecha_hora
  OR NEW.created_at IS NOT OLD.created_at
  OR (NEW.facturado IS NOT OLD.facturado AND NOT (OLD.tipo = 'CARGO' AND OLD.facturado = 0 AND NEW.facturado = 1))
BEGIN
	SELECT RAISE(ABORT, 'movimiento_cc es de solo agregado');
END;

-- PAGO (7.2): registro de solo agregado compartido con T-PC1-16/18/19/23, PC-2 y PC-3.
CREATE TABLE pago (
	id               INTEGER PRIMARY KEY CHECK (id > 0),
	venta_id         INTEGER REFERENCES venta (id),
	movimiento_cc_id INTEGER REFERENCES movimiento_cc (id),
	devolucion_id    INTEGER,
	turno_id         INTEGER NOT NULL REFERENCES caja_turno (id),
	intento_cobro_id INTEGER,
	cuenta_cobro_id  INTEGER,
	medio            TEXT    NOT NULL CHECK (medio IN ('EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO')),
	monto_centavos   INTEGER NOT NULL CHECK (monto_centavos <> 0 AND monto_centavos BETWEEN -10000000000 AND 10000000000),
	vuelto_centavos  INTEGER NOT NULL DEFAULT 0 CHECK (vuelto_centavos BETWEEN 0 AND 10000000000),
	estado           TEXT    NOT NULL DEFAULT 'APROBADO' CHECK (estado IN ('APROBADO', 'PENDIENTE', 'RECHAZADO', 'ANULADO')),
	id_externo       TEXT,
	aprobado_manual  INTEGER NOT NULL DEFAULT 0 CHECK (aprobado_manual IN (0, 1)),
	autorizado_por   INTEGER REFERENCES usuario (id),
	marca_tarjeta    TEXT,
	ultimos4         TEXT    CHECK (ultimos4 IS NULL OR (length(ultimos4) = 4 AND ultimos4 NOT GLOB '*[^0-9]*')),
	cuotas           INTEGER CHECK (cuotas IS NULL OR cuotas >= 1),
	lote             TEXT,
	cupon            TEXT,
	created_at       TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((venta_id IS NOT NULL) + (movimiento_cc_id IS NOT NULL) + (devolucion_id IS NOT NULL) = 1),
	CHECK ((devolucion_id IS NULL AND monto_centavos > 0) OR (devolucion_id IS NOT NULL AND monto_centavos < 0)),
	CHECK (medio = 'EFECTIVO' OR vuelto_centavos = 0)
) STRICT;

CREATE UNIQUE INDEX pago_id_externo ON pago (id_externo) WHERE id_externo IS NOT NULL;
CREATE UNIQUE INDEX pago_cupon_manual ON pago (cuenta_cobro_id, lote, cupon) WHERE lote IS NOT NULL AND cupon IS NOT NULL;
CREATE INDEX pago_turno_medio ON pago (turno_id, medio);
CREATE INDEX pago_venta ON pago (venta_id) WHERE venta_id IS NOT NULL;
CREATE INDEX pago_movimiento_cc ON pago (movimiento_cc_id) WHERE movimiento_cc_id IS NOT NULL;
CREATE INDEX pago_devolucion ON pago (devolucion_id) WHERE devolucion_id IS NOT NULL;

CREATE TRIGGER pago_sin_reemplazo BEFORE INSERT ON pago
WHEN EXISTS (SELECT 1 FROM pago WHERE id = NEW.id)
  OR (NEW.id_externo IS NOT NULL AND EXISTS (SELECT 1 FROM pago WHERE id_externo = NEW.id_externo))
  OR (NEW.cuenta_cobro_id IS NOT NULL AND NEW.lote IS NOT NULL AND NEW.cupon IS NOT NULL AND EXISTS (
      SELECT 1 FROM pago WHERE cuenta_cobro_id = NEW.cuenta_cobro_id AND lote = NEW.lote AND cupon = NEW.cupon
  ))
BEGIN
	SELECT RAISE(ABORT, 'pago es de solo agregado');
END;

CREATE TRIGGER pago_sin_delete BEFORE DELETE ON pago
BEGIN
	SELECT RAISE(ABORT, 'pago es de solo agregado');
END;

CREATE TRIGGER pago_inmutable BEFORE UPDATE ON pago
WHEN NEW.id IS NOT OLD.id
  OR NEW.venta_id IS NOT OLD.venta_id
  OR NEW.movimiento_cc_id IS NOT OLD.movimiento_cc_id
  OR NEW.devolucion_id IS NOT OLD.devolucion_id
  OR NEW.turno_id IS NOT OLD.turno_id
  OR NEW.intento_cobro_id IS NOT OLD.intento_cobro_id
  OR NEW.cuenta_cobro_id IS NOT OLD.cuenta_cobro_id
  OR NEW.medio IS NOT OLD.medio
  OR NEW.monto_centavos IS NOT OLD.monto_centavos
  OR NEW.vuelto_centavos IS NOT OLD.vuelto_centavos
  OR NEW.aprobado_manual IS NOT OLD.aprobado_manual
  OR NEW.autorizado_por IS NOT OLD.autorizado_por
  OR NEW.marca_tarjeta IS NOT OLD.marca_tarjeta
  OR NEW.ultimos4 IS NOT OLD.ultimos4
  OR NEW.cuotas IS NOT OLD.cuotas
  OR NEW.lote IS NOT OLD.lote
  OR NEW.cupon IS NOT OLD.cupon
  OR NEW.created_at IS NOT OLD.created_at
  OR (NEW.id_externo IS NOT OLD.id_externo AND NOT (OLD.id_externo IS NULL AND OLD.aprobado_manual = 1))
  OR (NEW.id_externo IS NOT NULL AND NEW.id_externo IS NOT OLD.id_externo AND EXISTS (SELECT 1 FROM pago WHERE id_externo = NEW.id_externo AND id <> OLD.id))
BEGIN
	SELECT RAISE(ABORT, 'pago: solo puede cambiar estado o vincular id_externo desde aprobado_manual');
END;

-- Integridad referencial en venta.cliente_id sin editar 0006_ventas.sql.
CREATE INDEX venta_cliente ON venta (cliente_id) WHERE cliente_id IS NOT NULL;

CREATE TRIGGER venta_cliente_insert BEFORE INSERT ON venta
WHEN NEW.cliente_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM cliente WHERE id = NEW.cliente_id)
BEGIN
	SELECT RAISE(ABORT, 'venta: cliente_id inexistente');
END;

CREATE TRIGGER venta_cliente_update BEFORE UPDATE OF cliente_id ON venta
WHEN NEW.cliente_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM cliente WHERE id = NEW.cliente_id)
BEGIN
	SELECT RAISE(ABORT, 'venta: cliente_id inexistente');
END;
