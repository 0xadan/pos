-- 0032_indice_cobro_comprobante (T-PC3-11, revisión F4 ronda 1, D1): lectura de comprobantes por cobro recibido.
-- El índice único de 0031 excluye Descartado y no sirve para buscar por cobro. Solo hacia adelante.
CREATE INDEX comprobante_fiscal_cobro ON comprobante_fiscal (cobro_recibido_id) WHERE cobro_recibido_id IS NOT NULL;
