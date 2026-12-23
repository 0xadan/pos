-- 0069_rubro_caja_stock_minimo (T-PC6-22, ADR 0086, propuesta 0073).
-- 1) rubro.color (color de la guía; NULL = sin color propio) y rubro.boton_en_caja (1 = el rubro tiene
--    pestaña en el panel de la caja, como hasta ahora).
-- 2) producto.stock_minimo_milesimas: «Avisar con» (RF-18, RF-19); NULL = sin aviso.
-- La lista de colores admitidos la valida el dominio: la base solo cuida la forma #RRGGBB.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE rubro ADD COLUMN color TEXT CHECK (color IS NULL OR color GLOB '#[0-9A-F][0-9A-F][0-9A-F][0-9A-F][0-9A-F][0-9A-F]');
ALTER TABLE rubro ADD COLUMN boton_en_caja INTEGER NOT NULL DEFAULT 1 CHECK (boton_en_caja IN (0, 1));

ALTER TABLE producto ADD COLUMN stock_minimo_milesimas INTEGER
	CHECK (stock_minimo_milesimas IS NULL OR stock_minimo_milesimas BETWEEN 0 AND 1000000000);
