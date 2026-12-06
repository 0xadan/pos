# Implementación — T-PC1-16 Cobro en efectivo y fiado; máquina de estados

## Pruebas en rojo (tanda 1: Backend Go + vector compartido — `qa-pruebas`, 2026-12-05)

### Archivos creados / modificados
- `testdata/dinero/cobro.json` (N): vectores compartidos Go ↔ Vitest para `billetes_rapidos`, `cobros` (efectivo, vuelto, `CP-04`, `CP-29`, `CP-31`, `CP-34`, `CP-43`, `HU-04`, `HU-07`, `HU-18`, mixto `RF-71`, errores) e `impresion` (`RF-47`).
- `backend/internal/shared/flags/flags_test.go` (M): `TestFeatures_ImpresionEnums` (`RF-40`, `RF-47`, `CP-43`, `RNF-10`, `Sec. 10.5`).
- `backend/internal/contabilidad/dominio/clientes_test.go` (M): `TestValidarCobroVenta_Tabla` (`RF-06`, `RF-26`, `RF-71`, `RN-09`, `CP-29`, `CP-34`, `CP-43`, `HU-07`, `RNF-12`, `7.2`).
- `backend/internal/contabilidad/adaptadores/sqlite/clientes_test.go` (M): `TestSQLiteClientes_PagosVentaYEfectivoEsperadoRN22` (`InsertarPagoVenta`, `ListarPagosDeVenta`, solo agregado en `pago`, `autorizado_por`, fechas UTC, `RN-22` excluyendo `FIADO` y ventas `Cancelada`).
- `backend/internal/contabilidad/servicio/clientes_test.go` (M): `TestServicioClientes_RegistrarCobroVentaEnTx` (`EFECTIVO`, `FIADO` `CP-29`, mixto `EFECTIVO + FIADO`, borde `== límite`, `CP-34` con y sin `AutorizadoPor`, `fiado_enabled=false`, cliente inactivo/inexistente, `CP-43` sin redondeo).
- `backend/internal/pos/dominio/cobro_test.go` (N): `TestCobro_ValidarTramosYVuelto_Tabla`, `TestCobro_VectoresCompartidos`, `TestCobro_ResolverImpresion_RF47`, `TestVenta_ConfirmarDirectoYCancelarConMotivo_74` (`RF-06`, `RF-26`, `RF-32`, `RF-40`, `RF-47`, `RF-67`, `RF-71`, `RN-08`, `RN-14`, `RN-17`, `RN-18`, `RN-21`, `CP-04`, `CP-29`, `CP-31`, `CP-34`, `CP-43`, `HU-04`, `HU-07`, `HU-17`, `HU-18`, `Sec. 5`, `7.2`, `7.4`, `10.5`).
- `backend/internal/pos/servicio/cobro_test.go` (N): `TestServicioAcciones_IncluyeCanceladoYFiadoSobreLimite`, `TestCobrarTicket_ExigeDispositivoTurnoYTicketNoVacio`, `TestCobrarTicket_Efectivo_CP04_CP31_CP43_OutboxYModoImpresion`, `TestCobrarTicket_ConAjusteRN08_Y_RedondeoCero`, `TestCobrarTicket_FiadoYMixto_CP29_RN22_Outbox`, `TestCobrarTicket_FiadoSobreLimite_CP34_SinDeadlock_Y_Auditoria` (SQLite real `MaxOpenConns=1`, `usuarios.RequierePIN`, `contabilidad`, `outbox`, logs sin PIN `RNF-04`), `TestCobrarTicket_FallasYAtomicidadYConcurrencia` (`ErrTicketModificado` y rollback completo con falsos), `TestCancelarTicket_F11_HU17_ConItemsYTrasVaciado`.
- `backend/internal/pos/adaptadores/http/cobro_test.go` (N): `TestHTTPCobro_AuthOrigenYMetodo`, `TestHTTPCobrar_Efectivo_Fiado_Mixto_Y_FormatoJSON`, `TestHTTPCobrar_CP34_PINYSinSecretosEnLogsYRespuesta`, `TestHTTPCobrar_ErroresDeValidacionYNegocio`, `TestHTTPCancelar_F11_HU17` (`RNF-04`, `RNF-12`, `RNF-15`, `ADR 0003`, `ADR 0010`).
- `backend/cmd/server/clientes_test.go` (M): actualización de `GET /api/caja/features` para incluir `impresion_modo` e `impresion_default` en `TestRun_ClientesCC_HU07_RN22_Y_Reinicio` y `TestRun_FiadoDeshabilitadoPorConfig`.
- `backend/cmd/server/cobro_test.go` (N): `TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio` (incluye `redondeo_precio_multiplo_centavos = 5000` sin redondear cobros `CP-43`, efectivo, mixto, `CP-34`, `F11`, `RN-22`, `RN-21`, persistencia de `outbox` `VentaConfirmada` al reiniciar proceso, logs sin secretos) y `TestRun_ImpresionModosConfig` (`RF-47`, `Sec. 10.5`).

