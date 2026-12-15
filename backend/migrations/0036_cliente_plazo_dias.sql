-- T-PC4-07 (RF-86, 7.2): plazo de pago propio del cliente en días. NULL = usa el general (fiado_plazo_dias).
ALTER TABLE cliente ADD COLUMN plazo_dias INTEGER CHECK (plazo_dias IS NULL OR plazo_dias BETWEEN 1 AND 365);
