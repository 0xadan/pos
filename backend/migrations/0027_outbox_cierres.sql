-- T-PC3-08 (ADR 0045): índice parcial para listar cierres con motivo (omitido_receptor, series trabadas)
-- sin recorrer todo el outbox. Sin columnas nuevas.
CREATE INDEX outbox_cierres ON outbox (evento, created_at) WHERE estado = 'PROCESADO' AND ultimo_error IS NOT NULL;
