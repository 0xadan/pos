-- «Esperar transferencia» en el cobro de cuenta (T-NUE-45, ADR 0102). No es un intento_cobro: ese es de una venta.
-- Registro de solo agregado: cambia mientras está EsperandoPago y queda cerrado en Aprobado o Cancelado.
CREATE TABLE espera_transferencia_cc (
	id                     INTEGER PRIMARY KEY CHECK (id > 0),
	cliente_id             INTEGER NOT NULL REFERENCES cliente (id),
	cuenta_cobro_id        INTEGER NOT NULL REFERENCES cuenta_cobro (id),
	monto_centavos         INTEGER NOT NULL CHECK (monto_centavos > 0),
	estado                 TEXT    NOT NULL CHECK (estado IN ('EsperandoPago', 'Aprobado', 'Cancelado')),
	clave_solicitud        TEXT    NOT NULL UNIQUE,
	desde                  TEXT    NOT NULL CHECK (desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	vence_en               TEXT    NOT NULL CHECK (vence_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	nota                   TEXT,
	receptor_doc_tipo      INTEGER,
	receptor_doc_nro       TEXT,
	receptor_condicion_iva INTEGER,
	a_favor                INTEGER NOT NULL DEFAULT 0 CHECK (a_favor IN (0, 1)),
	imprimir               INTEGER NOT NULL DEFAULT 0 CHECK (imprimir IN (0, 1)),
	usuario_id             INTEGER NOT NULL REFERENCES usuario (id),
	candidatas_json        TEXT    NOT NULL DEFAULT '[]' CHECK (json_valid(candidatas_json)),
	pago_id                INTEGER REFERENCES pago (id),
	created_at             TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((estado = 'Aprobado') = (pago_id IS NOT NULL))
) STRICT;

CREATE UNIQUE INDEX espera_transferencia_cc_abierta ON espera_transferencia_cc (cliente_id) WHERE estado = 'EsperandoPago';

CREATE TRIGGER espera_transferencia_cc_sin_reemplazo BEFORE INSERT ON espera_transferencia_cc
WHEN EXISTS (SELECT 1 FROM espera_transferencia_cc WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud
	OR (NEW.estado = 'EsperandoPago' AND cliente_id = NEW.cliente_id AND estado = 'EsperandoPago'))
BEGIN
	SELECT RAISE(ABORT, 'espera_transferencia_cc es de solo agregado');
END;

CREATE TRIGGER espera_transferencia_cc_solo_estado BEFORE UPDATE ON espera_transferencia_cc
WHEN OLD.estado <> 'EsperandoPago'
  OR NEW.id IS NOT OLD.id OR NEW.cliente_id IS NOT OLD.cliente_id OR NEW.cuenta_cobro_id IS NOT OLD.cuenta_cobro_id
  OR NEW.monto_centavos IS NOT OLD.monto_centavos OR NEW.clave_solicitud IS NOT OLD.clave_solicitud
  OR NEW.desde IS NOT OLD.desde OR NEW.vence_en IS NOT OLD.vence_en OR NEW.nota IS NOT OLD.nota
  OR NEW.receptor_doc_tipo IS NOT OLD.receptor_doc_tipo OR NEW.receptor_doc_nro IS NOT OLD.receptor_doc_nro
  OR NEW.receptor_condicion_iva IS NOT OLD.receptor_condicion_iva OR NEW.a_favor IS NOT OLD.a_favor
  OR NEW.imprimir IS NOT OLD.imprimir OR NEW.usuario_id IS NOT OLD.usuario_id OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'espera_transferencia_cc: solo cambian el estado, el pago y las candidatas');
END;

CREATE TRIGGER espera_transferencia_cc_sin_borrado BEFORE DELETE ON espera_transferencia_cc
BEGIN
	SELECT RAISE(ABORT, 'espera_transferencia_cc es de solo agregado');
END;
