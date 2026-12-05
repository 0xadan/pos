# Plan — T-PC1-14 Tickets en espera

Estado: **aprobado**

## Resumen (lo que ve el Dueño)
El cajero puede pausar el ticket en curso con `F3`, atender otra venta y consultar o retomar cualquiera de los tickets pausados con `Q` (navegando con `↑`/`↓` y eligiendo con `Enter` o clic), con persistencia inmediata en SQLite ante cortes de luz. Si al retomar hay un ticket con ítems en curso, el sistema lo deja automáticamente en espera y trae el elegido; si el ticket en curso quedó vacío tras `Supr`, se cierra automáticamente para liberar el lugar. Se prueba con tests de tabla e integración en SQLite temporal, Vitest y flujo E2E en Playwright (`CP-30`, `@PC-1` HU-03 y `RN-15`).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/pos/dominio/errores.go` | modif. | Agrega `CodigoTicketVacio` y `ErrTicketVacio` (`"No hay ítems en el ticket para enviar a espera."`). |
| `backend/internal/pos/dominio/ticket.go` | modif. | Agrega `TieneItemsActivos`, `Pausar`, `Retomar` y `CancelarVacia` usando `EstadoVenta.Aplicar`. |
| `backend/internal/pos/dominio/ticket_test.go` | modif. | Pruebas de tabla puras para pausa, retoma, ticket vacío y cancelación de venta vacía. |
| `backend/internal/pos/servicio/servicio.go` | modif. | Extiende `Repositorio` con `LeerPorID`, `ListarPausadas`, `ContarPausadas` y `ActualizarEstadoVenta`. |
| `backend/internal/pos/servicio/espera.go` | nuevo | Casos de uso `PausarTicketEnCurso`, `ListarTicketsEnEspera` y `RetomarTicketEnEspera`. |
| `backend/internal/pos/servicio/espera_test.go` | nuevo | Pruebas de integración con SQLite temporal (`RF-02`, `RF-20`, `CP-30`, auto-pausa y `Supr` vacío). |
| `backend/internal/pos/adaptadores/sqlite/repositorio.go` | modif. | Factoriza `leerVenta` e implementa `LeerPorID`, `ListarPausadas`, `ContarPausadas` y `ActualizarEstadoVenta`. |
| `backend/internal/pos/adaptadores/http/rutas.go` | modif. | Monta `GET /api/caja/espera`, `POST /api/caja/ticket/espera` y `POST /api/caja/espera/{id}/retomar`. |
| `backend/internal/pos/adaptadores/http/espera.go` | nuevo | Handlers HTTP JSON y DTOs para listar, pausar y retomar tickets en espera. |
| `backend/internal/pos/adaptadores/http/espera_test.go` | nuevo | Pruebas HTTP de contrato, errores, sesión/origen y persistencia de espera. |
| `backend/cmd/server/venta_test.go` | modif. | Pruebas de proceso real (`TestRun_*`) de montaje y recuperación de tickets en espera tras reinicio (`CP-30`). |
| `frontend/src/lib/espera.ts` | nuevo | Cliente HTTP de espera (`listar`, `pausar`, `retomar`) y formateadores puros de hora BA y resumen de ítems. |
| `frontend/src/lib/espera.test.ts` | nuevo | Pruebas Vitest del cliente HTTP y helpers puros de `lib/espera.ts`. |
| `frontend/src/stores/ticket.svelte.ts` | modif. | Agrega `establecerVenta(v)` incrementando secuencia `lectura` para descartar lecturas viejas. |
| `frontend/src/stores/ticket.svelte.test.ts` | modif. | Pruebas Vitest de `establecerVenta` y descarte de `cargar()` en vuelo. |
| `frontend/src/stores/espera.svelte.ts` | nuevo | Store Svelte 5 con runas para contador en espera, modal `Q`, selección, pausa y retoma. |
| `frontend/src/stores/espera.svelte.test.ts` | nuevo | Pruebas Vitest del store de espera (incluye navegación, errores y sincronización). |
| `frontend/src/teclado/acciones.ts` | modif. | Habilita `'ver_espera'` y `'enviar_espera'` en `ACCIONES_IMPLEMENTADAS` (también en ayuda `H`). |
| `frontend/src/teclado/caja.ts` | modif. | Agrega acciones `'enviar_espera'`, `'ver_espera'`, `'espera_anterior'` y `'espera_siguiente'`; navegación en `esperaAbierta`. |
| `frontend/src/teclado/caja.test.ts` | modif. | Actualiza casos de `Q`/`F3` antes no disponibles y prueba `F3`, `Q`, modal `Q`, Búsqueda y ráfagas. |
| `frontend/src/components/ModalEspera.svelte` | nuevo | Modal `"Tickets en espera"` con lista navegable, vista previa de ítems y estado vacío. |
| `frontend/src/views/CajaPC.svelte` | modif. | Conecta `F3` y `Q`, indicador `"En espera: N (Q)"`, `ModalEspera`, limpieza de entrada y concurrencia con `colaLecturas`. |
| `frontend/e2e/caja-espera.spec.ts` | nuevo | Pruebas Playwright de `@PC-1` HU-03, `CP-30`, `RN-15` en modal `Q`, auto-pausa, `Supr` vacío y `F3` vacío. |

## Diseño
- **Módulos:** Todo el backend vive en `backend/internal/pos` (`dominio`, `servicio`, `adaptadores/sqlite`, `adaptadores/http`) sin cruzar fronteras hexagonales ni modificar `cmd/server/main.go` (las rutas se suman a `poshttp.Rutas`). El frontend vive en `frontend/src/{lib,stores,teclado,components,views}`.
- **Puertos y adaptadores (real / falso):** No aparecen sistemas externos nuevos ni se crean puertos externos nuevos. Se extiende el puerto interno `pos/servicio.Repositorio` (implementado por `pos/adaptadores/sqlite.Repositorio`); `pos/adaptadores/falso` (`Turno` y `Catalogo`) y `VerificadorTurno` no cambian.
- **Datos (sin migración nueva):** Se verifica que `backend/migrations/0006_ventas.sql` ya cubre el diseño completo:
  - `venta.estado` ya admite `'Pausada'` y `'Cancelada'` (`CHECK`).
  - El índice único parcial `venta_en_curso_dispositivo ON venta (dispositivo_id) WHERE estado = 'EnCurso'` admite 1 `EnCurso` y múltiples `Pausada` por dispositivo.
  - El índice `venta_estado_fecha ON venta (estado, fecha_hora)` cubre la consulta ordenada de `Q`.
  - Los triggers `venta_inmutable_identidad`, `venta_en_curso_unica_update`, `venta_estado_final` e `item_venta_solo_curso` admiten `EnCurso <-> Pausada` y `EnCurso -> Cancelada` siempre que, al retomar, se actualice la fila `EnCurso` previa antes de pasar la elegida a `EnCurso`.
  - **Reglas SQLite y consultas:**
    - `PausarTicketEnCurso` (`db.EnTransaccion`): exige turno abierto (`ExigirTurnoAbierto`), lee `EnCurso` del dispositivo de sesión, verifica `TieneItemsActivos()` (si está vacío o no existe, devuelve `ErrTicketVacio`), aplica `v.Pausar(ahora)` (`EnCurso -> Pausada`), actualiza `estado` y `fecha_hora` con `WHERE id = ? AND estado = 'EnCurso'` (`RowsAffected() == 1`) y cuenta las pausadas.
    - `ListarTicketsEnEspera` (`db.EnLectura`): exige turno abierto y lista `WHERE dispositivo_id = ? AND estado = 'Pausada' ORDER BY fecha_hora DESC, id DESC` (sin filtrar por `turno_id` ni `usuario_id`, dejando preparados `CP-45` en `T-PC1-18` y `U` en `T-PC4-02`). Carga todos los ítems activos (`cantidad_milesimas > 0`) de las ventas pausadas del dispositivo en una segunda consulta batch ordenada por `venta_id, id` (sin N+1).
    - `RetomarTicketEnEspera` (`db.EnTransaccion`):
      1. Exige turno abierto (`ExigirTurnoAbierto`).
      2. Lee la venta objetivo por `id` y `dispositivo_id` (`LeerPorID`): si no existe, devuelve `ErrNoExiste` (`404`); aplica `elegida.Retomar(ahora)` (`Pausada -> EnCurso`: si estaba en otro estado devuelve `ErrTransicionInvalida` `409` antes de tocar nada más).
      3. Lee `actual := LeerEnCurso(disp.ID)`. Si existe:
         - Si `actual.TieneItemsActivos()` → aplica `actual.Pausar(ahora)` (`EnCurso -> Pausada`) y ejecuta `ActualizarEstadoVenta` (`EnCurso` → `Pausada`, `RowsAffected() == 1`) (**auto-pausa**).
         - Si `!actual.TieneItemsActivos()` (0 ítems activos, p. ej. tras `Supr`) → aplica `actual.CancelarVacia(ahora)` (`EnCurso -> Cancelada`, `motivo_cancelacion = NULL`) y ejecuta `ActualizarEstadoVenta` (`EnCurso` → `Cancelada`, `RowsAffected() == 1`) para respetar `venta_en_curso_dispositivo` y la regla de solo agregado (nunca `DELETE`).
      4. Ejecuta `ActualizarEstadoVenta` sobre `elegida` (`Pausada` → `EnCurso`, `RowsAffected() == 1`).
      5. Cuenta las pausadas restantes (`ContarPausadas`) y devuelve `{venta: elegida, autoPausada, enEspera}`.
- **Estados (7.4):** Usa `EstadoVenta.Aplicar` (`pos/dominio/estados.go`) para las transiciones `EnCurso --EvPausar--> Pausada`, `Pausada --EvRetomar--> EnCurso` y `EnCurso --EvCancelar--> Cancelada` (solo para fila vacía en auto-limpieza al retomar). Sin estados nuevos. Sin PIN ni entrada en `LOG_AUDITORIA` (`RN-21`).
- **Outbox:** No aplica (el outbox procesa efectos posteriores a `VentaConfirmada`).
- **API:** Rutas bajo `ProtegerOrigen` + `sesion.Exigir`, importes `*_centavos`/`*_milesimas`, fechas UTC `2006-01-02T15:04:05.000Z`. `GET /api/caja/ticket` conserva su contrato exacto (`{"venta": null | VentaJSON}`):
  - `GET /api/caja/espera` → `200 {"tickets": [VentaJSON, ...], "cantidad": int}` (409 `sin_turno` sin turno abierto).
  - `POST /api/caja/ticket/espera` (cuerpo vacío) → `200 {"venta": null, "pausada": VentaJSON, "en_espera": int}` (409 `sin_turno` | `ticket_vacio`).
  - `POST /api/caja/espera/{id}/retomar` (cuerpo vacío) → `200 {"venta": VentaJSON, "auto_pausada": VentaJSON | null, "en_espera": int}` (400 `datos_invalidos`, 404 `no_existe`, 409 `sin_turno` | `transicion_invalida`).
  - *Nota:* cada `VentaJSON` reutiliza `ventaSalida` (incluye `unidades`, `ultimo_item_id`, `total_final_centavos` y `items` activos).
- **Frontend:**
  - `teclado/acciones.ts`: agrega `'ver_espera'` (`Q`) y `'enviar_espera'` (`F3`) a `ACCIONES_IMPLEMENTADAS`.
  - `teclado/caja.ts`: agrega `'enviar_espera'` y `'ver_espera'` en `Escaneo` (solo con `turno === 'abierto'` y `!ctx.enRafaga`), y `'espera_anterior'` / `'espera_siguiente'` (`ArrowUp`/`ArrowDown` con `repeat` permitido) dentro de `modalAbierto` cuando `ctx.esperaAbierta === true`; `Enter` (`!repeat`) dispara `'confirmar'` (retoma) y `Esc`/`Alt+V` disparan `'cancelar'` (cierra). En `Búsqueda`, `Q` escribe y `F3` no opera.
  - `teclado/modos.ts`: `ModalEspera` mapea a `tipoModal = 'ignorar'` → indicador `MODAL` y lecturas del lector ignoradas con `audio.error()` y `AVISO_MODAL` (`"Cerrá esta ventana antes de escanear."`).
  - `lib/espera.ts` y `stores/espera.svelte.ts`: cliente y estado con runas (`abierto`, `tickets`, `cantidad`, `seleccion`, `cargando`, `enviando`, `error`), sincronizando `cantidad` al abrir caja y al reconectar WebSocket.
  - `components/ModalEspera.svelte`: modal `"Tickets en espera"` con foco en el contenedor (`tabindex="-1"`), lista ordenada del más reciente al más antiguo (`#numero_ticket`, hora en `America/Argentina/Buenos_Aires` con fecha si es de otro día, unidades, total en `$`, resumen corto de productos), vista previa de ítems de la fila resaltada y mensaje `"No hay tickets en espera."` si está vacío.
  - `views/CajaPC.svelte`:
    - Indicador discreto `"En espera: N (Q)"` (`data-testid="indicador-espera"`) cuando `turno === 'abierto' && N > 0`, clicable para abrir `Q`.
    - Al pausar o retomar con éxito: limpia `entradaCodigo`, resetea `multiplicador` y errores (`ticket.limpiarEntrada()`), cierra avisos y devuelve el foco a `Código`.
    - Si `F3` se presiona con ticket vacío (tras esperar `colaLecturas`): `audio.error()` y aviso `"No hay ítems en el ticket para enviar a espera."`.
    - **Concurrencia con `colaLecturas` (`RN-15`):** `pausarTicket` y `retomarTicket` activan estado de bloqueo (`enviandoModal = true`, nuevas lecturas rechazadas con `audio.error()` + `TXT_ESPERA`) y esperan `await colaLecturas.esperar()` antes de llamar al backend, evitando partir un código recién escaneado entre dos tickets.
    - **Protección para `Q` inicial en ráfaga (ADR 0013):** en `alLeer`, si `esperaAbierta || ayudaAbierta` es `true`, se ignora la ráfaga completa con `audio.error()` y `AVISO_MODAL` aunque haya arrancado en `ESCANEO` en la 1ª tecla.

