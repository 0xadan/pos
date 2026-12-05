# Verificación — T-PC1-14 Tickets en espera

Commit base: `7058593c72704add4fc1e7a57bfcad4b4e1145b4` · Verificado sobre: working tree (`main`) · Fecha: 2026-12-05

## Estado de git al verificar
- Commit base: `7058593` (`T-PC1-13: búsqueda por texto y consultor de precios con V`).
- Working tree: 14 archivos modificados (`backend/cmd/server/venta_test.go`, `backend/internal/pos/adaptadores/http/rutas.go`, `backend/internal/pos/adaptadores/sqlite/repositorio.go`, `backend/internal/pos/dominio/{errores.go,ticket.go,ticket_test.go}`, `backend/internal/pos/servicio/servicio.go`, `frontend/src/lib/ticket.ts`, `frontend/src/stores/{ticket.svelte.ts,ticket.svelte.test.ts}`, `frontend/src/teclado/{acciones.ts,caja.ts,caja.test.ts}`, `frontend/src/views/CajaPC.svelte`), archivos nuevos de la tarea (`backend/internal/pos/adaptadores/http/{espera.go,espera_test.go}`, `backend/internal/pos/servicio/{espera.go,espera_test.go}`, `frontend/e2e/caja-espera.spec.ts`, `frontend/src/components/ModalEspera.svelte`, `frontend/src/lib/{espera.ts,espera.test.ts}`, `frontend/src/stores/{espera.svelte.ts,espera.svelte.test.ts}`) y registro `docs/tareas/T-PC1-14/` (`01-analisis.md`, `02-plan.md`, `03-implementacion.md`, `04-revision.md`, `ESTADO.md`).
- Archivos sin seguimiento preexistentes sin tocar: `backend/server`, `docs/propuestas/plan-respaldo-ia-agy.md`, `testdata/starpos/VENTAS_*.csv`.

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go `go test ./...`: 37 paquetes con pruebas `ok` (0 fallas; verificado también sin caché con `go test -count=1 ./internal/pos/...` y `go test -count=1 ./cmd/server`) · Vitest v5.1.2: 27 archivos, 980 pruebas `passed` (0 fallas) · `scripts/interfaz/medir-ram_test.sh`: 9/9 `ok` (`medir-ram: todo ok`) |
| `make lint` | ✅ `go vet ./...`, `go vet -tags e2e ./cmd/server`, `go tool staticcheck ./...`, `go tool staticcheck -tags e2e ./cmd/server`, `CGO_ENABLED=0 go build ./...`, `gofmt -l .`, `eslint .` (`0` errores/avisos) y `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings` (`0 errors and 0 warnings`) |
| `make test-e2e` | ✅ `go test -tags e2e -run E2ESemilla ./cmd/server` `ok` · Playwright: `70 passed (2.7m)` (0 fallas; incluye los 4 escenarios de `frontend/e2e/caja-espera.spec.ts`) |
| `python3 scripts/agentes/guardarrailes.py --base 7058593c72704add4fc1e7a57bfcad4b4e1145b4 --estricto` | ✅ `guardarraíles: 35 archivos · 0 errores · 0 avisos` |
| `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-14 --estricto` | ✅ `Cubiertos: 3/3` (`RF-02` en 9 archivos, `CP-30` en 3 archivos, `HU-03` en 4 archivos) |

## Definición de terminado
### Requisitos
- [x] Cumple la descripción de la tarea y su criterio *Acepta*. — Evidencia: `backend/internal/pos/servicio/espera.go`, `backend/internal/pos/adaptadores/http/espera.go`, `frontend/src/components/ModalEspera.svelte`, `frontend/src/views/CajaPC.svelte`; probado para `CP-30` y `@PC-1` `HU-03` en `backend/internal/pos/servicio/espera_test.go`, `backend/cmd/server/venta_test.go` (`TestRun_Espera_HU03_Y_ReinicioCP30`) y `frontend/e2e/caja-espera.spec.ts`.
- [x] Escenarios Gherkin de la etapa en curso cumplidos (y solo esos). — Evidencia: `@PC-1` `HU-03` ("Pausar y retomar un ticket") y `@PC-1` `RN-15` en modal `Q` cubiertos en `frontend/e2e/caja-espera.spec.ts` y `backend/internal/pos/servicio/espera_test.go`; escenarios de etapas posteriores (`@PC-4` `HU-03` con `U`, `CP-45`) permanecen fuera de alcance.
- [x] Cada RF/CP de la tarea tiene al menos una prueba que cita su ID (`trazabilidad.py --tarea`). — Evidencia: `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-14 --estricto` → `Cubiertos: 3/3` (`RF-02`, `CP-30`, `HU-03`).

