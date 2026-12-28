-- T-NUE-68 (RF-07): cómo quedó la conexión de cada cuenta con Mercado Pago, según las consultas que ya se hacen
-- (no suma ninguna). mp_probada_en es la última respuesta que dijo algo del token; mp_ultima_ok_en, la última buena.
ALTER TABLE cuenta_cobro ADD COLUMN mp_estado TEXT CHECK (mp_estado IN ('ok', 'rechazada'));
ALTER TABLE cuenta_cobro ADD COLUMN mp_probada_en TEXT;
ALTER TABLE cuenta_cobro ADD COLUMN mp_ultima_ok_en TEXT;
ALTER TABLE cuenta_cobro ADD COLUMN mp_cuit TEXT;
