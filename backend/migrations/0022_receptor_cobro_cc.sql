-- 0022_receptor_cobro_cc: receptor del cobro de cuenta (Alt+W) en la fila del abono (T-PC3-12, RN-09, RN-11, ADR 0041/0042).
-- Todo NULL = Consumidor Final. Solo hacia adelante.
ALTER TABLE movimiento_cc ADD COLUMN receptor_doc_tipo INTEGER;
ALTER TABLE movimiento_cc ADD COLUMN receptor_doc_nro TEXT;
ALTER TABLE movimiento_cc ADD COLUMN receptor_condicion_iva INTEGER CHECK (receptor_condicion_iva IS NULL OR receptor_condicion_iva > 0);

-- Todo o nada y con forma válida (DNI 96 de 7 u 8 dígitos; CUIT 80 o CUIL 86 de 11, sin guiones).
CREATE TRIGGER movimiento_cc_receptor_forma BEFORE INSERT ON movimiento_cc
WHEN NOT (
	(NEW.receptor_doc_tipo IS NULL AND NEW.receptor_doc_nro IS NULL AND NEW.receptor_condicion_iva IS NULL)
	OR (NEW.receptor_doc_tipo IS NOT NULL AND NEW.receptor_doc_nro IS NOT NULL AND NEW.receptor_condicion_iva IS NOT NULL
		AND NEW.receptor_doc_nro NOT GLOB '*[^0-9]*'
		AND ((NEW.receptor_doc_tipo = 96 AND length(NEW.receptor_doc_nro) IN (7, 8))
			OR (NEW.receptor_doc_tipo IN (80, 86) AND length(NEW.receptor_doc_nro) = 11)))
)
BEGIN
	SELECT RAISE(ABORT, 'movimiento_cc: receptor incompleto o con documento inválido');
END;

-- Solo el abono lleva receptor.
CREATE TRIGGER movimiento_cc_receptor_solo_pago BEFORE INSERT ON movimiento_cc
WHEN NEW.receptor_doc_tipo IS NOT NULL AND NEW.tipo <> 'PAGO'
BEGIN
	SELECT RAISE(ABORT, 'movimiento_cc: solo el pago lleva receptor');
END;

-- El trigger inmutable de la 0007 lista columnas una por una: se recrea idéntico más las tres nuevas.
DROP TRIGGER movimiento_cc_inmutable;
CREATE TRIGGER movimiento_cc_inmutable BEFORE UPDATE ON movimiento_cc
WHEN NEW.id IS NOT OLD.id
  OR NEW.cliente_id IS NOT OLD.cliente_id
  OR NEW.venta_id IS NOT OLD.venta_id
  OR NEW.turno_id IS NOT OLD.turno_id
  OR NEW.usuario_id IS NOT OLD.usuario_id
  OR NEW.tipo IS NOT OLD.tipo
  OR NEW.monto_centavos IS NOT OLD.monto_centavos
  OR NEW.nota IS NOT OLD.nota
  OR NEW.fecha_hora IS NOT OLD.fecha_hora
  OR NEW.created_at IS NOT OLD.created_at
  OR NEW.receptor_doc_tipo IS NOT OLD.receptor_doc_tipo
  OR NEW.receptor_doc_nro IS NOT OLD.receptor_doc_nro
  OR NEW.receptor_condicion_iva IS NOT OLD.receptor_condicion_iva
  OR (NEW.facturado IS NOT OLD.facturado AND NOT (OLD.tipo = 'CARGO' AND OLD.facturado = 0 AND NEW.facturado = 1))
BEGIN
	SELECT RAISE(ABORT, 'movimiento_cc es de solo agregado');
END;
