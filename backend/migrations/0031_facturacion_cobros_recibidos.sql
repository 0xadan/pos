-- T-PC3-11: facturación de cobros recibidos (RF-81, RN-23, ADR 0047/0048). Solo hacia adelante.

-- Cuenta: apagada de fábrica; activar exige facturar_desde (UTC) y rubro.
ALTER TABLE cuenta_cobro ADD COLUMN facturar_automatico INTEGER NOT NULL DEFAULT 0 CHECK (facturar_automatico IN (0, 1));
ALTER TABLE cuenta_cobro ADD COLUMN facturar_desde TEXT
	CHECK (facturar_desde IS NULL OR facturar_desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z');
ALTER TABLE cuenta_cobro ADD COLUMN rubro_id INTEGER REFERENCES rubro (id)
	CHECK (facturar_automatico = 0 OR (facturar_desde IS NOT NULL AND rubro_id IS NOT NULL));

-- RN-23.3: a lo sumo una factura vigente por cobro recibido.
CREATE UNIQUE INDEX comprobante_fiscal_cobro_vigente ON comprobante_fiscal (cobro_recibido_id)
	WHERE tipo_cbte = 11 AND cobro_recibido_id IS NOT NULL AND estado <> 'Descartado';

-- NC de una factura de cobro recibido (ADR 0048): mismo cobro_recibido_id, CUIT, PV, receptor y tope de saldo.
DROP TRIGGER comprobante_fiscal_nc_alta;

CREATE TRIGGER comprobante_fiscal_nc_alta BEFORE INSERT ON comprobante_fiscal
WHEN (NEW.tipo_cbte = 11 AND NEW.cbte_asociado_id IS NOT NULL)
  OR (NEW.tipo_cbte = 13 AND (
	NEW.cbte_asociado_id IS NULL
	OR NEW.pago_id IS NOT NULL
	OR NOT EXISTS (SELECT 1 FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id AND a.tipo_cbte = 11
		AND a.estado IN ('FacturadaCAE', 'ConNCParcial')
		AND a.cuit = NEW.cuit AND a.punto_venta = NEW.punto_venta
		AND ((a.venta_id IS NOT NULL AND a.venta_id IS NEW.venta_id AND NEW.cobro_recibido_id IS NULL)
		  OR (a.venta_id IS NULL AND a.cobro_recibido_id IS NOT NULL AND a.cobro_recibido_id IS NEW.cobro_recibido_id AND NEW.venta_id IS NULL))
		AND a.doc_tipo IS NEW.doc_tipo AND a.doc_nro IS NEW.doc_nro
		AND a.condicion_iva_receptor IS NEW.condicion_iva_receptor)
	OR NEW.monto_centavos + COALESCE((SELECT sum(n.monto_centavos) FROM comprobante_fiscal n
		WHERE n.cbte_asociado_id = NEW.cbte_asociado_id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0)
		> (SELECT a.monto_centavos FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id)))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: nota de crédito inválida o por encima del saldo');
END;
