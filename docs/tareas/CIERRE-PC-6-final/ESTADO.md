# Estado — CIERRE-PC-6 completo con pantallas (modo frontend)

Fase actual: cerrada — CIERRE-PC-6 completo con pantallas, APROBADO por el Dueño delegado (ronda 2); sin tag hasta tener CI. Carril c1, motor claude

## Hecho (iteración 1, 2026-12-18)
- CI de GitHub: sigue sin correr por facturación (fallos en 3 s). Sin tag `etapa-pc-6` hasta tener CI verde (orden del Dueño).
- `trazabilidad.py --etapa PC-6` 41/41; `guardarrailes.py --todo` 0 errores.
- `make test` ✅ (4 min 10 s; Go 104 paquetes ok, Vitest 266 archivos / 5996, instalación y kit 77 ok). `make lint` ✅ (svelte-check 1390, 0/0).
- `auditor-etapa` → `AUDITORIA-PC-6.md` «Con pantallas» (H11–H18): 0 bloqueantes, 2 importantes.
- H12 (Cierre Z aceptaba `frase_backup`) CORREGIDO en esta rama (prueba en `cmd/server/frase_backup_test.go`).
- `cajero-simulado` terminó: anotado en `AUDITORIA-PC-6.md` (H19 IMPORTANTE, H20–H26 menores). Su informe ya está pasado; no repetirlo.

## Iteración 2 (2026-12-18): H11 corregido en esta rama
- `POST /api/clientes/{id}/pagos` exige `clave_solicitud` (400 «Falta la clave de la solicitud.»); prueba `TestHTTP_CobroCC_SinClaveEs400`; pruebas de Go y e2e `caja-cierre` con clave; ADR 0062 #7, CLAUDE.md, FRONTEND-PENDIENTE, AUDITORIA y CHANGELOG al día.
- `make lint` y `make test` verdes. Revisaron pagos y alcance: sin bloqueantes ni importantes. Revisores: alcance, pagos.
- (Un fallo suelto de `TestCajaCierre_ReinicioConOutboxPendiente` bajo carga con `go test ./...` en paralelo; pasa aislado.)

## Iteración 3 (2026-12-18)
- H19: NO se reproduce. Dos e2e nuevas en `compras-reposicion.spec.ts` (Enviar a los 0 y 700 ms de tildar «Incluir último costo», con el PUT demorado 1,2 s) pasan sin tocar código: `pedirEnvio` ya espera `guardado.vaciar()`. Quedan como regresión. Pasaron las 12 de la spec.
- H13–H18, H20–H26 pasados a `docs/ideas.md` (sección «Cierre completo de PC-6 con pantallas»).
- Revisores: ninguno (solo prueba e2e y docs; sin código de producto).

## Iteración 4 (2026-12-18, motor claude)
- Punto 4 HECHO: `revisor-rendimiento` → sección «Con pantallas» en `RENDIMIENTO-PC-6.md`: sin bloqueantes; búsqueda 4.000 productos 4,7–10,7 ms, 41 MiB con ticket de 50, build 3,78 MB. Heredados IMPORTANTES P1 (un solo chunk) y P2 (RAM WebKitGTK) a medir en la PC real.

## Falta (una cosa por iteración)
1. ~~H11~~ HECHO (rama `corregir/PC-6-H11`, ver abajo). Detalle original: (IMPORTANTE, riesgo alto): `POST /api/clientes/{id}/pagos` tiene que exigir `clave_solicitud` (400 si falta); actualizar `clientes_test.go:124`, `fallas_restaurar_test.go:67`, ADR 0062 punto 7 y `CLAUDE.md` (línea de idempotencia de cobro de cuenta). Con `corregir` + revisor-pagos/revisor-dinero.
2. ~~H13–H18 menores~~ HECHO: H13–H18: a `docs/ideas.md` (H17: PARA-EL-DUENO con PC-6, índice de ADR 0069 y 0077).
3. ~~H19~~ HECHO (no se reproduce; e2e de regresión). Original: H19 (IMPORTANTE, pantalla): «Enviar pedido» tiene que esperar a que termine de guardarse «Incluir último costo» (prueba e2e/Vitest que falle primero). H20–H26 a `docs/ideas.md`.
4. ~~`revisor-rendimiento`~~ HECHO (después, máquina sin carga) → `RENDIMIENTO-PC-6.md` «Con pantallas».
5. `make test-e2e` entera (una corrida, sin otro `make dev`), `make test`, `make lint` al final.
6. Escribir «Cierre completo de PC-6 con pantallas» en `CIERRE-PC-6.md` (modelo: CIERRE-PC-5), Dueño delegado, `carril.sh integrar cierre/PC-6-final`, `cola.py terminar CIERRE-PC-6`. Sin tag mientras no haya CI.

## Iteración 5 (2026-12-18)
- e2e entera 4 veces; corregidas 2 specs (backup-drive carga la frase antes del Z; PLU de mermas); 3 intermitentes de la parte 1 a `docs/ideas.md`. `make test` y `make lint` verdes. Dueño delegado: APROBADO ronda 2. Integrar con `carril.sh integrar` y `cola.py terminar CIERRE-PC-6`.