### Evidencia de rojo (`cd backend && go test ./...`)
| Paquete / Prueba | Falla por | OK |
| :--- | :--- | :---: |
| `internal/shared/flags` (`TestFeatures_ImpresionEnums`) | `flags.Cargar` aún no valida enums `impresion_modo` / `impresion_default` (fallan las 9 variantes inválidas) | ✅ |
| `internal/contabilidad/dominio` | `[build failed]` — faltan `ErrAutorizacionRequerida`, `PedidoCobroVentaTx`, `TramoPagoVenta`, `ResultadoCobroVenta` (y `ValidarCobroVenta`) | ✅ |
| `internal/contabilidad/adaptadores/sqlite` | `[build failed]` — faltan `Repositorio.InsertarPagoVenta`, `Repositorio.ListarPagosDeVenta` y campo `Pago.AutorizadoPor` | ✅ |
| `internal/contabilidad/servicio` | `[build failed]` — faltan `Servicio.RegistrarCobroVentaEnTx` y tipos `PedidoCobroVentaTx`/`TramoPagoVenta`/`ResultadoCobroVenta` | ✅ |
| `internal/pos/dominio` | `[build failed]` — faltan `TramoCobro`, `MedioEfectivo`, `ValidarCobro`, `ResolverImpresion`, `ConfirmarDirecto`, `CancelarConMotivo`, errores de cobro/PIN | ✅ |
| `internal/pos/servicio` y `internal/pos/adaptadores/http` | `[setup failed]` — falta el paquete `backend/internal/pos/adaptadores/usuarios` (y contratos `CobrarTicket`, `CancelarTicket`, `NuevoCompleto`, dobles falsos y endpoints `/cobrar`, `/cancelar`) | ✅ |
| `cmd/server` (`TestRun_ClientesCC_HU07_RN22_Y_Reinicio`, `TestRun_FiadoDeshabilitadoPorConfig`) | `GET /api/caja/features` responde `{"fiado_enabled":true}` / `{"fiado_enabled":false}` sin `impresion_modo` ni `impresion_default` | ✅ |
| `cmd/server` (`TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio`) | `POST /api/caja/ticket/cobrar = 404 page not found` | ✅ |
| `cmd/server` (`TestRun_ImpresionModosConfig`) | `GET /api/caja/features` sin `impresion_modo`/`impresion_default` y `run` arranca sin rechazar `"impresion_modo": "automatico"` | ✅ |

