-- 0048_entorno_arca: entorno de ARCA con el que se emitió en esta base (T-PC6-16, tanda 2).
-- RF-09, RF-10, RF-11, ADR 0066. Una sola fila (id = 1): modo de POS_ARCA y cuándo se fijó.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z, controlado con CHECK.
-- Nace vacía: la completa el primer arranque (ver VerificarEntornoARCA).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE entorno_arca (
	id             INTEGER PRIMARY KEY CHECK (id = 1),
	entorno        TEXT    NOT NULL CHECK (entorno IN ('homologacion', 'produccion', 'falso')),
	actualizado_en TEXT    NOT NULL CHECK (actualizado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
