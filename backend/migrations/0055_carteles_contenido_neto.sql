-- 0055_carteles_contenido_neto: carteles de ofertas con los modelos del Dueño (T-PC6-18).
-- Documento maestro RF-16, CP-73, 7.2 (propuestas 0043 y 0045; ADR 0068).
-- 1) producto.contenido_milesimas y producto.unidad_contenido: contenido neto opcional
--    (1 = 1 g o 1 ml). Las dos o ninguna, y solo en productos NORMAL (los pesables ya van por kg).
-- 2) cola_cartel: cola propia de carteles para la Epson (PENDIENTE -> IMPRESA | DESCARTADA, finales).
--    La imagen vive solo mientras el cartel está PENDIENTE; la tabla no se borra.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE producto ADD COLUMN contenido_milesimas INTEGER CHECK (contenido_milesimas BETWEEN 1 AND 1000000);
ALTER TABLE producto ADD COLUMN unidad_contenido TEXT CHECK (unidad_contenido IN ('G', 'ML'));

CREATE TRIGGER producto_contenido_neto_alta BEFORE INSERT ON producto
WHEN (NEW.contenido_milesimas IS NULL) <> (NEW.unidad_contenido IS NULL)
  OR (NEW.contenido_milesimas IS NOT NULL AND NEW.tipo <> 'NORMAL')
BEGIN
	SELECT RAISE(ABORT, 'producto: el contenido neto lleva cantidad y unidad, y solo va en productos por unidad');
END;

CREATE TRIGGER producto_contenido_neto_cambio BEFORE UPDATE OF contenido_milesimas, unidad_contenido, tipo ON producto
WHEN (NEW.contenido_milesimas IS NULL) <> (NEW.unidad_contenido IS NULL)
  OR (NEW.contenido_milesimas IS NOT NULL AND NEW.tipo <> 'NORMAL')
BEGIN
	SELECT RAISE(ABORT, 'producto: el contenido neto lleva cantidad y unidad, y solo va en productos por unidad');
END;

CREATE TABLE cola_cartel (
	id          INTEGER PRIMARY KEY CHECK (id > 0),
	oferta_id   INTEGER REFERENCES oferta (id), -- NULL = Lista de ofertas
	version     TEXT    NOT NULL CHECK (length(version) = 16 AND version NOT GLOB '*[^0-9a-f]*'),
	descripcion TEXT    NOT NULL CHECK (length(descripcion) BETWEEN 1 AND 120),
	copias      INTEGER NOT NULL CHECK (copias BETWEEN 1 AND 10),
	alto_px     INTEGER NOT NULL CHECK (alto_px BETWEEN 1 AND 4000),
	huella      TEXT    NOT NULL CHECK (length(huella) = 64 AND huella NOT GLOB '*[^0-9a-f]*'),
	imagen_png  BLOB    CHECK (imagen_png IS NULL OR length(imagen_png) BETWEEN 1 AND 1048576),
	estado      TEXT    NOT NULL CHECK (estado IN ('PENDIENTE', 'IMPRESA', 'DESCARTADA')),
	intento_en  TEXT    CHECK (intento_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	impresa_en  TEXT    CHECK (impresa_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at  TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((estado = 'PENDIENTE') = (imagen_png IS NOT NULL)),
	CHECK ((estado = 'IMPRESA') = (impresa_en IS NOT NULL))
) STRICT;

-- Una sola pendiente por imagen (misma huella).
CREATE UNIQUE INDEX cola_cartel_pendiente ON cola_cartel (huella) WHERE estado = 'PENDIENTE';
CREATE INDEX cola_cartel_estado ON cola_cartel (estado, created_at, id);

-- REPLACE borra antes de insertar (y sin recursive_triggers no dispara el trigger de DELETE):
-- se rechaza antes del INSERT. Tope de 20 pendientes (cada una guarda hasta 1 MiB).
CREATE TRIGGER cola_cartel_sin_reemplazo BEFORE INSERT ON cola_cartel
WHEN EXISTS (SELECT 1 FROM cola_cartel WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'cola_cartel no se reemplaza');
END;

CREATE TRIGGER cola_cartel_tope BEFORE INSERT ON cola_cartel
WHEN NEW.estado = 'PENDIENTE' AND (SELECT count(*) FROM cola_cartel WHERE estado = 'PENDIENTE') >= 20
BEGIN
	SELECT RAISE(ABORT, 'cola_cartel: hay 20 pendientes');
END;

CREATE TRIGGER cola_cartel_sin_delete BEFORE DELETE ON cola_cartel
BEGIN
	SELECT RAISE(ABORT, 'cola_cartel no se borra');
END;

-- Un UPDATE solo cambia estado, imagen (a NULL), impresa_en, intento_en y updated_at.
CREATE TRIGGER cola_cartel_inmutable BEFORE UPDATE ON cola_cartel
WHEN NEW.id IS NOT OLD.id
  OR NEW.oferta_id IS NOT OLD.oferta_id
  OR NEW.version IS NOT OLD.version
  OR NEW.descripcion IS NOT OLD.descripcion
  OR NEW.copias IS NOT OLD.copias
  OR NEW.alto_px IS NOT OLD.alto_px
  OR NEW.huella IS NOT OLD.huella
  OR NEW.created_at IS NOT OLD.created_at
  OR (NEW.imagen_png IS NOT NULL AND NEW.imagen_png IS NOT OLD.imagen_png)
BEGIN
	SELECT RAISE(ABORT, 'cola_cartel: solo cambian estado, imagen (a NULL), impresa_en, intento_en y updated_at');
END;

CREATE TRIGGER cola_cartel_final BEFORE UPDATE ON cola_cartel
WHEN OLD.estado IN ('IMPRESA', 'DESCARTADA')
BEGIN
	SELECT RAISE(ABORT, 'cola_cartel: IMPRESA y DESCARTADA son finales');
END;