## Plan de pruebas

Todas las pruebas usan SQLite en `t.TempDir()`, reloj falso (`reloj.Falso`), adaptadores/clientes falsos, sin `time.Sleep`, sin red externa y sin rutas de producción (`/var/lib/pos`). Pruebas heredadas que cambian: `frontend/src/teclado/caja.test.ts` (líneas 481 y 484: `'q'` y `'F3'` pasan de `'no_disponible'` a `'ver_espera'` y `'enviar_espera'`). (`frontend/src/teclado/modos.test.ts` ya cubre `tipoModal: 'ignorar'` para `RN-15` / `CP-37`).

### 1. Go dominio (`backend/internal/pos/dominio/ticket_test.go`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestVenta_TieneItemsActivos` (slice vacío/nil, solo ítems suprimidos con `CantidadMilesimas == 0`, al menos 1 ítem activo `PRODUCTO`/`PESABLE`/`GENERICO`) | tabla Go | `RF-02`, `RNF-12`, `7.4` | `backend/internal/pos/dominio/ticket_test.go` |
| `TestVenta_Pausar` (`EnCurso` con ítems pasa a `VentaPausada` conservando ítems, totales, `Unidades()`, `UltimoItemID`, `ClienteID` y `FechaHora` UTC truncada a ms; `EnCurso` vacío o solo ítems en 0 devuelve `ErrTicketVacio` sin mutar; estados ≠ `EnCurso` devuelven `ErrTransicionInvalida` sin mutar) | tabla Go | `RF-02`, `RF-68`, `RNF-08`, `RNF-12`, `RNF-15`, `7.4` | `backend/internal/pos/dominio/ticket_test.go` |
| `TestVenta_Retomar` (`Pausada` pasa a `VentaEnCurso` actualizando `FechaHora` UTC truncada a ms y conservando ítems/totales/destacado; estados `EnCurso`, `EsperandoPago`, `Confirmada`, `Cancelada`, `DevueltaParcial` y `Anulada` devuelven `ErrTransicionInvalida` sin mutar) | tabla Go | `RF-02`, `RF-68`, `RNF-08`, `RNF-15`, `7.4` | `backend/internal/pos/dominio/ticket_test.go` |
| `TestVenta_CancelarVacia` (`EnCurso` con 0 ítems activos pasa a `VentaCancelada` con `MotivoCancelacion == nil` y `FechaHora` UTC truncada a ms; rechaza con ítems activos o desde estados ≠ `EnCurso` sin mutar) | tabla Go | `RF-02`, `RNF-08`, `RNF-14`, `RNF-15`, `7.4` | `backend/internal/pos/dominio/ticket_test.go` |

