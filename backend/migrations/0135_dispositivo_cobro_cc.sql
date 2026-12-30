-- 0135_dispositivo_cobro_cc: de qué dispositivo es cada cobro de deuda que hace un celular (T-AND1-02, RF-21, ADR 0144).
-- Una espera de transferencia la confirma o cancela solo quien la inició, y tras un corte cada celular consulta lo suyo.
-- Las esperas anteriores quedan en NULL: son de la PC.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE espera_transferencia_cc ADD COLUMN dispositivo_id INTEGER REFERENCES dispositivo (id);

DROP TRIGGER espera_transferencia_cc_solo_estado;
CREATE TRIGGER espera_transferencia_cc_solo_estado BEFORE UPDATE ON espera_transferencia_cc
WHEN OLD.estado <> 'EsperandoPago'
  OR NEW.id IS NOT OLD.id OR NEW.cliente_id IS NOT OLD.cliente_id OR NEW.cuenta_cobro_id IS NOT OLD.cuenta_cobro_id
  OR NEW.monto_centavos IS NOT OLD.monto_centavos OR NEW.clave_solicitud IS NOT OLD.clave_solicitud
  OR NEW.desde IS NOT OLD.desde OR NEW.vence_en IS NOT OLD.vence_en OR NEW.nota IS NOT OLD.nota
  OR NEW.receptor_doc_tipo IS NOT OLD.receptor_doc_tipo OR NEW.receptor_doc_nro IS NOT OLD.receptor_doc_nro
  OR NEW.receptor_condicion_iva IS NOT OLD.receptor_condicion_iva OR NEW.a_favor IS NOT OLD.a_favor
  OR NEW.imprimir IS NOT OLD.imprimir OR NEW.usuario_id IS NOT OLD.usuario_id OR NEW.created_at IS NOT OLD.created_at
  OR NEW.dispositivo_id IS NOT OLD.dispositivo_id
BEGIN
	SELECT RAISE(ABORT, 'espera_transferencia_cc: solo cambian el estado, el pago y las candidatas');
END;

-- El cobro anotado desde un celular (efectivo o a mano). El que llega por QR o transferencia ya lo dice su intento o
-- su espera.
CREATE TABLE pago_celular (
	pago_id        INTEGER PRIMARY KEY CHECK (pago_id > 0) REFERENCES pago (id),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id)
) STRICT;

-- REPLACE borra antes de insertar (y sin recursive_triggers no dispara el trigger de DELETE): se rechaza antes del INSERT.
CREATE TRIGGER pago_celular_alta BEFORE INSERT ON pago_celular
BEGIN
	SELECT RAISE(ABORT, 'pago_celular es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM pago_celular WHERE pago_id = NEW.pago_id);
END;
CREATE TRIGGER pago_celular_sin_update BEFORE UPDATE ON pago_celular
BEGIN
	SELECT RAISE(ABORT, 'pago_celular es de solo agregado');
END;
CREATE TRIGGER pago_celular_sin_delete BEFORE DELETE ON pago_celular
BEGIN
	SELECT RAISE(ABORT, 'pago_celular es de solo agregado');
END;
