-- 0041_rentabilidad_comisiones: comisión de cobro por cuenta y medio, y comisión real
-- (T-PC5-06, RN-26, RF-22; maestro 7.2; ADR 0055 para cobro_recibido.comision_real_centavos).
-- comision_cobro es de solo agregado: un cambio de comisión es una fila nueva con vigencia.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE comision_cobro (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	cuenta_cobro_id INTEGER NOT NULL REFERENCES cuenta_cobro (id),
	medio           TEXT    NOT NULL CHECK (medio IN ('TRANSFERENCIA', 'QR', 'TARJETA')),
	cuotas          INTEGER CHECK (cuotas IS NULL OR (medio = 'TARJETA' AND cuotas BETWEEN 1 AND 99)),
	comision_pb     INTEGER NOT NULL CHECK (comision_pb BETWEEN 0 AND 10000),
	vigente_desde   TEXT    NOT NULL CHECK (vigente_desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	usuario_id      INTEGER NOT NULL REFERENCES usuario (id),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX comision_cobro_vigencia ON comision_cobro (cuenta_cobro_id, medio, cuotas, vigente_desde);

CREATE TRIGGER comision_cobro_sin_update BEFORE UPDATE ON comision_cobro
BEGIN
	SELECT RAISE(ABORT, 'comision_cobro es de solo agregado');
END;

CREATE TRIGGER comision_cobro_sin_delete BEFORE DELETE ON comision_cobro
BEGIN
	SELECT RAISE(ABORT, 'comision_cobro es de solo agregado');
END;

CREATE TRIGGER comision_cobro_sin_reemplazo BEFORE INSERT ON comision_cobro
WHEN EXISTS (SELECT 1 FROM comision_cobro WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'comision_cobro es de solo agregado');
END;

-- Comisión real informada por Mercado Pago (fee_details). NULL = no llegó: se estima.
ALTER TABLE pago ADD COLUMN comision_real_centavos INTEGER
	CHECK (comision_real_centavos IS NULL OR comision_real_centavos BETWEEN 0 AND 10000000000);
ALTER TABLE cobro_recibido ADD COLUMN comision_real_centavos INTEGER
	CHECK (comision_real_centavos IS NULL OR comision_real_centavos BETWEEN 0 AND 10000000000);

-- La comisión real se escribe solo en el INSERT: tampoco cambia después.
DROP TRIGGER pago_inmutable;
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
  OR NEW.comision_real_centavos IS NOT OLD.comision_real_centavos
  OR NEW.created_at IS NOT OLD.created_at
  OR (NEW.id_externo IS NOT OLD.id_externo AND NOT (OLD.id_externo IS NULL AND OLD.aprobado_manual = 1))
  OR (NEW.id_externo IS NOT NULL AND NEW.id_externo IS NOT OLD.id_externo AND EXISTS (SELECT 1 FROM pago WHERE id_externo = NEW.id_externo AND id <> OLD.id))
BEGIN
	SELECT RAISE(ABORT, 'pago: solo puede cambiar estado o vincular id_externo desde aprobado_manual');
END;

DROP TRIGGER cobro_recibido_inmutable;
CREATE TRIGGER cobro_recibido_inmutable BEFORE UPDATE ON cobro_recibido
WHEN NEW.id IS NOT OLD.id
  OR NEW.cuenta_cobro_id IS NOT OLD.cuenta_cobro_id
  OR NEW.id_externo IS NOT OLD.id_externo
  OR NEW.monto_centavos IS NOT OLD.monto_centavos
  OR NEW.fecha_pago IS NOT OLD.fecha_pago
  OR NEW.tipo IS NOT OLD.tipo
  OR NEW.e2e_fin IS NOT OLD.e2e_fin
  OR NEW.comision_real_centavos IS NOT OLD.comision_real_centavos
  OR NEW.created_at IS NOT OLD.created_at
  OR (OLD.pago_id IS NOT NULL AND NEW.pago_id IS NOT OLD.pago_id)
  OR (NEW.pago_id IS NOT NULL AND NEW.pago_id IS NOT OLD.pago_id
      AND EXISTS (SELECT 1 FROM cobro_recibido WHERE pago_id = NEW.pago_id AND id <> OLD.id))
BEGIN
	SELECT RAISE(ABORT, 'cobro_recibido: ese dato no cambia');
END;
