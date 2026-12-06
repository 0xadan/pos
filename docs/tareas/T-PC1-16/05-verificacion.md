# Verificación — T-PC1-16 Cobro en efectivo y fiado; máquina de estados

Commit base: `376e3697b07d81bf966e821b59dd9b82974799c4` · Verificado sobre: working tree (`main`) · Fecha: 2026-12-06

## Estado de git al verificar
- Commit base: `376e3697b07d81bf966e821b59dd9b82974799c4`.
- Working tree (`git status -sb`):
  - 30 archivos modificados (`backend/cmd/server/{clientes_test.go,main.go}`, `backend/internal/contabilidad/adaptadores/sqlite/{clientes.go,clientes_test.go}`, `backend/internal/contabilidad/dominio/{clientes.go,clientes_test.go,errores.go}`, `backend/internal/contabilidad/servicio/{clientes.go,clientes_test.go,servicio.go}`, `backend/internal/pos/adaptadores/contabilidad/adaptador.go`, `backend/internal/pos/adaptadores/falso/adaptadores.go`, `backend/internal/pos/adaptadores/http/rutas.go`, `backend/internal/pos/dominio/errores.go`, `backend/internal/pos/servicio/servicio.go`, `backend/internal/shared/flags/{flags.go,flags_test.go,http.go}`, `frontend/e2e/caja-modos.spec.ts`, `frontend/src/lib/{clientesApi.test.ts,clientesApi.ts,ticket.test.ts,ticket.ts}`, `frontend/src/stores/{ticket.svelte.test.ts,ticket.svelte.ts}`, `frontend/src/teclado/{acciones.ts,caja.test.ts,caja.ts,mapa.test.ts}`, `frontend/src/views/CajaPC.svelte`).
  - 14 archivos nuevos de código/pruebas/vector (`backend/cmd/server/cobro_test.go`, `backend/internal/pos/adaptadores/http/{cobro.go,cobro_test.go}`, `backend/internal/pos/adaptadores/usuarios/adaptador.go`, `backend/internal/pos/dominio/{cobro.go,cobro_test.go}`, `backend/internal/pos/servicio/{cobro.go,cobro_test.go}`, `frontend/e2e/caja-cobro.spec.ts`, `frontend/src/components/{ModalCancelarTicket.svelte,ModalCobro.svelte}`, `frontend/src/lib/{cobro.ts,cobro.test.ts}`, `testdata/dinero/cobro.json`) y registro `docs/tareas/T-PC1-16/` (`01-analisis.md`, `02-plan.md`, `03-implementacion.md`, `04-revision.md`, `ESTADO.md`).
  - Sin cambios en `docs/analisis-funcional.md`, `config/atajos.json`, `docs/PLAN_IMPLEMENTACION.md` ni en `backend/migrations/`.
  - Archivos sin seguimiento preexistentes sin tocar: `backend/server`, `docs/propuestas/plan-respaldo-ia-agy.md`, `testdata/starpos/VENTAS_*_2026-11-27-135454.csv`.

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ **20s**, 0 fallas: Go `go test ./...` `ok` en todos los paquetes (corrida adicional sin caché `cd backend && go test -count=1 -json ./...` en **19s**: `37` paquetes `ok`, `0` fallas, `679` tests + `2531` subtests = `3210` casos) · Vitest v5.1.2 (`pnpm test`, `2.05s`): `30` archivos, `1053` tests `passed`, `0` fallas · `bash scripts/interfaz/medir-ram_test.sh`: `9/9` `ok` (`medir-ram: todo ok`) |
| `make lint` | ✅ **23s**, 0 errores, 0 advertencias (`go vet ./...`, `go vet -tags e2e ./cmd/server`, `go tool staticcheck ./...`, `go tool staticcheck -tags e2e ./cmd/server`, `CGO_ENABLED=0 go build ./...`, `gofmt -l .` vacío, `eslint .`, `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings`: `0 errors and 0 warnings`) |
| `make test-e2e` | ✅ **3m7s**, 0 fallas: `go test -tags e2e -run E2ESemilla ./cmd/server` `ok` (`1.195s`) · Playwright (`pnpm exec playwright test`): `81 passed (3.1m)` (incluye los 6 flujos de `frontend/e2e/caja-cobro.spec.ts` y `CP-37` sobre el cobro real en `frontend/e2e/caja-modos.spec.ts`) |
| `python3 scripts/agentes/guardarrailes.py --base 376e3697b07d81bf966e821b59dd9b82974799c4 --estricto` | ✅ `guardarraíles: 55 archivos · 0 errores · 0 avisos` |
| `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16 --estricto` | ✅ `Cubiertos: 12/12` (`RF-40`, `RF-05`, `RF-06`, `RF-47`, `RF-67`, `CP-37`, `CP-04`, `CP-29`, `CP-31`, `CP-34`, `CP-43`, `HU-18`) |

