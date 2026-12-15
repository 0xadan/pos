-- 0039_ofertas: ofertas en caja (T-PC5-01, RF-14, RF-84, RN-18, RN-25; documento maestro 7.2).
-- Tres tablas nuevas (oferta, oferta_item, oferta_aviso) y, sobre item_venta, un índice
-- parcial y un trigger por oferta_id (la columna nació en 0006 sin REFERENCES: no se
-- reconstruye la tabla). Importes en centavos, porcentajes en puntos básicos. Fechas: TEXT en
-- UTC 2006-01-02T15:04:05.000Z.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE oferta (
	id                 INTEGER PRIMARY KEY CHECK (id > 0),
	titulo             TEXT    NOT NULL CHECK (length(trim(titulo)) >= 1),
	tipo               TEXT    NOT NULL CHECK (tipo IN ('PRECIO', 'CANTIDAD', 'COMBO', 'CRUZADA')),
	estado             TEXT    NOT NULL CHECK (estado IN ('BORRADOR', 'ACTIVA', 'FINALIZADA')),
	origen             TEXT    NOT NULL DEFAULT 'MANUAL' CHECK (origen IN ('MANUAL', 'SUGERIDA', 'ASISTENTE')),
	precio_centavos    INTEGER,
	cantidad_minima    INTEGER,
	descuento_centavos INTEGER,
	descuento_pb       INTEGER,
	margen_minimo_pb   INTEGER NOT NULL CHECK (margen_minimo_pb BETWEEN 0 AND 10000),
	vigencia_desde     TEXT    NOT NULL CHECK (vigencia_desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	vigencia_hasta     TEXT    NOT NULL CHECK (vigencia_hasta GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	publicada_en       TEXT CHECK (publicada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	imagen_path        TEXT,
	asistente_paso_id  INTEGER, -- sin REFERENCES hasta la tarea del asistente (T-PC6-09)
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at         TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at         TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (vigencia_desde < vigencia_hasta),
	CHECK (tipo = 'CANTIDAD' OR cantidad_minima IS NULL),
	CHECK (tipo <> 'CANTIDAD' OR (cantidad_minima IS NOT NULL AND cantidad_minima >= 2)),
	-- PRECIO, CANTIDAD y COMBO llevan precio y ningún descuento.
	CHECK (tipo = 'CRUZADA' OR (precio_centavos IS NOT NULL AND precio_centavos > 0 AND descuento_centavos IS NULL AND descuento_pb IS NULL)),
	-- CRUZADA lleva exactamente uno de los dos descuentos y ningún precio.
	CHECK (tipo <> 'CRUZADA' OR (precio_centavos IS NULL AND (
		(descuento_centavos IS NOT NULL AND descuento_centavos > 0 AND descuento_pb IS NULL) OR
		(descuento_pb IS NOT NULL AND descuento_pb BETWEEN 1 AND 9999 AND descuento_centavos IS NULL))))
) STRICT;

CREATE INDEX oferta_estado ON oferta (estado, vigencia_hasta);

-- Una oferta no se borra; FINALIZADA es final y una ACTIVA no vuelve a borrador.
CREATE TRIGGER oferta_sin_delete BEFORE DELETE ON oferta
BEGIN
	SELECT RAISE(ABORT, 'oferta no se borra');
END;

CREATE TRIGGER oferta_estados BEFORE UPDATE ON oferta
WHEN OLD.estado = 'FINALIZADA' OR (OLD.estado = 'ACTIVA' AND NEW.estado = 'BORRADOR')
BEGIN
	SELECT RAISE(ABORT, 'oferta: transicion de estado invalida');
END;

CREATE TABLE oferta_item (
	oferta_id          INTEGER NOT NULL REFERENCES oferta (id),
	producto_id        INTEGER NOT NULL REFERENCES producto (id),
	cantidad_milesimas INTEGER NOT NULL CHECK (cantidad_milesimas > 0),
	rol                TEXT    NOT NULL CHECK (rol IN ('ITEM', 'DISPARADOR', 'COMPLEMENTO')),
	PRIMARY KEY (oferta_id, producto_id)
) STRICT;

CREATE INDEX oferta_item_producto ON oferta_item (producto_id);

-- OFERTA_AVISO (RF-84): registro de solo agregado, uno por oferta y venta; "aceptado"
-- solo pasa de 0 a 1.
CREATE TABLE oferta_aviso (
	id          INTEGER PRIMARY KEY CHECK (id > 0),
	oferta_id   INTEGER NOT NULL REFERENCES oferta (id),
	venta_id    INTEGER NOT NULL REFERENCES venta (id),
	mostrado_en TEXT    NOT NULL CHECK (mostrado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	aceptado    INTEGER NOT NULL DEFAULT 0 CHECK (aceptado IN (0, 1)),
	usuario_id  INTEGER NOT NULL REFERENCES usuario (id),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (venta_id, oferta_id)
) STRICT;

CREATE TRIGGER oferta_aviso_sin_reemplazo BEFORE INSERT ON oferta_aviso
WHEN EXISTS (SELECT 1 FROM oferta_aviso WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'oferta_aviso es de solo agregado');
END;

CREATE TRIGGER oferta_aviso_sin_delete BEFORE DELETE ON oferta_aviso
BEGIN
	SELECT RAISE(ABORT, 'oferta_aviso es de solo agregado');
END;

CREATE TRIGGER oferta_aviso_inmutable BEFORE UPDATE ON oferta_aviso
WHEN NEW.id IS NOT OLD.id
  OR NEW.oferta_id IS NOT OLD.oferta_id
  OR NEW.venta_id IS NOT OLD.venta_id
  OR NEW.mostrado_en IS NOT OLD.mostrado_en
  OR NEW.usuario_id IS NOT OLD.usuario_id
  OR NEW.created_at IS NOT OLD.created_at
  OR NEW.aceptado < OLD.aceptado
BEGIN
	SELECT RAISE(ABORT, 'oferta_aviso: solo aceptado puede pasar de 0 a 1');
END;

-- item_venta.oferta_id (de 0006, sin REFERENCES): índice parcial y control al insertar.
CREATE INDEX item_venta_oferta ON item_venta (oferta_id) WHERE oferta_id IS NOT NULL;

CREATE TRIGGER item_venta_oferta_existe BEFORE INSERT ON item_venta
WHEN NEW.oferta_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM oferta WHERE id = NEW.oferta_id)
BEGIN
	SELECT RAISE(ABORT, 'item_venta: la oferta no existe');
END;
