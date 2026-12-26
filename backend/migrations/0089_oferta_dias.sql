-- T-NUE-32 (RF-14): días de la semana en que rige la oferta. Máscara: bit 0 = lunes … bit 6 = domingo;
-- 0 = todos los días.
ALTER TABLE oferta ADD COLUMN dias_semana INTEGER NOT NULL DEFAULT 0 CHECK (dias_semana BETWEEN 0 AND 127);
