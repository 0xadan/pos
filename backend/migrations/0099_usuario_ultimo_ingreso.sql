-- T-NUE-72 (RF-32): cuándo entró por última vez cada usuario a la caja; NULL = no se sabe.
ALTER TABLE usuario ADD COLUMN ultimo_ingreso TEXT;
