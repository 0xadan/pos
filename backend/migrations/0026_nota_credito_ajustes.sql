-- T-PC3-07 (revisión F4, ronda 1): ajustes a 0025_nota_credito.sql. Solo hacia adelante: 0025 no se edita.
-- D1: REPLACE que choca con una UNIQUE; F2: receptor copiado del asociado; D2: monto y asociado inmutables;
-- D3: índice de eventos abiertos del outbox. Ver docs/tareas/T-PC3-07/04-revision.md y ADR 0044.

DROP TRIGGER devolucion_nc_alta;

-- Una fila nueva no puede pisar otra (INSERT OR REPLACE borraría en silencio), ni por id ni por una de las dos UNIQUE.
CREATE TRIGGER devolucion_nc_alta BEFORE INSERT ON devolucion_nc
WHEN EXISTS (SELECT 1 FROM devolucion_nc WHERE id = NEW.id)
  OR EXISTS (SELECT 1 FROM devolucion_nc WHERE devolucion_id = NEW.devolucion_id AND comprobante_id = NEW.comprobante_id)
  OR EXISTS (SELECT 1 FROM devolucion_nc WHERE nota_credito_id = NEW.nota_credito_id)
BEGIN
	SELECT RAISE(ABORT, 'devolucion_nc es de solo agregado');
END;

DROP TRIGGER comprobante_fiscal_nc_alta;

-- Alta: la factura no lleva asociado; la NC lleva uno válido, sin pago, de su misma venta, CUIT, punto de venta y receptor,
-- y no supera el saldo (las NC en PendienteCAE y FacturadaCAE ya reservaron).
CREATE TRIGGER comprobante_fiscal_nc_alta BEFORE INSERT ON comprobante_fiscal
WHEN (NEW.tipo_cbte = 11 AND NEW.cbte_asociado_id IS NOT NULL)
  OR (NEW.tipo_cbte = 13 AND (
	NEW.cbte_asociado_id IS NULL
	OR NEW.pago_id IS NOT NULL
	OR NOT EXISTS (SELECT 1 FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id AND a.tipo_cbte = 11
		AND a.estado IN ('FacturadaCAE', 'ConNCParcial')
		AND a.cuit = NEW.cuit AND a.punto_venta = NEW.punto_venta
		AND a.venta_id IS NOT NULL AND a.venta_id IS NEW.venta_id
		AND a.doc_tipo IS NEW.doc_tipo AND a.doc_nro IS NEW.doc_nro
		AND a.condicion_iva_receptor IS NEW.condicion_iva_receptor)
	OR NEW.monto_centavos + COALESCE((SELECT sum(n.monto_centavos) FROM comprobante_fiscal n
		WHERE n.cbte_asociado_id = NEW.cbte_asociado_id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0)
		> (SELECT a.monto_centavos FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id)))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: nota de crédito inválida o por encima del saldo');
END;

-- Monto y asociado de una NC no cambian después del alta (el tope se controla solo al insertar y al reintentar).
CREATE TRIGGER comprobante_fiscal_nc_inmutable BEFORE UPDATE OF monto_centavos, cbte_asociado_id ON comprobante_fiscal
WHEN NEW.tipo_cbte = 13 AND (NEW.monto_centavos IS NOT OLD.monto_centavos OR NEW.cbte_asociado_id IS NOT OLD.cbte_asociado_id)
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: el monto y la factura asociada de una nota de crédito no cambian');
END;

-- bloqueoDeVenta (fiscal/servicio) mira solo los eventos que siguen abiertos: sin este índice recorre todo el outbox.
CREATE INDEX outbox_abiertos ON outbox (evento) WHERE estado <> 'PROCESADO';
