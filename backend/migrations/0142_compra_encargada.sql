-- 0142_compra_encargada: un pedido mandado al celular de quien compra (T-AND2-03, RF-78, RF-94, RN-27, ADR 0152).
-- El pedido pasa a ENVIADO como cualquier otro: no hay estados nuevos. Tope, efectivo y respuestas no mueven la caja, los
-- costos ni los precios.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- «Hace las compras» (RF-94): apagado por defecto y solo para un Cajero.
ALTER TABLE usuario ADD COLUMN puede_comprar INTEGER NOT NULL DEFAULT 0
	CHECK (puede_comprar IN (0, 1) AND (puede_comprar = 0 OR rol = 'CAJERO'));

-- «Queda poco» (RF-18). Lo anotado hasta hoy es «Se acabó».
ALTER TABLE faltante_anotado ADD COLUMN nivel TEXT NOT NULL DEFAULT 'ACABADO' CHECK (nivel IN ('ACABADO', 'POCO'));
CREATE TRIGGER faltante_anotado_nivel_fijo BEFORE UPDATE ON faltante_anotado
WHEN NEW.nivel IS NOT OLD.nivel
BEGIN
	SELECT RAISE(ABORT, 'faltante_anotado: el nivel no cambia');
END;

-- Por qué está el renglón; NULL si se agregó a mano. Lo protegen los triggers de 0047: solo cambia en un borrador.
ALTER TABLE pedido_proveedor_item ADD COLUMN motivo TEXT CHECK (motivo IN ('SE_ACABO', 'QUEDA_POCO', 'SE_VENDE'));

