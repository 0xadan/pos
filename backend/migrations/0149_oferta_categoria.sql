-- 0149_oferta_categoria: oferta por categoría (T-NUE-159, RF-14, RN-31, documento maestro 7.2, ADR 0155).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE oferta ADD COLUMN categoria_id INTEGER REFERENCES categoria (id)
	CHECK ((tipo = 'CATEGORIA') = (categoria_id IS NOT NULL));

-- La última fila de participante que el Dueño vio: apaga la franja de «salió solo».
ALTER TABLE oferta ADD COLUMN salidas_vistas_id INTEGER NOT NULL DEFAULT 0;

-- Cada fila es un cambio de un producto en una oferta en porcentaje; manda la última. Solo agregado.
CREATE TABLE oferta_participante (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	oferta_id       INTEGER NOT NULL REFERENCES oferta (id),
	producto_id     INTEGER NOT NULL REFERENCES producto (id),
	participa       INTEGER NOT NULL CHECK (participa IN (0, 1)),
	motivo          TEXT CHECK (motivo <> ''), -- la lista la valida el dominio
	subio_costo     INTEGER NOT NULL CHECK (subio_costo IN (0, 1)),
	precio_centavos INTEGER NOT NULL CHECK (precio_centavos >= 0),
	costo_centavos  INTEGER NOT NULL CHECK (costo_centavos >= 0),
	comision_pb     INTEGER NOT NULL CHECK (comision_pb BETWEEN 0 AND 10000),
	usuario_id      INTEGER REFERENCES usuario (id), -- solo en lo aceptado
	creado_en       TEXT NOT NULL CHECK (creado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((participa = 1) = (motivo IS NULL))
) STRICT;

CREATE INDEX oferta_participante_producto ON oferta_participante (oferta_id, producto_id, id);

CREATE TRIGGER oferta_participante_tipo BEFORE INSERT ON oferta_participante
WHEN NOT EXISTS (SELECT 1 FROM oferta WHERE id = NEW.oferta_id AND tipo IN ('CATEGORIA', 'MONTO'))
BEGIN SELECT RAISE(ABORT, 'oferta_participante: solo en una oferta por categoría o por monto'); END;

CREATE TRIGGER oferta_participante_sin_update BEFORE UPDATE ON oferta_participante
BEGIN SELECT RAISE(ABORT, 'oferta_participante es de solo agregado'); END;

CREATE TRIGGER oferta_participante_sin_delete BEFORE DELETE ON oferta_participante
BEGIN SELECT RAISE(ABORT, 'oferta_participante es de solo agregado'); END;

CREATE TRIGGER oferta_participante_sin_reemplazo BEFORE INSERT ON oferta_participante
WHEN EXISTS (SELECT 1 FROM oferta_participante WHERE id = NEW.id)
BEGIN SELECT RAISE(ABORT, 'oferta_participante es de solo agregado'); END;

-- La última fila de cada producto; participo = alguna vez entró.
CREATE VIEW oferta_participante_vigente AS
SELECT p.id, p.oferta_id, p.producto_id, p.participa, p.motivo, p.subio_costo, p.precio_centavos, p.costo_centavos,
	p.comision_pb, p.usuario_id, p.creado_en,
	(SELECT max(x.participa) FROM oferta_participante x
		WHERE x.oferta_id = p.oferta_id AND x.producto_id = p.producto_id) AS participo
FROM oferta_participante p
WHERE p.id = (SELECT max(y.id) FROM oferta_participante y
	WHERE y.oferta_id = p.oferta_id AND y.producto_id = p.producto_id);