### 2. Go servicio + SQLite temporal (`backend/internal/pos/servicio/espera_test.go`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestEspera_ExigeTurnoAbierto_Y_Dispositivo` (`PausarTicketEnCurso`, `ListarTicketsEnEspera` y `RetomarTicketEnEspera` sin turno → `ErrSinTurno`; sin dispositivo en contexto → `ErrSinDispositivo`) | integración SQLite | `RF-02`, `RF-20` | `backend/internal/pos/servicio/espera_test.go` |
| `TestEspera_PausarTicketVacio_Rechaza` (sin venta `EnCurso` y con venta vaciada por `SuprimirItem` → `ErrTicketVacio`, sin insertar ni dejar filas `Pausada`) | integración SQLite | `RF-02`, `7.4` | `backend/internal/pos/servicio/espera_test.go` |
| `TestEspera_PausarYRetomar_HU03` (ticket con 4 ítems: normal, pack, genérico `02`, pesable `101` + 2ª venta; lista ordenada `fecha_hora DESC, id DESC` con carga batch sin ítems en 0; retoma restaura los 4 ítems, importes en centavos, unidades y destacado; `log_auditoria` sin filas nuevas de espera) | integración SQLite | `RF-02`, `RF-05`, `RF-68`, `RN-21`, `RNF-03`, `RNF-12`, `RNF-15`, `7.4`, `@PC-1 HU-03` | `backend/internal/pos/servicio/espera_test.go` |
| `TestEspera_RetomarConEnCursoActivo_AutoPausa` (en una misma transacción SQLite, `EnCurso` con ítems activos pasa a `Pausada` con `autoPausada != nil` y el elegido pasa a `EnCurso` respetando `venta_en_curso_dispositivo`) | integración SQLite | `RF-02`, `RNF-08`, `RNF-14`, `7.4` | `backend/internal/pos/servicio/espera_test.go` |
| `TestEspera_RetomarConEnCursoVacioTrasSupr_SinBorrarFilas` (`EnCurso` vaciado con `SuprimirItem` pasa a `Cancelada` con `motivo_cancelacion IS NULL` y `autoPausada == nil`; el elegido pasa a `EnCurso`; conteo físico intacto sin `DELETE` en `venta` ni `item_venta`) | integración SQLite | `RF-02`, `RNF-14`, `7.4` | `backend/internal/pos/servicio/espera_test.go` |
| `TestEspera_RetomarErroresYAislamientoDispositivo` (`id <= 0` → `DatosInvalidos`; inexistente o de otro `dispositivo_id` → `ErrNoExiste`; ya `EnCurso` o `Cancelada` → `ErrTransicionInvalida` sin tocar el `EnCurso` vigente) | integración SQLite | `RF-02`, `RNF-08`, `7.4` | `backend/internal/pos/servicio/espera_test.go` |
| `TestEspera_CorteDeLuz_CP30` (2 tickets pausados en SQLite temporal con `synchronous=FULL`; cerrar la base, reabrir el archivo y armar un servicio nuevo; ambos tickets siguen listados intactos y se pueden retomar) | integración SQLite | `CP-30`, `RF-02`, `RF-05`, `RNF-03`, `RNF-14` | `backend/internal/pos/servicio/espera_test.go` |
| `TestEspera_MultiTurnoYMultiUsuario_RF20` (ticket pausado en turno 1 cerrado y con otro `usuario_id`; en turno 2 abierto `ListarTicketsEnEspera` lo devuelve sin filtrar por `turno_id` ni `usuario_id` y `RetomarTicketEnEspera` conserva inmutables `turno_id`, `usuario_id`, `dispositivo_id` y `created_at`) | integración SQLite | `RF-20`, `RF-02`, `RNF-14` | `backend/internal/pos/servicio/espera_test.go` |

