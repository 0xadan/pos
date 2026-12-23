-- T-NUE-36 (RF-41, RF-65): descuento de la boleta (bonificación), que baja el total de la compra. Los costos
-- de los productos no se tocan. NULL = sin descuento.
ALTER TABLE compra ADD COLUMN descuento_centavos INTEGER CHECK (descuento_centavos >= 0);
