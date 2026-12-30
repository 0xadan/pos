-- 0140_costo_visto: distingue el costo visto con la calculadora del celular (T-AND2-02, RF-42) de una lista de un
-- corredor. Es una carga de un solo producto: entra en la comparación de RF-17 y no en las listas cargadas.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.
ALTER TABLE lista_proveedor_carga ADD COLUMN costo_visto INTEGER NOT NULL DEFAULT 0 CHECK (costo_visto IN (0, 1));
