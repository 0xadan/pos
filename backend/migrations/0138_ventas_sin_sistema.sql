-- 0138_ventas_sin_sistema: ventas hechas desde un celular sin conexión con el local (T-AND2-04, RF-95, RN-28, ADR 0149).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE venta ADD COLUMN origen TEXT NOT NULL DEFAULT 'CAJA' CHECK (origen IN ('CAJA', 'CONTINGENCIA'));
ALTER TABLE venta ADD COLUMN clave_contingencia TEXT CHECK (length(clave_contingencia) BETWEEN 1 AND 100);

CREATE UNIQUE INDEX venta_clave_contingencia ON venta (clave_contingencia) WHERE clave_contingencia IS NOT NULL;
CREATE INDEX venta_sin_sistema ON venta (fecha_hora) WHERE origen = 'CONTINGENCIA';

-- La clave y el origen van juntos. REPLACE borra antes de insertar: se rechaza antes del INSERT.
CREATE TRIGGER venta_contingencia_insert BEFORE INSERT ON venta
WHEN (NEW.origen = 'CONTINGENCIA') <> (NEW.clave_contingencia IS NOT NULL)
  OR (NEW.clave_contingencia IS NOT NULL AND EXISTS (SELECT 1 FROM venta WHERE clave_contingencia = NEW.clave_contingencia))
BEGIN
	SELECT RAISE(ABORT, 'venta: clave de contingencia repetida o fuera de una venta sin sistema');
END;
CREATE TRIGGER venta_contingencia_fija BEFORE UPDATE ON venta
WHEN NEW.origen IS NOT OLD.origen OR NEW.clave_contingencia IS NOT OLD.clave_contingencia
BEGIN
	SELECT RAISE(ABORT, 'venta: el origen y su clave no cambian');
END;

-- Cómo se pasó cada una. venta.usuario_id es quien vendió, según el celular; pasada_por, quien la pasó.
CREATE TABLE venta_contingencia (
	venta_id       INTEGER PRIMARY KEY REFERENCES venta (id),
	-- SHA-256 en hexadecimal de lo vendido: la misma clave con otros datos se rechaza.
	huella         TEXT    NOT NULL CHECK (length(huella) = 64),
	-- 1: el nombre se eligió sin PIN (RF-95).
	sin_comprobar  INTEGER NOT NULL CHECK (sin_comprobar IN (0, 1)),
	pasada_por     INTEGER NOT NULL REFERENCES usuario (id),
	-- NULL: la pasó el Dueño.
	autorizado_por INTEGER REFERENCES usuario (id),
	pasada_en      TEXT    NOT NULL CHECK (pasada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER venta_contingencia_alta BEFORE INSERT ON venta_contingencia
BEGIN
	SELECT RAISE(ABORT, 'venta_contingencia es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM venta_contingencia WHERE venta_id = NEW.venta_id);
	SELECT RAISE(ABORT, 'venta_contingencia: la venta no es sin sistema')
	WHERE NOT EXISTS (SELECT 1 FROM venta WHERE id = NEW.venta_id AND origen = 'CONTINGENCIA');
END;
CREATE TRIGGER venta_contingencia_sin_update BEFORE UPDATE ON venta_contingencia
BEGIN
	SELECT RAISE(ABORT, 'venta_contingencia es de solo agregado');
END;
CREATE TRIGGER venta_contingencia_sin_delete BEFORE DELETE ON venta_contingencia
BEGIN
	SELECT RAISE(ABORT, 'venta_contingencia es de solo agregado');
END;

-- Lo último que cada celular dijo que le falta pasar (RN-28.7 y 28.9). No es un registro: cada aviso pisa al anterior.
-- celular lo genera la app y no cambia al vincularlo de nuevo, para no contar dos veces lo mismo.
CREATE TABLE ventas_en_celular (
	celular        TEXT    PRIMARY KEY CHECK (length(celular) BETWEEN 1 AND 100),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id),
	-- [{"clave","hora","total_centavos","cuenta_cobro_id"}]
	ventas_json    TEXT    NOT NULL CHECK (json_valid(ventas_json)),
	avisado_en     TEXT    NOT NULL CHECK (avisado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