### Pruebas
- [x] Pruebas del dominio (de tabla). — Evidencia: `TestVenta_TieneItemsActivos`, `TestVenta_Pausar`, `TestVenta_Retomar`, `TestVenta_CancelarVacia` en `backend/internal/pos/dominio/ticket_test.go`.
- [x] Si toca un sistema externo: pruebas con su adaptador falso (ARCA, MP, terminal, balanza, impresora, LLM, Drive). — N/A: `T-PC1-14` no incorpora puertos ni sistemas externos; persiste localmente en SQLite (probado con SQLite en `t.TempDir()` y `reloj.Falso`).
- [x] `make test` en verde. — Evidencia: Go `go test ./...` (37 paquetes `ok`), Vitest `27` archivos / `980` pruebas `passed` y `medir-ram_test.sh` `9/9 ok`.
- [x] `make lint` en verde. — Evidencia: `go vet`, `staticcheck` (incl. `-tags e2e`), `CGO_ENABLED=0 go build`, `gofmt`, `eslint` y `svelte-check` con `0 errors and 0 warnings`.
- [x] `make test-e2e` en verde si toca la caja (desde T-PC1-08). — Evidencia: Playwright `70 passed (2.7m)`, incluidos los 4 tests de `frontend/e2e/caja-espera.spec.ts`.
- [x] Ninguna prueba usa ARCA producción, credenciales reales de MP ni la impresora real. — Evidencia: `backend/internal/pos/servicio/espera_test.go`, `backend/internal/pos/adaptadores/http/espera_test.go`, `backend/cmd/server/venta_test.go` y `frontend/e2e/caja-espera.spec.ts` usan solo SQLite temporal, `reloj.Falso` y servidor local en `127.0.0.1`.

### Reglas
- [x] Importes en centavos `int64`; redondeo solo en `shared/dinero`; precios calculados hacia arriba (RF-40); los cobros no se redondean. — Evidencia: `TestPosDominio_SinFloat_RNF12` en `backend/internal/pos/dominio/ticket_test.go`, `TestHTTP_Espera_PausarListarRetomar_Y_Errores` (`conDecimales` sin floats en JSON), `frontend/src/lib/espera.ts` y `frontend/src/components/ModalEspera.svelte` delegando formato en `frontend/src/lib/dinero.ts`.
- [x] Operaciones externas idempotentes y "consultar antes de reintentar". — N/A: no hay operaciones hacia sistemas externos en esta tarea; en SQLite las transiciones verifican estado esperado (`WHERE id = ? AND estado = ?` + `exigirUnaFila`) y la UI bloquea doble envío (`enviando`, `operandoEspera`, sin reintentos automáticos en POST).
- [x] Efectos posteriores por outbox; manejadores idempotentes. — N/A: el outbox procesa efectos posteriores a `VentaConfirmada` (`T-PC1-16`), fuera de alcance en `T-PC1-14`.
- [x] Funciona sin internet si el requisito no depende de la red. — Evidencia: todas las operaciones (`GET /api/caja/espera`, `POST /api/caja/ticket/espera`, `POST /api/caja/espera/{id}/retomar`) operan sobre SQLite local; `frontend/e2e/caja-espera.spec.ts` valida cero peticiones externas y `frontend/src/lib/espera.test.ts` cubre `sin_conexion` sin reintentos en `POST`.
- [x] Acciones de RN-21 en `LOG_AUDITORIA`; PIN donde la tabla lo indica. — N/A para pausar/retomar (la tabla de `RN-21` no incluye `F3` ni `Q`); verificado que no escriben entradas en `log_auditoria` en `TestEspera_PausarYRetomar_HU03`, `TestHTTP_Espera_PausarListarRetomar_Y_Errores` y `TestRun_Espera_HU03_Y_ReinicioCP30`.
- [x] Ningún secreto en repositorio, logs, API ni registro de la tarea. — Evidencia: `guardarrailes.py --base 7058593c72704add4fc1e7a57bfcad4b4e1145b4 --estricto` (`0 errores · 0 avisos`).
- [x] Tablas de registro de solo agregado. — Evidencia: `backend/internal/pos/adaptadores/sqlite/repositorio.go` no contiene `DELETE`, `REPLACE` ni `UPSERT`; cuando un ticket `EnCurso` quedó vacío por `Supr`, `RetomarTicketEnEspera` lo transiciona a `Cancelada` con `motivo_cancelacion = NULL` sin borrar filas (verificado en `TestEspera_RetomarConEnCursoVacioTrasSupr_SinBorrarFilas` y `TestRun_Espera_HU03_Y_ReinicioCP30`).
- [x] Backend en `127.0.0.1`. — Evidencia: `DireccionPorDefecto = "127.0.0.1:7070"` en `backend/internal/shared/config/config.go` y validación estricta en `backend/internal/shared/servidor/servidor.go`.
- [x] `guardarrailes.py` sin errores. — Evidencia: `35 archivos · 0 errores · 0 avisos`.

