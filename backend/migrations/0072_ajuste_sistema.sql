-- 0072_ajuste_sistema: valores sueltos que se guardan en la base (no en un archivo de config): el límite de fiado
-- que se copia a cada cliente nuevo y la marca de «primer uso terminado».
-- Es configuración, no registro: se reemplaza y se borra. Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z.

CREATE TABLE ajuste_sistema (
	clave      TEXT    NOT NULL PRIMARY KEY CHECK (clave IN ('fiado_limite_defecto_centavos', 'primer_uso_terminado')),
	valor      INTEGER NOT NULL CHECK (valor BETWEEN 1 AND 10000000000),
	updated_at TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
