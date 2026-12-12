-- T-PC3-08 (ADR 0045): comprobantes a mirar en «Facturación pendiente» (PendienteCAE o RechazadaARCA):
-- el listado no recorre la tabla entera. Sin columnas nuevas.
CREATE INDEX comprobante_fiscal_abiertos ON comprobante_fiscal (estado, id) WHERE estado IN ('PendienteCAE', 'RechazadaARCA');
