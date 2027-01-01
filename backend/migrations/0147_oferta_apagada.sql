-- 0147_oferta_apagada: la oferta que se apaga sola bajo el costo (RN-25, CP-150, T-NUE-157, ADR 0153).
-- El apagado va en tabla aparte: el trigger oferta_estados impide tocar una FINALIZADA y «Ya lo saqué» tiene que
-- andar igual. La oferta sigue ACTIVA: «apagada» es una fila sin resolver.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE oferta ADD COLUMN bajo_piso_autorizada INTEGER NOT NULL DEFAULT 0 CHECK (bajo_piso_autorizada IN (0, 1));

-- Las que ya se habían forzado con PIN: la última autorización tiene que ser del precio de hoy (costo + margen =
-- precio; si no, después se corrigió). La cruzada no tiene precio para comparar: la autorización, que se escribe
-- después de guardar, no puede ser anterior al último guardado. Ante la duda queda en 0 y se apaga.
UPDATE oferta SET bajo_piso_autorizada = 1
WHERE estado <> 'FINALIZADA' AND (
	SELECT CASE WHEN oferta.tipo = 'CRUZADA' THEN l.fecha_hora >= oferta.updated_at
		ELSE json_extract(l.detalle_json, '$.costo_total_centavos') + json_extract(l.detalle_json, '$.margen_centavos') = oferta.precio_centavos
		END
	FROM log_auditoria l
	WHERE l.accion = 'OFERTA_BAJO_PISO' AND l.entidad = 'oferta' AND l.entidad_id = oferta.id
	ORDER BY l.id DESC LIMIT 1) = 1;

CREATE TABLE oferta_apagada (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	oferta_id       INTEGER NOT NULL REFERENCES oferta (id),
	motivo          TEXT NOT NULL CHECK (motivo <> ''), -- la lista la valida el dominio
	producto_id     INTEGER REFERENCES producto (id),   -- NULL = costo del conjunto
	costo_centavos  INTEGER NOT NULL CHECK (costo_centavos >= 0),
	precio_centavos INTEGER NOT NULL CHECK (precio_centavos >= 0),
	apagada_en      TEXT NOT NULL CHECK (apagada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	resuelta_en     TEXT CHECK (resuelta_en IS NULL OR resuelta_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	sacado_en       TEXT CHECK (sacado_en IS NULL OR sacado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	sacado_por      INTEGER REFERENCES usuario (id),
	CHECK ((sacado_en IS NULL) = (sacado_por IS NULL))
) STRICT;

CREATE UNIQUE INDEX oferta_apagada_abierta ON oferta_apagada (oferta_id) WHERE resuelta_en IS NULL;

CREATE TRIGGER oferta_apagada_sin_delete BEFORE DELETE ON oferta_apagada
BEGIN SELECT RAISE(ABORT, 'oferta_apagada es de solo agregado'); END;

CREATE TRIGGER oferta_apagada_sin_reemplazo BEFORE INSERT ON oferta_apagada
WHEN EXISTS (SELECT 1 FROM oferta_apagada WHERE id = NEW.id)
BEGIN SELECT RAISE(ABORT, 'oferta_apagada es de solo agregado'); END;

CREATE TRIGGER oferta_apagada_inmutable
BEFORE UPDATE OF id, oferta_id, motivo, producto_id, costo_centavos, precio_centavos, apagada_en ON oferta_apagada
BEGIN SELECT RAISE(ABORT, 'oferta_apagada solo cambia resuelta_en y sacado'); END;

-- resuelta_en y el sacado se escriben una sola vez.
CREATE TRIGGER oferta_apagada_resuelta_fija BEFORE UPDATE OF resuelta_en ON oferta_apagada
WHEN OLD.resuelta_en IS NOT NULL
BEGIN SELECT RAISE(ABORT, 'oferta_apagada es de solo agregado'); END;

CREATE TRIGGER oferta_apagada_sacado_fijo BEFORE UPDATE OF sacado_en, sacado_por ON oferta_apagada
WHEN OLD.sacado_en IS NOT NULL
BEGIN SELECT RAISE(ABORT, 'oferta_apagada es de solo agregado'); END;
