# Verificación — T-PC1-15 Clientes y cuenta corriente

Commit base: `b6f8fdf44129529ed3af1e7837a361575a8eea55` · Verificado sobre: working tree (`main`) · Fecha: 2026-12-05

## Estado de git al verificar
- Commit base: `b6f8fdf44129529ed3af1e7837a361575a8eea55` (`T-PC1-14: tickets en espera con F3 y Q`).
- Working tree:
  - 25 archivos modificados (`backend/cmd/server/main.go`, `backend/internal/contabilidad/adaptadores/http/{rutas.go,turno.go}`, `backend/internal/contabilidad/dominio/errores.go`, `backend/internal/contabilidad/servicio/servicio.go`, `backend/internal/pos/adaptadores/contabilidad/adaptador.go`, `backend/internal/pos/adaptadores/falso/adaptadores.go`, `backend/internal/pos/adaptadores/http/{rutas.go,ticket.go}`, `backend/internal/pos/adaptadores/sqlite/repositorio.go`, `backend/internal/pos/dominio/{errores.go,ticket.go}`, `backend/internal/pos/servicio/{espera.go,servicio.go,ticket.go}`, `backend/migrations/esquema_test.go`, `frontend/src/App.svelte`, `frontend/src/components/ModalEspera.svelte`, `frontend/src/lib/ticket.ts`, `frontend/src/stores/{ruta.svelte.ts,ticket.svelte.ts}`, `frontend/src/teclado/{acciones.ts,caja.ts,caja.test.ts}`, `frontend/src/views/CajaPC.svelte`).
  - 25 archivos nuevos de la tarea (`backend/migrations/0007_clientes_cc_pagos.sql`, `backend/migrations/clientes_cc_pagos_test.go`, `backend/internal/shared/flags/http.go`, `backend/internal/contabilidad/dominio/{clientes.go,clientes_test.go}`, `backend/internal/contabilidad/adaptadores/sqlite/{clientes.go,clientes_test.go}`, `backend/internal/contabilidad/servicio/{clientes.go,clientes_test.go}`, `backend/internal/contabilidad/adaptadores/http/{clientes.go,clientes_test.go}`, `backend/internal/pos/servicio/clientes_test.go`, `backend/internal/pos/adaptadores/http/clientes_test.go`, `backend/cmd/server/clientes_test.go`, `frontend/src/lib/{whatsapp.ts,whatsapp.test.ts,clientesApi.ts,clientesApi.test.ts}`, `frontend/src/components/{ModalAsignarCliente.svelte,ModalCobroCC.svelte}`, `frontend/src/views/Clientes.svelte`, `frontend/e2e/caja-clientes.spec.ts`) y registro `docs/tareas/T-PC1-15/` (`ESTADO.md`, `01-analisis.md`, `02-plan.md`, `03-implementacion.md`, `04-revision.md`).
  - Sin cambios en `docs/analisis-funcional.md`, `config/atajos.json` ni `docs/PLAN_IMPLEMENTACION.md`.
  - Archivos sin seguimiento preexistentes sin tocar: `backend/server`, `docs/propuestas/plan-respaldo-ia-agy.md`, `testdata/starpos/VENTAS_*.csv`.

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go `go test ./...`: 37 paquetes con pruebas `ok` (de 52 paquetes; 15 `[no test files]`), 0 fallas · Vitest v5.1.2: 29 archivos, 996 pruebas `passed` (0 fallas) · `scripts/interfaz/medir-ram_test.sh`: 9/9 `ok` (`medir-ram: todo ok`) |
| `make lint` | ✅ `go vet ./...`, `go vet -tags e2e ./cmd/server`, `go tool staticcheck ./...`, `go tool staticcheck -tags e2e ./cmd/server`, `CGO_ENABLED=0 go build ./...`, `eslint .` (0 errores/avisos) y `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings` (`0 errors and 0 warnings`) |
| `make test-e2e` | ✅ `go test -tags e2e -run E2ESemilla ./cmd/server` `ok` · Playwright: `74 passed (2.9m)` (0 fallas; incluye los 4 escenarios de `frontend/e2e/caja-clientes.spec.ts`) |
| `python3 scripts/agentes/guardarrailes.py --base b6f8fdf44129529ed3af1e7837a361575a8eea55 --estricto` | ✅ `guardarraíles: 58 archivos · 0 errores · 0 avisos` |
| `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-15 --estricto` | ✅ `Cubiertos: 3/3` (`RF-21` en 12 archivos, `RF-44` en 4 archivos, `RF-71` en 12 archivos) |

