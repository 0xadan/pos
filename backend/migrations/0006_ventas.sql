-- 0006_ventas: ticket de venta y sus líneas (T-PC1-10).
-- Documento maestro 7.2 (VENTA, ITEM_VENTA), 7.4 (7 estados de VENTA),
-- RF-05, RF-34 (unidades_por_pack), RN-17 (costo congelado), RN-21,
-- RNF-12, RNF-14, RNF-15.
-- Tablas de registro de solo agregado: sin DELETE físico, sin REPLACE/UPSERT.
-- Columnas con FK a tablas futuras (cliente_id -> cliente en T-PC1-15,
-- oferta_id -> oferta en PC-5) quedan sin REFERENCES hasta su etapa.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE venta (
	id                   INTEGER PRIMARY KEY CHECK (id > 0),
	numero_ticket        INTEGER NOT NULL UNIQUE CHECK (numero_ticket > 0),
	turno_id             INTEGER NOT NULL REFERENCES caja_turno (id),
	usuario_id           INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id       INTEGER NOT NULL REFERENCES dispositivo (id),
	cliente_id           INTEGER,
	fecha_hora           TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	total_bruto_centavos INTEGER NOT NULL DEFAULT 0 CHECK (total_bruto_centavos >= 0),
	ajustes_centavos     INTEGER NOT NULL DEFAULT 0,
	total_final_centavos INTEGER NOT NULL DEFAULT 0,
	estado               TEXT    NOT NULL CHECK (estado IN ('EnCurso', 'Pausada', 'Cancelada', 'EsperandoPago', 'Confirmada', 'DevueltaParcial', 'Anulada')),
	facturar_manual      INTEGER NOT NULL DEFAULT 0 CHECK (facturar_manual IN (0, 1)),
	motivo_cancelacion   TEXT,
	created_at           TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (total_final_centavos = total_bruto_centavos + ajustes_centavos)
) STRICT;

-- Un solo ticket EnCurso por dispositivo (RF-05).
CREATE UNIQUE INDEX venta_en_curso_dispositivo ON venta (dispositivo_id) WHERE estado = 'EnCurso';
CREATE INDEX venta_turno ON venta (turno_id);
CREATE INDEX venta_estado_fecha ON venta (estado, fecha_hora);

CREATE TRIGGER venta_sin_reemplazo BEFORE INSERT ON venta
WHEN EXISTS (SELECT 1 FROM venta WHERE id = NEW.id)
  OR EXISTS (SELECT 1 FROM venta WHERE numero_ticket = NEW.numero_ticket)
  OR (NEW.estado = 'EnCurso' AND EXISTS (
      SELECT 1 FROM venta WHERE dispositivo_id = NEW.dispositivo_id AND estado = 'EnCurso'
  ))
BEGIN
	SELECT RAISE(ABORT, 'venta es de solo agregado');
END;

CREATE TRIGGER venta_sin_delete BEFORE DELETE ON venta
BEGIN
	SELECT RAISE(ABORT, 'venta es de solo agregado');
END;

CREATE TRIGGER venta_inmutable_identidad BEFORE UPDATE ON venta
WHEN NEW.id IS NOT OLD.id
  OR NEW.numero_ticket IS NOT OLD.numero_ticket
  OR NEW.turno_id IS NOT OLD.turno_id
  OR NEW.usuario_id IS NOT OLD.usuario_id
  OR NEW.dispositivo_id IS NOT OLD.dispositivo_id
  OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'venta: los datos de identidad no cambian');
END;

CREATE TRIGGER venta_en_curso_unica_update BEFORE UPDATE ON venta
WHEN NEW.estado = 'EnCurso' AND OLD.estado <> 'EnCurso'
  AND EXISTS (SELECT 1 FROM venta WHERE dispositivo_id = NEW.dispositivo_id AND estado = 'EnCurso' AND id <> OLD.id)
BEGIN
	SELECT RAISE(ABORT, 'venta: ya hay un ticket EnCurso en este dispositivo');
END;

CREATE TRIGGER venta_estado_final BEFORE UPDATE ON venta
WHEN OLD.estado IN ('Cancelada', 'Anulada')
  OR (OLD.estado = 'Confirmada' AND (
      NEW.estado NOT IN ('Confirmada', 'DevueltaParcial', 'Anulada')
      OR NEW.fecha_hora IS NOT OLD.fecha_hora
      OR NEW.cliente_id IS NOT OLD.cliente_id
      OR NEW.total_bruto_centavos IS NOT OLD.total_bruto_centavos
      OR NEW.ajustes_centavos IS NOT OLD.ajustes_centavos
      OR NEW.total_final_centavos IS NOT OLD.total_final_centavos
      OR NEW.facturar_manual IS NOT OLD.facturar_manual
      OR NEW.motivo_cancelacion IS NOT OLD.motivo_cancelacion
  ))
  OR (OLD.estado = 'DevueltaParcial' AND (
      NEW.estado NOT IN ('DevueltaParcial', 'Anulada')
      OR NEW.fecha_hora IS NOT OLD.fecha_hora
      OR NEW.cliente_id IS NOT OLD.cliente_id
      OR NEW.total_bruto_centavos IS NOT OLD.total_bruto_centavos
      OR NEW.ajustes_centavos IS NOT OLD.ajustes_centavos
      OR NEW.total_final_centavos IS NOT OLD.total_final_centavos
      OR NEW.facturar_manual IS NOT OLD.facturar_manual
      OR NEW.motivo_cancelacion IS NOT OLD.motivo_cancelacion
  ))
