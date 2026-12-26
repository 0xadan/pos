-- 0109_pago_anotado_a_mano: buscar los pagos anotados a mano (ADR 0114) sin recorrer toda la tabla de pagos.
CREATE INDEX pago_anotado_a_mano ON pago (created_at) WHERE aprobado_manual = 1 AND id_externo IS NULL;
