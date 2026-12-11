-- 0021_cuit_rubro_receptor: rubros que factura cada CUIT, caché de condiciones IVA del receptor y receptor + tope
-- congelado en la venta (T-PC3-05, RF-54, RN-09, RN-11, RN-16, ADR 0041). Solo hacia adelante.
-- Las restricciones son red de seguridad de datos; la política vive en el servicio.

-- CUIT_RUBRO (RF-54): configuración, el PUT reemplaza la lista (admite DELETE). Sin filas = el CUIT factura todo.
CREATE TABLE cuit_rubro (
	cuit       TEXT    NOT NULL REFERENCES cuit_monotributo (cuit),
	rubro_id   INTEGER NOT NULL REFERENCES rubro (id),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	PRIMARY KEY (cuit, rubro_id)
) STRICT;

CREATE TRIGGER cuit_rubro_rubro_activo BEFORE INSERT ON cuit_rubro
WHEN EXISTS (SELECT 1 FROM rubro WHERE id = NEW.rubro_id AND deleted_at IS NOT NULL)
BEGIN
	SELECT RAISE(ABORT, 'cuit_rubro: el rubro está dado de baja');
END;

-- Caché de condiciones IVA del receptor (WSFE): se reemplaza entera en una transacción.
CREATE TABLE arca_condicion_iva (
	id             INTEGER PRIMARY KEY,
	descripcion    TEXT    NOT NULL,
	actualizado_at TEXT    NOT NULL CHECK (actualizado_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- Receptor de la venta (todo NULL = Consumidor Final) y tope de RN-09 congelado al abrir el primer cobro con comprobante.
ALTER TABLE venta ADD COLUMN receptor_doc_tipo INTEGER;
ALTER TABLE venta ADD COLUMN receptor_doc_nro TEXT;
ALTER TABLE venta ADD COLUMN receptor_condicion_iva INTEGER CHECK (receptor_condicion_iva IS NULL OR receptor_condicion_iva > 0);
ALTER TABLE venta ADD COLUMN receptor_tope_centavos INTEGER CHECK (receptor_tope_centavos IS NULL OR receptor_tope_centavos >= 0);

-- Receptor: todo o nada y con forma válida (DNI 96 de 7 u 8 dígitos; CUIT 80 o CUIL 86 de 11, sin guiones).
CREATE TRIGGER venta_receptor_forma BEFORE UPDATE OF receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva ON venta
WHEN NOT (
	(NEW.receptor_doc_tipo IS NULL AND NEW.receptor_doc_nro IS NULL AND NEW.receptor_condicion_iva IS NULL)
	OR (NEW.receptor_doc_tipo IS NOT NULL AND NEW.receptor_doc_nro IS NOT NULL AND NEW.receptor_condicion_iva IS NOT NULL
		AND NEW.receptor_doc_nro NOT GLOB '*[^0-9]*'
		AND ((NEW.receptor_doc_tipo = 96 AND length(NEW.receptor_doc_nro) IN (7, 8))
			OR (NEW.receptor_doc_tipo IN (80, 86) AND length(NEW.receptor_doc_nro) = 11)))
)
BEGIN
	SELECT RAISE(ABORT, 'venta: receptor incompleto o con documento inválido');
END;

-- EnCurso: el receptor se pisa o se borra. EsperandoPago (hay un tramo aprobado): solo NULL a valor. Otros estados: fijo.
CREATE TRIGGER venta_receptor_estado BEFORE UPDATE OF receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva ON venta
WHEN (NEW.receptor_doc_tipo IS NOT OLD.receptor_doc_tipo OR NEW.receptor_doc_nro IS NOT OLD.receptor_doc_nro
		OR NEW.receptor_condicion_iva IS NOT OLD.receptor_condicion_iva)
	AND (OLD.estado NOT IN ('EnCurso', 'EsperandoPago')
		OR (OLD.estado = 'EsperandoPago' AND OLD.receptor_doc_tipo IS NOT NULL))
BEGIN
	SELECT RAISE(ABORT, 'venta: el receptor ya no se puede cambiar');
END;

-- Tope congelado: una sola vez (NULL a valor); 0 es un valor (tope apagado), no ausencia.
CREATE TRIGGER venta_receptor_tope BEFORE UPDATE OF receptor_tope_centavos ON venta
WHEN NEW.receptor_tope_centavos IS NOT OLD.receptor_tope_centavos
	AND (OLD.receptor_tope_centavos IS NOT NULL OR OLD.estado NOT IN ('EnCurso', 'EsperandoPago'))
BEGIN
	SELECT RAISE(ABORT, 'venta: el tope congelado no se puede cambiar');
END;
