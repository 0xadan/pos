ALTER TABLE producto ADD COLUMN nota_vencimiento TEXT
    CHECK (nota_vencimiento IS NULL OR length(nota_vencimiento) BETWEEN 1 AND 120);