## Definición de terminado
### Requisitos
- [x] Cumple la descripción de la tarea y su criterio *Acepta*. — Evidencia: cobro `Espacio` (`1` Efectivo, `5` Fiado y mixto), billetes rápidos acumulables `F5`–`F8`, `J` justo, `Retroceso` borra importe entregado, vuelto, modos de impresión `RF-47` (`siempre`/`nunca`/`preguntar`), cancelación `F11`, transacción única `Confirmada` + `pago` + `movimiento_cc` + `LOG_AUDITORIA` + `outbox` `VentaConfirmada` y deuda `CP-37` de `T-PC1-11` en `backend/internal/pos/dominio/cobro.go`, `backend/internal/pos/servicio/cobro.go`, `backend/internal/pos/adaptadores/http/cobro.go`, `backend/internal/contabilidad/servicio/clientes.go`, `frontend/src/lib/cobro.ts`, `frontend/src/components/{ModalCobro.svelte,ModalCancelarTicket.svelte}` y `frontend/src/views/CajaPC.svelte`; *Acepta* cubierto en `TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio` (`backend/cmd/server/cobro_test.go`), `frontend/e2e/caja-cobro.spec.ts` y `frontend/e2e/caja-modos.spec.ts:691`.
- [x] Escenarios Gherkin de la etapa en curso cumplidos (y solo esos). — Evidencia: `@PC-1` `HU-01` ("El lector no cambia el total durante el cobro", test 62 en `frontend/e2e/caja-modos.spec.ts:691`, `4.9s`), `@PC-1` `HU-04` tramo sin impresión física ("Venta en efectivo offline sin imprimir", `frontend/e2e/caja-cobro.spec.ts`, test 35, `4.8s`), `@PC-1` `HU-07` ("Venta a cuenta y cobro parcial" y "Fiado por encima del límite", tests 37 y 38), `@PC-1` `HU-17` ("Cancelar un ticket en curso", test 40 y `TestCancelarTicket_F11_HU17_ConItemsYTrasVaciado`) y `@PC-1` `HU-18` ("Billetes rápidos acumulados", test 36 y `TestCobro_VectoresCompartidos` / `frontend/src/lib/cobro.test.ts`). Medios `2`/`3`/`4`, impresión física ESC/POS y `P` en Escaneo, `INTENTO_COBRO`, `COMPROBANTE_FISCAL` y Cajero permanecen fuera de alcance y deshabilitados.
- [x] Cada RF/CP de la tarea tiene al menos una prueba que cita su ID (`trazabilidad.py --tarea`). — Evidencia: `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16 --estricto` → `Cubiertos: 12/12`.

