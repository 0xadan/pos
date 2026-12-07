# Verificación — T-PC1-19

Commit base: `1ca7f391e0bc620bf23b4a1f6e324be271bf2d18` · Verificado sobre: `working tree` · Fecha: 2026-12-06

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go 783 pruebas (3.900 c/subpruebas, 0 fallas) · Vitest 34 arch / 1.200 pruebas · `medir-ram_test.sh` 9 ok |
| `make lint` | ✅ `go vet`, `staticcheck`, `CGO_ENABLED=0 go build`, `eslint`, `svelte-check` (0 errores, 0 avisos) |
| `make test-e2e` | ✅ `E2ESemilla` ok · Playwright 101/101 pasadas (6/6 en `ajustes-devoluciones.spec.ts`) |
| `guardarrailes.py --base 1ca7f391…` | ✅ 65 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC1-19` | ✅ 7/7 cubiertos (`RN-21`, `RF-33`, `RF-35`, `RF-46`, `RN-08`, `HU-17`, `CP-41`) |

## Definición de terminado
- [x] Descripción y *Acepta*: `E`/`D`, devoluciones `Alt+T`, `G`, señas/envases (`CajaPC.svelte`, `devoluciones.go`) y `TestRN21_TablaCompletaPC1_19`.
- [x] Escenarios `@PC-1` (4 de HU-17): `frontend/e2e/ajustes-devoluciones.spec.ts` y `backend/internal/pos/servicio/devolucion_test.go`.
- [x] Trazabilidad: `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-19` → 7/7.
- [x] Pruebas de tabla y dobles falsos: `ajustes_test.go`, `devolucion_test.go`, `ticket_test.go`, `FakeImpresora`.
- [x] `make test`, `make lint`, `make test-e2e` en verde; sin credenciales reales ni impresora física.
- [x] Dinero `int64` / `shared/dinero`: `ajustes.go`, `devolucion.go`, `frontend/src/lib/dinero.ts`.
- [x] Idempotencia externa: N/A (sin red externa en PC-1). Outbox cajón 60 s: `cajon.go`, `devolucion.go`, `manejadores.go`.
- [x] Offline: `ajustes-devoluciones.spec.ts` (0 peticiones externas) y `devolucion_test.go`.
- [x] RN-21 y PIN: `backend/cmd/server/rn21_test.go` (18 acciones + 5 `PIN_RECHAZADO` en `log_auditoria`).
- [x] Sin secretos (`rn21_test.go`), solo agregado (`0009_devoluciones.sql` + triggers), `127.0.0.1` (`servidor.go`), `guardarrailes.py` 0/0.
- [x] Ayuda `H` y atajos: `acciones.ts`, `mapa.test.ts`. Doc maestro intacto (`git diff` vacío).
- [ ] Pendiente de F6: entrada en `CHANGELOG.md`, ADR `0020`, propuesta `0011` y `06-cierre.md`.

## Criterio *Acepta* — prueba manual para el Dueño
1. Arrancar con `make dev`, abrir la caja con `F` y cargar un producto de `$7.000` y otro de `$3.000`.
2. Probar `E` (recargo sin PIN) y `D` (descuento con PIN del Dueño) sobre un ítem; borrar el ítem con `Supr` y verificar que sus líneas `AJUSTE` desaparecen del ticket.
3. Cobrar `$10.000` en efectivo (`Espacio` → `1` → `J` → `Enter`), abrir `Alt+T`, elegir la venta, devolver el ítem de `$3.000` con motivo y PIN; verificar que el estado queda `"Devuelta parcial"` y en `F2` / `X` el efectivo esperado bajó `$3.000`.
4. Cobrar una venta fiada (`W` → `Espacio` → `5` → `Enter`), anularla total desde `Alt+T` con motivo y PIN y verificar que el saldo del cliente vuelve a `$0` sin mover efectivo de caja.
5. Probar `G` con PIN (muestra aviso de cajón abierto), agregar `+ Seña` / `+ Envase` al ticket, cobrarlo y usar `Devolver seña/envase` sin ticket con motivo y PIN.
6. Para validar toda la tabla RN-21 hasta T-PC1-19: correr `cd backend && go test -v ./cmd/server -run TestRN21_TablaCompletaPC1_19`.

## [Persona] pendiente
- (ninguno propio de T-PC1-19; la prueba física en la TM-T20II quedó registrada en T-PC1-17)

## Veredicto
**LISTO PARA F6** (todas las verificaciones técnicas en verde; resta documentación/cierre en F6).