### 3. Go HTTP y proceso real (`backend/internal/pos/adaptadores/http/espera_test.go`, `backend/cmd/server/venta_test.go`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestHTTP_Espera_SeguridadTurnoYListaVacia` (`401 sin_sesion` sin cookie, `403` Origin ajeno, `405` método inválido, `409 sin_turno` en las 3 rutas; `GET /api/caja/espera` vacío devuelve `200 {"tickets":[],"cantidad":0}`) | HTTP `httptest` | `RF-02`, `RF-20`, `RNF-04`, `RNF-09` | `backend/internal/pos/adaptadores/http/espera_test.go` |
| `TestHTTP_Espera_PausarListarRetomar_Y_Errores` (contrato completo de `POST /api/caja/ticket/espera`, `GET /api/caja/espera` y `POST /api/caja/espera/{id}/retomar` incl. auto-pausa y `Supr` vacío; `409 ticket_vacio`, `400 datos_invalidos`, `404 no_existe`, `409 transicion_invalida`; JSON sin decimales flotantes y fechas UTC `...Z`) | HTTP `httptest` | `RF-02`, `RF-68`, `RN-21`, `RNF-09`, `RNF-12`, `RNF-15`, `7.4` | `backend/internal/pos/adaptadores/http/espera_test.go` |
| `TestRun_RutasEsperaMontadasYExigeSesionYTurno` (montaje real en `cmd/server` bajo `ProtegerOrigen`, `sesion.Exigir` y turno abierto) | proceso real | `RF-20`, `RNF-04`, `RNF-09` | `backend/cmd/server/venta_test.go` |
| `TestRun_Espera_HU03_Y_ReinicioCP30` (ticket de 4 ítems + 2º ticket pausados, apagar y reiniciar servidor real sobre la misma carpeta temporal `CP-30`, verificar recuperación de ambos tickets en `GET /api/caja/espera`, retoma intacta de los 4 ítems `@PC-1 HU-03`, auto-pausa/`Supr` vacío en BD sin `DELETE` y `log_auditoria` sin entradas de espera) | proceso real | `CP-30`, `@PC-1 HU-03`, `RF-02`, `RF-05`, `RF-68`, `RN-21`, `RNF-03`, `RNF-12`, `RNF-14`, `RNF-15`, `7.4` | `backend/cmd/server/venta_test.go` |

