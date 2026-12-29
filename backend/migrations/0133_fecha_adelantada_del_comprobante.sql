-- 0133_fecha_adelantada_del_comprobante: un comprobante numerado cuando la hora de la PC estaba adelantada quedaba con una
-- fecha que todavía no llegó y no se podía corregir (RNF-15, RN-10, RN-19). La fecha sigue congelada mientras el número
-- exista, salvo un caso: PendienteCAE, sin CAE, con el mismo número y a una fecha anterior. Cuándo se usa lo decide el
-- emisor, después de consultar a ARCA (ADR 0039). El resto del trigger es igual al de 0019.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

DROP TRIGGER comprobante_fiscal_inmutable;

CREATE TRIGGER comprobante_fiscal_inmutable BEFORE UPDATE ON comprobante_fiscal
WHEN NEW.id IS NOT OLD.id
  OR NEW.venta_id IS NOT OLD.venta_id
  OR NEW.cobro_recibido_id IS NOT OLD.cobro_recibido_id
  OR NEW.pago_id IS NOT OLD.pago_id
  OR NEW.cuit IS NOT OLD.cuit
  OR NEW.punto_venta IS NOT OLD.punto_venta
  OR NEW.tipo_cbte IS NOT OLD.tipo_cbte
  OR NEW.created_at IS NOT OLD.created_at
  -- Lo que se envió a ARCA no cambia desde que hay número o CAE.
  OR ((OLD.numero IS NOT NULL OR OLD.cae IS NOT NULL) AND (
	NEW.monto_centavos IS NOT OLD.monto_centavos
	OR NEW.doc_tipo IS NOT OLD.doc_tipo
	OR NEW.doc_nro IS NOT OLD.doc_nro
	OR NEW.condicion_iva_receptor IS NOT OLD.condicion_iva_receptor
	OR NEW.cbte_asociado_id IS NOT OLD.cbte_asociado_id))
  -- El número se asigna (NULL a N) solo a un PendienteCAE.
  OR (OLD.numero IS NULL AND NEW.numero IS NOT NULL AND NEW.estado <> 'PendienteCAE')
  OR (OLD.cae IS NOT NULL AND (NEW.cae IS NOT OLD.cae OR NEW.cae_vto IS NOT OLD.cae_vto))
  -- Número ya guardado: solo se libera (N a NULL) con el rechazo del mismo UPDATE y sin CAE.
  OR (OLD.numero IS NOT NULL AND NEW.numero IS NOT OLD.numero
	AND NOT (NEW.numero IS NULL AND NEW.fecha_cbte IS NULL AND NEW.estado = 'RechazadaARCA'
		AND OLD.estado = 'PendienteCAE' AND OLD.cae IS NULL))
  -- La fecha queda congelada mientras el número exista, salvo una fecha adelantada que se corrige hacia atrás.
  OR (OLD.fecha_cbte IS NOT NULL AND NEW.numero IS NOT NULL AND NEW.fecha_cbte IS NOT OLD.fecha_cbte
	AND NOT COALESCE(NEW.fecha_cbte < OLD.fecha_cbte AND NEW.numero = OLD.numero
		AND OLD.estado = 'PendienteCAE' AND NEW.estado = 'PendienteCAE'
		AND OLD.cae IS NULL AND NEW.cae IS NULL, 0))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: ese dato no cambia');
END;