Controles adicionales ejecutados:
- `cd backend && gofmt -l .`: limpio (sin diferencias).
- `cd backend && go test -count=1 ./internal`: `ok pos/backend/internal 0.032s`.
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16 --estricto`: `Cubiertos: 12/12`.
- `python3 scripts/agentes/guardarrailes.py --base 376e3697b07d81bf966e821b59dd9b82974799c4 --estricto`: `19 archivos · 0 errores · 0 avisos`.

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | F3 tanda 1 (`qa-pruebas`): vector `testdata/dinero/cobro.json` y pruebas Go en rojo | `go test ./...` falla en los 7 paquetes esperados; guardarraíles y trazabilidad 12/12 en verde |
| 2 | F3 tanda 1b (`dev-backend`): implementación Backend Go según `02-plan.md` | En verde: `shared/flags`, `contabilidad/{dominio,adaptadores/sqlite,servicio,adaptadores/http}`, `pos/dominio`, `go vet ./...`, `go tool staticcheck ./...`, `gofmt -l .`, `guardarrailes.py` (37 archivos, 0 errores), `trazabilidad.py` (12/12). Quedan 3 archivos de prueba con fallos genuinos en sus aserciones/setup (ver abajo; no editados salvo 2 typos de compilación) |
| 3 | F3 tanda 1c (`qa-pruebas`): corrección de las 6 inconsistencias de contrato/esquema en pruebas Go | `cd backend && go test -count=1 ./...`: **todos los paquetes Go en verde**; `go vet ./...`, `go tool staticcheck ./...`, `gofmt -l .`: OK |
| 4 | F3 tanda 2a (`qa-pruebas`): pruebas Frontend (Vitest + Playwright) en rojo | Vitest (`pnpm test`): `6 failed \| 24 passed (30)` (`13 failed \| 997 passed (1010)` más `cobro.test.ts` sin módulo `./cobro`); ESLint limpio (0 errores); `trazabilidad.py --estricto` `12/12`; `guardarrailes.py --estricto` `45 archivos · 0 errores · 0 avisos` |
| 5 | F3 tanda 2b (`dev-frontend`): implementación Frontend Svelte 5 / TS según `02-plan.md` | En verde: `make lint` (`go vet`, `staticcheck`, `CGO_ENABLED=0 go build`, `gofmt`, `eslint`, `svelte-check`: 0 errores, 0 avisos), `go test ./...`, `medir-ram_test.sh`, `trazabilidad.py` (12/12), `guardarrailes.py` (54 archivos, 0 errores), 29/30 suites Vitest (`1052 passed \| 1 failed (1053)`) y 74/74 E2E previas. Quedan 3 desajustes en pruebas sin editar (ver abajo) |
| 6 | F3 tanda 2c (`qa-pruebas`): ajustes finales en pruebas Frontend y corrida total en verde | `make test`: Go (todos los paquetes ok), Vitest `30 passed (30)` / `1053 passed (1053)`, `medir-ram_test.sh` ok; `make lint`: 0 errores y 0 avisos; `make test-e2e`: `81 passed (3.0m)`; `trazabilidad.py --estricto` `12/12`; `guardarrailes.py --estricto` `54 archivos · 0 errores · 0 avisos` |

## Implementación Backend Go (tanda 1b — `dev-backend`, 2026-12-05)

### Archivos creados / modificados
- `backend/internal/shared/flags/flags.go` (M): `validarEnums` para `impresion_modo` (`siempre`|`nunca`|`preguntar`) e `impresion_default` (`no_imprimir`|`imprimir`).
- `backend/internal/shared/flags/http.go` (M): `GET /api/caja/features` devuelve `fiado_enabled`, `impresion_modo` e `impresion_default`.
- `backend/internal/contabilidad/dominio/errores.go` (M): `ErrAutorizacionRequerida`.
- `backend/internal/contabilidad/dominio/clientes.go` (M): `Pago` (`AprobadoManual`, `AutorizadoPor`), `TramoPagoVenta`, `PedidoCobroVentaTx`, `ResultadoCobroVenta` y `ValidarCobroVenta`.
- `backend/internal/contabilidad/servicio/servicio.go` (M): `InsertarPagoVenta` y `ListarPagosDeVenta` en `Repositorio`.
- `backend/internal/contabilidad/servicio/clientes.go` (M): `RegistrarCobroVentaEnTx` dentro de la `tx` de `pos`.
- `backend/internal/contabilidad/adaptadores/sqlite/clientes.go` (M): `InsertarPagoVenta` (compartido con `InsertarPagoCC` vía `insertarPago`) y `ListarPagosDeVenta`.
- `backend/internal/pos/dominio/errores.go` (M): `CodigoPINRequerido`, `CodigoPINIncorrecto`, `CodigoPINFormato`, `CodigoClienteRequerido`, `CodigoTicketModificado` y sentinelas.
- `backend/internal/pos/dominio/cobro.go` (N): `MedioPago`, `TramoCobro`, `ResumenCobro`, `ValidarCobro`, `ResolverImpresion`, `ConfirmarDirecto` y `CancelarConMotivo`.
- `backend/internal/pos/servicio/servicio.go` (M): `AccionTicketCancelado`, `AccionFiadoSobreLimite`, `Acciones()`, puertos `RegistradorCobros`, `VerificadorPIN`, `PublicadorOutbox` y `NuevoCompleto`.
- `backend/internal/pos/servicio/cobro.go` (N): `CobrarTicket` (pre-lectura + `VerificarDueno` fuera de tx + única `EnTransaccion` con re-validación, `ConfirmarDirecto`, pagos/CC, auditoría, `outbox` `VentaConfirmada` + `Despertar` tras commit) y `CancelarTicket` (`F11`).
- `backend/internal/pos/adaptadores/contabilidad/adaptador.go` (M): implementa `servicio.RegistradorCobros`.
- `backend/internal/pos/adaptadores/usuarios/adaptador.go` (N): implementa `servicio.VerificadorPIN` sobre `*usuarios.Servicio.RequierePIN`.
- `backend/internal/pos/adaptadores/falso/adaptadores.go` (M): dobles `RegistradorCobros`, `VerificadorPIN` y `PublicadorOutbox`.
- `backend/internal/pos/adaptadores/http/cobro.go` (N) y `rutas.go` (M): `POST /api/caja/ticket/cobrar` y `POST /api/caja/ticket/cancelar`, conversión de `pin` a `registro.Secreto` y mapeo `400`/`403`/`409`.
- `backend/cmd/server/main.go` (M): cableado de `pos.NuevoCompleto`.

### Controles ejecutados tras la última edición
- `cd backend && go vet ./... && go tool staticcheck ./...`: OK (exit 0).
- `cd backend && gofmt -l .`: limpio (sin diferencias).
- `python3 scripts/agentes/guardarrailes.py --base 376e3697b07d81bf966e821b59dd9b82974799c4 --estricto`: `37 archivos · 0 errores · 0 avisos`.
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16 --estricto`: `Cubiertos: 12/12`.
- `cd backend && go test -count=1 ./...`: pasan `internal/shared/flags`, `internal/contabilidad/...`, `internal/pos/dominio` y el resto de paquetes; fallan únicamente 3 archivos de prueba de `T-PC1-16` por desajustes en las pruebas escritas en tanda 1 (informados al orquestador sin editar sus aserciones):
  1. `backend/internal/pos/servicio/cobro_test.go:423` y `backend/internal/pos/adaptadores/http/cobro_test.go:340`: esperan `Estado == "CONFIRMADO"` en `pago`, pero la tabla `pago` en `0007_clientes_cc_pagos.sql:129` tiene `CHECK (estado IN ('APROBADO', 'PENDIENTE', 'RECHAZADO', 'ANULADO'))` y `EfectivoEsperadoTurno` filtra `estado = 'APROBADO'`.
  2. `backend/internal/pos/servicio/cobro_test.go:637`: espera `EstadoDeuda == EstadoDentroLimite` cuando `saldo == 2_000_000 == limite`, pero `contabilidad/dominio/clientes.go:257` (`EvaluarEstadoDeuda`) devuelve `EstadoLimiteSuperado` cuando `saldo >= limite`.
  3. `backend/internal/pos/servicio/cobro_test.go:724`: espera `PIN_RECHAZADO = 1`, pero en el paso 2 (`PIN = "12"`, línea 707) `usuarios.RequierePIN` también registra `PIN_RECHAZADO` con `motivo = "formato"` (`shared/usuarios/servicio.go:270`), por lo que tras el paso 3 (`"9999"`) hay `2` registros.
  4. `backend/internal/pos/servicio/cobro_test.go:774`, `backend/internal/pos/adaptadores/http/cobro_test.go:485` y `backend/cmd/server/cobro_test.go:306`: los subtests/tests intentan llamar a `AbrirTurno` (`POST /api/caja/turno/apertura`) sin PIN del Dueño configurado (`sinPINDueno()` / `conAPISinPIN()` / sin `fijarPINPrevio`), pero `AbrirTurno` exige `DuenoConPIN` (`409 falta_dueno`). Para probar `ErrFaltaDueno` en `CobrarTicket`, el PIN debe quitarse después de abrir turno y preparar el ticket (o usar un doble de `VerificadorPIN`); en `TestRun_ImpresionModosConfig` falta `fijarPINPrevio(t, env)`.
  5. `backend/cmd/server/cobro_test.go:112-117`: `POST /api/clientes` responde `{"cliente":{"id":...}}` (como en `clientes_test.go:92`), pero `cliCreado` intenta decodificar `id` en raíz (`cliCreado.ID == 0`), haciendo fallar `POST /api/caja/ticket/cliente` en la línea 154 con `400 datos_invalidos`.
  6. `backend/cmd/server/cobro_test.go:251`: consulta `SUM(monto_centavos - vuelto_centavos)` con `estado = 'CONFIRMADO'`, donde además del estado inválido `'CONFIRMADO'`, `pago.monto_centavos` ya es neto (`$1.130 + $2.000 = $3.130`) y restarle `vuelto_centavos` (`$3.000`) da `$130` en vez de `$3.130`.

