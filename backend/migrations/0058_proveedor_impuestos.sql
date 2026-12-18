-- RF-92 (T-PC6-20): preferencia de impuestos por proveedor (7.2). Solo hacia
-- adelante; los proveedores existentes quedan en «Ya es el precio final».
ALTER TABLE proveedor ADD COLUMN costo_sin_impuestos INTEGER NOT NULL DEFAULT 0 CHECK (costo_sin_impuestos IN (0, 1));
ALTER TABLE proveedor ADD COLUMN iva_pb INTEGER NOT NULL DEFAULT 2100 CHECK (iva_pb IN (0, 1050, 2100));
ALTER TABLE proveedor ADD COLUMN otros_impuestos_pb INTEGER NOT NULL DEFAULT 0 CHECK (otros_impuestos_pb BETWEEN 0 AND 10000);
