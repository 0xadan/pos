-- 0046_pago_clave_solicitud: clave por envío del cobro de cuenta corriente (T-PC6-15, RF-21, RN-22, ADR 0062).
-- Repetir el mismo envío encuentra la clave y no crea otro pago. NULL = pago de venta, de devolución o sin clave.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE pago ADD COLUMN clave_solicitud TEXT
	CHECK (clave_solicitud IS NULL OR length(clave_solicitud) BETWEEN 1 AND 100);

CREATE UNIQUE INDEX pago_clave_solicitud ON pago (clave_solicitud) WHERE clave_solicitud IS NOT NULL;

-- Solo la lleva un cobro de cuenta. Una clave usada no se pisa (INSERT OR REPLACE borraría el pago en silencio).
CREATE TRIGGER pago_clave_solicitud_alta BEFORE INSERT ON pago
WHEN NEW.clave_solicitud IS NOT NULL
  AND (NEW.movimiento_cc_id IS NULL OR EXISTS (SELECT 1 FROM pago WHERE clave_solicitud = NEW.clave_solicitud))
BEGIN
	SELECT RAISE(ABORT, 'pago: clave de solicitud repetida o fuera de un cobro de cuenta');
END;

-- La clave se escribe solo en el INSERT: tampoco cambia después. El resto es igual a 0041.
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
  OR NEW.clave_solicitud IS NOT OLD.clave_solicitud
  OR NEW.created_at IS NOT OLD.created_at
  OR (NEW.id_externo IS NOT OLD.id_externo AND NOT (OLD.id_externo IS NULL AND OLD.aprobado_manual = 1))
  OR (NEW.id_externo IS NOT NULL AND NEW.id_externo IS NOT OLD.id_externo AND EXISTS (SELECT 1 FROM pago WHERE id_externo = NEW.id_externo AND id <> OLD.id))
BEGIN
	SELECT RAISE(ABORT, 'pago: solo puede cambiar estado o vincular id_externo desde aprobado_manual');
END;
