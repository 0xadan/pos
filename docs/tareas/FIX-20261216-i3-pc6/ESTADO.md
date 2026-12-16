# Estado — I3 de RENDIMIENTO-PC-6 (índice de fecha en log_auditoria)

Fase actual: F4 — revisión (flujo corregir) · rama `corregir/pc-6-4` · carril c1 · motor claude · unidad CIERRE-PC-6

## Qué era
El tablero de auditoría (T-PC6-06, RF-46, RN-21) filtra `log_auditoria` por `fecha_hora` y ordena por `id DESC`. La tabla no tenía ningún índice: un período viejo recorría por `rowid` hacia atrás todas las filas más nuevas que el período (lineal, sin tope: tabla de solo agregado).

## Prueba (roja primero)
`backend/internal/shared/auditoria/consulta_plan_internal_test.go` → `TestPlan_ConsultaPorIndiceDeFecha_I3`: EXPLAIN QUERY PLAN del mismo SQL que corre (`consultaSQL`, extraída de `consultarSQL` sin cambiar el texto) con 6 combinaciones de filtros; exige `SEARCH a USING INDEX log_auditoria_fecha (fecha_hora>? AND fecha_hora<?)` y ningún `SCAN a`. Con main: rojo en los 6 (`SCAN a` o `SEARCH a USING INTEGER PRIMARY KEY (rowid<?)`). La base no corre `ANALYZE`, así que el plan no depende de estadísticas.

## Arreglo
- Migración `0056_log_auditoria_fecha` (número provisorio; lo fija `carril.sh integrar`): `CREATE INDEX log_auditoria_fecha ON log_auditoria (fecha_hora)`. Solo agrega un índice.
- `consulta_sqlite.go`: `consultaSQL(f)` arma consulta y parámetros (mismo texto); `consultarSQL` la usa.
- Medición (prueba temporal, borrada): 500.000 filas, una semana con 3.360 filas, límite 50 → con índice 8,2–8,3 ms en cualquier período; sin índice 149 ms (día 30), 109 ms (día 300), 19 ms (día 900).
- Otras consultas de `log_auditoria`: `EventosControl` (informe de control) también usa el rango de fecha; `UltimoZSinBackup` (`fecha_hora >= cierre`) puede usarlo; `PausadasAlCerrar` no filtra por fecha y no cambia.

## Verificación
(pendiente)

## Revisión
(pendiente)

## Dueño delegado
(pendiente)
