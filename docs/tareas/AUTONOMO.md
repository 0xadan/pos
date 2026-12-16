# Modo autónomo — decisiones vigentes y bitácora

Lo leen los carriles en cada iteración (`.agents/flujos/autonomo.md`). **Mantenelo corto** (≤ 60 líneas): la historia vieja va a `docs/tareas/historial/`.

- Nivel de autonomía, límite, modo y carriles: `.agents/config/autonomia.json` (`/pos:autonomia` o `make autonomia`).
- Lanzar: `make autonomo` · Ver cómo va: `make autonomo-estado` · Frenar: `make autonomo-parar`.
- Pendientes tuyos: `docs/tareas/PARA-EL-DUENO.md`.

## Decisiones del Dueño
- (2026-12-15) **Motores:** los carriles pueden correr con Claude Code o Antigravity (`agy`). Las tareas de riesgo alto y los cierres de etapa, solo con Claude.
- (2026-12-15) **Orden:** primero la app completa, después se lleva al local a probar. Entra todo el plan menos Payway (T-PC6-07, fuera); stock (T-PC6-04) y borradores del asistente (T-PC6-09) van al final de PC-6. T-PC4-06 pasa a la validación final.
- (2026-12-15) **Diseño en Claude Design; el código, después de aprobado.** Caja, cobro, ofertas y cierre los aprueba solo el Dueño; las secundarias, también el Dueño delegado.
- (2026-12-15) **GitHub:** `carril.sh integrar` sube `main` sola. Ningún otro push.
- (2026-12-15) **Cierre Z sin la frase del Dueño:** la frase se pide solo para restaurar (RNF-04). Es T-PC6-14.
- (2026-12-14) **Backend primero.** PC-4 a PC-6 se hacen en modo `backend`: cada tarea cierra su parte de Go y API y queda `cerrada salvo [Frontend]`; la pantalla se anota en `docs/tareas/FRONTEND-PENDIENTE.md`. El frontend empieza cuando el Dueño lo diga, con el diseño hecho en Claude Design.
- (2026-12-12) Pasos `[Persona]` y servicios reales: se hace todo lo automatizable con adaptadores falsos y la tarea queda `cerrada salvo [Persona]`, sin tildar. Nunca ARCA de producción ni credenciales reales.
- (2026-12-11) Alcance congelado: las ideas nuevas van a `docs/ideas.md`. Los cambios al documento maestro son solo propuestas.
- (2026-12-11) Rubros: no se cargan filas en `CUIT_RUBRO`; todos los CUIT facturan todo y se alternan por el tope.

