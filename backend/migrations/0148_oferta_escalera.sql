-- 0148_oferta_escalera: oferta por escalera (T-NUE-158, RF-14, RN-31, documento maestro 7.2, ADR 0154).
-- El CHECK de tipo no se puede cambiar: «oferta» se rehace con el mismo nombre (nunca RENAME), una sola vez y con los
-- siete tipos de 7.2; CATEGORIA y MONTO los rechaza el dominio hasta su tarea. Las claves foráneas de las hijas se
-- controlan al COMMIT. Los cinco triggers y los tres índices se vuelven a crear al final.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

PRAGMA defer_foreign_keys = ON;

CREATE TABLE oferta_0148 AS SELECT * FROM oferta;
DROP TABLE oferta;

CREATE TABLE oferta (
	id                    INTEGER PRIMARY KEY CHECK (id > 0),
	titulo                TEXT    NOT NULL CHECK (length(trim(titulo)) >= 1),
	tipo                  TEXT    NOT NULL CHECK (tipo IN ('PRECIO', 'CANTIDAD', 'COMBO', 'CRUZADA', 'ESCALERA', 'CATEGORIA', 'MONTO')),
	estado                TEXT    NOT NULL CHECK (estado IN ('BORRADOR', 'ACTIVA', 'FINALIZADA')),
	origen                TEXT    NOT NULL DEFAULT 'MANUAL' CHECK (origen IN ('MANUAL', 'SUGERIDA', 'ASISTENTE')),
	precio_centavos       INTEGER,
	cantidad_minima       INTEGER,
	descuento_centavos    INTEGER,
	descuento_pb          INTEGER,
	margen_minimo_pb      INTEGER NOT NULL CHECK (margen_minimo_pb BETWEEN 0 AND 10000),
	vigencia_desde        TEXT    NOT NULL CHECK (vigencia_desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	vigencia_hasta        TEXT    NOT NULL CHECK (vigencia_hasta GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	publicada_en          TEXT CHECK (publicada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	imagen_path           TEXT,
	asistente_paso_id     INTEGER, -- sin REFERENCES; lo cuidan los triggers oferta_paso_*
	created_at            TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at            TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at            TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	dias_semana           INTEGER NOT NULL DEFAULT 0 CHECK (dias_semana BETWEEN 0 AND 127),
	grupo_precio_id       INTEGER CHECK (grupo_precio_id IS NULL OR (grupo_precio_id > 0 AND tipo IN ('PRECIO', 'CANTIDAD', 'ESCALERA'))),
	armada_por_usuario_id INTEGER REFERENCES usuario (id),
	clave_solicitud       TEXT CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	huella_solicitud      TEXT CHECK (length(huella_solicitud) = 64),
	bajo_piso_autorizada  INTEGER NOT NULL DEFAULT 0 CHECK (bajo_piso_autorizada IN (0, 1)),
	CHECK (vigencia_desde < vigencia_hasta),
	CHECK (tipo = 'CANTIDAD' OR cantidad_minima IS NULL),
	CHECK (tipo <> 'CANTIDAD' OR (cantidad_minima IS NOT NULL AND cantidad_minima >= 2)),
	-- PRECIO, CANTIDAD y COMBO llevan precio y ningún descuento.
	CHECK (tipo NOT IN ('PRECIO', 'CANTIDAD', 'COMBO') OR (precio_centavos IS NOT NULL AND precio_centavos > 0 AND descuento_centavos IS NULL AND descuento_pb IS NULL)),
	-- CRUZADA lleva exactamente uno de los dos descuentos y ningún precio.
	CHECK (tipo <> 'CRUZADA' OR (precio_centavos IS NULL AND (
		(descuento_centavos IS NOT NULL AND descuento_centavos > 0 AND descuento_pb IS NULL) OR
		(descuento_pb IS NOT NULL AND descuento_pb BETWEEN 1 AND 9999 AND descuento_centavos IS NULL)))),
	-- ESCALERA lleva precio y cantidad en cada escalón (oferta_escalon).
	CHECK (tipo <> 'ESCALERA' OR (precio_centavos IS NULL AND descuento_centavos IS NULL AND descuento_pb IS NULL)),
	-- CATEGORIA y MONTO llevan solo un porcentaje.
	CHECK (tipo NOT IN ('CATEGORIA', 'MONTO') OR (precio_centavos IS NULL AND descuento_centavos IS NULL
		AND descuento_pb IS NOT NULL AND descuento_pb BETWEEN 1 AND 9999))
) STRICT;

INSERT INTO oferta (id, titulo, tipo, estado, origen, precio_centavos, cantidad_minima, descuento_centavos, descuento_pb,
	margen_minimo_pb, vigencia_desde, vigencia_hasta, publicada_en, imagen_path, asistente_paso_id, created_at, updated_at,
	deleted_at, dias_semana, grupo_precio_id, armada_por_usuario_id, clave_solicitud, huella_solicitud, bajo_piso_autorizada)
SELECT id, titulo, tipo, estado, origen, precio_centavos, cantidad_minima, descuento_centavos, descuento_pb,
	margen_minimo_pb, vigencia_desde, vigencia_hasta, publicada_en, imagen_path, asistente_paso_id, created_at, updated_at,
	deleted_at, dias_semana, grupo_precio_id, armada_por_usuario_id, clave_solicitud, huella_solicitud, bajo_piso_autorizada
FROM oferta_0148;

DROP TABLE oferta_0148;

CREATE INDEX oferta_estado ON oferta (estado, vigencia_hasta);
CREATE INDEX oferta_grupo_precio ON oferta (grupo_precio_id) WHERE grupo_precio_id IS NOT NULL;
CREATE UNIQUE INDEX oferta_clave_solicitud ON oferta (clave_solicitud) WHERE clave_solicitud IS NOT NULL;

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

CREATE TRIGGER oferta_paso_insert BEFORE INSERT ON oferta
WHEN NEW.asistente_paso_id IS NOT NULL
  AND (NEW.origen <> 'ASISTENTE' OR NOT EXISTS (SELECT 1 FROM asistente_paso WHERE id = NEW.asistente_paso_id))
BEGIN
	SELECT RAISE(ABORT, 'oferta: paso del asistente inválido');
END;

-- El paso se fija una sola vez, en una oferta ASISTENTE y con un paso existente.
CREATE TRIGGER oferta_paso_update BEFORE UPDATE ON oferta
WHEN NEW.asistente_paso_id IS NOT OLD.asistente_paso_id
  AND (OLD.asistente_paso_id IS NOT NULL OR NEW.origen <> 'ASISTENTE'
	OR NOT EXISTS (SELECT 1 FROM asistente_paso WHERE id = NEW.asistente_paso_id))
BEGIN
	SELECT RAISE(ABORT, 'oferta: paso del asistente inválido');
END;

CREATE TRIGGER oferta_origen_inmutable BEFORE UPDATE ON oferta
WHEN NEW.origen IS NOT OLD.origen
BEGIN
	SELECT RAISE(ABORT, 'oferta: el origen no cambia');
END;

-- Los escalones de una ESCALERA (hasta 3). Al editar una sin ventas se borran y se vuelven a insertar.
CREATE TABLE oferta_escalon (
	oferta_id       INTEGER NOT NULL REFERENCES oferta (id),
	cantidad_desde  INTEGER NOT NULL CHECK (cantidad_desde BETWEEN 2 AND 100000),
	precio_centavos INTEGER NOT NULL CHECK (precio_centavos > 0),
	PRIMARY KEY (oferta_id, cantidad_desde)
) STRICT;

CREATE TRIGGER oferta_escalon_valido BEFORE INSERT ON oferta_escalon
WHEN NOT EXISTS (SELECT 1 FROM oferta WHERE id = NEW.oferta_id AND tipo = 'ESCALERA')
	OR (SELECT count(*) FROM oferta_escalon WHERE oferta_id = NEW.oferta_id) >= 3
BEGIN
	SELECT RAISE(ABORT, 'oferta_escalon: hasta 3 y solo en una escalera');
END;