### Pruebas
- [x] Pruebas del dominio (de tabla). — Evidencia: `TestCobro_ValidarTramosYVuelto_Tabla`, `TestCobro_VectoresCompartidos`, `TestCobro_ResolverImpresion_RF47` y `TestVenta_ConfirmarDirectoYCancelarConMotivo_74` (`backend/internal/pos/dominio/cobro_test.go`), `TestValidarCobroVenta_Tabla` (`backend/internal/contabilidad/dominio/clientes_test.go`), `TestFeatures_ImpresionEnums` (`backend/internal/shared/flags/flags_test.go`), más `frontend/src/lib/cobro.test.ts` (43 tests contra `testdata/dinero/cobro.json`).
- [x] Si toca un sistema externo: pruebas con su adaptador falso (ARCA, MP, terminal, balanza, impresora, LLM, Drive). — Evidencia: no usa red, ARCA, MP ni impresora real; las fronteras hexagonales `pos` → `contabilidad`, `usuarios` y `outbox` se prueban tanto con dobles programables (`falso.RegistradorCobros`, `falso.VerificadorPIN`, `falso.PublicadorOutbox` en `backend/internal/pos/adaptadores/falso/adaptadores.go`) para fallas y rollback atómico en `TestCobrarTicket_FallasYAtomicidadYConcurrencia` (`backend/internal/pos/servicio/cobro_test.go`), como con adaptadores reales y SQLite en `pos/servicio/cobro_test.go` y `backend/cmd/server/cobro_test.go`.
- [x] `make test` en verde. — Evidencia: Go `37` paquetes `ok` (`3210` casos en `go test -count=1`), Vitest `30` archivos / `1053` tests `passed` y `medir-ram_test.sh` `9/9 ok`.
- [x] `make lint` en verde. — Evidencia: `go vet` y `staticcheck` (incl. `-tags e2e`), `CGO_ENABLED=0 go build ./...`, `gofmt -l .` vacío, `eslint .` y `svelte-check --fail-on-warnings` (`0 errors and 0 warnings`).
- [x] `make test-e2e` en verde si toca la caja (desde T-PC1-08). — Evidencia: `E2ESemilla` `ok` (`1.195s`) y Playwright `81 passed (3.1m)`.
- [x] Ninguna prueba usa ARCA producción, credenciales reales de MP ni la impresora real. — Evidencia: SQLite en `t.TempDir()`, `reloj.Falso`, listener `127.0.0.1` y Playwright local sin tráfico externo.

### Reglas
- [x] Importes en centavos `int64`; redondeo solo en `shared/dinero`; precios calculados hacia arriba (RF-40); los cobros no se redondean. — Evidencia: sin `float` ni llamadas a `Redondear` en `pos`, `contabilidad` ni `cobro.ts`; `CP-43` verificado en Go, Vitest y Playwright.
- [x] Operaciones externas idempotentes y "consultar antes de reintentar". — Evidencia: doble envío bloqueado en UI (`enviando`), sin reintento de `POST` en `ticket.ts`, y doble cobro secuencial/concurrente rechazado por `WHERE id = ? AND estado = 'EnCurso'` (`TestCobrarTicket_FallasYAtomicidadYConcurrencia`).
- [x] Efectos posteriores por outbox; manejadores idempotentes. — Evidencia: `VentaConfirmada` publicado en `outbox` en la misma `EnTransaccion`, `Despertar()` tras `commit`, probado con rollback y reinicio.
- [x] Funciona sin internet si el requisito no depende de la red. — Evidencia: 100% offline en SQLite local.
- [x] Acciones de RN-21 en `LOG_AUDITORIA`; PIN donde la tabla lo indica. — Evidencia: `FIADO_SOBRE_LIMITE` (PIN previo a `EnTransaccion`, `PIN_RECHAZADO` y `FIADO_SOBRE_LIMITE` con `autorizado_por`) y `TICKET_CANCELADO` (sin PIN).
- [x] Ningún secreto en repositorio, logs, API ni registro de la tarea. — Evidencia: `cobrarEntrada.PIN` es `*registro.Secreto`, probado en `slog`/HTTP, `guardarrailes.py --estricto` `0 errores · 0 avisos`.
- [x] Tablas de registro de solo agregado. — Evidencia: triggers vigentes sin `DELETE`/`REPLACE`.
- [x] Backend en `127.0.0.1`. — Evidencia: `servidor.Escuchar` y `ProtegerOrigen` + `sesion.Exigir`.
- [x] `guardarrailes.py` sin errores. — Evidencia: `guardarrailes: 55 archivos · 0 errores · 0 avisos`.

