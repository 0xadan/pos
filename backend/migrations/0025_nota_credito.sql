-- 0025_nota_credito: Nota de Crédito C por devolución (T-PC3-07, RF-38, CP-11, RN-04, RN-11, 7.4, ADR 0044).
-- devolucion_nc vincula una devolución con la NC que anula parte de una factura (solo agregado). Los triggers de
-- comprobante_fiscal solo agregan condiciones a 0019 (que no se toca): asociado válido, tope de saldo (reserva por
-- inserción) y transición de la factura según lo que suman sus NC con CAE. Solo hacia adelante.

CREATE TABLE devolucion_nc (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	devolucion_id   INTEGER NOT NULL REFERENCES devolucion (id),
	-- La factura (tipo 11) que anula la NC.
	comprobante_id  INTEGER NOT NULL REFERENCES comprobante_fiscal (id),
	nota_credito_id INTEGER NOT NULL UNIQUE REFERENCES comprobante_fiscal (id),
	monto_centavos  INTEGER NOT NULL CHECK (monto_centavos > 0),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (devolucion_id, comprobante_id)
) STRICT;

CREATE INDEX devolucion_nc_comprobante ON devolucion_nc (comprobante_id);

CREATE TRIGGER devolucion_nc_sin_update BEFORE UPDATE ON devolucion_nc
BEGIN
	SELECT RAISE(ABORT, 'devolucion_nc es de solo agregado');
END;

CREATE TRIGGER devolucion_nc_sin_delete BEFORE DELETE ON devolucion_nc
BEGIN
	SELECT RAISE(ABORT, 'devolucion_nc es de solo agregado');
END;

-- Una fila nueva no puede pisar otra (INSERT OR REPLACE borraría en silencio).
CREATE TRIGGER devolucion_nc_alta BEFORE INSERT ON devolucion_nc
WHEN EXISTS (SELECT 1 FROM devolucion_nc WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'devolucion_nc es de solo agregado');
END;

CREATE INDEX comprobante_fiscal_asociado ON comprobante_fiscal (cbte_asociado_id) WHERE cbte_asociado_id IS NOT NULL;

-- Alta: la factura no lleva asociado; la NC lleva uno válido, sin pago, de su misma venta, CUIT y punto de venta,
-- y no supera el saldo (las NC en PendienteCAE y FacturadaCAE ya reservaron).
CREATE TRIGGER comprobante_fiscal_nc_alta BEFORE INSERT ON comprobante_fiscal
WHEN (NEW.tipo_cbte = 11 AND NEW.cbte_asociado_id IS NOT NULL)
  OR (NEW.tipo_cbte = 13 AND (
	NEW.cbte_asociado_id IS NULL
	OR NEW.pago_id IS NOT NULL
	OR NOT EXISTS (SELECT 1 FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id AND a.tipo_cbte = 11
		AND a.estado IN ('FacturadaCAE', 'ConNCParcial')
		AND a.cuit = NEW.cuit AND a.punto_venta = NEW.punto_venta
		AND a.venta_id IS NOT NULL AND a.venta_id IS NEW.venta_id)
	OR NEW.monto_centavos + COALESCE((SELECT sum(n.monto_centavos) FROM comprobante_fiscal n
		WHERE n.cbte_asociado_id = NEW.cbte_asociado_id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0)
		> (SELECT a.monto_centavos FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id)))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: nota de crédito inválida o por encima del saldo');
END;

-- Reintento de una NC rechazada: el mismo tope (T-PC3-08).
CREATE TRIGGER comprobante_fiscal_nc_reintento BEFORE UPDATE OF estado ON comprobante_fiscal
WHEN NEW.tipo_cbte = 13 AND OLD.estado = 'RechazadaARCA' AND NEW.estado = 'PendienteCAE'
  AND NEW.monto_centavos + COALESCE((SELECT sum(n.monto_centavos) FROM comprobante_fiscal n
		WHERE n.cbte_asociado_id = NEW.cbte_asociado_id AND n.tipo_cbte = 13 AND n.id <> NEW.id
		AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0)
	> (SELECT a.monto_centavos FROM comprobante_fiscal a WHERE a.id = NEW.cbte_asociado_id)
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: la nota de crédito supera el saldo de la factura');
END;

-- La factura pasa a ConNCParcial o AnuladaConNC según lo que suman sus NC con CAE.
CREATE TRIGGER comprobante_fiscal_nc_asociado BEFORE UPDATE OF estado ON comprobante_fiscal
WHEN NEW.estado IS NOT OLD.estado AND NEW.estado IN ('ConNCParcial', 'AnuladaConNC')
  AND NOT (
	(NEW.estado = 'AnuladaConNC' AND COALESCE((SELECT sum(n.monto_centavos) FROM comprobante_fiscal n
		WHERE n.cbte_asociado_id = NEW.id AND n.tipo_cbte = 13 AND n.estado = 'FacturadaCAE'), 0) = NEW.monto_centavos)
	OR (NEW.estado = 'ConNCParcial' AND COALESCE((SELECT sum(n.monto_centavos) FROM comprobante_fiscal n
		WHERE n.cbte_asociado_id = NEW.id AND n.tipo_cbte = 13 AND n.estado = 'FacturadaCAE'), 0) BETWEEN 1 AND NEW.monto_centavos - 1))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: el estado no coincide con las notas de crédito con CAE');
END;
