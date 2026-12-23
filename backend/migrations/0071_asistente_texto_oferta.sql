-- 0071_asistente_texto_oferta: pedidos de «Proponer con IA» (T-PC6-22, RF-57, RN-24, ADR 0089).
-- Registro: cada pedido se guarda antes de llamar al proveedor (así cuenta en el cupo diario del asistente), se
-- cierra una sola vez con su resultado y nunca se borra. datos_json es exactamente lo que se mandó.
CREATE TABLE asistente_texto_pedido (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id),
	datos_json     TEXT    NOT NULL CHECK (json_valid(datos_json)),
	estado         TEXT    NOT NULL CHECK (estado IN ('PEDIDO', 'RESPONDIDO', 'NUMERO_INVENTADO', 'SIN_CONEXION', 'CLAVE_RECHAZADA', 'RESPUESTA_INVALIDA')),
	texto          TEXT    CHECK (length(texto) <= 2000),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX asistente_texto_pedido_fecha ON asistente_texto_pedido (created_at);

CREATE TRIGGER asistente_texto_pedido_sin_reemplazo BEFORE INSERT ON asistente_texto_pedido
WHEN EXISTS (SELECT 1 FROM asistente_texto_pedido WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'asistente_texto_pedido es de solo agregado');
END;
CREATE TRIGGER asistente_texto_pedido_solo_cierre BEFORE UPDATE ON asistente_texto_pedido
WHEN OLD.estado <> 'PEDIDO' OR NEW.estado = 'PEDIDO' OR NEW.id <> OLD.id OR NEW.usuario_id <> OLD.usuario_id
	OR NEW.dispositivo_id <> OLD.dispositivo_id OR NEW.datos_json <> OLD.datos_json OR NEW.created_at <> OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'asistente_texto_pedido solo se cierra una vez');
END;
CREATE TRIGGER asistente_texto_pedido_sin_delete BEFORE DELETE ON asistente_texto_pedido
BEGIN
	SELECT RAISE(ABORT, 'asistente_texto_pedido es de solo agregado');
END;
