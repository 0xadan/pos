# T-PC3-09 — Tope anual, proyección y recategorización

- Rama: `tarea/T-PC3-09` (desde `main` 7db9475). Modo autónomo (Dueño delegado).
- Fase: F5 — `make test` y `make lint` verdes; `make test-e2e` falló solo en `fiscal-tope.spec.ts:80` (la spec esperaba el CUIT y necesita turno abierto). Spec en corrección; después repetir `make test-e2e` ENTERO una vez, actualizar `05-verificacion.md`, escribir `06-cierre.md`, F7.
- Riesgo: alto (fiscal). ADR previsto 0046; propuesta 0034; migración 0029.
- Parada 1, vuelta 1: Dueño delegado = CAMBIOS (preselección RN-16, Playwright proyección, citar CP-09, punto 10.6 #4 en 0034). Abogado del diablo: 10 hallazgos, todos adoptados en `02-plan.md` (la venta en curso va a `docs/ideas.md`).
- Próximo paso: F4 con revisores: alcance, fiscal, dinero, datos, pruebas (riesgo alto), seguridad, caja. Luego F5 (`make test`, `make lint`, `make test-e2e` entero una vez), F6 (ADR 0046, propuesta 0034 con la condición del Dueño delegado en el punto (a), CHANGELOG), F7 (cierre con Dueño delegado + merge `--no-ff`). Commit-base de la tarea: `7db9475`.
- Arrastres: restar NC con CAE del acumulado por CUIT (`sin_nota_credito`); tope con vigencia (RF-09); rubros no se cargan.
- T-PC2-08 queda `cerrada salvo [Persona]` (no bloquea).