### 4. Frontend Vitest (`lib/`, `stores/`, `teclado/`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `crearClienteEspera` (`listar`, `pausar`, `retomar` con `*_centavos`/`*_milesimas` enteros, rechazo local de `id` inválido, `409 ticket_vacio`, `sin_conexion` offline sin reintentos en POST) | Vitest | `RF-02`, `RF-05`, `RNF-03`, `RNF-09`, `RNF-12` | `frontend/src/lib/espera.test.ts` |
| `formatearHoraEspera` y `resumenItemsEspera` (UTC → `America/Argentina/Buenos_Aires` con mismo día `HH:mm` y cruce de medianoche UTC/BA `2026-12-02T01:30:00.000Z → 01/12 22:30`; resumen de ítems y truncado `+N más` sin floats) | Vitest | `RF-02`, `RNF-12`, `RNF-15` | `frontend/src/lib/espera.test.ts` |
| `establecerVenta` y `limpiarEntrada` en `stores/ticket.svelte.ts` (asigna venta o `null`, selecciona `ultimoItemId`, resetea multiplicador/errores e incrementa secuencia `lectura` descartando `cargar()` en vuelo tras WS) | Vitest | `RF-02`, `RF-05`, `RF-68` | `frontend/src/stores/ticket.svelte.test.ts` |
| `crearEstadoEspera` en `stores/espera.svelte.ts` (sincronización de `cantidad` con turno/reconexión WS y limpieza sin turno, `abrir` con lista/vacío y descarte al cerrar, `moverSeleccion` `↑`/`↓` en topes, `pausar` y `retomarSeleccionado` actualizando `ticket` y bloqueando doble envío, `audio.error()` en `ticket_vacio`/fallo) | Vitest | `RF-02`, `RF-05`, `RF-20`, `RF-31`, `RF-68`, `RNF-03` | `frontend/src/stores/espera.svelte.test.ts` |
| `teclado/caja.test.ts`: acciones `F3` y `Q` en `Escaneo`, `Búsqueda`, `Modal` (`esperaAbierta`) y ayuda `H` (`Q`/`q` → `'ver_espera'`, `F3` → `'enviar_espera'` con turno y `!enRafaga`; `Q`/`F3` en `Búsqueda` → `'ninguna'`; en `esperaAbierta`: `↑`/`↓` con `repeat` permitido, `Enter` `!repeat` → `'confirmar'`, `Esc`/`Alt+V` → `'cancelar'`, letras → `'ninguna'`; habilitadas en `ACCIONES_IMPLEMENTADAS` / `filasAyuda`) | Vitest | `RF-27`, `RN-15`, `CP-46`, `RNF-16` | `frontend/src/teclado/caja.test.ts` |

