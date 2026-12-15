-- 0043_merma_consumo: mermas y consumo interno (T-PC5-07, RF-51, CP-15).
-- Cada fila es una baja de mercadería: MERMA (se perdió o venció) o CONSUMO_INTERNO
-- (se usó en el local). Guarda el costo unitario del momento: la pérdida no cambia si
-- después cambia el costo del producto. Tabla de solo agregado: no se edita ni se borra.
-- Cantidad en milésimas; costo en centavos; fechas TEXT en UTC 2006-01-02T15:04:05.000Z.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE merma_consumo (
	id                      INTEGER PRIMARY KEY CHECK (id > 0),
	producto_id             INTEGER NOT NULL REFERENCES producto (id),
	usuario_id              INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id          INTEGER REFERENCES dispositivo (id),
	tipo                    TEXT    NOT NULL CHECK (tipo IN ('MERMA', 'CONSUMO_INTERNO')),
	cantidad_milesimas      INTEGER NOT NULL CHECK (cantidad_milesimas > 0),
	costo_unitario_centavos INTEGER NOT NULL CHECK (costo_unitario_centavos >= 0),
	costo_real              INTEGER NOT NULL CHECK (costo_real IN (0, 1)),
	motivo                  TEXT    NOT NULL CHECK (length(motivo) BETWEEN 1 AND 120),
	fecha_hora              TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX merma_consumo_fecha ON merma_consumo (fecha_hora);
CREATE INDEX merma_consumo_producto ON merma_consumo (producto_id, fecha_hora);

CREATE TRIGGER merma_consumo_sin_reemplazo BEFORE INSERT ON merma_consumo
WHEN EXISTS (SELECT 1 FROM merma_consumo WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'merma_consumo no se reemplaza');
END;

CREATE TRIGGER merma_consumo_sin_update BEFORE UPDATE ON merma_consumo
BEGIN
	SELECT RAISE(ABORT, 'merma_consumo no se edita');
END;

CREATE TRIGGER merma_consumo_sin_delete BEFORE DELETE ON merma_consumo
BEGIN
	SELECT RAISE(ABORT, 'merma_consumo no se borra');
END;