## Corrección de pruebas Backend Go en verde (tanda 1c — `qa-pruebas`, 2026-12-05)

- `backend/internal/pos/servicio/cobro_test.go` (M): ajuste a `Estado == "APROBADO"` (`0007_clientes_cc_pagos.sql`), `EstadoLimiteSuperado` en borde `saldo == limite` (`EvaluarEstadoDeuda`), `PIN_RECHAZADO = 2` (formato + PIN incorrecto) y limpieza de `pin_hash = NULL` posterior a `AbrirTurno` para probar `ErrFaltaDueno`.
- `backend/internal/pos/adaptadores/http/cobro_test.go` (M): ajuste a `"APROBADO"` y limpieza de `pin_hash = NULL` posterior a `AbrirTurno` en `falta_dueno`.
- `backend/cmd/server/cobro_test.go` (M): decodificación de `{"cliente":{"id":...}}` en `POST /api/clientes`, suma `RN-22` neta sobre `monto_centavos` con `estado = 'APROBADO'` y `fijarPINPrevio` previo a `AbrirTurno` en `TestRun_ImpresionModosConfig`.
- Verificación final Go: `cd backend && go test -count=1 ./...` → todos los paquetes en verde (`exit 0`); `gofmt -l .`, `go vet ./...` y `go tool staticcheck ./...` sin errores ni avisos.