## Definición de terminado
### Requisitos
- [x] Cumple la descripción de la tarea y su criterio *Acepta*. — Evidencia: migración `backend/migrations/0007_clientes_cc_pagos.sql`, módulo `contabilidad` (`backend/internal/contabilidad/{dominio,adaptadores/sqlite,servicio,adaptadores/http}/clientes.go`), módulo `pos` (`AsignarCliente` y `POST /api/caja/ticket/cliente`), `backend/internal/shared/flags/http.go`, `frontend/src/views/Clientes.svelte`, `frontend/src/components/{ModalAsignarCliente.svelte,ModalCobroCC.svelte}` y `frontend/src/views/CajaPC.svelte`; *Acepta* 1 y 2 probados en `TestRun_ClientesCC_HU07_RN22_Y_Reinicio` (`backend/cmd/server/clientes_test.go`) y `frontend/e2e/caja-clientes.spec.ts`.
- [x] Escenarios Gherkin de la etapa en curso cumplidos (y solo esos). — Evidencia: tramo PC-1/T-PC1-15 de `@PC-1` `HU-07` ("Venta a cuenta y cobro parcial": asignación `W` con aviso de deuda, `Alt+W` `$10.000` en efectivo que baja saldo y suma `$10.000` al efectivo esperado del turno, enlace `wa.me`) y `@PC-1` `RN-15` en modales `W` y `Alt+W` probados en `backend/cmd/server/clientes_test.go` y `frontend/e2e/caja-clientes.spec.ts`. Escenarios posteriores (`5` Fiado y PIN `CP-34` de `T-PC1-16`, `CP-47` de `T-PC3-04`, pagos digitales `PC-2`) permanecen fuera de alcance.
- [x] Cada RF/CP de la tarea tiene al menos una prueba que cita su ID (`trazabilidad.py --tarea`). — Evidencia: `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-15 --estricto` → `Cubiertos: 3/3` (`RF-21`, `RF-44`, `RF-71`); además las pruebas citan `CP-29`, `CP-37`, `CP-46`, `RN-15`, `RN-22` y `HU-07`.

### Pruebas
- [x] Pruebas del dominio (de tabla). — Evidencia: `TestValidarCliente_Tabla`, `TestNormalizarBusquedaClientes_Tabla`, `TestEvaluarEstadoDeudaYLimite_Tabla`, `TestValidarCobroCC_Tabla` y `TestCalcularDiasDeudaBA_Tabla` en `backend/internal/contabilidad/dominio/clientes_test.go`.
- [x] Si toca un sistema externo: pruebas con su adaptador falso (ARCA, MP, terminal, balanza, impresora, LLM, Drive). — Evidencia: `T-PC1-15` no usa sistemas externos reales (`wa.me` se genera como URL en `frontend/src/lib/whatsapp.ts` sin API externa); la frontera hexagonal `pos` → `contabilidad` se prueba tanto con el adaptador falso `Clientes` en `backend/internal/pos/adaptadores/falso/adaptadores.go` (`TestPOS_AsignarCliente_TicketVacioConItemsYQuitar`) como con el adaptador real en `TestPOS_AsignarCliente_EsperaEstadosYAdaptadorReal` (`backend/internal/pos/servicio/clientes_test.go`).
- [x] `make test` en verde. — Evidencia: Go `go test ./...` (37 paquetes con pruebas `ok`, 0 fallas), Vitest `29` archivos / `996` pruebas `passed` (incluye `whatsapp.test.ts` 5, `clientesApi.test.ts` 4 y `teclado/caja.test.ts` 102) y `medir-ram_test.sh` `9/9 ok`.
- [x] `make lint` en verde. — Evidencia: `go vet` y `staticcheck` (incl. `-tags e2e`), `CGO_ENABLED=0 go build ./...`, `eslint .` y `svelte-check --fail-on-warnings` (`0 errors and 0 warnings`).
- [x] `make test-e2e` en verde si toca la caja (desde T-PC1-08). — Evidencia: `E2ESemilla` `ok` y Playwright `74 passed (2.9m)`, incluyendo los 4 tests de `frontend/e2e/caja-clientes.spec.ts`.
- [x] Ninguna prueba usa ARCA producción, credenciales reales de MP ni la impresora real. — Evidencia: todas las pruebas Go usan `t.TempDir()`, `reloj.Falso` y servidor local `127.0.0.1`, y las pruebas Playwright corren contra el binario local con semilla E2E y 0 peticiones externas.

