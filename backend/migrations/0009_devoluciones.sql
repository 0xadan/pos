-- 0009_devoluciones: registro de devoluciones de ventas, señas y envases (T-PC1-19).
-- Documento maestro 7.2 (DEVOLUCION), RF-33, RF-35, RN-21, RN-22, HU-17,
-- RNF-12, RNF-14, RNF-15, ADR 0020.
-- devolucion es una tabla de registro de solo agregado (sin UPDATE, sin DELETE,
-- sin REPLACE/UPSERT).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE devolucion (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	venta_id       INTEGER REFERENCES venta (id),
	tipo           TEXT    NOT NULL CHECK (tipo IN ('VENTA', 'SENA', 'ENVASE')),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por INTEGER REFERENCES usuario (id),
	motivo         TEXT    NOT NULL CHECK (length(motivo) BETWEEN 1 AND 500),
	total          INTEGER NOT NULL CHECK (total IN (0, 1)),
	monto_centavos INTEGER NOT NULL CHECK (monto_centavos BETWEEN 1 AND 10000000000),
	fecha_hora     TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((tipo = 'VENTA') = (venta_id IS NOT NULL)),
	CHECK (tipo = 'VENTA' OR total = 1)
) STRICT;

CREATE INDEX devolucion_venta ON devolucion (venta_id) WHERE venta_id IS NOT NULL;
CREATE INDEX devolucion_fecha ON devolucion (fecha_hora, id);

CREATE TRIGGER devolucion_sin_reemplazo BEFORE INSERT ON devolucion
WHEN EXISTS (SELECT 1 FROM devolucion WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'devolucion es de solo agregado');
END;

CREATE TRIGGER devolucion_sin_update BEFORE UPDATE ON devolucion
BEGIN
	SELECT RAISE(ABORT, 'devolucion es de solo agregado');
END;

CREATE TRIGGER devolucion_sin_delete BEFORE DELETE ON devolucion
BEGIN
	SELECT RAISE(ABORT, 'devolucion es de solo agregado');
END;