CREATE TABLE pedido_encargo (
	pedido_id          INTEGER PRIMARY KEY REFERENCES pedido_proveedor (id),
	comprador_id       INTEGER NOT NULL REFERENCES usuario (id),
	tope_centavos      INTEGER NOT NULL CHECK (tope_centavos > 0),
	efectivo_centavos  INTEGER NOT NULL CHECK (efectivo_centavos >= 0),
	-- Desde qué aumento contra el último costo hay que consultar, en puntos básicos.
	consultar_desde_pb INTEGER NOT NULL CHECK (consultar_desde_pb BETWEEN 1 AND 100000),
	mandado_por        INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id     INTEGER NOT NULL REFERENCES dispositivo (id),
	clave_solicitud    TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	huella_solicitud   TEXT    NOT NULL CHECK (length(huella_solicitud) = 64),
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
CREATE INDEX pedido_encargo_comprador ON pedido_encargo (comprador_id, pedido_id);

-- Una fila por respuesta. Vale la última de cada renglón por hora anotada; una corrección es otra fila.
CREATE TABLE pedido_encargo_respuesta (
	id                    INTEGER PRIMARY KEY CHECK (id > 0),
	pedido_id             INTEGER NOT NULL REFERENCES pedido_encargo (pedido_id),
	item_id               INTEGER NOT NULL REFERENCES pedido_proveedor_item (id),
	resultado             TEXT    NOT NULL CHECK (resultado IN ('LLEVADO', 'MENOS', 'NO_HABIA', 'CARO', 'REEMPLAZO')),
	-- Lo que llevó, en unidades (o kilos); 0 si no llevó nada.
	cantidad_milesimas    INTEGER NOT NULL CHECK (cantidad_milesimas BETWEEN 0 AND 999999999),
	unidades_por_bulto    INTEGER NOT NULL CHECK (unidades_por_bulto BETWEEN 1 AND 9999),
	-- El precio de hoy del bulto. En «Estaba caro» puede estar, y no suma.
	precio_bulto_centavos INTEGER CHECK (precio_bulto_centavos > 0),
	reemplazo_producto_id INTEGER REFERENCES producto (id),
	usuario_id            INTEGER NOT NULL REFERENCES usuario (id),
	anotada_en            TEXT    NOT NULL CHECK (anotada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at            TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((resultado IN ('LLEVADO', 'MENOS', 'REEMPLAZO')) = (cantidad_milesimas > 0)),
	CHECK (cantidad_milesimas = 0 OR precio_bulto_centavos IS NOT NULL),
	CHECK ((resultado = 'REEMPLAZO') = (reemplazo_producto_id IS NOT NULL))
) STRICT;
CREATE INDEX pedido_encargo_respuesta_item ON pedido_encargo_respuesta (pedido_id, item_id, anotada_en, id);

CREATE TRIGGER pedido_encargo_respuesta_del_pedido BEFORE INSERT ON pedido_encargo_respuesta
WHEN NOT EXISTS (SELECT 1 FROM pedido_proveedor_item WHERE id = NEW.item_id AND pedido_id = NEW.pedido_id)
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_respuesta: el renglón es de otro pedido');
END;

-- «Terminé la compra», una sola vez. gastado es lo que mostró el celular al calcular el vuelto.
CREATE TABLE pedido_encargo_cierre (
	pedido_id        INTEGER PRIMARY KEY REFERENCES pedido_encargo (pedido_id),
	gastado_centavos INTEGER NOT NULL CHECK (gastado_centavos >= 0),
	usuario_id       INTEGER NOT NULL REFERENCES usuario (id),
	anotada_en       TEXT    NOT NULL CHECK (anotada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at       TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- Hojas de la boleta. La imagen va en <datos>/boletas-encargadas/<sha256>.<ext>, fuera de la copia de seguridad.
CREATE TABLE pedido_encargo_foto (
	id         INTEGER PRIMARY KEY CHECK (id > 0),
	pedido_id  INTEGER NOT NULL REFERENCES pedido_encargo (pedido_id),
	sha256     TEXT    NOT NULL CHECK (length(sha256) = 64),
	extension  TEXT    NOT NULL CHECK (extension IN ('jpg', 'png')),
	usuario_id INTEGER NOT NULL REFERENCES usuario (id),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (pedido_id, sha256)
) STRICT;

-- Solo agregado. REPLACE borra antes de insertar (y sin recursive_triggers no dispara el trigger de DELETE): se rechaza
-- antes del INSERT.
CREATE TRIGGER pedido_encargo_alta BEFORE INSERT ON pedido_encargo
WHEN EXISTS (SELECT 1 FROM pedido_encargo WHERE pedido_id = NEW.pedido_id OR clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo es de solo agregado');
END;
CREATE TRIGGER pedido_encargo_sin_update BEFORE UPDATE ON pedido_encargo
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo es de solo agregado');
END;
CREATE TRIGGER pedido_encargo_sin_delete BEFORE DELETE ON pedido_encargo
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo es de solo agregado');
END;

CREATE TRIGGER pedido_encargo_respuesta_alta BEFORE INSERT ON pedido_encargo_respuesta
WHEN EXISTS (SELECT 1 FROM pedido_encargo_respuesta WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_respuesta es de solo agregado');
END;
CREATE TRIGGER pedido_encargo_respuesta_sin_update BEFORE UPDATE ON pedido_encargo_respuesta
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_respuesta es de solo agregado');
END;
CREATE TRIGGER pedido_encargo_respuesta_sin_delete BEFORE DELETE ON pedido_encargo_respuesta
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_respuesta es de solo agregado');
END;

CREATE TRIGGER pedido_encargo_cierre_alta BEFORE INSERT ON pedido_encargo_cierre
WHEN EXISTS (SELECT 1 FROM pedido_encargo_cierre WHERE pedido_id = NEW.pedido_id)
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_cierre es de solo agregado');
END;
CREATE TRIGGER pedido_encargo_cierre_sin_update BEFORE UPDATE ON pedido_encargo_cierre
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_cierre es de solo agregado');
END;
CREATE TRIGGER pedido_encargo_cierre_sin_delete BEFORE DELETE ON pedido_encargo_cierre
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_cierre es de solo agregado');
END;

CREATE TRIGGER pedido_encargo_foto_alta BEFORE INSERT ON pedido_encargo_foto
WHEN EXISTS (SELECT 1 FROM pedido_encargo_foto WHERE id = NEW.id OR (pedido_id = NEW.pedido_id AND sha256 = NEW.sha256))
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_foto es de solo agregado');
END;
CREATE TRIGGER pedido_encargo_foto_sin_update BEFORE UPDATE ON pedido_encargo_foto
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_foto es de solo agregado');
END;
CREATE TRIGGER pedido_encargo_foto_sin_delete BEFORE DELETE ON pedido_encargo_foto
BEGIN
	SELECT RAISE(ABORT, 'pedido_encargo_foto es de solo agregado');
END;
