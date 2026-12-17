# Estado — T-PC5-07 Mermas y consumo interno

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tandas 1, 1b y 2 verdes; tanda 3 (zona caja) pendiente |
| Próximo paso | terminar tandas 1, 1b y 2; tanda 3 (zona caja) cuando T-PC5-01 la suelte |
| Commit base | 79da1fffdd64bb65ff66bc7d89aacb2ead08ceea |
| Plan aprobado | backend: sí (carril). Pantalla: sí (Dueño delegado, 2026-12-17, APROBADO con Tanda 1b) |
| Etapa | PC-5 |
| Modo | frontend (nivel 4, carril c2; backend antes: nivel 4) |
| Riesgo | normal (tabla nueva de solo agregado, costos en centavos; sin cobros ni fiscal) |
| Diseño | aprobado (Dueño, 2026-12-16) — 11 artboards, ../pos-rediseno/bocetos/T-PC5-07/; referencia para programar y comparar: ../pos-rediseno/almacen/project/ (estilo Almacén, mismo nombre) |
| Revisores | ninguno (sin subagentes). Si el Dueño quiere revisión: `/pos:revisar` |

## Decisiones tomadas (Dueño delegado)
- Solo Dueño (rutas vedadas al Cajero, muestran costos); sin PIN (no está en RN-21); sin turno obligatorio; no descuenta stock (RN-05).
- Migración 0043 reservada. Para probar en local se usaron archivos 0040–0042 vacíos, ya borrados.

## Diferencias con el lienzo (provisorias)
- Testid del campo de «Otro»: `baja-motivo-texto` (el plan decía `baja-motivo-otro`, que choca con la píldora).
- Barra de costo por fila en pasos de 5 % (`lib/barras.ts`, sin `style=`).
- Estados de período no dibujados: «Completá las dos fechas.» / «Revisá las fechas.» (como CuerpoControl), sin pedir al backend.

## Notas del Dueño delegado (plan de pantalla)
- Confirmado: la búsqueda del consultor ya excluye los dados de baja (`activoVendible` en catalogo/adaptadores/sqlite/busqueda.go); el 409 queda de respaldo.
- Prueba de 1b también con etiqueta por peso si `balanza_ean` la admite.
- Gramos precargados editables (e2e 2).

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (c2) | F0–F7 | Dominio, SQLite, servicio, HTTP, 3 pruebas HTTP; contabilidad y permisos verdes |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F2 | Retomada en modo frontend; CI de main verde; zona pantalla-mermas tomada; caja la tiene T-PC5-01 (tanda 3 espera) |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F2 | Plan de pantalla (arquitecto) APROBADO por el Dueño delegado, incluida la Tanda 1b (gramos de la etiqueta en el consultor) |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F3 | Tandas 1 y 1b (Go: TestMermas_Pesable, TestGetConsultor_GramosEtiqueta, verdes) y 2 (Vitest 4154/4154, 74 nuevas; eslint y svelte-check limpios) |
