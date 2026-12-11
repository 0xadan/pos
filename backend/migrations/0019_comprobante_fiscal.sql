-- 0019_comprobante_fiscal: comprobante fiscal (T-PC3-03, RN-10, RN-04, 7.2, 7.4).
-- Registro de solo agregado: cambia de estado, nunca se borra. Sin error_codigo (plan v2).
-- Las restricciones son red de seguridad de datos; la política vive en el servicio.

CREATE TABLE comprobante_fiscal (
	id                     INTEGER PRIMARY KEY CHECK (id > 0),
	venta_id               INTEGER REFERENCES venta (id),
	cobro_recibido_id      INTEGER REFERENCES cobro_recibido (id),
	-- NULL si se factura efectivo con C o es una NC.
	pago_id                INTEGER REFERENCES pago (id),
	cuit                   TEXT    NOT NULL REFERENCES cuit_monotributo (cuit),
	punto_venta            INTEGER NOT NULL CHECK (punto_venta > 0),
	tipo_cbte              INTEGER NOT NULL CHECK (tipo_cbte IN (11, 13)),
	-- Se guarda antes de FECAESolicitar.
	numero                 INTEGER CHECK (numero > 0),
	fecha_cbte             TEXT    CHECK (fecha_cbte GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
	doc_tipo               INTEGER NOT NULL CHECK (doc_tipo >= 0),
	doc_nro                TEXT    NOT NULL,
	condicion_iva_receptor INTEGER NOT NULL CHECK (condicion_iva_receptor > 0),
	monto_centavos         INTEGER NOT NULL CHECK (monto_centavos > 0),
	cae                    TEXT    CHECK (length(cae) = 14 AND cae NOT GLOB '*[^0-9]*'),
	cae_vto                TEXT    CHECK (cae_vto GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
	cbte_asociado_id       INTEGER REFERENCES comprobante_fiscal (id),
	estado                 TEXT    NOT NULL CHECK (estado IN ('PendienteCAE', 'FacturadaCAE', 'RechazadaARCA', 'Descartado', 'ConNCParcial', 'AnuladaConNC')),
	entrega                TEXT    CHECK (entrega IN ('IMPRESO', 'DIGITAL', 'RECHAZADO')),
	intentos               INTEGER NOT NULL CHECK (intentos >= 0),
	request_xml            TEXT,
	response_xml           TEXT,
	created_at             TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at             TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	-- No ambos orígenes; al menos uno de venta, cobro recibido o pago (cuenta corriente, CP-47).
	CHECK (NOT (venta_id IS NOT NULL AND cobro_recibido_id IS NOT NULL)),
	CHECK (venta_id IS NOT NULL OR cobro_recibido_id IS NOT NULL OR pago_id IS NOT NULL),
	-- El número y su fecha se guardan y se liberan juntos.
	CHECK ((numero IS NULL) = (fecha_cbte IS NULL)),
	CHECK ((cae IS NULL) = (cae_vto IS NULL)),
	CHECK (cae IS NULL OR numero IS NOT NULL),
	-- Un rechazo libera el número.
	CHECK (estado <> 'RechazadaARCA' OR numero IS NULL),
	-- Con CAE: facturado o posterior; sin CAE: nunca.
	CHECK ((estado IN ('FacturadaCAE', 'ConNCParcial', 'AnuladaConNC')) = (cae IS NOT NULL))
) STRICT;

-- Un número por serie (cuit, punto de venta, tipo), nunca repetido (CP-24).
CREATE UNIQUE INDEX comprobante_fiscal_numero ON comprobante_fiscal (cuit, punto_venta, tipo_cbte, numero) WHERE numero IS NOT NULL;
-- A lo sumo un número en vuelo por serie.
CREATE UNIQUE INDEX comprobante_fiscal_en_vuelo ON comprobante_fiscal (cuit, punto_venta, tipo_cbte)
	WHERE numero IS NOT NULL AND cae IS NULL AND estado = 'PendienteCAE';
-- Un pago, una factura tipo 11 no descartada (RN-04, solo como dato).
CREATE UNIQUE INDEX comprobante_fiscal_pago ON comprobante_fiscal (pago_id)
	WHERE pago_id IS NOT NULL AND tipo_cbte = 11 AND estado <> 'Descartado';

-- Alta: siempre PendienteCAE, y sin pisar nada (INSERT OR REPLACE borraría filas en silencio).
CREATE TRIGGER comprobante_fiscal_alta BEFORE INSERT ON comprobante_fiscal
WHEN NEW.estado <> 'PendienteCAE'
  OR EXISTS (SELECT 1 FROM comprobante_fiscal WHERE id = NEW.id
	OR (NEW.numero IS NOT NULL AND cuit = NEW.cuit AND punto_venta = NEW.punto_venta AND tipo_cbte = NEW.tipo_cbte AND numero = NEW.numero)
	OR (NEW.numero IS NOT NULL AND cuit = NEW.cuit AND punto_venta = NEW.punto_venta AND tipo_cbte = NEW.tipo_cbte
		AND numero IS NOT NULL AND cae IS NULL AND estado = 'PendienteCAE')
	OR (NEW.pago_id IS NOT NULL AND NEW.tipo_cbte = 11 AND pago_id = NEW.pago_id AND tipo_cbte = 11 AND estado <> 'Descartado'))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal es de solo agregado');
END;

CREATE TRIGGER comprobante_fiscal_sin_delete BEFORE DELETE ON comprobante_fiscal
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal es de solo agregado');
END;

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
  -- La fecha queda congelada mientras el número exista.
  OR (OLD.fecha_cbte IS NOT NULL AND NEW.numero IS NOT NULL AND NEW.fecha_cbte IS NOT OLD.fecha_cbte)
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: ese dato no cambia');
END;

-- Grafo de 7.4.
CREATE TRIGGER comprobante_fiscal_transicion BEFORE UPDATE OF estado ON comprobante_fiscal
WHEN NEW.estado IS NOT OLD.estado AND NOT (
	(OLD.estado = 'PendienteCAE' AND NEW.estado IN ('FacturadaCAE', 'RechazadaARCA'))
	OR (OLD.estado = 'RechazadaARCA' AND NEW.estado IN ('PendienteCAE', 'Descartado'))
	OR (OLD.estado = 'FacturadaCAE' AND NEW.estado IN ('ConNCParcial', 'AnuladaConNC'))
	OR (OLD.estado = 'ConNCParcial' AND NEW.estado = 'AnuladaConNC'))
BEGIN
	SELECT RAISE(ABORT, 'comprobante_fiscal: transición no permitida');
END;