## Pruebas Frontend en rojo (tanda 2a: Vitest + Playwright — `qa-pruebas`, 2026-12-05)

### Archivos creados / modificados
- `frontend/src/lib/clientesApi.test.ts` (M): expectativa de `obtenerFeatures()` ampliada con `impresionModo` e `impresionDefault` + casos `siempre`/`nunca` y rechazo de valores inválidos (`RF-47`, `RNF-10`, `Sec. 10.5`).
- `frontend/src/lib/cobro.test.ts` (N): pruebas unitarias de `cobro.ts` contra `testdata/dinero/cobro.json` (billetes rápidos `F5`–`F8`/`J`/`Retroceso`, vuelto, `validarCobro`, mixtos en ambos órdenes, `superaLimiteFiado` y `resolverImpresion` `RF-47`, sin `float`).
- `frontend/src/lib/ticket.test.ts` (M): `cobrar(p)` (`POST /api/caja/ticket/cobrar`) y `cancelar(motivo?)` (`POST /api/caja/ticket/cancelar`), validación entera local, mapeo `400`/`403`/`409` y cero reintentos offline (`RNF-03`).
- `frontend/src/stores/ticket.svelte.test.ts` (M): `ticket.cobrar(...)` y `ticket.cancelar(...)` (`audio.ok()` / `audio.error()`, limpieza del ticket en curso, bloqueo `enviando`, preservación del ticket ante error).
- `frontend/src/teclado/caja.test.ts` (M): actualización de línea 496 (`Espacio` y `F11` salen de `no_disponible`) y suite `Espacio`, `F11`, `ModalCobro` (`selector` `1`/`5`/`2`–`4`, `efectivo`, `fiado`, `pin` aislado, `F5`–`F8`/`J`/`P` según `config/atajos.json` incluida reasignación) y `ModalCancelarTicket`.
- `frontend/src/teclado/mapa.test.ts` (M): habilitación de las 8 acciones de `T-PC1-16` en `ACCIONES_IMPLEMENTADAS` manteniendo `reimprimir_ultimo` (`P` Escaneo) en `'Próximamente'`.
- `frontend/e2e/caja-cobro.spec.ts` (N): flujos E2E completos (`CP-04`/`HU-04`/`RF-47`, `CP-31`/`HU-18`/`RF-67`/`RNF-01 < 300 ms`/`RNF-16`, `CP-29`/`HU-07`/`RN-22`/mixtos `1+5` y `5+1`, `CP-34`/`RN-21`, `CP-43` sin redondeo, `F11` `HU-17` con y sin ítems, ayuda `H` y medios `2`/`3`/`4` deshabilitados).
- `frontend/e2e/caja-modos.spec.ts` (M): completa la prueba E2E real de `CP-37` sobre `ModalCobro` (`selector`, `efectivo`, `fiado`, `pin` `type="password"`) con `AVISO_COBRO`, y `ModalCancelarTicket` (`F11`) con `AVISO_MODAL`.