## Bitácora
| Fecha | Unidad | Resultado | Commit | Pruebas | Tiempo y notas |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-15 | T-PC4-02 | cerrada salvo [Frontend] | (merge) | lint verde; go test verde salvo 2 que fallan igual en main; vitest verde | 5 revisores, 1 bloqueante corregido (costos con mayúsculas); riesgo alto: PIN, migración y cobros |
| 2026-12-15 | T-PC4-04 | cerrada salvo [Frontend] | ver `git log` de `tarea/T-PC4-04` | Go 76 paquetes ok, lint limpio, Vitest 3669 ok | revisión: 3 importantes corregidos; `/tmp` sin cuota por copia ajena (no se borró) |
| 2026-12-15 | T-PC4-05 | cerrada salvo [Frontend] | (ver merge) | make test y lint verdes; Vitest 3669; 9 pruebas nuevas de Go | revisión con 3 revisores y 1 ronda; fase más larga: revisor-pruebas (mutaciones) |
| 2026-12-15 | T-PC4-08 | cerrada salvo [Frontend]; integrada tras la 0036 de T-PC4-07 (revisión alcance y datos, cierre del Dueño delegado) | 77d2d66 | make test verde (91 paquetes Go, Vitest 3669, kit 20) y lint verde; 10 pruebas nuevas de Go | 00:55 → 01:16; fase más larga: espera de la 0036 |
| 2026-12-15 | T-PC4-07 | cerrada salvo [Frontend] | (ver merge) | make test y lint verdes; 91 paquetes Go, Vitest 3669; 22 pruebas nuevas | 4 revisores, 1 ronda (1 importante corregido); 9 mutaciones, 8 muertas; riesgo alto: migración 0036 y cálculo de dinero |
| 2026-12-15 | T-PC5-04 | cerrada salvo [Frontend] | (ver merge) | lint verde; Go 78 paquetes ok y 1 rojo heredado de main (TestRestaurarBackup_VolverAtras…); Vitest 3669 | 3 revisores, 1 ronda (2 importantes corregidos); riesgo alto: migración 0038; revisor-pruebas pendiente |
| 2026-12-15 | T-PC5-01 | cerrada salvo [Frontend] | (ver merge) | make lint verde; make test sin fallas nuevas | 5 revisores, 1 ronda (3 importantes corregidos); riesgo alto: dinero + migración 0039; AD-2/AD-4 restricciones conservadoras para confirmar |
| 2026-12-15 | T-PC5-05 | cerrada salvo [Frontend] | (ver merge) | lint verde; Go pos/... verde; cmd/server solo falló permisos (corregido) | sin subagentes ni revisores; riesgo bajo |
| 2026-12-15 | T-PC5-09 | cerrada salvo [Frontend] | (ver merge) | lint verde; Go 82 paquetes ok; Vitest 3669 | 6 revisores, 1 ronda; riesgo alto: costos, clave IA, migración 0044 |
| 2026-12-15 | T-PC5-11 | cerrada salvo [Frontend]; sin integrar: espera la migración 0041 de T-PC5-06 | rama `tarea/T-PC5-11` | lint verde; make test verde con la migración como 0039 (solo falló la lista de tablas, corregida); luego renombrada a 0042 | sin subagentes ni revisores; riesgo medio (migración, orden de la caja) |
| 2026-12-15 | T-PC5-08 | cerrada salvo [Frontend] | (ver merge) | make lint verde; Go ./... verde; Vitest 3669; 8 pruebas nuevas (CP-68, CP-69) | sin subagentes ni revisores; riesgo medio (solo lectura); ADR 0056 |
| 2026-12-15 | T-PC5-06 | cerrada salvo [Frontend] | (ver merge) | make lint verde; Go ./... verde (94 paquetes); Vitest 3669; ~30 pruebas nuevas (CP-66, CP-67) | revisor-pruebas y revisor-datos; riesgo alto; ADR 0055; migración 0041 |
| 2026-12-15 | T-PC5-10 | cerrada salvo [Frontend] | (ver merge) | make lint verde; Go 95 paquetes ok; Vitest 3669; 6 mutaciones, 0 sobrevivieron | 5 revisores, 1 ronda (2 importantes corregidos); riesgo alto: migración 0045, clave de IA, proveedor externo; plan en 2 vueltas |
| 2026-12-15 | T-PC5-12 | cerrada salvo [Frontend] | (ver merge) | make test y lint verdes; Vitest 3669; ~40 pruebas nuevas de Go (CP-58, CP-61) | 4 revisores, 1 ronda; 9 mutaciones, 0 vivas; riesgo alto: dinero; ADR 0060; sin migración |
| 2026-12-15 | T-PC5-11 | cerrada salvo [Frontend] | (ver merge) | make lint verde; make test verde (Go, Vitest 3669, kit); migración 0042 con 0039-0041 ya en main | sin revisores por subagente; riesgo medio |
| 2026-12-15 | T-PC5-07 | cerrada salvo [Frontend] | (ver merge) | make lint verde; Go verde (esquema de tablas actualizado); 3 pruebas HTTP nuevas | sin subagentes ni revisores; riesgo normal; migración 0043 |
| 2026-12-15 | T-PC5-03 | cerrada salvo [Frontend] | (ver merge) | make test verde (Go 99 paquetes, Vitest 3669, kit 26); make lint verde; RF-16 1/1 | 01:30–15:10; fase más larga F3 (implementación ~15 min); riesgo bajo; ADR 0061 |
| 2026-12-15 | T-PC5-02 | cerrada salvo [Frontend] | (ver merge) | make test (Go 96 paquetes ok, Vitest 3669) y make lint verdes; 6 pruebas nuevas (RF-57, RF-73) | 4 revisores, 1 ronda (solo menores); riesgo normal; sin migración ni ADR; primer commit 01:29 (F1), retomada 14:28, último ~15:00; fase más larga F3 (dev-backend 13 min) |
| 2026-12-15 | CIERRE-PC-5 | cerrado (backend-pc-5) | (ver merge) | make test verde (Go 99, Vitest 3669, kit 31; 7 min 07 s); make lint verde; make test-e2e entera 463/463 (9 min 43 s); trazabilidad 45/45 | iteraciones 1–10 (carril c2); 7 importantes corregidos o hechos; rendimiento sin bloqueantes; fase más larga: correcciones H15/H16 |
| 2026-12-15 | T-PC6-02 | cerrada salvo [Frontend] | (ver merge) | make test verde (Go 100 paquetes, Vitest 3669; kit 71 sin `$TMPDIR`); make lint verde; RF-18, RF-90, HU-14, CP-70 | 22:45–23:20; motores agy (F0–F3) y claude (F3–F7, tras corte por cupo); fase más larga F4 (revisor-pruebas ~10 min, 9 mutaciones); riesgo alto; ADR 0064, migración 0047 |
| 2026-12-15 | T-PC6-15 | cerrada salvo [Frontend] | (ver merge) | make test y make lint verdes; guardarraíles 0; 6 mutaciones, 0 vivas | 22:03–23:2x, motor claude; 6 revisores, 2 rondas; riesgo alto; migración 0046, ADR 0062, propuesta 0040 |
| 2026-12-15 | T-PC6-10 | cerrada | (ver merge) | make lint verde; Go verde; jornada sintética 6 ventas y real 59 ventas ($460.500,00 al centavo) en verde; trazabilidad 19/19 | revisaron alcance, dinero, seguridad, pruebas (0 importantes); riesgo normal; solo pruebas y datos de prueba; motor claude |
| 2026-12-15 | T-PC6-14 | cerrada salvo [Frontend] | (ver merge) | make test y make lint verdes (kit 71, svelte-check 0/0); guardarraíles 0 errores; ADR 0063 | motor claude, carril c1; 4 revisores (alcance, seguridad, datos, pruebas), 2 rondas, 9 mutaciones 0 vivas; 21:54–22:25 (+cierre); riesgo alto (cripto), abogado del diablo en el plan; fase más larga F3 |
| 2026-12-16 | T-PC6-11 | cerrada | (ver merge) | make test verde (Go 99 paquetes, Vitest 3669, kit 71), make lint verde; 129 pruebas de fallas; 8 mutaciones, 0 vivas | motor claude, carril c2; primer commit 2026-12-15 23:22, último 2026-12-16 ~01:50; fase más larga F4 (2 rondas, 6 revisores); riesgo alto; arreglo: aviso del backup del Z cortado |
| 2026-12-16 | T-PC6-01 | cerrada salvo [Frontend] | (ver merge) | make test (Go 100 paquetes, Vitest 3669, kit 71) y make lint verdes; guardarraíles 0 errores; ADR 0067, propuesta 0042 | motor claude, carril c3 (F0–F2 con agy); 6 revisores, 2 rondas, 14 mutaciones (3 vivas en ronda 1, 0 en ronda 2); 23:35–01:43; riesgo alto (migración, IA con datos hostiles), abogado del diablo en el plan; fase más larga F3 |
| 2026-12-16 | T-PC6-16 | cerrada (sin pantalla) | (ver merge) | make test verde (Go 99 paquetes, Vitest 3669, kit 71); make lint verde; guardarraíles 0 errores; trazabilidad 3/3; ADR 0066, migración 0048 | motor claude, carril c1; riesgo alto (migración y fiscal), abogado del diablo en el plan (VentaConfirmada pendiente); 5 revisores, 2 rondas, 9 mutaciones; 23:11–00:30; fase más larga F4 (revisión ~45 min) |
| 2026-12-16 | T-PC6-17 | cerrada (motor claude, carril c1) | ver merge de `tarea/T-PC6-17` | Go 101 paquetes, Vitest 3669, kit 71, instalacion_test 5/5, lint verde | 00:34–00:50; fase más larga: F4 (3 revisores, 2 rondas, 1 IMPORTANTE fiscal corregido); sin pantalla |
| 2026-12-16 | T-PC6-06 | cerrada salvo [Frontend] | (merge) | make test (Go 101, Vitest 3669, kit 71) y lint verdes; e2e no aplica | motor claude, carril c3; 02:09–02:55; fase más larga: F3 (implementación + make test); sin migración ni ADR; 3 revisores, 1 ronda |
