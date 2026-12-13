# T-DIS-01 — Revisión (F4)
Revisores: alcance, caja, pruebas, rendimiento. Una ronda.
- **Alcance:** sin bloqueantes. IMPORTANTE: `servidor.sh` (POS_DRIVE=falso) viene de T-PC4-03, no de esta tarea; la 4d se commitea con el cierre. Resuelto.
- **Caja:** sin bloqueantes ni importantes; comportamiento igual al original. Menores heredados, sin corregir (el refactor no cambia comportamiento): `colaLlena` fijo en false en `lecturaCaja` (fila muerta), el campo Código se vacía antes de encolar, orden de creación de stores frágil (comentar), falta un test de `reabriendo` con lectura previa.
- **Pruebas:** 27 mutaciones, 2 sobrevivían (suma de pagos y monto 0 en `validarIntegrado`, dinero). Corregido con 4 casos nuevos en `tramosCobro.test.ts`; ahora fallan. Menores: referencias transcritas del código viejo, `waitForTimeout` en caracterización.
- **Rendimiento:** latencia p95 19,7 / 20,9 / 20,9 ms (base 21,9; límite 25,2). JS gzip 189.206 B = +3,02 % sobre 183.654, por encima del tope +2 %: **aceptado por el Dueño** (2026-12-13). CSS 6.840 B.
