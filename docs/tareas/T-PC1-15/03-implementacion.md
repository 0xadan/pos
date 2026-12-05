# Implementación — T-PC1-15 Clientes y cuenta corriente

## Pruebas en rojo (antes de implementar — `qa-pruebas`, 2026-12-05)

### Archivos creados/modificados
- `backend/migrations/esquema_test.go` (M): suma `"cliente"`, `"movimiento_cc"` y `"pago"` en `TestEsquema_TablasStrict` (`7.2`, `RNF-14`, `RF-21`, `RF-71`).
- `backend/migrations/clientes_cc_pagos_test.go` (N): `TestClientes0007_MigracionesAnterioresIntactas`, `TestClientes0007_ColumnasIndicesYCheck`, `TestClientes0007_SoloAgregadoReemplazoYBajaConSaldo`, `TestClientes0007_IntegridadVentaClienteID` (`7.2`, `RF-21`, `RF-71`, `RNF-12`, `RNF-14`, `RNF-15`).
- `backend/internal/contabilidad/dominio/clientes_test.go` (N): `TestValidarCliente_Tabla`, `TestNormalizarBusquedaClientes_Tabla`, `TestEvaluarEstadoDeudaYLimite_Tabla`, `TestValidarCobroCC_Tabla`, `TestCalcularDiasDeudaBA_Tabla` (`RF-21`, `RF-71`, `CP-29`, `@PC-1 HU-07`, `RNF-12`, `RNF-15`).
- `backend/internal/contabilidad/adaptadores/sqlite/clientes_test.go` (N): `TestSQLiteClientes_CRUDUnicidadYBusqueda`, `TestSQLiteClientes_MovimientosDeudoresYEfectivoEsperadoRN22` (`RF-21`, `RF-71`, `RN-22`, `CP-29`, `RNF-12`, `RNF-14`, `RNF-15`).
- `backend/internal/contabilidad/servicio/clientes_test.go` (N): `TestServicioClientes_ABMSaldoInicialYBaja`, `TestServicioClientes_CobroCC_EfectivoRN22YRechazos` (`RF-05`, `RF-20`, `RF-21`, `RF-46`, `RF-71`, `RN-21`, `RN-22`, `CP-29`, `@PC-1 HU-07`, `RNF-03`, `RNF-10`, `RNF-12`, `RNF-14`, `RNF-15`).
- `backend/internal/contabilidad/adaptadores/http/clientes_test.go` (N): `TestHTTP_Clientes_SeguridadYSinTurno`, `TestHTTP_Clientes_ContratoABMDeudoresYMovimientos`, `TestHTTP_Clientes_CobroCC_EfectivoEsperadoYFlags` (`RF-20`, `RF-21`, `RF-44`, `RF-71`, `RN-22`, `CP-29`, `@PC-1 HU-07`, `10.5`, `RNF-04`, `RNF-09`, `RNF-10`, `RNF-12`, `RNF-15`).
- `backend/internal/pos/servicio/clientes_test.go` (N): `TestPOS_AsignarCliente_TicketVacioConItemsYQuitar`, `TestPOS_AsignarCliente_EsperaEstadosYAdaptadorReal` (`RF-02`, `RF-20`, `RF-21`, `RF-71`, `RNF-07`, `RNF-08`, `RNF-10`, `RNF-14`, `7.4`).
- `backend/internal/pos/adaptadores/http/clientes_test.go` (N): `TestHTTP_TicketCliente_SeguridadYContrato` (`RF-21`, `RF-71`, `RNF-04`, `RNF-09`, `RNF-10`, `RNF-12`, `RNF-15`).
- `backend/cmd/server/clientes_test.go` (N): `TestRun_ClientesCC_HU07_RN22_Y_Reinicio`, `TestRun_FiadoDeshabilitadoPorConfig` (`RF-05`, `RF-21`, `RF-44`, `RF-71`, `RN-21`, `RN-22`, `CP-29`, `@PC-1 HU-07`, `10.5`, `RNF-03`, `RNF-04`, `RNF-12`, `RNF-14`, `RNF-15`).
- `frontend/src/lib/whatsapp.test.ts` (N): `normalizarTelefonoAR`, `urlWhatsAppSaldo`, `urlWhatsAppPago` (`RF-44`, `RF-71`, `1.5 [S9]`, `RNF-12`).
- `frontend/src/lib/clientesApi.test.ts` (N): `crearClienteClientesApi` y `crearClienteTicket.asignarCliente` (`RF-05`, `RF-21`, `RF-71`, `RN-22`, `RNF-03`, `RNF-09`, `RNF-12`).
- `frontend/src/teclado/caja.test.ts` (M): actualización de `ACCIONES_IMPLEMENTADAS` (`asignar_cliente`, `cobro_cuenta_corriente`) y bajas en `no_disponible`, más suite `W`, `Alt+W`, `fiadoHabilitado`, `clienteAbierto`, `cobroCCAbierto` y ayuda `H` (`RF-21`, `RF-27`, `RN-15`, `CP-46`, `RNF-16`, `10.5`).
- `frontend/e2e/caja-clientes.spec.ts` (N): `@PC-1 HU-07` parcial + `Acepta` 1 + `CP-29` + `RN-22`, `RF-71` aviso rojo/F3/Q/quitar con `W`, `Acepta` 2 `#/clientes` (ABM, movimientos BA, deudores y `wa.me`), `RN-15`/`CP-37`/`CP-46`/`RNF-03` (`W`/`Alt+W` y ADR 0013).

