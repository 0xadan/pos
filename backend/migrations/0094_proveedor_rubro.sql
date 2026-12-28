-- T-NUE-39 (RF-66): rubro del proveedor, texto libre («Fiambres», «Gaseosas, aguas y almacén»).
ALTER TABLE proveedor ADD COLUMN rubro TEXT CHECK (rubro IS NULL OR length(rubro) BETWEEN 1 AND 100);
