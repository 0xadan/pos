-- T-NUE-37 (RF-17, RN-17): si los precios de una lista vienen con IVA (1), sin IVA (0) o la lista no lo
-- aclara (NULL, incluidas las anteriores a esta columna).
ALTER TABLE lista_proveedor_carga ADD COLUMN precios_con_iva INTEGER CHECK (precios_con_iva IN (0, 1));