### Evidencia de rojo inicial
| Suite / Prueba | Falla por | OK |
| :--- | :--- | :---: |
| Go `migrations` (`esquema_test.go`, `clientes_cc_pagos_test.go`) | Falta `0007_clientes_cc_pagos.sql` y las tablas `cliente`, `movimiento_cc` y `pago` (`TestEsquema_TablasStrict` y las 4 pruebas `TestClientes0007_*`) | ✅ |
| Go `contabilidad/dominio` (`cd backend && go test ./...`) | `[build failed]` — faltan `DatosCliente`, `PedidoCobroCC`, `ResultadoValidacionCobroCC`, `EstadoDeuda`, `ValidarCliente`, `NormalizarBusquedaCliente`, `EvaluarEstadoDeuda`, `SuperaLimite`, `ValidarCobroCC`, `CalcularDiasDeudaBA` y errores de dominio | ✅ |
| Go `contabilidad/adaptadores/sqlite` | `[build failed]` — faltan métodos de clientes/CC/pagos/RN-22 en `sqlite.Repositorio` y tipos en `dominio` | ✅ |
| Go `contabilidad/servicio` | `[build failed]` — faltan `NuevoConFlags`, `CrearCliente`, `DarDeBajaCliente`, `ReactivarCliente`, `CobrarCuentaCorriente`, `EfectivoEsperadoTurnoAbierto`, `ResumenClienteEn`, etc. | ✅ |
| Go `contabilidad/adaptadores/http` | `[build failed]` — falta `servicio.NuevoConFlags` y las rutas `/api/clientes*` / `/api/caja/turno/efectivo-esperado` | ✅ |
| Go `pos/servicio` | `[build failed]` — faltan `posfalso.Clientes`, `NuevoConClientes`, `dominio.ClienteVenta`, `Venta.Cliente`, `AsignarCliente`, `ActualizarClienteVenta` | ✅ |
| Go `pos/adaptadores/http` | `[build failed]` — faltan `contservicio.NuevoConFlags`, `posservicio.NuevoConClientes` y `POST /api/caja/ticket/cliente` | ✅ |
| Go `cmd/server` (`TestRun_ClientesCC*`, `TestRun_FiadoDeshabilitadoPorConfig`) | `GET /api/caja/features = 404 page not found` (esperaba `200`) | ✅ |
| Vitest `src/lib/whatsapp.test.ts` (`cd frontend && pnpm test`) | `Error: Cannot find module './whatsapp'` | ✅ |
| Vitest `src/lib/clientesApi.test.ts` | `Error: Cannot find module './clientesApi'` | ✅ |
| Vitest `src/teclado/caja.test.ts` | 4 fallan: faltan `asignar_cliente`/`cobro_cuenta_corriente` en `ACCIONES_IMPLEMENTADAS`, `'no_disponible'` para `W`, `'ninguna'` en `clienteAbierto` para `ArrowUp` y mapa reasignado | ✅ |

