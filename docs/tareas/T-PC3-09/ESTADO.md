# T-PC3-09 — Tope anual, proyección y recategorización

- Rama: `tarea/T-PC3-09` (desde `main` 7db9475). Modo autónomo (Dueño delegado).
- Fase: F3 — tanda 1 (dominio backend) y pantalla (frontend) en implementación en paralelo. Pruebas rojas commiteadas (dominio, Vitest, e2e `fiscal-tope.spec.ts` sin correr).
- Riesgo: alto (fiscal). ADR previsto 0046; propuesta 0034; migración 0029.
- Parada 1, vuelta 1: Dueño delegado = CAMBIOS (preselección RN-16, Playwright proyección, citar CP-09, punto 10.6 #4 en 0034). Abogado del diablo: 10 hallazgos, todos adoptados en `02-plan.md` (la venta en curso va a `docs/ideas.md`).
- Próximo paso: (1) verificar que `go test ./internal/shared/dinero/ ./internal/fiscal/dominio/` y `pnpm vitest run` pasan; commit. (2) Tanda 2 backend: qa-pruebas de integración (migración 0029, FacturadoPorCuit, alta/edición con PIN, aptitud-cobro con `cuit_sugerido`, HTTP) → dev-backend; luego `make test`. (3) F4 revisión (alcance, fiscal, dinero, datos, pruebas, seguridad, caja). (4) F5 `make test`/`lint`/`test-e2e`. (5) F6: ADR 0046, propuesta 0034 (el punto (a) dice que el sugerido excluye ≥100% y posterga rojos), CHANGELOG. (6) F7 cierre con Dueño delegado + merge.
- Arrastres: restar NC con CAE del acumulado por CUIT (`sin_nota_credito`); tope con vigencia (RF-09); rubros no se cargan.
- T-PC2-08 queda `cerrada salvo [Persona]` (no bloquea).
