-- T-NUE-73 (RF-07, RF-53): tarjeta a mano y Point se prenden por separado. NULL = lo mismo que admite_tarjeta
-- (como estaban las cuentas), que sigue siendo «alguna de las dos».
ALTER TABLE cuenta_cobro ADD COLUMN admite_tarjeta_manual INTEGER CHECK (admite_tarjeta_manual IN (0, 1));
ALTER TABLE cuenta_cobro ADD COLUMN admite_point INTEGER CHECK (admite_point IN (0, 1));
