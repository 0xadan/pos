-- D10 (RF-11, RN-02, ADR 0112): el Dueño dijo que ese CUIT no facturó nada fuera del sistema; apaga el aviso de «Hoy».
ALTER TABLE cuit_monotributo ADD COLUMN sin_facturado_externo INTEGER NOT NULL DEFAULT 0 CHECK (sin_facturado_externo IN (0, 1));