### Documentación
- [x] Atajos y ayuda `H` actualizados si hay teclas nuevas (las de etapas posteriores, deshabilitadas). — Evidencia: `config/atajos.json` define `ver_espera` (`Q`) y `enviar_espera` (`F3`); `frontend/src/teclado/acciones.ts` las habilita en `ACCIONES_IMPLEMENTADAS`, dejando deshabilitadas las de tareas/etapas posteriores; probado en `frontend/src/teclado/caja.test.ts` y `frontend/e2e/caja-espera.spec.ts`.
- [ ] `CHANGELOG.md` con la entrada de la tarea. — Pendiente de **F6** (se redacta en la fase de documentación posterior a F5).
- [x] ADR si hubo decisión técnica; `CLAUDE.md` actualizado si la decisión lo cambia (y adaptadores regenerados). — N/A: sin dependencias nuevas, migraciones nuevas ni puertos externos nuevos (aplica la decisión del Dueño en F1 sobre auto-pausa y limpieza de `EnCurso` vacío).
- [x] Documento maestro sin cambios (o cambio aprobado por el Dueño, en commit aparte). — Evidencia: `git status --short docs/analisis-funcional.md` limpio (sin cambios).
- [x] Registro `docs/tareas/T-PC1-14/` completo. — Evidencia: presentes `01-analisis.md`, `02-plan.md`, `03-implementacion.md`, `04-revision.md`, `05-verificacion.md` y `ESTADO.md`.

## Criterio *Acepta* — prueba manual para el Dueño
1. Levantá el sistema en desarrollo con `make dev`, abrí `http://127.0.0.1:5173/`, emparejá la pantalla si hace falta y abrí la caja con `F`.
2. Cargá 4 ítems en el ticket (por ejemplo: 2 Coca-Cola, 1 pack de cerveza, `02` + `Enter` con `$1.500` de pan y `101` + `Enter` con `250` g de jamón) y presioná `F3`.
   Debería ver: el ticket vuelve a `$0` y `0` unidades, se limpia cualquier código o multiplicador pendiente, el foco queda en `Código` y aparece el indicador `En espera: 1 (Q)`.
3. Cargá otro producto (por ejemplo 1 Coca-Cola) y volvé a presionar `F3`.
   Debería ver: aparece `En espera: 2 (Q)` y el ticket en curso queda vacío.
4. Cortá y volvé a levantar el servidor (`Ctrl+C` y `make dev`, simulando un corte de luz de `CP-30`), recargá la página en el navegador y presioná `Q`.
   Debería ver: el indicador de modo arriba muestra `MODAL`, se abre `"Tickets en espera"` con los 2 tickets ordenados del más reciente al más antiguo, hora de Buenos Aires, unidades, total en `$` y vista previa de ítems al mover con `↑`/`↓`.
5. Con el modal `Q` abierto, pasá un código con el lector de códigos de barras.
   Debería ver: suena el tono de error, aparece `"Cerrá esta ventana antes de escanear."` y el ticket no cambia.
6. Elegí el ticket de 4 ítems con `↑`/`↓` y presioná `Enter` (o hacé clic en su fila).
   Debería ver: el modal se cierra, vuelve a modo `ESCANEO`, el indicador baja a `En espera: 1 (Q)` y el ticket en curso recupera intactos los 4 ítems, el último ítem destacado, el contador de unidades y el total.
7. (Opcional) Cargá un producto nuevo en el ticket en curso, presioná `Q` y elegí el otro ticket pausado con `Enter`: el ticket activo pasa automáticamente a espera y se retoma el elegido.

## [Persona] pendiente
- (ninguno)

## Veredicto
**LISTO PARA CERRAR** *(pendiente únicamente de F6: guardar `CHANGELOG.md`, tildar `T-PC1-14` en `docs/PLAN_IMPLEMENTACION.md` y commit tras la parada de cierre con el Dueño).*
