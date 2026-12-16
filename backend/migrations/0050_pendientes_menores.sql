-- 0050_pendientes_menores: pendientes menores de T-PC6-13.
-- (a) foto_quitar_fondo_uso: registro de cada «Quitar fondo» pedido (RF-56, RN-24), de solo
--     agregado; sirve para el tope diario (foto_quitar_fondo_por_dia). Fechas: TEXT en UTC.
-- (b) venta_receptor_forma_insert: la misma condición que venta_receptor_forma (0021), pero al INSERTAR.
-- (c) índice cuit_rubro(rubro_id) (T-PC3-05).
-- (d) índice parcial dispositivo(operador_usuario_id) (T-PC4-02).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE foto_quitar_fondo_uso (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	producto_id    INTEGER NOT NULL REFERENCES producto (id),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id INTEGER REFERENCES dispositivo (id),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX foto_quitar_fondo_uso_fecha ON foto_quitar_fondo_uso (created_at);

CREATE TRIGGER foto_quitar_fondo_uso_sin_reemplazo BEFORE INSERT ON foto_quitar_fondo_uso
WHEN EXISTS (SELECT 1 FROM foto_quitar_fondo_uso WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'foto_quitar_fondo_uso es de solo agregado');
END;

CREATE TRIGGER foto_quitar_fondo_uso_sin_update BEFORE UPDATE ON foto_quitar_fondo_uso
BEGIN
	SELECT RAISE(ABORT, 'foto_quitar_fondo_uso es de solo agregado');
END;

CREATE TRIGGER foto_quitar_fondo_uso_sin_delete BEFORE DELETE ON foto_quitar_fondo_uso
BEGIN
	SELECT RAISE(ABORT, 'foto_quitar_fondo_uso es de solo agregado');
END;

CREATE TRIGGER venta_receptor_forma_insert BEFORE INSERT ON venta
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

CREATE INDEX cuit_rubro_rubro ON cuit_rubro (rubro_id);

CREATE INDEX dispositivo_operador ON dispositivo (operador_usuario_id) WHERE operador_usuario_id IS NOT NULL;