BEGIN
	SELECT RAISE(ABORT, 'venta: estado final inmutable');
END;

CREATE TABLE item_venta (
	id                       INTEGER PRIMARY KEY CHECK (id > 0),
	venta_id                 INTEGER NOT NULL REFERENCES venta (id),
	producto_id              INTEGER REFERENCES producto (id),
	rubro_id                 INTEGER REFERENCES rubro (id),
	oferta_id                INTEGER,
	item_ajustado_id         INTEGER REFERENCES item_venta (id),
	tipo                     TEXT    NOT NULL CHECK (tipo IN ('PRODUCTO', 'GENERICO', 'PESABLE', 'AJUSTE', 'SENA', 'ENVASE')),
	descripcion              TEXT    NOT NULL CHECK (length(descripcion) >= 1),
	cantidad_milesimas       INTEGER NOT NULL CHECK (cantidad_milesimas >= 0),
	unidades_por_pack        INTEGER NOT NULL DEFAULT 1 CHECK (unidades_por_pack >= 1),
	precio_unitario_centavos INTEGER NOT NULL,
	importe_centavos         INTEGER NOT NULL,
	costo_unitario_centavos  INTEGER NOT NULL DEFAULT 0 CHECK (costo_unitario_centavos >= 0),
	costo_estimado           INTEGER NOT NULL DEFAULT 0 CHECK (costo_estimado IN (0, 1)),
	devuelto_milesimas       INTEGER NOT NULL DEFAULT 0 CHECK (devuelto_milesimas >= 0 AND devuelto_milesimas <= cantidad_milesimas),
	created_at               TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (tipo IN ('AJUSTE', 'SENA', 'ENVASE') OR producto_id IS NOT NULL),
	CHECK (tipo IN ('PRODUCTO', 'GENERICO', 'PESABLE') OR unidades_por_pack = 1)
) STRICT;

CREATE INDEX item_venta_venta ON item_venta (venta_id, id);
CREATE INDEX item_venta_producto ON item_venta (producto_id) WHERE producto_id IS NOT NULL;

CREATE TRIGGER item_venta_sin_reemplazo BEFORE INSERT ON item_venta
WHEN EXISTS (SELECT 1 FROM item_venta WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'item_venta es de solo agregado');
END;

CREATE TRIGGER item_venta_sin_delete BEFORE DELETE ON item_venta
BEGIN
	SELECT RAISE(ABORT, 'item_venta es de solo agregado');
END;

CREATE TRIGGER item_venta_solo_curso BEFORE UPDATE ON item_venta
WHEN NEW.id IS NOT OLD.id
  OR NEW.venta_id IS NOT OLD.venta_id
  OR NEW.producto_id IS NOT OLD.producto_id
  OR NEW.rubro_id IS NOT OLD.rubro_id
  OR NEW.oferta_id IS NOT OLD.oferta_id
  OR NEW.item_ajustado_id IS NOT OLD.item_ajustado_id
  OR NEW.tipo IS NOT OLD.tipo
  OR NEW.descripcion IS NOT OLD.descripcion
  OR NEW.unidades_por_pack IS NOT OLD.unidades_por_pack
  OR NEW.precio_unitario_centavos IS NOT OLD.precio_unitario_centavos
  OR NEW.costo_unitario_centavos IS NOT OLD.costo_unitario_centavos
  OR NEW.costo_estimado IS NOT OLD.costo_estimado
  OR NEW.created_at IS NOT OLD.created_at
  OR (
      (NEW.cantidad_milesimas IS NOT OLD.cantidad_milesimas OR NEW.importe_centavos IS NOT OLD.importe_centavos)
      AND NOT EXISTS (SELECT 1 FROM venta WHERE id = OLD.venta_id AND estado = 'EnCurso')
  )
  OR (
      NEW.devuelto_milesimas IS NOT OLD.devuelto_milesimas
      AND (
          NEW.devuelto_milesimas < OLD.devuelto_milesimas
          OR NOT EXISTS (SELECT 1 FROM venta WHERE id = OLD.venta_id AND estado IN ('Confirmada', 'DevueltaParcial'))
      )
  )
BEGIN
	SELECT RAISE(ABORT, 'item_venta: solo se modifica cantidad en una venta EnCurso');
END;
