-- 0048_listas_proveedores: listas de precios de corredores leídas con IA (T-PC6-01, RF-17, CU-03,
-- RN-24; tablas fuera del documento maestro 7.2: ADR de la tarea y propuesta al maestro).
-- lectura_lista guarda cada pedido antes de llamar al LLM; lectura_lista_resultado, su resultado.
-- lista_proveedor_carga es la confirmación del Dueño (una por lista leída, idempotente por
-- clave_solicitud; hash_solicitud = sha256 hex del cuerpo normalizado, patrón ADR 0062) y
-- lista_proveedor_item sus cotizaciones. Una cotización NO es un costo real (RN-17): no toca
-- producto.costo_centavos. El archivo vive en disco por lista_token: no hay archivo_path.
-- Todas de solo agregado (sin UPDATE, DELETE ni REPLACE). Fechas: TEXT en UTC
-- 2006-01-02T15:04:05.000Z; vigencia_desde es AAAA-MM-DD (día local de Buenos Aires).
-- Sin recursive_triggers: *_sin_reemplazo rechaza antes el REPLACE que borraría la fila.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE lectura_lista (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	lista_token    TEXT    NOT NULL UNIQUE CHECK (length(lista_token) > 0),
	proveedor_id   INTEGER NOT NULL REFERENCES proveedor (id),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id),
	sha256_archivo TEXT    NOT NULL CHECK (length(sha256_archivo) = 64),
	mime_type      TEXT    NOT NULL CHECK (mime_type IN ('application/pdf', 'image/jpeg', 'image/png')),
	modelo         TEXT    NOT NULL CHECK (length(modelo) > 0),
	fecha_hora     TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX lectura_lista_fecha ON lectura_lista (fecha_hora);
CREATE INDEX lectura_lista_sha ON lectura_lista (sha256_archivo);

CREATE TABLE lectura_lista_resultado (
	lectura_id  INTEGER PRIMARY KEY REFERENCES lectura_lista (id),
	codigo      TEXT    NOT NULL CHECK (length(codigo) > 0),
	lineas      INTEGER NOT NULL CHECK (lineas >= 0),
	descartadas INTEGER NOT NULL CHECK (descartadas >= 0),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TABLE lista_proveedor_carga (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	lista_token     TEXT    NOT NULL UNIQUE CHECK (length(lista_token) > 0),
	clave_solicitud TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) > 0),
	hash_solicitud  TEXT    NOT NULL CHECK (length(hash_solicitud) = 64),
	proveedor_id    INTEGER NOT NULL REFERENCES proveedor (id),
	usuario_id      INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id  INTEGER NOT NULL REFERENCES dispositivo (id),
	vigencia_desde  TEXT    NOT NULL CHECK (vigencia_desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
	items_guardados INTEGER NOT NULL CHECK (items_guardados > 0),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TABLE lista_proveedor_item (
	id                    INTEGER PRIMARY KEY CHECK (id > 0),
	carga_id              INTEGER NOT NULL REFERENCES lista_proveedor_carga (id),
	proveedor_id          INTEGER NOT NULL REFERENCES proveedor (id),
	producto_id           INTEGER NOT NULL REFERENCES producto (id),
	codigo_proveedor      TEXT    NOT NULL DEFAULT '' CHECK (length(codigo_proveedor) <= 64),
	descripcion           TEXT    NOT NULL CHECK (length(descripcion) BETWEEN 1 AND 200),
	unidades_por_pack     INTEGER NOT NULL DEFAULT 1 CHECK (unidades_por_pack BETWEEN 1 AND 9999),
	precio_costo_centavos INTEGER NOT NULL CHECK (precio_costo_centavos > 0),
	vigencia_desde        TEXT    NOT NULL CHECK (vigencia_desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
	confianza_pb          INTEGER NOT NULL CHECK (confianza_pb BETWEEN 0 AND 10000),
	created_at            TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (carga_id, producto_id)
) STRICT;

-- Última cotización por (producto, proveedor).
CREATE INDEX lista_proveedor_item_ultima ON lista_proveedor_item (producto_id, proveedor_id, vigencia_desde DESC, id DESC);

CREATE TRIGGER lectura_lista_sin_reemplazo BEFORE INSERT ON lectura_lista
WHEN EXISTS (SELECT 1 FROM lectura_lista WHERE id = NEW.id OR lista_token = NEW.lista_token)
BEGIN
	SELECT RAISE(ABORT, 'lectura_lista es de solo agregado');
END;
CREATE TRIGGER lectura_lista_sin_update BEFORE UPDATE ON lectura_lista
BEGIN
	SELECT RAISE(ABORT, 'lectura_lista es de solo agregado');
END;
CREATE TRIGGER lectura_lista_sin_delete BEFORE DELETE ON lectura_lista
BEGIN
	SELECT RAISE(ABORT, 'lectura_lista es de solo agregado');
END;

CREATE TRIGGER lectura_lista_resultado_sin_reemplazo BEFORE INSERT ON lectura_lista_resultado
WHEN EXISTS (SELECT 1 FROM lectura_lista_resultado WHERE lectura_id = NEW.lectura_id)
BEGIN
	SELECT RAISE(ABORT, 'lectura_lista_resultado es de solo agregado');
END;
CREATE TRIGGER lectura_lista_resultado_sin_update BEFORE UPDATE ON lectura_lista_resultado
BEGIN
	SELECT RAISE(ABORT, 'lectura_lista_resultado es de solo agregado');
END;
CREATE TRIGGER lectura_lista_resultado_sin_delete BEFORE DELETE ON lectura_lista_resultado
BEGIN
	SELECT RAISE(ABORT, 'lectura_lista_resultado es de solo agregado');
END;

CREATE TRIGGER lista_proveedor_carga_sin_reemplazo BEFORE INSERT ON lista_proveedor_carga
WHEN EXISTS (SELECT 1 FROM lista_proveedor_carga
             WHERE id = NEW.id OR lista_token = NEW.lista_token OR clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'lista_proveedor_carga es de solo agregado');
END;
CREATE TRIGGER lista_proveedor_carga_sin_update BEFORE UPDATE ON lista_proveedor_carga
BEGIN
	SELECT RAISE(ABORT, 'lista_proveedor_carga es de solo agregado');
END;
CREATE TRIGGER lista_proveedor_carga_sin_delete BEFORE DELETE ON lista_proveedor_carga
BEGIN
	SELECT RAISE(ABORT, 'lista_proveedor_carga es de solo agregado');
END;

CREATE TRIGGER lista_proveedor_item_sin_reemplazo BEFORE INSERT ON lista_proveedor_item
WHEN EXISTS (SELECT 1 FROM lista_proveedor_item
             WHERE id = NEW.id OR (carga_id = NEW.carga_id AND producto_id = NEW.producto_id))
BEGIN
	SELECT RAISE(ABORT, 'lista_proveedor_item es de solo agregado');
END;
CREATE TRIGGER lista_proveedor_item_sin_update BEFORE UPDATE ON lista_proveedor_item
BEGIN
	SELECT RAISE(ABORT, 'lista_proveedor_item es de solo agregado');
END;
CREATE TRIGGER lista_proveedor_item_sin_delete BEFORE DELETE ON lista_proveedor_item
BEGIN
	SELECT RAISE(ABORT, 'lista_proveedor_item es de solo agregado');
END;
