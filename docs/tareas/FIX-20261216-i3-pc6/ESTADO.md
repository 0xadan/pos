# Estado — I3 de RENDIMIENTO-PC-6 (índice de fecha en log_auditoria)

Fase actual: cerrada — Dueño delegado APROBADO (flujo corregir) · rama `corregir/pc-6-4` · carril c1 · motor claude · unidad CIERRE-PC-6

## Qué era
El tablero de auditoría (T-PC6-06, RF-46, RN-21) filtra `log_auditoria` por `fecha_hora` y ordena por `id DESC`. La tabla no tenía ningún índice: un período viejo recorría por `rowid` hacia atrás todas las filas más nuevas que el período (lineal, sin tope: tabla de solo agregado).

## Prueba (roja primero)
`backend/internal/shared/auditoria/consulta_plan_internal_test.go` → `TestPlan_ConsultaPorIndiceDeFecha_I3`: EXPLAIN QUERY PLAN del mismo SQL que corre (`consultaSQL`, extraída de `consultarSQL` sin cambiar el texto) con 6 combinaciones de filtros; exige `SEARCH a USING INDEX log_auditoria_fecha (fecha_hora>? AND fecha_hora<?)` y ningún `SCAN a`. Con main: rojo en los 6 (`SCAN a` o `SEARCH a USING INTEGER PRIMARY KEY (rowid<?)`). La base no corre `ANALYZE`, así que el plan no depende de estadísticas.

## Arreglo (3 rondas de F4)
- Migración `0056_log_auditoria_fecha` (número de `reservar.py numero migracion`, provisorio; lo fija `carril.sh integrar`): `CREATE INDEX log_auditoria_fecha ON log_auditoria (fecha_hora)`. Solo agrega un índice. Creación: 0,81 s con 500.000 filas en SSD (una vez).
- Ronda 1 (solo el índice) → BLOQUEANTE de rendimiento: el planner siempre entraba por el índice y ordenaba todo el período (1 año reciente 0,3 → 569 ms).
- Ronda 3 (actual): `consulta_sqlite.go` → `usarIndiceFecha` cuenta por el índice, con tope, las filas del período (hasta 10.000) y las posteriores (hasta 8×período+1). Va por índice si el período tiene < 10.000 filas y las posteriores superan 8 veces (ordenar ~2,4 µs/fila contra saltear ~0,3 µs/fila). Si no, `consultaSQL(f, false)` usa `+a.fecha_hora`: el recorrido por rowid de siempre (nunca peor que main). Contrato sin cambios (orden `id DESC`, cursor por `id`).
- Pruebas: `TestPlan_ConsultaPorIndiceDeFecha_I3` (planes de las dos variantes, 6 combinaciones de filtros; roja con main), `TestUsarIndiceFecha_I3` (9 casos con 20.000 filas, bordes exactos 16.001/16.000), `TestConsultaSQL_MismasFilasConLosDosPlanes_I3` (mismas filas y orden, con reloj corrido).
- Otras consultas de `log_auditoria`: `EventosControl` y `UltimoZSinBackup` mejoran (SEARCH por el índice); `PausadasAlCerrar` igual.
- Medición final (revisor-rendimiento, 500.000 filas, ~700/día): recientes y anchos 2–4 ms; 7 días viejos 20 ms (main 133–259); 14 días viejos 38 ms; 1 mes viejo (~21.000 filas) 159 ms, igual que main.

## Límite que decide el Dueño delegado
Períodos viejos de 1–2 semanas en 20–40 ms y uno viejo de más de 10.000 filas igual que antes. Es el panel del Dueño (RF-46), no la caja. Con la historia real (50–200 acciones/día) un mes viejo entra por el índice.

## Verificación (a1f7a873, árbol limpio)
- `make test` ✅ (5 min 39 s; Go 105 paquetes ok, 0 FAIL; Vitest 122 archivos / 3669; kit e instalación ok).
- `make lint` ✅ (go vet, staticcheck, eslint; svelte-check 924 archivos, 0/0).
- guardarraíles en cada commit: 0 errores.

## Revisión
`04-revision.md`: alcance, datos y rendimiento; 3 rondas; 0 B / 0 I abiertos en el alcance de I3; residual de rendimiento como límite para el delegado.

## Dueño delegado
APROBADO: el agregado `usarIndiceFecha` queda dentro del objetivo de I3 (el índice solo era una regresión medida; contrato sin cambios; nunca peor que main). Residual aceptado como límite (panel del Dueño, RNF-01 mide la caja). Corrió las 3 pruebas I3 en verde. Menores aceptados sin acción: texto exacto del plan en la prueba y sondeos sin los filtros.