### Reglas
- [x] Importes en centavos `int64`; redondeo solo en `shared/dinero`; precios calculados hacia arriba (RF-40); los cobros no se redondean. — Evidencia: `backend/internal/contabilidad/dominio/clientes.go` usa exclusivamente `dinero.Centavos` (`int64`) sin `float`, los tests HTTP validan ausencia de decimales en JSON y `frontend/src/lib/{clientesApi.ts,whatsapp.ts}` validan enteros en centavos (`whatsapp.test.ts`, `clientesApi.test.ts`).
- [x] Operaciones externas idempotentes y "consultar antes de reintentar". — N/A para sistemas externos (sin red/APIs externas en `T-PC1-15`); en la UI `ModalCobroCC.svelte` bloquea doble envío (`if (cargando) return`) y `clientesApi.ts` no reintenta `POST` ante error de red (probado en `clientesApi.test.ts`).
- [x] Efectos posteriores por outbox; manejadores idempotentes. — N/A: `W` y `Alt+W` ejecutan operaciones locales en una transacción SQLite única; los efectos posteriores al confirmar venta (`outbox`) corresponden a `T-PC1-16`.
- [x] Funciona sin internet si el requisito no depende de la red. — Evidencia: ABM de clientes, asignación `W`, consulta de movimientos/deudores, generación de enlaces `wa.me` y cobro `Alt+W` en efectivo operan 100% sobre SQLite local; verificado en `frontend/e2e/caja-clientes.spec.ts` (offline sin tráfico externo) y `TestRun_ClientesCC_HU07_RN22_Y_Reinicio`.
- [x] Acciones de RN-21 en `LOG_AUDITORIA`; PIN donde la tabla lo indica. — N/A para acciones de `T-PC1-15` (la tabla cerrada de `RN-21` no incluye ABM de clientes, `W` ni `Alt+W`; el control con PIN por fiar por encima del límite se activa en `T-PC1-16`). Verificado en `TestServicioClientes_CobroCC_EfectivoRN22YRechazos` que no escribe filas espurias en `log_auditoria`.
- [x] Ningún secreto en repositorio, logs, API ni registro de la tarea. — Evidencia: `python3 scripts/agentes/guardarrailes.py --base b6f8fdf44129529ed3af1e7837a361575a8eea55 --estricto` (`58 archivos · 0 errores · 0 avisos`).
- [x] Tablas de registro de solo agregado. — Evidencia: `backend/migrations/0007_clientes_cc_pagos.sql` define triggers `*_sin_reemplazo`, `*_sin_delete` e inmutabilidad en `cliente`, `movimiento_cc` y `pago` (probado con 29 subcasos en `TestClientes0007_SoloAgregadoReemplazoYBajaConSaldo` con `PRAGMA recursive_triggers = 0`); los repositorios `contabilidad/adaptadores/sqlite/clientes.go` y `pos/adaptadores/sqlite/repositorio.go` no contienen `DELETE`, `REPLACE` ni `UPSERT`.
- [x] Backend en `127.0.0.1`. — Evidencia: `DireccionPorDefecto = "127.0.0.1:7070"` y `ValidarDireccion` en `backend/internal/shared/config/config.go` + `servidor.Escuchar` en `backend/internal/shared/servidor/servidor.go`, con `ProtegerOrigen` + `sesion.Exigir` en `backend/cmd/server/main.go`.
- [x] `guardarrailes.py` sin errores. — Evidencia: `58 archivos · 0 errores · 0 avisos`.

