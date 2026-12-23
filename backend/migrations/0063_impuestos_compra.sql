-- 0063_impuestos_compra: lista de impuestos de compra con nombre y costo sin impuestos del producto
-- (RF-92). Porcentajes en puntos básicos.
-- 1) impuesto_compra: IVA 21 % y 10,5 % fijos (es_iva = 1) y los demás que cargue el Dueño. Nunca se
--    borra: la baja es activo = 0. El nombre es único entre los activos, sin distinguir mayúsculas.
-- 2) producto.costo_neto_centavos y producto.costo_impuestos_ids (JSON, p. ej. [1,3]): el costo sin
--    impuestos y los impuestos que se le suman; NULL = el costo guardado es el final, sin desglose.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE impuesto_compra (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	nombre TEXT NOT NULL,
	pb INTEGER NOT NULL CHECK (pb BETWEEN 0 AND 10000),
	es_iva INTEGER NOT NULL DEFAULT 0,
	activo INTEGER NOT NULL DEFAULT 1
) STRICT;

CREATE UNIQUE INDEX impuesto_compra_nombre ON impuesto_compra (lower(nombre)) WHERE activo = 1;

INSERT INTO impuesto_compra (nombre, pb, es_iva) VALUES ('IVA 21 %', 2100, 1), ('IVA 10,5 %', 1050, 1);

ALTER TABLE producto ADD COLUMN costo_neto_centavos INTEGER;

ALTER TABLE producto ADD COLUMN costo_impuestos_ids TEXT;
