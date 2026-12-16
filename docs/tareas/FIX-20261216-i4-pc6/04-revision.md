# Revisión — I4 de RENDIMIENTO-PC-6

Revisores: alcance, datos

Diff: `git diff main..corregir/pc-6-2` (repositorio.go, prueba nueva, CHANGELOG, registro).

## alcance — 0 BLOQUEANTE, 0 IMPORTANTE
- Hace solo lo que fijó el delegado: la consulta de `UltimoZSinBackup`, sin migración, prueba roja con muchos turnos sin fila y mucha auditoría. Maestro sin tocar. CHANGELOG en «Corregido».
- MENOR: el tope de 3 s podía dar falsos rojos con carga → ver abajo.

## datos — 0 BLOQUEANTE, 0 IMPORTANTE
- Equivalencia semántica: mismo filtro y orden (`CERRADO`, `cierre DESC, id DESC`); `backup.turno_id` es `UNIQUE` (migración 0033), así que el `LIMIT 1` equivale al LEFT JOIN; sin turnos cerrados devuelve `(0, false)`.
- EXPLAIN QUERY PLAN en base migrada: un `SCAN caja_turno` + `TEMP B-TREE`, búsqueda en `backup` por el autoíndice y un solo `SCAN` de `log_auditoria` (ya no uno por turno).
- Mutación repetida (consulta vieja en una copia): la prueba falla (9,7 s); con la nueva pasa.
- MENOR: margen de ~3x con el tope de 3 s → **aplicado**: el tope se mide solo sobre la llamada y bajó a 1 s (hoy 32 ms; la consulta vieja, 10,97 s: ~30x de margen a cada lado).
- MENOR: el empate de `cierre` no tiene prueba propia (se sostiene por lectura del SQL, que no cambió en el orden); el turno abierto posterior ya lo cubre `TestAnotarZSinBackup`. Sin cambio.
