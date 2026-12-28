-- T-NUE-35 (RF-65, RF-92): IVA y percepciones de la compra, incluidos en el total (NULL = sin desglose;
-- el subtotal es el total menos los dos) y la compra de la que salió cada cambio de precio o costo (RF-37).
ALTER TABLE compra ADD COLUMN iva_centavos INTEGER CHECK (iva_centavos >= 0);
ALTER TABLE compra ADD COLUMN percepciones_centavos INTEGER CHECK (percepciones_centavos >= 0);
ALTER TABLE historial_precio ADD COLUMN compra_id INTEGER REFERENCES compra (id);