### Evidencia de rojo (`cd frontend && pnpm test`)
| Suite / Archivo | Falla por | OK |
| :--- | :--- | :---: |
| `src/lib/cobro.test.ts` | `Error: Cannot find module './cobro'` | ✅ |
| `src/lib/clientesApi.test.ts` (2 fallos) | `obtenerFeatures()` aún devuelve solo `{ fiadoEnabled }` sin `impresionModo` / `impresionDefault` | ✅ |
| `src/lib/ticket.test.ts` (3 fallos) | `TypeError: c.cobrar is not a function` / `c.cancelar is not a function` | ✅ |
| `src/stores/ticket.svelte.test.ts` (3 fallos) | `s.cobrar` / `s.cancelar` aún no existen en el store `ticket` | ✅ |
| `src/teclado/caja.test.ts` (4 fallos) | `accionCaja` devuelve `'no_disponible'` / `'ninguna'` para `Espacio`, `F11` y subpasos de `ModalCobro` | ✅ |
| `src/teclado/mapa.test.ts` (1 fallo) | `ACCIONES_IMPLEMENTADAS` aún no incluye `cobrar`, `cancelar_ticket`, `billete_*`, `justo` y `confirmar_imprimir` (`'Próximamente'`) | ✅ |

Controles adicionales ejecutados:
- `cd frontend && pnpm exec eslint src/lib/clientesApi.test.ts src/lib/cobro.test.ts src/lib/ticket.test.ts src/stores/ticket.svelte.test.ts src/teclado/caja.test.ts src/teclado/mapa.test.ts e2e/caja-cobro.spec.ts e2e/caja-modos.spec.ts`: 0 errores, 0 avisos (`exit 0`).
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16 --estricto`: `Cubiertos: 12/12`.
- `python3 scripts/agentes/guardarrailes.py --base 376e3697b07d81bf966e821b59dd9b82974799c4 --estricto`: `45 archivos · 0 errores · 0 avisos`.

## Implementación Frontend Svelte 5 / TypeScript (tanda 2b — `dev-frontend`, 2026-12-05)

### Archivos creados / modificados
- `frontend/src/lib/clientesApi.ts` (M): tipos `ImpresionModo`, `ImpresionDefault`, ampliación de `FeaturesCaja` y validación estricta en `obtenerFeatures()`.
- `frontend/src/lib/cobro.ts` (N): lógica pura de cobro en centavos enteros (`DENOMINACIONES_BILLETES`, `aplicarBilleteRapido`, `calcularVueltoEfectivo`, `resolverImpresion`, `superaLimiteFiado`, `validarCobro`), sin `float` ni redondeo.
- `frontend/src/lib/ticket.ts` (M): tipos `PagoCobroTicket`, `PedidoCobrar`, `ResultadoCobroTicket` y métodos `cobrar` (`POST /api/caja/ticket/cobrar`) y `cancelar` (`POST /api/caja/ticket/cancelar`) con validación entera local.
- `frontend/src/stores/ticket.svelte.ts` (M): acciones `cobrar` y `cancelar` con `audio.ok()`/`audio.error()`, bloqueo `enviando` y limpieza del ticket al confirmar/cancelar.
- `frontend/src/teclado/acciones.ts` (M): habilitadas en `ACCIONES_IMPLEMENTADAS` las 8 acciones de `T-PC1-16` (`cobrar`, `cancelar_ticket`, `billete_1000`, `billete_2000`, `billete_10000`, `billete_20000`, `justo`, `confirmar_imprimir`).
- `frontend/src/teclado/caja.ts` (M): acciones `abrir_cobro`, `cancelar_ticket`, selector `1`/`5`/`2`–`4`, atajos `cobro` desde `config/atajos.json` y aislamiento completo en subpaso `pin` y `ModalCancelarTicket`.
- `frontend/src/components/ModalCobro.svelte` (N): modal de cobro con selector (`1` Efectivo, `5` Fiado, `2`/`3`/`4` deshabilitados), tramos mixtos `1+5` y `5+1`, billetes rápidos `F5`–`F8` acumulables, `J` justo, `Retroceso` limpia `#cobro-recibido`, vuelto inmediato, `Enter`/`P` según `impresionModo`/`impresionDefault`, subpaso `pin` `type="password"` y blindaje `esDeRafaga` (`CP-37`).
- `frontend/src/components/ModalCancelarTicket.svelte` (N): modal `F11` con motivo obligatorio `1..500` caracteres y blindaje `esDeRafaga`.
- `frontend/src/views/CajaPC.svelte` (M): integración de `ModalCobro`, `ModalCancelarTicket`, `impresionModo`/`impresionDefault`, `tipoModal` (`'cobro'`/`'ignorar'`), guardia ADR 0013 en `alLeer`, espera `colaLecturas` al abrir cobro/cancelar, banner `aviso-ultima-venta` y teclas `Espacio`/`F11`.

