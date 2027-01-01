-- 0150_oferta_monto: descuento por monto (T-NUE-160, RF-14, RN-18, RN-31, documento maestro 7.2, ADR 0156).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- Desde qué importe vale. El porcentaje va en descuento_pb y los participantes en oferta_participante (0149).
ALTER TABLE oferta ADD COLUMN monto_minimo_centavos INTEGER
	CHECK ((tipo = 'MONTO') = (monto_minimo_centavos IS NOT NULL)
		AND (monto_minimo_centavos IS NULL OR monto_minimo_centavos > 0));

-- La regla de la venta: viaja en cada AJUSTE del descuento y la devolución la lee de acá.
ALTER TABLE item_venta ADD COLUMN monto_minimo_centavos INTEGER
	CHECK (monto_minimo_centavos IS NULL
		OR (monto_minimo_centavos > 0 AND tipo = 'AJUSTE' AND oferta_id IS NOT NULL));
ALTER TABLE item_venta ADD COLUMN monto_descuento_pb INTEGER
	CHECK ((monto_descuento_pb IS NULL) = (monto_minimo_centavos IS NULL)
		AND (monto_descuento_pb IS NULL OR monto_descuento_pb BETWEEN 1 AND 9999));

-- Un descuento a mano al total que hoy no suma porque el de monto descuenta más: queda en 0 y guarda su valor en
-- precio_unitario_centavos.
ALTER TABLE item_venta ADD COLUMN en_pausa INTEGER NOT NULL DEFAULT 0
	CHECK (en_pausa IN (0, 1) AND (en_pausa = 0 OR (tipo = 'AJUSTE' AND oferta_id IS NULL
		AND item_ajustado_id IS NULL AND cantidad_milesimas = 0 AND importe_centavos = 0)));

CREATE TRIGGER item_venta_regla_monto_fija BEFORE UPDATE ON item_venta
WHEN NEW.monto_minimo_centavos IS NOT OLD.monto_minimo_centavos
  OR NEW.monto_descuento_pb IS NOT OLD.monto_descuento_pb
BEGIN SELECT RAISE(ABORT, 'item_venta: la regla del descuento por monto no cambia'); END;

CREATE TRIGGER item_venta_pausa_solo_curso BEFORE UPDATE ON item_venta
WHEN NEW.en_pausa IS NOT OLD.en_pausa
  AND (SELECT estado FROM venta WHERE id = OLD.venta_id) IS NOT 'EnCurso'
BEGIN SELECT RAISE(ABORT, 'item_venta: la pausa solo cambia con la venta en curso'); END;

-- La marca de que el renglón participaba en esa oferta por monto cuando se cargó. Solo agregado.
CREATE TABLE item_venta_monto (
	item_venta_id INTEGER NOT NULL REFERENCES item_venta (id),
	oferta_id     INTEGER NOT NULL REFERENCES oferta (id),
	created_at    TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	PRIMARY KEY (item_venta_id, oferta_id)
) STRICT;

CREATE TRIGGER item_venta_monto_tipo BEFORE INSERT ON item_venta_monto
WHEN NOT EXISTS (SELECT 1 FROM oferta WHERE id = NEW.oferta_id AND tipo = 'MONTO')
BEGIN SELECT RAISE(ABORT, 'item_venta_monto: solo de una oferta por monto'); END;

CREATE TRIGGER item_venta_monto_sin_update BEFORE UPDATE ON item_venta_monto
BEGIN SELECT RAISE(ABORT, 'item_venta_monto es de solo agregado'); END;

CREATE TRIGGER item_venta_monto_sin_delete BEFORE DELETE ON item_venta_monto
BEGIN SELECT RAISE(ABORT, 'item_venta_monto es de solo agregado'); END;

CREATE TRIGGER item_venta_monto_sin_reemplazo BEFORE INSERT ON item_venta_monto
WHEN EXISTS (SELECT 1 FROM item_venta_monto WHERE item_venta_id = NEW.item_venta_id AND oferta_id = NEW.oferta_id)
BEGIN SELECT RAISE(ABORT, 'item_venta_monto es de solo agregado'); END;
