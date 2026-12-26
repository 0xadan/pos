-- T-NUE-27 (RF-19): un producto puede quedar fuera del control de stock aunque su categoría lo tenga
-- («No controlar»).
ALTER TABLE producto ADD COLUMN stock_excluido INTEGER NOT NULL DEFAULT 0 CHECK (stock_excluido IN (0, 1));
