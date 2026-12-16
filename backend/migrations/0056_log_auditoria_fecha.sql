-- 0056_log_auditoria_fecha: índice por fecha del registro de auditoría (I3 de RENDIMIENTO-PC-6).
-- RF-46, RN-21, RNF-01: el tablero de auditoría (T-PC6-06) filtra por período; sin índice,
-- un período viejo recorre todas las filas más nuevas (la tabla es de solo agregado y crece sin tope).
-- Solo agrega un índice: no toca datos ni triggers.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE INDEX log_auditoria_fecha ON log_auditoria (fecha_hora);
