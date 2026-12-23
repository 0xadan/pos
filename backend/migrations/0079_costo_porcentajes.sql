-- T-NUE-26 (RF-92): «otros impuestos» como porcentaje libre por producto. El costo sin impuestos puede
-- llevar, en vez de los impuestos con nombre (costo_impuestos_ids), su IVA y otros porcentajes sueltos.
ALTER TABLE producto ADD COLUMN costo_iva_pb INTEGER CHECK (costo_iva_pb IN (0, 1050, 2100));
ALTER TABLE producto ADD COLUMN costo_otros_pb INTEGER CHECK (costo_otros_pb BETWEEN 0 AND 10000);