### Documentación
- [x] Atajos y ayuda `H` actualizados si hay teclas nuevas (las de etapas posteriores, deshabilitadas). — Evidencia: `ACCIONES_IMPLEMENTADAS` en `frontend/src/teclado/acciones.ts:25-32`, probado en `mapa.test.ts` y `caja-cobro.spec.ts`.
- [ ] `CHANGELOG.md` con la entrada de la tarea. — Pendiente de **F6** (`documentador`).
- [ ] ADR si hubo decisión técnica; `CLAUDE.md` actualizado si la decisión lo cambia (y adaptadores regenerados). — Pendiente de **F6**: `docs/decisiones/0017-cobro-efectivo-fiado.md`.
- [x] Documento maestro sin cambios (o cambio aprobado por el Dueño, en commit aparte). — Evidencia: `docs/analisis-funcional.md` sin cambios.
- [x] Registro `docs/tareas/T-PC1-16/` completo. — Evidencia: `01-analisis.md` a `05-verificacion.md` y `ESTADO.md`.

## Criterio *Acepta* — prueba manual para el Dueño
1. Levantá el entorno con `make dev` (y `make dev-pin` si aún no fijaste PIN en `.dev-data`), abrí `http://127.0.0.1:5173/`, emparejá la pantalla y abrí turno con `F` (`20000` + `Enter`). Verificá con `H` que `Espacio`, `F11`, `F5`–`F8`, `J` y `P` (en cobro) figuran habilitadas y `P` (Escaneo) y medios `2`/`3`/`4` como pendientes.
2. **CP-04:** cargá `$4.950`, apretá `Espacio` → `1` → `5000` → `Enter`. Debe mostrar vuelto `$50`, sonar aprobado, cerrar inmediato con ticket vacío y mostrar el banner de última venta sin imprimir nada.
3. **CP-31 + HU-18:** cargá `$1.700`, `Espacio` → `1` → `F5` dos veces (`$2.000`, vuelto `$300`), probá `Retroceso` (borra todo) y `J` (justo); luego con `$7.300` apretá `F7` (`$10.000`, vuelto `$2.700`) + `Enter`.
4. **CP-37:** con `Espacio` abierto (selector, efectivo o PIN), escaneá un código de barras → sonido de error, aviso `"Terminá el cobro antes de escanear"`, total y campos sin cambios.
5. **CP-29 + mixto:** con un cliente con saldo `$15.000` y límite `$20.000`, asignalo con `W`, cargá `$3.000`, `Espacio` → `5` → `Enter` (saldo pasa a `$18.000`; con `Alt+W` `$10.000` baja a `$8.000`). Probá también un pago mixto Efectivo + Fiado.
6. **CP-34:** con saldo `$18.000` y límite `$20.000`, cargá `$5.000`, `W` + `Espacio` → `5` → `Enter`: pide PIN del Dueño; PIN erróneo rechaza con sonido de error; PIN válido confirma y sube saldo a `$23.000`.
7. **CP-43:** con `redondeo_precio_multiplo_centavos = 5000` en `config/features.json`, cobrá `$1.130` → cobra exacto `$1.130` sin redondeo.
8. **HU-17 (`F11`):** con ítems pide motivo obligatorio y cancela; con 0 ítems (solo cliente `W`) cancela directo sin pedir motivo.

## [Persona] pendiente
- (ninguno)

## Veredicto
**LISTO PARA CERRAR** *(tras completar F6 documentación y aprobación de cierre en Parada 2).*
