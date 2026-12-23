-- 0070_permisos_cajero: lo que cada cajero puede hacer sin el PIN del Dueño (RF-26, RN-21). Apagados por defecto:
-- los usuarios que ya existen siguen como hasta ahora.

ALTER TABLE usuario ADD COLUMN puede_descuentos INTEGER NOT NULL DEFAULT 0 CHECK (puede_descuentos IN (0, 1));
ALTER TABLE usuario ADD COLUMN puede_abrir_cajon INTEGER NOT NULL DEFAULT 0 CHECK (puede_abrir_cajon IN (0, 1));
ALTER TABLE usuario ADD COLUMN puede_devoluciones INTEGER NOT NULL DEFAULT 0 CHECK (puede_devoluciones IN (0, 1));