### Controles ejecutados tras la última edición
- `make lint`: OK (`go vet`, `staticcheck`, `CGO_ENABLED=0 go build`, `gofmt`, `eslint`, `svelte-check`: 0 errores, 0 avisos).
- `cd backend && go test ./...` y `bash scripts/interfaz/medir-ram_test.sh`: OK (todos en verde).
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16 --estricto`: `Cubiertos: 12/12`.
- `python3 scripts/agentes/guardarrailes.py --base 376e3697b07d81bf966e821b59dd9b82974799c4 --estricto`: `54 archivos · 0 errores · 0 avisos`.
- `cd frontend && pnpm vitest run`: `29 passed | 1 failed (30)` (`1052 passed | 1 failed (1053)`). Pasan todas las pruebas nuevas (`cobro.test.ts` 43/43, `clientesApi.test.ts` 5/5, `ticket.test.ts` 11/11, `ticket.svelte.test.ts` 17/17, `mapa.test.ts` 73/73 y todos los casos `T-PC1-16` de `caja.test.ts`). Falla únicamente la prueba heredada `frontend/src/teclado/caja.test.ts:403-427` (`teclado caja: acciones implementadas en T-PC1-15`), que aún compara `ACCIONES_IMPLEMENTADAS` contra la lista fija de 17 acciones previa a `T-PC1-16`.
- `cd frontend && pnpm exec playwright test --grep-invert "cobro:|CP-37 lector ignorado en ModalCobro real"`: `74 passed` (sin regresiones).
- `cd frontend && pnpm exec playwright test e2e/caja-cobro.spec.ts` y `e2e/caja-modos.spec.ts` (`CP-37`): detectados 2 desajustes en las pruebas E2E escritas en tanda 2a (informados al orquestador sin editar archivos de prueba):
  1. **Velocidad entre teclas humanas de 1 carácter (< 50 ms):** en `frontend/e2e/caja-modos.spec.ts:743-747` (`press(' ')` → `press('5')`) y `frontend/e2e/caja-cobro.spec.ts:215-218, 242-245, 269-271, 285-286, 350-351, 380-381, 403-404, 454-456, 490-491, 512-515` (`press(' ')` → `press('1')`/`press('5')`, `press('1')` → `press('j')`), Playwright dispara las teclas consecutivas en ~8–37 ms (< `lector_umbral_ms = 50 ms`), por lo que `DetectorLector` las clasifica legítimamente como `rafaga` y `accionCaja` las ignora (`caja.test.ts:1014, 1038`). Faltó `await pausaHumana(page)` entre teclas humanas de 1 carácter (como ya usa `caja-modos.spec.ts:447` y `e2e/ayudas.ts:24`).
  2. **Espera tras escaneo antes de `Delete` (`frontend/e2e/caja-cobro.spec.ts:559-560`):** `await escanearConLector(page, EAN_COCA)` seguido sin espera de `await page.keyboard.press('Delete')` dispara `Delete` mientras el `POST /api/caja/ticket/escanear` está en vuelo y el ticket aún tiene 0 ítems (`await expect(page.getByTestId('ticket-item')).toHaveCount(1)` faltante).

## Cierre de F3 en verde (`qa-pruebas`, 2026-12-06)

### Ajustes aplicados en pruebas
- `frontend/src/teclado/caja.test.ts` (M): actualización de `teclado caja: acciones implementadas en T-PC1-16` con las 27 acciones de `ACCIONES_IMPLEMENTADAS` (incluye las 8 de `T-PC1-16`).
- `frontend/e2e/caja-modos.spec.ts` (M): `pausaHumana(page)` intercalada entre pulsaciones humanas de 1 carácter en `ModalCobro` (`CP-37`).
- `frontend/e2e/caja-cobro.spec.ts` (M): `pausaHumana(page)` entre teclas humanas de 1 carácter, espera explícita de `resumen-turno` / `Conectado` / foco en `Código` tras `page.reload()` y tras cada escaneo antes de `Espacio` / `W` / `Delete`, y aserción de mensaje `PIN incorrecto.` (`ErrPINIncorrecto`).

### Verificación completa de F3 (post última edición)
- `make test`:
  - `cd backend && go test ./...`: todos los paquetes en verde (`exit 0`).
  - `cd frontend && pnpm test`: `Test Files 30 passed (30)`, `Tests 1053 passed (1053)`.
  - `bash scripts/interfaz/medir-ram_test.sh`: todo ok.
- `make lint`: `go vet ./...`, `go vet -tags e2e ./cmd/server`, `go tool staticcheck ./...`, `go tool staticcheck -tags e2e ./cmd/server`, `CGO_ENABLED=0 go build ./...`, `eslint .` y `svelte-check --fail-on-warnings` (`0 errors and 0 warnings`).
- `make test-e2e`: `go test -tags e2e -run E2ESemilla ./cmd/server` ok + Playwright `81 passed (3.0m)` (todas las E2E previas + 6 nuevas en `e2e/caja-cobro.spec.ts` + `CP-37` real en `e2e/caja-modos.spec.ts`).
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16 --estricto`: `Cubiertos: 12/12`.
- `python3 scripts/agentes/guardarrailes.py --base 376e3697b07d81bf966e821b59dd9b82974799c4 --estricto`: `54 archivos · 0 errores · 0 avisos`.

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| Corrección de compilación en `backend/internal/pos/servicio/cobro_test.go:286` y `backend/internal/pos/adaptadores/http/cobro_test.go:231` (`dinero.Centavos(precio / 2)`) | `precio / 2` tenía tipo `int64` y `CostoCentavos` exige `dinero.Centavos` (typo de compilación en pruebas de tanda 1) | No | Pendiente |