### 5. Frontend Playwright (`frontend/e2e/caja-espera.spec.ts`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `@PC-1 HU-03` "Pausar y retomar un ticket" (cargar 4 ítems: Coca-Cola, pack, genérico `02`, pesable `101`; pausar con `F3` en < 300 ms sin activar búsqueda del navegador; verificar entrada limpia e indicador `"En espera: 1 (Q)"`; atender otra venta; abrir `Q`, validar hora BA/resumen/vista previa y retomar con `Enter` restaurando los 4 ítems, total, unidades y destacado) | Playwright | `@PC-1 HU-03`, `RF-02`, `RF-27`, `RF-68`, `CP-46`, `RNF-01`, `RNF-12`, `RNF-15`, `RNF-16` | `frontend/e2e/caja-espera.spec.ts` |
| `CP-30`: pausar 2 tickets con `F3` (`"En espera: 2 (Q)"`), recargar (`page.reload()`) y abrir un nuevo contexto de página sin red externa (complementado con el reinicio real del servidor en `cmd/server/venta_test.go`): ambos tickets siguen en `Q` ordenados más reciente primero y se retoman intactos con `↑`/`↓` + `Enter` | Playwright | `CP-30`, `RF-02`, `RF-05`, `RNF-03` | `frontend/e2e/caja-espera.spec.ts` |
| `RN-15` y `CP-37` en modal `Q` (`ESCANEO`, `BÚSQUEDA`, `MODAL`, `H`): en `Q`, `indicador-modo` = `MODAL`, letras humanas no son comandos, ráfaga de `escanearConLector` (incluida lectura que arranca con `Q`) se ignora con sonido (`tonosError`), `"Cerrá esta ventana antes de escanear."` y cero POST de escaneo; `Esc`/`Alt+V` cierran; `Q` vacío muestra `"No hay tickets en espera."`; en `Búsqueda` `q` escribe letra y `F3` no pausa; `H` muestra `Q` y `F3` habilitadas | Playwright | `RN-15`, `CP-37`, `RF-27`, `RF-31` | `frontend/e2e/caja-espera.spec.ts` |
| Auto-pausa, `Supr` vacío y `F3` vacío: `F3` sin ítems (y tras vaciar con `Delete`) suena error (`RF-31`) y avisa `"No hay ítems en el ticket para enviar a espera."`; con ticket vaciado por `Delete` retomar desde `Q` funciona sin error; retomar con ticket activo `EnCurso` auto-pausa el actual y actualiza `"En espera: N (Q)"`; sin errores de consola ni peticiones externas | Playwright | `RF-02`, `RF-31`, `RNF-03`, `RNF-14` | `frontend/e2e/caja-espera.spec.ts` |

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e` (toca la caja).
- Criterio manual para el Dueño:
  1. Abrir caja con `F`, cargar 4 productos, presionar `F3`: el ticket pasa a `$0`, se limpia la entrada y aparece `"En espera: 1 (Q)"`.
  2. Cargar otro producto, volver a presionar `F3`: aparece `"En espera: 2 (Q)"`.
  3. Reiniciar el servidor (`make dev` o recargar tras reiniciar backend) y presionar `Q`: ambos tickets siguen listados con sus importes y unidades; elegir el de 4 ítems con `↑`/`↓` + `Enter` lo devuelve intacto al ticket en curso.
  4. Estando en el modal `Q`, escanear un código con el lector: suena error, avisa `"Cerrá esta ventana antes de escanear."` y el ticket no cambia.
- [Persona]: no aplica.

## Decisiones
- ADR necesarios: ninguno (no hay dependencias nuevas, migración nueva ni puertos externos nuevos; se aplica la decisión del Dueño en F1 sobre auto-pausa y limpieza de `EnCurso` vacío).
- Propuestas al documento maestro: ninguna.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-datos, revisor-dinero, revisor-caja, verificador

## Fuera de alcance
- Cobro (`Espacio`), cancelación con `F11` (y motivo) y evento `VentaConfirmada` en outbox (`T-PC1-16`).
- Asignar cliente al ticket (`W`) y cuenta corriente (`T-PC1-15`).
- Impresión (`P`) y cajón (`G`) (`T-PC1-17`).
- Aviso de tickets en espera en Cierre Z (`CP-45` → `T-PC1-18`).
- Recargos/descuentos (`E`/`D`), devoluciones y auditoría `RN-21` (`T-PC1-19`).
- Cambio de usuario (`U`) y permisos de Cajero (`@PC-4` `HU-03`, `CP-20` → `T-PC4-02`).
- Cancelar o borrar directamente un ticket desde `Q` (`7.4` solo permite `Pausada --> EnCurso`).
- Compartir tickets pausados entre dispositivos distintos.
- Editar `docs/analisis-funcional.md` o `backend/migrations/0006_ventas.sql`.

## Riesgos
- **Choque con `venta_en_curso_dispositivo` tras `Supr` o con ticket activo:** mitigado transicionando primero el `EnCurso` actual (`Pausada` si tiene ítems, `Cancelada` sin motivo si quedó vacío) antes de pasar el elegido a `EnCurso` en la misma transacción SQLite.
- **Carrera entre `colaLecturas` y `F3` / retoma en `Q`:** mitigado esperando `await colaLecturas.esperar()` con `enviando` activo y rechazando nuevas lecturas con `TXT_ESPERA` durante la transición.
- **Lectura Code 128 que arranca con `Q` en `ESCANEO` (límite ADR 0013):** mitigado en `alLeer` descartando la lectura si `esperaAbierta || ayudaAbierta` ya quedó abierto, con sonido de error y `AVISO_MODAL`.
- **Doble pulsación o race al retomar/pausar:** mitigado con `UPDATE ... WHERE id = ? AND estado = ?` (`RowsAffected == 1` → `409 transicion_invalida`) y bloqueo `enviando` en UI.
- **Respuesta tardía de `GET /api/caja/ticket` al reconectar WS:** mitigado con `ticket.establecerVenta` que incrementa el número de secuencia `lectura`.
- **Filtrado indebido por `turno_id` o `usuario_id` en `Q`:** mitigado filtrando solo por `dispositivo_id` y `estado = 'Pausada'`, cubierto por prueba de integración multi-turno y multi-usuario.
- **Pruebas existentes de teclado:** `frontend/src/teclado/caja.test.ts` (líneas 481 y 484) espera hoy `'no_disponible'` para `'q'` y `'F3'`; se actualiza en esta tarea.