### Documentación
- [x] Atajos y ayuda `H` actualizados si hay teclas nuevas (las de etapas posteriores, deshabilitadas). — Evidencia: `config/atajos.json` define `asignar_cliente` (`W`) y `cobro_cuenta_corriente` (`Alt+W`); `frontend/src/teclado/acciones.ts` las suma a `ACCIONES_IMPLEMENTADAS` y `CajaPC.svelte` las filtra en `accionesHabilitadas` si `!fiadoHabilitado`, manteniendo deshabilitadas las teclas de tareas/etapas posteriores (probado en `frontend/src/teclado/caja.test.ts` y `frontend/e2e/caja-clientes.spec.ts`).
- [ ] `CHANGELOG.md` con la entrada de la tarea. — Pendiente de **F6** (`documentador`, posterior a F5).
- [ ] ADR si hubo decisión técnica; `CLAUDE.md` actualizado si la decisión lo cambia (y adaptadores regenerados). — Pendiente de **F6**: `docs/decisiones/0016-clientes-cuenta-corriente.md` previsto en `02-plan.md` (sin cambios a `CLAUDE.md` ni dependencias nuevas).
- [x] Documento maestro sin cambios (o cambio aprobado por el Dueño, en commit aparte). — Evidencia: `git diff b6f8fdf44129529ed3af1e7837a361575a8eea55 -- docs/analisis-funcional.md` vacío (sin cambios).
- [x] Registro `docs/tareas/T-PC1-15/` completo. — Evidencia: presentes `01-analisis.md`, `02-plan.md`, `03-implementacion.md`, `04-revision.md`, `ESTADO.md` y este documento `05-verificacion.md`.

## Criterio *Acepta* — prueba manual para el Dueño
1. Levantá el entorno en desarrollo con `make dev`, abrí `http://127.0.0.1:5173/`, emparejá la pantalla si hace falta y abrí la caja con `F` ingresando `$20.000` (`20000` + `Enter`).
   Debería ver: la caja abierta en modo `ESCANEO` con el enlace `"Clientes"` arriba.
2. Entrá a `"Clientes"` (`#/clientes`), creá el cliente `"Juan Pérez"` con teléfono móvil argentino (por ejemplo `11 5555-1234`), límite `$20.000` (`20000`) y saldo inicial `$15.000` (`15000`); opcionalmente creá otro cliente con deuda sin teléfono para probar el caso sin teléfono.
   Debería ver: el cliente queda creado con saldo `$15.000`, en su ficha aparece el movimiento `SALDO_INICIAL` en hora de Buenos Aires y el botón de baja queda bloqueado mientras tenga saldo distinto de `$0`.
3. Volvé a la caja (`#/`) y presioná `W` (incluso sin haber escaneado productos). Elegí `"Juan Pérez"` con `↑`/`↓` + `Enter` (o clic) y luego intentá pasar un código con el lector mientras el modal `W` está abierto.
   Debería ver: con `W` abierto el indicador marca `MODAL` y una lectura del lector se ignora con tono de error y `"Cerrá esta ventana antes de escanear."`; al confirmar la selección vuelve a `ESCANEO`, el cliente queda asignado y aparece el aviso destacado amarillo con su deuda de `$15.000` sin bloquear el campo `Código`.
4. Presioná `Alt+W`, elegí `"Juan Pérez"`, cargá `$10.000` (`10000`) como monto a cobrar y `$20.000` (`20000`) en "Efectivo recibido", y confirmá con `Enter`.
   Debería ver: muestra el vuelto `$10.000`, el saldo de `"Juan Pérez"` baja a `$5.000` (también actualizado en el banner del ticket en caja), ofrece el enlace `wa.me` con el texto prearmado del pago de `$10.000` y nuevo saldo `$5.000`, y `GET /api/caja/turno/efectivo-esperado` devuelve `esperado_efectivo_centavos = 3000000` (`$30.000`: `$20.000` de fondo fijo + `$10.000` del cobro de cuenta corriente, sin mostrar el esperado en la barra principal de la caja).
5. Volvé a `#/clientes` → pestaña **Lista de deudores**.
   Debería ver: los clientes con deuda ordenados de mayor a menor saldo, los días transcurridos desde el último movimiento, el filtro opcional `≥ 7 días`, el botón/enlace `wa.me` habilitado con URL `https://wa.me/549...` para quienes tienen teléfono y el botón deshabilitado `"Sin teléfono"` para los que no tienen.

## [Persona] pendiente
- (ninguno)

## Veredicto
**LISTO PARA CERRAR** *(pendiente únicamente de F6: redactar entrada en `CHANGELOG.md`, crear ADR `docs/decisiones/0016-clientes-cuenta-corriente.md`, actualizar `ESTADO.md`, tildar `T-PC1-15` en `docs/PLAN_IMPLEMENTACION.md` y hacer el commit tras la parada de cierre con el Dueño).*
