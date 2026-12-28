-- T-NUE-30 (RF-87): «Quitar» un sinónimo es una baja lógica; el mismo sinónimo se puede volver a cargar.
ALTER TABLE sinonimo ADD COLUMN deleted_at TEXT;
DROP INDEX sinonimo_unico;
CREATE UNIQUE INDEX sinonimo_unico ON sinonimo (termino, tipo, COALESCE(equivalente, ''), COALESCE(categoria_id, 0))
    WHERE deleted_at IS NULL;
