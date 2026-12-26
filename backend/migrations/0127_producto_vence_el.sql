-- RF-36 (propuesta 0143): el vencimiento de un producto es una fecha (día local "AAAA-MM-DD"), no una nota.
-- nota_vencimiento queda en la base sin uso.
ALTER TABLE producto ADD COLUMN vence_el TEXT
    CHECK (vence_el IS NULL OR (length(vence_el) = 10 AND vence_el IS date(vence_el)));
