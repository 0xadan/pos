-- 0080_nota_cierre: la nota opcional que se escribe al hacer el Cierre Z (RF-20, T-NUE-20). Se guarda
-- en el mismo UPDATE que cierra el turno; el trigger caja_turno_cerrado_final la deja fija.
ALTER TABLE caja_turno ADD COLUMN nota_cierre TEXT;
