-- Costo sin impuestos de cada renglón (RF-92, lienzo Q-Cargar-compra y Q-Detalle): solo para mostrarlo en el
-- detalle de la compra. El costo que se guarda en el producto sigue siendo `costo_unitario_centavos` (RN-17).
-- NULL: compra sin impuestos sumados aparte o anterior a esta versión.
ALTER TABLE compra_item ADD COLUMN costo_neto_unitario_centavos INTEGER
	CHECK (costo_neto_unitario_centavos IS NULL OR costo_neto_unitario_centavos >= 0);