Controles adicionales ejecutados:
- `cd backend && go test -count=1 ./internal`: `ok pos/backend/internal 0.029s` (fronteras RNF-07/RNF-08 limpias).
- `cd backend && gofmt -l .`: limpio (0 archivos con diferencias).
- `cd frontend && pnpm test`: `Test Files 3 failed | 26 passed (29)`, `Tests 4 failed | 983 passed (987)` (más las 2 suites que no cargan por módulo faltante).
- `cd frontend && pnpm exec eslint src/lib/whatsapp.test.ts src/lib/clientesApi.test.ts src/teclado/caja.test.ts e2e/caja-clientes.spec.ts`: 0 errores, 0 avisos (`exit 0`).
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-15 --estricto`: `Cubiertos: 3/3` (`RF-21`, `RF-44`, `RF-71`).
- `python3 scripts/agentes/guardarrailes.py --base b6f8fdf44129529ed3af1e7837a361575a8eea55 --estricto`: `0 errores · 0 avisos`.

## Implementación backend (`dev-backend`, 2026-12-05)

### Archivos creados/modificados
- `backend/migrations/0007_clientes_cc_pagos.sql` (N): tablas `STRICT` `cliente`, `movimiento_cc` y `pago`, índices únicos/parciales, triggers de solo agregado, inmutabilidad, baja lógica impedida si saldo ≠ 0 y control referencial de `venta.cliente_id` sin tocar `0006_ventas.sql`.
- `backend/internal/shared/flags/http.go` (N): `flags.Rutas` exponiendo `GET /api/caja/features` (`fiado_enabled`).
- `backend/internal/contabilidad/dominio/errores.go` (M): `CodigoNoExiste`, `DatosInvalidos` y errores de clientes/CC/límite/feature flag (`ErrClienteNoExiste`, `ErrDocRepetido`, `ErrClienteInactivo`, `ErrClienteYaActivo`, `ErrClienteConSaldo`, `ErrSinDeuda`, `ErrAbonoSuperaDeuda`, `ErrFiadoDeshabilitado`).
- `backend/internal/contabilidad/dominio/clientes.go` (N): entidades `Cliente`, `MovimientoCC`, `Pago`, `Deudor`, `EfectivoEsperadoTurno`, `PedidoCobroCC`, `ResultadoValidacionCobroCC`, `ResultadoCobroCC`, `ValidarCliente`, `NormalizarBusquedaCliente`, `EvaluarEstadoDeuda`, `SuperaLimite`, `ValidarCobroCC`, `CalcularDiasDeudaBA` (`America/Argentina/Buenos_Aires` con `time/tzdata`).
- `backend/internal/contabilidad/adaptadores/sqlite/clientes.go` (N): persistencia SQLite de `cliente`, `movimiento_cc`, `pago`, listado/búsqueda normalizada, deudores y `EfectivoEsperadoTurno` (`RN-22`).
- `backend/internal/contabilidad/servicio/servicio.go` (M): puerto `Repositorio` ampliado y `NuevoConFlags(..., fiadoEnabled bool)` manteniendo `Nuevo` compatible (`fiadoEnabled = true`).
- `backend/internal/contabilidad/servicio/clientes.go` (N): casos de uso ABM de clientes (`SALDO_INICIAL` en la misma transacción sin turno), movimientos, deudores (`min_dias`), `CobrarCuentaCorriente` (`EFECTIVO` en turno abierto), `EfectivoEsperadoTurnoAbierto` (`RN-22`) y `ResumenClienteEn`.
- `backend/internal/contabilidad/adaptadores/http/rutas.go`, `turno.go`, `clientes.go` (M/M/N): rutas `/api/clientes*` y `/api/caja/turno/efectivo-esperado` (sin alterar `GET /api/caja/turno`) y mapeo `400`/`404`/`409`.
- `backend/internal/pos/dominio/errores.go` y `ticket.go` (M/M): errores `ErrFiadoDeshabilitado`, `ErrClienteInactivo`, `ErrClienteNoExiste`, `ClienteVenta`, campo `Venta.Cliente` y `Venta.AsignarCliente`.
- `backend/internal/pos/servicio/servicio.go`, `ticket.go` y `espera.go` (M/M/M): puerto `Clientes`, `NuevoConClientes` (manteniendo `Nuevo` compatible), `AsignarCliente` (también sobre ticket `EnCurso` vacío y `nil` para quitar) e hidratación de `Cliente` en ticket en curso, escaneo, pesable, producto rápido, `Supr` y espera (`F3`/`Q`).
- `backend/internal/pos/adaptadores/contabilidad/adaptador.go` (M): implementación de `pos/servicio.Clientes` delegando en `contabilidad/servicio.Servicio.ResumenClienteEn` con traducción de errores.
- `backend/internal/pos/adaptadores/falso/adaptadores.go` (M): doble `falso.Clientes` programable (`FijarCliente`, `FallarCon`).
- `backend/internal/pos/adaptadores/sqlite/repositorio.go` (M): `ActualizarClienteVenta` con guardia `WHERE id = ? AND estado = 'EnCurso'`.
- `backend/internal/pos/adaptadores/http/rutas.go` y `ticket.go` (M/M): `POST /api/caja/ticket/cliente` (con distinción explícita entre clave ausente y `null`) y campo `"cliente"` en `ventaSalida`.
- `backend/cmd/server/main.go` (M): cableado de `contabilidad.NuevoConFlags`, `pos.NuevoConClientes` y `flags.Rutas`.

### Evidencia en verde (backend)
- `cd backend && go test -count=1 ./...`: **exit 0**, todos los paquetes Go en verde (`migrations`, `internal` RNF-07/RNF-08, `contabilidad/{dominio,adaptadores/sqlite,servicio,adaptadores/http}`, `pos/{dominio,servicio,adaptadores/http}`, `shared/*`, `catalogo/*`, `compras_ia/*`, `cmd/server`).
- `cd backend && go vet ./...`: **exit 0**, 0 hallazgos.
- `cd backend && go tool staticcheck ./...`: **exit 0**, 0 hallazgos.
- `cd backend && gofmt -l .`: **exit 0**, 0 archivos sin formatear.
- `python3 scripts/agentes/guardarrailes.py --base b6f8fdf44129529ed3af1e7837a361575a8eea55 --estricto`: `44 archivos · 0 errores · 0 avisos`.
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-15 --estricto`: `Cubiertos: 3/3`.

## Implementación frontend (`dev-frontend`, 2026-12-05)

### Archivos creados/modificados
- `frontend/src/stores/ruta.svelte.ts` (M): agrega ruta `'clientes'` (`#/clientes`).
- `frontend/src/App.svelte` (M): renderiza `<Clientes />` cuando `ruta.actual === 'clientes'` con sesión emparejada.
- `frontend/src/lib/whatsapp.ts` (N): `normalizarTelefonoAR` (prefijo `549`, limpieza de `0`/`15`), `urlWhatsApp`, `urlWhatsAppSaldo` y `urlWhatsAppPago` validando enteros en centavos (`RF-44`, `RF-71`, `1.5 [S9]`, `RNF-12`).
- `frontend/src/lib/clientesApi.ts` (N): cliente HTTP `crearClienteClientesApi` para `/api/clientes*`, `/api/caja/features` y `/api/caja/turno/efectivo-esperado` con validación entera local y sin reintentos `POST` (`RF-05`, `RF-21`, `RF-71`, `RN-22`, `RNF-03`, `RNF-09`, `RNF-12`).
- `frontend/src/lib/ticket.ts` (M): suma `ClienteVentaEnTicket`, `clienteId`/`cliente` en `VentaTicket` y `asignarCliente(clienteId)` (`POST /api/caja/ticket/cliente`) en `crearClienteTicket`.
- `frontend/src/stores/ticket.svelte.ts` (M): acciones `asignarCliente(clienteId)` y `refrescarSiCliente(clienteId)` tras cobro CC.
- `frontend/src/teclado/acciones.ts` (M): habilita `'asignar_cliente'` y `'cobro_cuenta_corriente'` en `ACCIONES_IMPLEMENTADAS`.
- `frontend/src/teclado/caja.ts` (M): agrega `'abrir_asignar_cliente'`, `'abrir_cobro_cc'`, `'cliente_anterior'`, `'cliente_siguiente'`, soporte de `fiadoHabilitado`, `clienteAbierto` y `cobroCCAbierto` (`RF-27`, `RN-15`, `10.5`).
- `frontend/src/components/ModalAsignarCliente.svelte` (N): modal `W` en modo `MODAL` (`ignorar`), búsqueda en vivo, navegación `↑`/`↓`/`Enter`, quitar cliente y enlace a `#/clientes`.
- `frontend/src/components/ModalCobroCC.svelte` (N): modal `Alt+W` en modo `MODAL` (`ignorar`), selector de deudor, monto `<= saldo`, efectivo recibido opcional con vuelto en vivo y enlace `wa.me` tras confirmar.
- `frontend/src/components/ModalEspera.svelte` (M): muestra el nombre del cliente asignado en `espera-fila` y en la vista previa cuando existe (`F3`/`Q` conserva cliente).
- `frontend/src/views/Clientes.svelte` (N): pantalla `#/clientes` con pestañas `Clientes` (ABM con saldo inicial solo al crear y baja bloqueada con saldo ≠ 0), `Lista de deudores` (orden por deuda, filtro `≥ 7 días`, `wa.me` / `"Sin teléfono"`) y `Movimientos` (hora BA + cobro en efectivo con turno abierto).
- `frontend/src/views/CajaPC.svelte` (M): enlace `"Clientes"` (`#/clientes`) en barra superior, banner de cliente asignado con aviso amarillo/rojo no bloqueante aun con 0 ítems, lectura de `fiado_enabled`, atajos `W`/`Alt+W` y guardia ADR 0013 en `alLeer` para ráfagas iniciadas con `W` o `Alt+W` (sin mostrar efectivo esperado en cabecera).

### Evidencia en verde (frontend + conjunto)
- `make test`: **exit 0** — Go (`go test ./...` todos los paquetes ok), Vitest (**29 archivos · 996 pruebas en verde**), `medir-ram_test.sh` ok.
- `make lint`: **exit 0** — `go vet`, `staticcheck`, `CGO_ENABLED=0 go build ./...`, `gofmt`, `eslint .` (0 errores) y `svelte-check --fail-on-warnings` (0 errors, 0 warnings).
- `make test-e2e`: **exit 0** — `E2ESemilla` ok + Playwright (**74/74 pruebas en verde**, incluyendo las 4 de `e2e/caja-clientes.spec.ts`).

## Correcciones de revisión (F4 Ronda 1 — `dev-backend`, 2026-12-05)
- `backend/migrations/0007_clientes_cc_pagos.sql` (M):
  - En `pago_inmutable`, se agregó la comprobación de unicidad `OR (NEW.id_externo IS NOT NULL AND NEW.id_externo IS NOT OLD.id_externo AND EXISTS (SELECT 1 FROM pago WHERE id_externo = NEW.id_externo AND id <> OLD.id))` para bloquear `UPDATE OR REPLACE pago` con `id_externo` colisionante sin borrar filas cuando `PRAGMA recursive_triggers = 0`.
  - Se agregó el trigger `cliente_doc_unico_update` (`BEFORE UPDATE OF doc_nro, activo ON cliente`) que aborta con `'cliente: doc_nro repetido'` ante colisiones entre activos (también cubierto por `esDocRepetido` en `backend/internal/contabilidad/adaptadores/sqlite/clientes.go`).
- `backend/migrations/clientes_cc_pagos_test.go` (M):
  - En `TestClientes0007_SoloAgregadoReemplazoYBajaConSaldo` (conexión con `PRAGMA recursive_triggers = 0`), se agregaron los casos `UPDATE OR REPLACE pago` (colisión `id_externo`), `UPDATE OR REPLACE cliente` (cambio a `doc_nro` activo y reactivación con `doc_nro` repetido), `REPLACE` sin `id` en `pago` (`id_externo` y `(cuenta_cobro_id, lote, cupon)`), `INSERT OR IGNORE` y `UPSERT` (`ON CONFLICT DO UPDATE`) en `cliente`, `movimiento_cc` y `pago` (29 subcasos bloqueados en total), verificando conteo e integridad de todas las filas originales.
- Evidencia tras el ajuste: `cd backend && go test -count=1 ./...` (**37/37 paquetes en verde**), `go vet ./...` (**exit 0**), `go tool staticcheck ./...` (**exit 0**) y `gofmt -l .` (**0 archivos con diferencias**).

## Correcciones de revisión (F4 Ronda 1 — `dev-frontend`, 2026-12-05)
- `frontend/src/views/CajaPC.svelte` (M): se agregó el derivado `accionesHabilitadas` que excluye `'asignar_cliente'` y `'cobro_cuenta_corriente'` de `ACCIONES_IMPLEMENTADAS` cuando `!fiadoHabilitado` antes de pasarlo a `filasAyuda(...)`, manteniendo la ayuda `H` consistente con `accionCaja`.
- `frontend/src/components/ModalCobroCC.svelte` (M): se agregó `if (cargando) return` al inicio de `confirmar()` para evitar que `Enter` durante la carga dispare `audio.error()` y muestre `"Elegí un cliente con deuda."`.
- Evidencia tras los ajustes: `cd frontend && pnpm test` (**29 archivos · 996/996 pruebas**), `pnpm run lint` (**exit 0**), `pnpm run check` (**0 errors, 0 warnings**).

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | Pruebas primero (migraciones, Go dominio/sqlite/servicio/http/proceso, Vitest y Playwright E2E) (`qa-pruebas`) | Rojo verificado en Go (8 paquetes en rojo esperados: `migrations`, `contabilidad/{dominio,sqlite,servicio,http}`, `pos/{servicio,http}`, `cmd/server`) y Vitest (`3 failed | 26 passed`, 4 casos + 2 módulos faltantes); fronteras `internal` ok; trazabilidad `3/3`; guardarraíles `0/0` |
| 2 | Implementación backend F3 (`dev-backend`) | Todos los paquetes Go (`go test -count=1 ./...`), `go vet ./...`, `go tool staticcheck ./...` y `gofmt -l .` en verde; `guardarrailes.py --estricto` `0/0`; `trazabilidad.py --estricto` `3/3` |
| 3 | Implementación frontend F3 (`dev-frontend`) | `make test` (`996/996` Vitest + Go), `make lint` (`eslint` + `svelte-check` 0 errores/avisos) y `make test-e2e` (`74/74` Playwright) en verde |
| 4 | Corrección hallazgos `revisor-datos` F4 Ronda 1 (`dev-backend`) | `0007_clientes_cc_pagos.sql` (`pago_inmutable`, `cliente_doc_unico_update`) y `clientes_cc_pagos_test.go` (29 casos bloqueados + filas intactas); `go test -count=1 ./...` (37/37 pkgs), `go vet`, `staticcheck` y `gofmt` en verde |
| 5 | Corrección hallazgos `revisor-caja` F4 Ronda 1 (`dev-frontend`) | `CajaPC.svelte` (ayuda `H` con `!fiadoHabilitado`) y `ModalCobroCC.svelte` (`if (cargando) return` en `confirmar()`); `pnpm test` (`996/996`), `pnpm run lint` y `pnpm run check` en verde |

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :---: | :---: |
| 4 correcciones puntuales de typos en tests Go de `qa-pruebas` (`contabilidad/dominio/clientes_test.go:283` cast `int64(...)`, import sin uso en `contabilidad/servicio/clientes_test.go:50` y `pos/servicio/clientes_test.go:48-49`, y `":\s*-?\d+\.\d+` en `conDecimalesHTTP` de `contabilidad/adaptadores/http/clientes_test.go:31` para no matchear `:00.000` de fechas UTC) | Permitir compilación Go y evitar falso positivo con la parte horaria `:SS.000` de fechas RFC3339 UTC (igual que `pos/adaptadores/http/busqueda_test.go:82`), sin relajar ni alterar aserciones funcionales | No | Reportado |
| Se agregó visualización del nombre del cliente (`t.cliente.nombre`) en `frontend/src/components/ModalEspera.svelte` (no listado aparte en tabla de `02-plan.md`) | Exigido por `frontend/e2e/caja-clientes.spec.ts:299` (`F3`/`Q` conserva cliente visible en `espera-fila`) | Sí (muestra el cliente en lista de espera) | Implícito en E2E |
| En `frontend/src/lib/ticket.ts`, `clienteId`/`cliente` son opcionales en `VentaTicket` (poblados cuando existen en JSON) y `asignarCliente` es opcional en `ClienteTicket` (obligatorio en `ClienteTicketCompleto` de `crearClienteTicket`) | Preservar compatibilidad estricta con `toEqual(VENTA_ESP)` y `satisfies ClienteTicket` en pruebas unitarias previas (`ticket.test.ts`, `ticket.svelte.test.ts`, `espera.svelte.test.ts`) sin modificar pruebas existentes | No | Reportado |
