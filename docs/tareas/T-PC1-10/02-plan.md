# Plan — T-PC1-10 Caja I: ticket y escaneo

Estado: **aprobado**

## Resumen (lo que ve el Dueño)
Con el turno de caja abierto, la pantalla **Caja** pasa a operar un ticket en curso: acepta productos por código (`CODIGO_BARRA` y `PRODUCTO.referencia`), multiplicador `N*`, agrupación no consecutiva de escaneos (`RF-60`), códigos con pack (`RF-34`), genéricos `01`–`09` con importe (`CP-01`), contador total de unidades y último ítem destacado en grande (`RF-68`), navegación `↑`/`↓` y borrado/decremento `Supr` auditado (`RN-21`). Si un código no existe, suena una alerta local (`RF-31`), conserva el ticket intacto y ofrece **"Crear producto ahora"** (`CP-02`) para dar de alta el producto con su código en una transacción atómica y sumarlo al ticket. Cada cambio persiste en SQLite (`RF-05`) para recuperarse tras un reinicio o recarga, el módulo `pos` exige turno abierto (`ExigirTurnoAbierto`, `RF-20`) y `contabilidad` conecta el adaptador SQLite real de `VentasRecientes` para *Más usados* (`RF-63`, ADR 0011).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0006_ventas.sql` | nuevo | Tablas `venta` e `item_venta` (`STRICT`, columnas 7.2 + `unidades_por_pack`, 7 estados 7.4, fechas UTC `GLOB`, índices y triggers de solo agregado sin `DELETE`) |
| `backend/migrations/esquema_test.go` | modif. | Actualizar `TestEsquema_TablasStrict` sumando `item_venta` y `venta` |
| `backend/migrations/ventas_test.go` | nuevo | Pruebas de esquema de `0006_ventas.sql` (`0001`–`0005` intactas por sha256, `STRICT`, `CHECK`s, triggers `sin_delete`/`sin_reemplazo` e inmutabilidad) |
| `backend/internal/catalogo/servicio/servicio.go` | modif. | Agregar métodos en `Repositorio` para buscar activos por código de barras/referencia/genérico con su categoría/rubro |
| `backend/internal/catalogo/servicio/productos.go` | modif. | Agregar `CrearProductoConCodigoTx`, `CrearProductoConCodigo` y consultas de lectura para caja (`BuscarActivoPorCodigoBarra`, `BuscarActivoPorReferencia`, `BuscarActivoPorGenerico`) |
| `backend/internal/catalogo/adaptadores/sqlite/productos.go` | modif. | Consultas SQL de búsqueda activa por referencia/genérico y lectura con `rubro_id` |
| `backend/internal/catalogo/adaptadores/sqlite/codigos.go` | modif. | Lectura de código de barras + producto activo con `rubro_id` para caja |
| `backend/internal/contabilidad/adaptadores/sqlite/ventas.go` | modif. | Adaptador SQLite real `Ventas` (`NuevoVentas()`) para `servicio.VentasRecientes` (filtros de `RF-63` / ADR 0011) |
| `backend/internal/contabilidad/adaptadores/sqlite/ventas_test.go` | nuevo | Pruebas de integración SQLite de `VentasRecientes` (ventana, estados, tipos, devueltos y líneas `Supr`) |
| `backend/internal/pos/dominio/errores.go` | nuevo | Errores de dominio con código HTTP/API y mensajes en rioplatense (`ErrSinTurno`, `ErrCodigoInexistente`, etc.) |
| `backend/internal/pos/dominio/estados.go` | nuevo | Los 7 estados de `Venta` (7.4), eventos y tabla de transición `Aplicar` (sin lógica de estados futuros en servicio) |
| `backend/internal/pos/dominio/ticket.go` | nuevo | Entidades `Venta`, `ItemVenta`, `TipoItem`, `OrigenCodigo`, reglas `RN-20`, `N*`, packs `RF-34`, agrupación `RF-60`, costo `RN-17`, contador `RF-68` |
| `backend/internal/pos/dominio/estados_test.go` | nuevo | Pruebas exhaustivas estado × evento de la máquina 7.4 |
| `backend/internal/pos/dominio/ticket_test.go` | nuevo | Pruebas de tabla del dominio (`RN-20`, `RF-34`, `RF-60`, `RF-68` con `PESABLE`, `N*`, `Supr`, `sinfloat`) |
| `backend/internal/pos/servicio/servicio.go` | nuevo | Puertos `Repositorio`, `VerificadorTurno`, `Catalogo`; `Acciones()` (`ITEM_BORRADO`); constructor `Nuevo` |
| `backend/internal/pos/servicio/ticket.go` | nuevo | Casos de uso `TicketEnCurso`, `EscanearCodigo`, `SuprimirItem` (auditado `RN-21`) y `CrearProductoRapidoYAgregar` |
| `backend/internal/pos/servicio/ticket_test.go` | nuevo | Pruebas unitarias y de integración del servicio `pos` con SQLite temporal y adaptadores falsos |
| `backend/internal/pos/adaptadores/sqlite/repositorio.go` | nuevo | Persistencia SQLite de `venta` e `item_venta` (`EnCurso`, `numero_ticket`, `Supr` con `cantidad_milesimas = 0`, `DuenoConPIN`) |
| `backend/internal/pos/adaptadores/catalogo/adaptador.go` | nuevo | Puente `pos/servicio.Catalogo` sobre `*catalogo/servicio.Servicio` (sin que `pos/dominio` ni `pos/servicio` importen `catalogo`) |
| `backend/internal/pos/adaptadores/contabilidad/adaptador.go` | nuevo | Puente `pos/servicio.VerificadorTurno` sobre `*contabilidad/servicio.Servicio` (`ExigirTurnoAbierto`), traduciendo `ErrSinTurno` |
| `backend/internal/pos/adaptadores/falso/adaptadores.go` | nuevo | Adaptadores falsos programables con simulación de fallas para `Catalogo` y `VerificadorTurno` |
| `backend/internal/pos/adaptadores/http/rutas.go` | nuevo | Registro de rutas `/api/caja/ticket*` y mapeo de errores de dominio a HTTP 400/404/409/500 |
| `backend/internal/pos/adaptadores/http/ticket.go` | nuevo | Handlers JSON (`LeerJSON`, importes `*_centavos`, cantidades `*_milesimas`, fechas UTC) |
| `backend/internal/pos/adaptadores/http/ticket_test.go` | nuevo | Pruebas HTTP de handlers `pos` |
| `backend/internal/modulos_test.go` | modif. | Verificar fronteras hexagonales de `pos`, `catalogo` y `contabilidad` (sin imports cruzados prohibidos) |
| `backend/cmd/server/inicio.go` | modif. | Sumar `pos.Acciones()` al catálogo de `auditoria.NuevoServicio` |
| `backend/cmd/server/main.go` | modif. | Conectar `contabilidadsqlite.NuevoVentas()`, construir `pos.Servicio` con `features.AgruparEscaneos` y montar `poshttp.Rutas` |
| `backend/cmd/server/caja_test.go` | modif. | Actualizar `TestVentasRecientes_PendienteT_PC1_10` para exigir el adaptador real y probar *Más usados* con ventas reales |
| `backend/cmd/server/venta_test.go` | nuevo | Pruebas de proceso `run`: sesión 401, `sin_turno` 409, `CP-01`, `CP-02`, auditoría de `Supr`, reinicio del servidor con recuperación `RF-05` |
| `frontend/src/lib/audio.ts` | nuevo | Puerto `ReproductorAudio` + `crearAudioWeb()` (Web Audio API local, offline y compatible con CSP `'self'`) + `crearAudioFalso()` |
| `frontend/src/lib/audio.test.ts` | nuevo | Pruebas Vitest del puerto de audio |
| `frontend/src/lib/dinero.ts` | modif. | Helpers enteros `formatearCantidadEntera` y `parsearMultiplicador` (sin `float`, `parseFloat` ni `.toFixed`) |
| `frontend/src/lib/dinero.test.ts` | modif. | Pruebas Vitest de cantidad y multiplicador entero |
| `frontend/src/lib/ticket.ts` | nuevo | Cliente HTTP de `/api/caja/ticket*` y carga de categorías activas (`/api/categorias`) |
| `frontend/src/lib/ticket.test.ts` | nuevo | Pruebas Vitest del cliente de ticket |
| `frontend/src/stores/ticket.svelte.ts` | nuevo | Store con runas (`$state`/`$derived`) para ticket en curso, selección, destacado, `N*`, alta rápida y recarga |
| `frontend/src/stores/ticket.svelte.test.ts` | nuevo | Pruebas Vitest del store de ticket con `crearAudioFalso()` |
| `frontend/src/teclado/caja.ts` | modif. | Acciones de caja con turno abierto (`↑`, `↓`, `Supr`, `Esc`/`Alt+V`), filtro `[0-9*,.]` y `parsearEntradaCodigo` para `N*` |
| `frontend/src/teclado/caja.test.ts` | modif. | Pruebas Vitest de teclado de caja con turno abierto y modales |
| `frontend/src/components/ModalGenericoImporte.svelte` | nuevo | Modal de importe (`> $0`) para genéricos `01`–`09` (`CP-01`, decisión #1), retención de foco y vista previa en centavos |
| `frontend/src/components/ModalProductoRapido.svelte` | nuevo | Modal "Crear producto ahora" (`CP-02`, decisión #3): Código (precargado), Nombre, Precio (`> $0`), Categoría (`"General"`), Marca y Costo opcionales |
| `frontend/src/views/CajaPC.svelte` | modif. | Mantener `data-testid="resumen-turno"` (`caja-apertura.spec.ts`), integrar campo de código, `N*`, oferta de alta, último ítem destacado + contador `RF-68`, lista `↑`/`↓` + `Supr` y total |
| `frontend/src/App.svelte` | modif. | Recargar el ticket en curso al reconectar WebSocket cuando el turno esté abierto (`RF-05`) |
| `frontend/e2e/caja-ticket.spec.ts` | nuevo | E2E Playwright: `CP-01`, `CP-02`, `Supr`, `↑`/`↓` y recarga de página con ticket recuperado |

## Diseño

### Módulos y fronteras hexagonales (`RNF-07`, `RNF-08`)
- **`pos`**:
  - `pos/dominio`: puro (solo `shared/dinero` y stdlib); prohíbe `net/http`, `database/sql`, `modernc.org/sqlite`, `websocket`, `shared/db`, `shared/auditoria`, `shared/servidor`, `shared/sesion`, `adaptadores`, `catalogo` y `contabilidad`.
  - `pos/servicio`: orquesta transacciones (`shared/db`), reloj (`shared/reloj`), auditoría (`shared/auditoria`), sesión (`shared/sesion`) y flags (`shared/flags.Features.AgruparEscaneos`) usando puertos propios (`Repositorio`, `VerificadorTurno`, `Catalogo`). **No importa** `catalogo`, `contabilidad`, `net/http` ni adaptadores.
  - `pos/adaptadores/sqlite`: implementa `Repositorio`.
  - `pos/adaptadores/catalogo`: único puente hacia `*catalogo/servicio.Servicio`.
  - `pos/adaptadores/contabilidad`: único puente hacia `*contabilidad/servicio.Servicio` (`ExigirTurnoAbierto`).
  - `pos/adaptadores/http`: handlers HTTP JSON bajo `ProtegerOrigen` + `sesion.Exigir`.
  - `pos/adaptadores/falso`: dobles de prueba de `VerificadorTurno` y `Catalogo` con inyección de fallas.
- **`contabilidad`** y **`catalogo`**: ninguno importa `pos` ni se importan entre sí (verificado en `backend/internal/modulos_test.go`).
- **`cmd/server`**: reemplaza `contabilidadsqlite.SinVentas{}` por `contabilidadsqlite.NuevoVentas()`, registra `pos.Acciones()` en `auditoria.NuevoServicio`, arma `pos.Servicio` y monta `poshttp.Rutas`.

### Puertos y adaptadores (real / falso)
| Puerto | Dónde se define | Real | Falso |
| :--- | :--- | :--- | :--- |
| `VentasRecientes` (existente) | `contabilidad/servicio` | `contabilidad/adaptadores/sqlite.Ventas` (`NuevoVentas()`, consulta real sobre `venta` + `item_venta`) | `contabilidad/adaptadores/falso.Ventas` (ya existente) |
| `VerificadorTurno` | `pos/servicio` | `pos/adaptadores/contabilidad` sobre `*contabilidad.Servicio.ExigirTurnoAbierto` | `pos/adaptadores/falso.Turno` |
| `Catalogo` | `pos/servicio` | `pos/adaptadores/catalogo` sobre `*catalogo.Servicio` | `pos/adaptadores/falso.Catalogo` |
| `Repositorio` (POS) | `pos/servicio` | `pos/adaptadores/sqlite.Repositorio` | — (SQLite temporal en `t.TempDir()`) |
| `ReproductorAudio` | `frontend/src/lib/audio.ts` | `crearAudioWeb()` (Web Audio API local, offline y compatible con CSP `'self'`) | `crearAudioFalso()` |

### Datos: migración `backend/migrations/0006_ventas.sql`
- **`venta`** (`STRICT`, solo agregado, `created_at` UTC `GLOB`, sin FK a `cliente` hasta `T-PC1-15`): columnas 7.2, 7 estados de 7.4, `CHECK (total_final_centavos = total_bruto_centavos + ajustes_centavos)`, índice único parcial `venta_en_curso_dispositivo ON venta(dispositivo_id) WHERE estado = 'EnCurso'`, triggers `venta_sin_delete`, `venta_sin_reemplazo`, `venta_inmutable_identidad`, `venta_estado_final`/`venta_confirmada_inmutable`.
- **`item_venta`** (`STRICT`, solo agregado, `created_at` UTC `GLOB`, sin FK a `oferta` hasta `PC-5`): columnas 7.2 + `unidades_por_pack INTEGER NOT NULL DEFAULT 1 CHECK (unidades_por_pack >= 1)`, `CHECK`s por tipo/cantidad, triggers `item_venta_sin_delete`, `item_venta_sin_reemplazo` y `item_venta_solo_curso`.
- **Persistencia de `Supr` sin `DELETE` físico:** con `cantidad_milesimas > 1000` decrementa `1000`; con `cantidad_milesimas <= 1000` actualiza a `cantidad_milesimas = 0, importe_centavos = 0` (permitido solo con `venta.estado = 'EnCurso'`). Toda lectura de ticket activo, totales y `RF-60`/`RF-63` filtra `cantidad_milesimas > 0`.
- **Conexión `VentasRecientes` (`contabilidad/adaptadores/sqlite/ventas.go`):** filtra `v.estado IN ('Confirmada', 'DevueltaParcial')`, `v.fecha_hora >= ? AND v.fecha_hora < ?`, `iv.tipo IN ('PRODUCTO', 'GENERICO', 'PESABLE')`, `iv.producto_id IS NOT NULL`, `iv.cantidad_milesimas > 0`, `iv.devuelto_milesimas < iv.cantidad_milesimas`.

### Estados (7.4)
- `pos/dominio/estados.go` define los 7 estados de 7.4 y tabla de transición `Aplicar`. En `T-PC1-10` el servicio solo crea y opera ventas `EnCurso`.

### Outbox y auditoría
- Sin eventos en `outbox` en esta tarea (`Confirmada` en `T-PC1-16`).
- `Supr` registra `ITEM_BORRADO` en `log_auditoria` en la misma transacción, sin PIN (`RN-21`).

### Reglas de negocio y dinero en `pos`
- Dinero en `dinero.Centavos`, cantidades en `dinero.Milesimas`, cero `float`.
- `ExigirTurnoAbierto` (`RF-20`) en toda operación de ticket (`409 sin_turno`).
- `RN-20`: lectura solo `CODIGO_BARRA`; tecleado `01`–`09` genérico (modal importe), `100`–`399` aviso `no_disponible`, resto `CODIGO_BARRA` → `referencia` → `404 codigo_inexistente`.
- `N*`: enteros positivos `1..1000` para `NORMAL`.
- Packs `RF-34`: sin `precio_pack_centavos` suma `N * U` al precio unitario; con `precio_pack_centavos` agrega 1 línea de pack exacta al centavo (`unidades_por_pack = U`) y suma `U` al contador `RF-68`.
- `RF-60`: agrupa `PRODUCTO` no consecutivo con igual `producto_id`, `precio_unitario_centavos`, `unidades_por_pack`, `oferta_id IS NULL` y sin ajuste asociado, respetando `features.AgruparEscaneos`.
- `RN-17`: congela `costo_unitario_centavos` y `costo_estimado`.
- `CP-02`: alta mínima atómica `CrearProductoConCodigoTx` + agregado al ticket respetando `N*`.

### API (`pos/adaptadores/http`, bajo `ProtegerOrigen` + `sesion.Exigir`)
- `GET /api/caja/ticket`
- `POST /api/caja/ticket/escanear`
- `POST /api/caja/ticket/items/{id}/supr`
- `POST /api/caja/ticket/producto-rapido`

### Frontend (`CajaPC.svelte`, Svelte 5 + runas, sin `float`)
- Preserva `data-testid="resumen-turno"` (`caja-apertura.spec.ts`) y llama `ticket.cargar()` solo con turno `abierto` (`offline.spec.ts`).
- `Esc` cierra modal → cierra `aviso` → limpia `N*`/input/aviso de código inexistente.
- Campo de código `[0-9*,.]`, `N*`, último ítem destacado + contador `RF-68`, tabla `↑`/`↓` + `Supr`, `ModalGenericoImporte`, `ModalProductoRapido`, `ReproductorAudio` Web Audio API.

## Plan de pruebas

Cada archivo de prueba cita los IDs aplicables (`// RF-XX`, `// CP-XX`, etc.) y usa SQLite temporal en `t.TempDir()`, `reloj.Falso` y adaptadores falsos/locales sin red ni rutas fijas ni `time.Sleep`. En total quedan planificadas **62 pruebas**: **41 en Go**, **16 en Vitest** y **5 en Playwright** (4 flujos nuevos + verificación de regresión de la suite existente).

### Migración `0006_ventas.sql` (`backend/migrations`)
| Prueba | Tipo | Cubre (`// ID`) | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestEsquema_TablasStrict` *(modif.)* | integración SQLite | `7.2`, `RNF-14` | `backend/migrations/esquema_test.go` | Suma `item_venta` y `venta` a la lista exacta de tablas y verifica `STRICT = 1` en todas. |
| `TestVentas0006_MigracionesAnterioresIntactas` | integración SQLite | `RNF-14`, `CLAUDE.md` | `backend/migrations/ventas_test.go` | Verifica por `sha256` que `0001`–`0005` no cambiaron y que `0006_ventas.sql` quedó registrada en `schema_migraciones` con su checksum. |
| `TestVentas0006_ColumnasYCheck` | integración SQLite | `7.2`, `7.4`, `RF-34`, `RN-17`, `RNF-12`, `RNF-14` | `backend/migrations/ventas_test.go` | Valida columnas y tipos `STRICT` de `venta` e `item_venta` (incluye `unidades_por_pack >= 1`, `motivo_cancelacion`, sin FKs a `cliente`/`oferta`); prueba los 7 estados de `7.4`, rechazo de estado inválido/minúsculas, `total_final_centavos = total_bruto_centavos + ajustes_centavos`, `CHECK`s por `tipo` (`PRODUCTO`/`GENERICO`/`PESABLE`/`AJUSTE`/`SENA`/`ENVASE`), `cantidad_milesimas >= 0`, `devuelto_milesimas >= 0`, `costo_estimado`/`facturar_manual` `IN (0,1)` y rechazo de decimales/texto. |
| `TestVentas0006_FormatoDeFecha` | tabla / integración SQLite | `RNF-15` | `backend/migrations/ventas_test.go` | Rechaza en `venta.fecha_hora`, `venta.created_at` e `item_venta.created_at` cualquier fecha fuera de `2006-01-02T15:04:05.000Z` (`+00:00`, sin ms o local). |
| `TestVentas0006_SoloUnEnCursoPorDispositivo` | integración SQLite | `RF-05`, `7.2`, `7.4` | `backend/migrations/ventas_test.go` | El índice único parcial `venta_en_curso_dispositivo` rechaza una segunda `venta` `EnCurso` en el mismo dispositivo, pero permite `EnCurso` en otro dispositivo y múltiples `Confirmada`/`Pausada`/`Cancelada` en el mismo. |
| `TestVentas0006_SoloAgregadoEInmutabilidad` | integración SQLite | `7.2`, `7.4`, `RN-21`, `CLAUDE.md` | `backend/migrations/ventas_test.go` | `DELETE`, `INSERT OR REPLACE`, `REPLACE` y `UPSERT` fallan por triggers `sin_delete`/`sin_reemplazo` en `venta` e `item_venta`; en `venta` son inmutables `id`, `numero_ticket`, `turno_id`, `usuario_id`, `dispositivo_id`, `created_at` y los estados finales (`Confirmada`, `Cancelada`, `Anulada`) no retroceden ni cambian totales; `item_venta` solo permite modificar (`Supr` a `0`/decremento) mientras la venta está `EnCurso` (`item_venta_solo_curso`), nunca en `Confirmada`. |
| `TestVentas0006_ReemplazoBloqueadoSinRecursiveTriggers` | integración SQLite | `7.2`, `RNF-14`, `CLAUDE.md` | `backend/migrations/ventas_test.go` | Abre conexión cruda con `PRAGMA recursive_triggers = 0` y comprueba que `INSERT OR REPLACE`/`REPLACE`/`UPDATE OR REPLACE` sobre `venta` (inclusive nuevo `id` `EnCurso` del mismo dispositivo) e `item_venta` quedan bloqueados sin borrar filas existentes. |

### Adaptador real `VentasRecientes` (`backend/internal/contabilidad/adaptadores/sqlite`)
| Prueba | Tipo | Cubre (`// ID`) | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestVentasRecientes_VentanaYEstados_RF63` | integración SQLite | `RF-63`, `7.4`, `ADR 0011`, `RNF-15` | `backend/internal/contabilidad/adaptadores/sqlite/ventas_test.go` | Ventana móvil `[desde, hasta)` (`desde` entra, `desde - 1 ms` no; `hasta` no entra, `hasta - 1 ms` entra); incluye solo `Confirmada` y `DevueltaParcial` y excluye `EnCurso`, `Pausada`, `Cancelada`, `EsperandoPago` y `Anulada`. |
| `TestVentasRecientes_FiltrosDeItemsYSupr_RF63` | integración SQLite | `RF-63`, `ADR 0011`, `7.2` | `backend/internal/contabilidad/adaptadores/sqlite/ventas_test.go` | Incluye `PRODUCTO`/`GENERICO`/`PESABLE` con `producto_id IS NOT NULL`, `cantidad_milesimas > 0` y `devuelto_milesimas < cantidad_milesimas` (parcialmente devueltos entran); excluye `AJUSTE`/`SENA`/`ENVASE`, `producto_id IS NULL`, ítems puestos en `0` por `Supr` e ítems devueltos por completo (`devuelto_milesimas == cantidad_milesimas`); devuelve filas sin agrupar (`VentaID`, `ProductoID`, `Fecha`). |
| `TestVentasRecientes_IntegradoConAbrirTurno_RF63` | integración SQLite | `RF-63`, `RF-20`, `ADR 0011` | `backend/internal/contabilidad/adaptadores/sqlite/ventas_test.go` | Conecta `sqlite.NuevoVentas()` al servicio real de `contabilidad`: `AbrirTurno` rankea por `COUNT(DISTINCT venta_id)` sobre `venta`/`item_venta` reales y rellena sin repetir con genéricos y pesables. |

### Dominio `pos` (`backend/internal/pos/dominio`, puras)
| Prueba | Tipo | Cubre (`// ID`) | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestVenta_MaquinaEstados74` | tabla | `7.4`, `RNF-08` | `backend/internal/pos/dominio/estados_test.go` | Matriz exhaustiva estado × evento para los 7 estados de `7.4` (`EnCurso`, `Pausada`, `Cancelada`, `EsperandoPago`, `Confirmada`, `DevueltaParcial`, `Anulada`): acepta todas las transiciones válidas del diagrama y rechaza toda transición ilegal sin mutar el estado. |
| `TestClasificarCodigo_RN20` | tabla | `RN-20`, `RF-01`, `RF-28`, `RF-59` | `backend/internal/pos/dominio/ticket_test.go` | Origen `lector`: siempre busca en `CODIGO_BARRA` sin interpretar `01`–`09` ni `100`–`399`; origen `teclado`: `"01"`–`"09"` (2 dígitos exactos) → genérico (`"1"`, `"00"`, `"10"`, `"001"` no), `"100"`–`"399"` (3 dígitos) → PLU reservado (`"099"`, `"400"` no), resto → `CODIGO_BARRA` → `referencia`; rechaza vacío o inválido. |
| `TestValidarMultiplicador_N` | tabla | `RF-27`, `Sección 5`, `RNF-12` | `backend/internal/pos/dominio/ticket_test.go` | Acepta enteros `1..1000`; rechaza `0`, negativos (`-1`, `-5`), `1001` y fraccionarios para `NORMAL`. |
| `TestAgregarProducto_PacksRF34` | tabla | `RF-34`, `RF-60`, `RF-68`, `RNF-12` | `backend/internal/pos/dominio/ticket_test.go` | Pack sin `precio_pack_centavos` suma `N × unidades_por_pack` al precio unitario; pack con `precio_pack_centavos` (ej. 6 u. por `$5.000` con unitario `$1.000`) agrega 1 línea exacta al centavo (`unidades_por_pack = 6`, `importe = 500000`, sin dividir ni perder $2), `2*` sobre el pack suma `12` unidades al contador `RF-68`; no agrupa pack con unidad suelta de otro precio pero sí dos escaneos del mismo pack. |
| `TestAgruparEscaneos_RF60_CP01` | tabla | `RF-60`, `CP-01`, `HU-01 @PC-1`, `10.5`, `RNF-12` | `backend/internal/pos/dominio/ticket_test.go` | `3*` + EAN + `02` (`Pan $1.500`) + mismo EAN → una sola línea `x4` + `Pan $1.500` aunque no sean consecutivos; con `agrupar_escaneos = false` no agrupa; no agrupa precios distintos, `oferta_id != nil`, ajuste asociado, `GENERICO`, `PESABLE` ni filas suprimidas (`cantidad_milesimas = 0`). |
| `TestContadorUnidadesYDestacado_RF68_HU18` | tabla | `RF-68`, `@PC-1 HU-18` | `backend/internal/pos/dominio/ticket_test.go` | `NORMAL` suma unidades (y `unidades_por_pack` por pack); `PESABLE` (ej. `Jamón cocido 0,250 kg` + `Coca-Cola x3` = `4` unidades, literal `HU-18`) y `GENERICO` suman `1` por línea; `UltimoItemID` apunta al último agregado/incrementado y retrocede al anterior activo al suprimir a `0` (o `nil` si queda vacío). |
| `TestSuprimirItem_Dominio` | tabla | `RF-05`, `RN-21`, `Sección 5`, `7.2` | `backend/internal/pos/dominio/ticket_test.go` | `Supr` en `x4` baja a `x3` recalculando totales; en `x1` (o pack/genérico) pone `cantidad_milesimas = 0`, `importe_centavos = 0` sin borrar la línea; suprimir la última línea deja la venta `EnCurso` vacía en `$0`; error si no existe o ya está en `0`. |
| `TestCostoCongelado_RN17` | tabla | `RN-17` | `backend/internal/pos/dominio/ticket_test.go` | Congela `costo_unitario_centavos` y `costo_estimado` (`true` si costo estimado / sin costo real, `false` si `CostoReal`). |
| `TestPosDominio_SinFloat_RNF12` | tabla | `RNF-12` | `backend/internal/pos/dominio/ticket_test.go` | Inspección AST de todos los `.go` de producción en `pos/dominio`: prohíbe `float32`, `float64`, literales flotantes e identificadores `Float`. |

### Servicio `pos` (`backend/internal/pos/servicio`, integración con SQLite temporal + `reloj.Falso`)
| Prueba | Tipo | Cubre (`// ID`) | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestTicket_SinTurnoRechazaTodo_RF20` | integración SQLite | `RF-20`, `ADR 0011` | `backend/internal/pos/servicio/ticket_test.go` | Sin turno abierto (ni con turno `CERRADO`), `TicketEnCurso`, `EscanearCodigo`, `SuprimirItem` y `CrearProductoRapidoYAgregar` devuelven `ErrSinTurno` sin escribir en `venta`, `item_venta`, `producto` ni `log_auditoria`. |
| `TestTicket_EscanearCP01_AgrupacionYGenerico` | integración SQLite | `CP-01`, `RF-01`, `RF-05`, `RF-28`, `RF-59`, `RF-60`, `RF-68`, `RN-05`, `RN-17`, `RN-20`, `RNF-15`, `HU-01 @PC-1` | `backend/internal/pos/servicio/ticket_test.go` | Ejecuta `3*` EAN + `02` (`$1.500`) + EAN con `catalogo` y `contabilidad` reales: crea `venta` `EnCurso` (`turno_id`, `numero_ticket`, fechas UTC del `reloj.Falso`), línea `x4` + `Pan $1.500`, contador `5`, costos congelados, sin validar/descontar stock (`RN-05`); valida también `agrupar_escaneos = false`. |
| `TestTicket_EscanearRN20_OrdenYProductosDeBaja` | integración SQLite | `RN-20`, `RF-01`, `RF-28`, `RF-59` | `backend/internal/pos/servicio/ticket_test.go` | `lector` busca solo en `CODIGO_BARRA` activo; `teclado` resuelve `01`–`09` (exige importe `> 0`), `100`–`399` (`no_disponible` sin alta rápida), `CODIGO_BARRA` activo y luego `PRODUCTO.referencia` activo; producto dado de baja (`activo = 0`) da `ErrCodigoInexistente`. |
| `TestTicket_EscanearPackRF34` | integración SQLite | `RF-34`, `RF-68`, `RNF-12` | `backend/internal/pos/servicio/ticket_test.go` | Pack sin `precio_pack_centavos` suma `U` unidades al precio unitario; pack con `precio_pack_centavos` crea línea exacta al centavo y suma `N × U` en el contador `RF-68`. |
| `TestTicket_CodigoInexistenteConservaTicket_CP02` | integración SQLite | `CP-02`, `RN-20`, `HU-01 @PC-1` | `backend/internal/pos/servicio/ticket_test.go` | Con un ticket en curso cargado, escanear un código inexistente devuelve `ErrCodigoInexistente` dejando ticket, ítems y totales intactos. |
| `TestTicket_CrearProductoRapidoYAgregar_CP02` | integración SQLite | `CP-02`, `RF-01`, `RF-05`, `RN-17`, `RNF-14` | `backend/internal/pos/servicio/ticket_test.go` | Alta mínima atómica (`CrearProductoConCodigoTx`) de producto + código con categoría `"General"` (y marca/costo opcionales) y agregado al ticket respetando `N*` (`3*`) en una sola transacción (sin deadlock con `MaxOpenConns = 1`); prueba rollback completo ante falla en alta o en ticket. |
| `TestTicket_SuprimirItemAuditado_RN21` | integración SQLite | `RF-46`, `RN-21`, `RF-05`, `Sección 5`, `7.2` | `backend/internal/pos/servicio/ticket_test.go` | `Supr` decrementa `x4 → x3` y con `x1` deja `cantidad_milesimas = 0`, `importe_centavos = 0` (sin `DELETE` físico), registrando `ITEM_BORRADO` en `log_auditoria` en la misma transacción (sin PIN, usuario Dueño, dispositivo de sesión); última línea deja venta `EnCurso` en `$0`; reescanear crea nueva línea; rollback si falla auditoría. |
| `TestTicket_InmutabilidadTrasCambioEnCatalogo` | integración SQLite | `7.2`, `RN-17` | `backend/internal/pos/servicio/ticket_test.go` | Modificar precio, nombre o costo en `catalogo` luego de escanear no cambia los datos congelados del `item_venta` guardado. |
| `TestTicket_PersistenciaYRecuperacionPorDispositivo_RF05` | integración SQLite | `RF-05`, `7.2`, `RNF-03` | `backend/internal/pos/servicio/ticket_test.go` | Una nueva instancia de `Servicio` sobre la misma base recupera el ticket `EnCurso` del dispositivo con sus ítems activos (excluyendo filas en `0`), contador, último destacado y totales; un segundo dispositivo opera otro ticket sin colisión. |
| `TestPosServicio_SinFloat_RNF12` | tabla | `RNF-12` | `backend/internal/pos/servicio/ticket_test.go` | Inspección AST de los `.go` de producción en `pos/servicio` prohibiendo `float32`/`float64`/literales flotantes. |

### HTTP `pos` (`backend/internal/pos/adaptadores/http`, `httptest`)
| Prueba | Tipo | Cubre (`// ID`) | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestRutasTicket_SinSesionYOrigenAjeno` | HTTP | `RNF-04`, `ADR 0010`, `10.1` | `backend/internal/pos/adaptadores/http/ticket_test.go` | Las 4 rutas (`/api/caja/ticket`, `/escanear`, `/items/{id}/supr`, `/producto-rapido`) devuelven `401 sin_sesion` sin cookie y `403` con `Origin` ajeno. |
| `TestRutasTicket_MetodoIncorrecto` | HTTP | `10.1` | `backend/internal/pos/adaptadores/http/ticket_test.go` | Métodos HTTP inválidos sobre las rutas del ticket devuelven `405`. |
| `TestGetTicket_SinTurnoYConTicket` | HTTP | `RF-20`, `RF-05`, `RF-68`, `RNF-12`, `RNF-15` | `backend/internal/pos/adaptadores/http/ticket_test.go` | Sin turno `409 sin_turno`; sin ticket `200 {"venta":null}`; con ticket `200` devolviendo enteros `*_centavos`, `*_milesimas`, `unidades`, `ultimo_item_id`, fechas RFC 3339 UTC `...000Z` y sin secretos ni decimales. |
| `TestPostEscanear_CodigosEstadoYValidacion` | HTTP | `CP-01`, `CP-02`, `RF-01`, `RF-20`, `RN-20`, `RNF-12` | `backend/internal/pos/adaptadores/http/ticket_test.go` | `200` con ticket actualizado; tabla `400 datos_invalidos` (JSON roto, campos desconocidos, multiplicador `0`/`-1`/`1001`, origen inválido, decimal JSON, genérico sin importe o `<= 0`); `404 codigo_inexistente`; `409 sin_turno`; `409 no_disponible` para `100`–`399`. |
| `TestPostSuprimirItem_200YErrores` | HTTP | `RF-20`, `RN-21`, `Sección 5` | `backend/internal/pos/adaptadores/http/ticket_test.go` | `200` con ticket actualizado; `400 datos_invalidos` con `{id}` no numérico/`<= 0`; `404 no_existe` si el ítem no pertenece al ticket en curso; `409 sin_turno` sin turno. |
| `TestPostProductoRapido_201YValidacion` | HTTP | `CP-02`, `RF-01`, `RNF-12` | `backend/internal/pos/adaptadores/http/ticket_test.go` | `201` con `{venta, producto}` al dar de alta y sumar al ticket; `400 datos_invalidos` con precio `<= 0`, nombre vacío o categoría inexistente; `409` si el código ya existe; `409 sin_turno` sin turno. |

### Fronteras hexagonales, armado y proceso (`backend/internal/modulos_test.go`, `backend/cmd/server`)
| Prueba | Tipo | Cubre (`// ID`) | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestPos_DominioSinInfraestructura` | contrato | `RNF-07`, `RNF-08`, `CLAUDE.md` | `backend/internal/modulos_test.go` | `pos/dominio` no importa infraestructura, adaptadores, `catalogo` ni `contabilidad`; `pos/servicio` no importa `net/http`, `modernc.org/`, adaptadores, `catalogo` ni `contabilidad`. |
| `TestCatalogoYContabilidad_NoImportanPos` | contrato | `RNF-07`, `RNF-08` | `backend/internal/modulos_test.go` | Ningún paquete de `catalogo` ni `contabilidad` (incluyendo pruebas) importa `pos`. |
| `TestVentasRecientes_PendienteT_PC1_10` *(actualizada)* | proceso | `RF-63`, `ADR 0011` | `backend/cmd/server/caja_test.go` | Exige que `cmd/server` cablee `contabilidadsqlite.NuevoVentas()` en lugar de `SinVentas{}`; siembra ventas `Confirmada`/`DevueltaParcial` (excluyendo `AJUSTE`, ítems en `0` por `Supr` e ítems devueltos por completo) y verifica el ranking real en `GET /api/caja/turno/mas-usados`. |
| `TestRun_RutasTicketMontadasYExigeTurno` | proceso | `RF-20`, `RNF-04`, `ADR 0010` | `backend/cmd/server/venta_test.go` | Binario/proceso `run` real: `401 sin_sesion` sin cookie y `403` con Origin ajeno en `/api/caja/ticket*`; con sesión y sin turno `409 sin_turno`; tras `POST /api/caja/turno/apertura` habilita las rutas de ticket. |
| `TestRun_TicketCP01_CP02_AuditoriaSupr_Y_Reinicio` | proceso | `CP-01`, `CP-02`, `RF-01`, `RF-05`, `RF-34`, `RF-46`, `RF-60`, `RF-68`, `RN-20`, `RN-21`, `RNF-01`, `RNF-03` | `backend/cmd/server/venta_test.go` | Flujo completo contra `run`: siembra producto normal y pack (`RF-34`), ejecuta `CP-01` (`3*` + EAN + `02` `$1.500` + EAN), `CP-02` (código inexistente `404` + alta rápida con `N*`), `Supr` (auditoría `ITEM_BORRADO` registrada en `inicio.go`), **apaga y reinicia el servidor** sobre la misma carpeta, y verifica que `GET /api/caja/ticket` recupera el ticket `EnCurso` intacto. |
| `TestRun_AgruparEscaneosFlag` | proceso | `RF-60`, `10.5`, `RNF-10` | `backend/cmd/server/venta_test.go` | Con `agrupar_escaneos: false` en `features.json`, `run` real crea líneas separadas al escanear el mismo producto dos veces. |

### Frontend — Vitest (`frontend/src`)
| Prueba | Tipo | Cubre (`// ID`) | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `audio: crearAudioFalso registra error y ok` | Vitest | `RF-31`, `RNF-03` | `frontend/src/lib/audio.test.ts` | Verifica que `crearAudioFalso()` cuenta/registra llamadas `error()` y `ok()` sin `AudioContext` ni red. |
| `audio: crearAudioWeb usa AudioContext local y tolera ausencia` | Vitest | `RF-31`, `RNF-03` | `frontend/src/lib/audio.test.ts` | Usa `AudioContext` en memoria (sin `fetch` ni URLs) y no lanza error si el navegador bloquea o carece de audio. |
| `parsearMultiplicador: enteros positivos 1..1000` | Vitest | `RF-27`, `Sección 5`, `RNF-12` | `frontend/src/lib/dinero.test.ts` | Acepta `"1"`, `"3"`, `"1000"`, con espacios; rechaza `""`, `"0"`, `"-2"`, `"1001"`, `"0,5"`, `"1.5"`, `"abc"` y desbordes. |
| `formatearCantidadEntera: milésimas enteras sin float` | Vitest | `RF-68`, `RNF-12` | `frontend/src/lib/dinero.test.ts` | Formatea enteros (`1000 → "1"`, `4000 → "4"`) y milésimas (`250 → "0,250 kg"`) con aritmética entera. |
| `dinero.ts sin aritmética de punto flotante` *(actualizada)* | Vitest | `RNF-12` | `frontend/src/lib/dinero.test.ts` | Verifica que tampoco los helpers nuevos usen `parseFloat`, `toFixed`, `Math.round` ni `Number.parseFloat`. |
| `ticket API: GET /api/caja/ticket nulo y activo` | Vitest | `RF-05`, `RF-68`, `RNF-12` | `frontend/src/lib/ticket.test.ts` | Mapea `{venta: null}` y venta activa con `*_centavos`, `*_milesimas`, `unidades` y `ultimo_item_id`. |
| `ticket API: POST escanear, supr y producto-rapido` | Vitest | `CP-01`, `CP-02`, `RF-01`, `RF-20`, `RN-20`, `RN-21`, `RNF-12` | `frontend/src/lib/ticket.test.ts` | Envía payloads JSON enteros; traduce `404 codigo_inexistente`, `409 sin_turno`, `409 no_disponible` y `400 datos_invalidos` a `ErrorApi`; un error de red no reintenta el `POST`. |
| `ticket API: listarCategoriasActivas` | Vitest | `RF-01`, `CP-02` | `frontend/src/lib/ticket.test.ts` | Consulta `/api/categorias` y devuelve categorías activas para preseleccionar `"General"`. |
| `teclado caja: ↑, ↓, Supr, Enter y prioridad de Esc con turno abierto` | Vitest | `RF-27`, `Sección 5` | `frontend/src/teclado/caja.test.ts` | Con turno `abierto`: `ArrowUp`/`ArrowDown` navegan, `Delete` suprime, `Enter` envía código si hay entrada; `Esc` prioriza modal → aviso → limpiar `N*`/input/aviso inexistente; `f` ignorada con turno abierto. |
| `teclado caja: filtro de campo de código [0-9*,.]` | Vitest | `RF-27`, `Sección 5` | `frontend/src/teclado/caja.test.ts` | Acepta solo dígitos, `*`, `,` y `.`; rechaza letras (`a`, `f`), `+`, `-` y símbolos. |
| `teclado caja: parsearEntradaCodigo (N* y código)` | Vitest | `CP-01`, `RF-27`, `Sección 5`, `RNF-12` | `frontend/src/teclado/caja.test.ts` | `"3*7790895000997"` → `{ multiplicador: 3, codigo: "7790895000997" }`, `"02"` → `{ multiplicador: 1, codigo: "02" }`; rechaza `"0*123"`, `"1001*123"`, `"0,5*123"` y `"3*"`. |
| `teclado caja: modales producto rápido y genérico aíslan comandos` | Vitest | `RF-01`, `RN-15`, `CP-02` | `frontend/src/teclado/caja.test.ts` | Con `modalAbierto: true`, `f`, `a`, `m`, `Delete`, `ArrowUp` y `ArrowDown` devuelven `ninguna` (van al input); `Esc` y `Alt+V` cancelan salvo si `enviando === true`. |
| `ticket store: carga solo con turno abierto y recarga al reconectar WS` | Vitest | `RF-05`, `RF-20`, `RNF-03` | `frontend/src/stores/ticket.svelte.test.ts` | No pide `GET /api/caja/ticket` con turno `sin_turno`/`cargando`/`error` (compatibilidad con `offline.spec.ts`); sí carga al abrir turno y recarga al pasar WS a `conectado`. |
| `ticket store: flujo CP-01, destacado, unidades y ↑/↓` | Vitest | `CP-01`, `RF-28`, `RF-60`, `RF-68`, `RN-20` | `frontend/src/stores/ticket.svelte.test.ts` | `3*` + EAN + `02` (abre `ModalGenericoImporte`, confirma `$1.500`) + mismo EAN → línea `x4`, contador `5`, destacado en último ítem y navegación `↑`/`↓`. |
| `ticket store: CP-02 código inexistente dispara audio error, conserva ticket y abre alta rápida` | Vitest | `CP-02`, `RF-01`, `RF-31`, `RN-20` | `frontend/src/stores/ticket.svelte.test.ts` | Con `crearAudioFalso()`: `404 codigo_inexistente` dispara `audio.error()`, conserva el ticket intacto, precarga código y categoría `"General"` en alta rápida y al guardar aplica el `N*` pendiente limpiando `N*`/input. |
| `ticket store: Supr actualiza ticket, reajusta selección y limpia al quedar vacío` | Vitest | `RF-05`, `RF-68`, `RN-21` | `frontend/src/stores/ticket.svelte.test.ts` | Decrementa `x4 → x3` conservando selección; al eliminar la última unidad reajusta la selección a la línea vecina o `null` si queda vacío. |

### Frontend — E2E Playwright (`frontend/e2e`, `make test-e2e`)
| Prueba | Tipo | Cubre (`// ID`) | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `ticket: CP-01 multiplicador 3*, genérico 02 y agrupación no consecutiva en < 300 ms` | Playwright | `CP-01`, `RF-01`, `RF-28`, `RF-59`, `RF-60`, `RF-68`, `RNF-01`, `HU-01 @PC-1` | `frontend/e2e/caja-ticket.spec.ts` | Asegura turno abierto de forma idempotente (compatible con `caja-apertura.spec.ts` antes en la corrida y también al correr aislada), mantiene visible `data-testid="resumen-turno"`, siembra producto normal (`Coca-Cola 2.25L` `$1.500`) por API; ingresa `3*` + EAN + `Enter`, `02` + `Enter` (`ModalGenericoImporte` → `1500` + `Enter`), y mismo EAN + `Enter` → verifica línea única `x4` (`$6.000`) + `Pan $1.500`, último ítem destacado en grande, contador `5` unidades, total `$7.500` y `< 300 ms` por acción. |
| `ticket: CP-02 código inexistente, alerta sonora, ticket intacto y Crear producto ahora` | Playwright | `CP-02`, `RF-01`, `RF-31`, `RN-15`, `RN-20`, `HU-01 @PC-1` | `frontend/e2e/caja-ticket.spec.ts` | Con ticket activo, ingresa código inexistente + `Enter`: verifica alerta/oferta "Crear producto ahora" conservando las líneas previas intactas y reproducción local de audio sin errores de consola; abre el modal (código precargado, categoría `"General"` preseleccionada), escribe letras `f`, `a`, `m` verificando que van al campo y no disparan atajos ni tocan el ticket, completa nombre y precio `> $0` y confirma → crea producto y lo suma al ticket (y valida cancelar con `Esc`/`Alt+V`). |
| `ticket: código reservado 100-399 avisa próxima versión sin borrar ticket` | Playwright | `RN-20`, `RF-01` | `frontend/e2e/caja-ticket.spec.ts` | Teclear `101` + `Enter` muestra aviso corto de próxima versión (cerrable con `Esc`), sin abrir "Crear producto ahora" y conservando el ticket intacto. |
| `ticket: ↑/↓, Supr y persistencia tras recarga de página (RF-05)` | Playwright | `RF-05`, `RF-27`, `RF-68`, `Sección 5`, `RNF-03` | `frontend/e2e/caja-ticket.spec.ts` | Navega líneas con `ArrowUp`/`ArrowDown`, suprime con `Delete` (`x4 → x3`, y `x1` desaparece), recarga con `page.reload()` y verifica tras reconectar que el ticket `EnCurso` conserva sus líneas, contador y total exactos. |
| `regresión caja-apertura.spec.ts, offline.spec.ts y suite E2E existente` | Playwright (regresión) | `RF-20`, `RNF-03`, `RNF-16`, `T-PC1-08`, `T-PC1-09` | `frontend/e2e/caja-apertura.spec.ts`, `frontend/e2e/offline.spec.ts`, `frontend/e2e/*.spec.ts` | Corre `make test-e2e` completo validando `caja-apertura.spec.ts` (`data-testid="resumen-turno"`, `Esc` sobre `aviso`), `offline.spec.ts` (0 peticiones externas, 0 violaciones CSP, 0 `console.error`), `teclas.spec.ts`, `emparejar.spec.ts`, `conexion.spec.ts` y `prueba-ram.spec.ts`. |

> **Nota sobre `catalogo` (`CrearProductoConCodigoTx` y búsquedas activas):** si el arquitecto decide agregar pruebas unitarias directas del paquete `catalogo`, se pueden sumar a `backend/internal/catalogo/servicio/productos_test.go`; igualmente quedan cubiertas de extremo a extremo por las pruebas de integración de `pos/servicio` y de proceso en `cmd/server`.

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`, `python3 scripts/agentes/guardarrailes.py --base 76f2c88ef090b294c8f03c8ad19272459c353db4`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-10`.
- Criterio manual para el Dueño: abrir la caja con `F`, teclear `3*` + código EAN, luego `02` + `Enter` + `$1500`, luego el mismo EAN (`x4` en una sola línea, último ítem destacado y contador de unidades); probar código inexistente → alerta sonora + "Crear producto ahora" conservando el ticket; probar `↑`/`↓` y `Supr`; reiniciar servidor/recargar navegador y verificar que el ticket en curso sigue intacto.
- [Persona]: no aplica.

## Decisiones
- **ADR necesarios:** `docs/decisiones/0012-ventas-ticket-escaneo.md` (en F6).
- **Propuestas al documento maestro:** opcionalmente sumar `int unidades_por_pack` a `ITEM_VENTA` en 7.2 (sin editar `docs/analisis-funcional.md`).
- **Dependencias nuevas:** ninguna.

## Revisores previstos
`revisor-alcance`, `revisor-dinero`, `revisor-datos`, `revisor-caja`, `revisor-seguridad`, `verificador`.

## Fuera de alcance
- Modos formales Escaneo / Búsqueda / Modal, `config/atajos.json`, ayuda `H`, detección de ráfaga del lector (`T-PC1-11`).
- Panel lateral derecho, `Alt+1`…`Alt+5`, botones de genéricos, pesables `100`–`399` (`T-PC1-12`).
- Búsqueda `A`/`M`/`B` y consultor `V` (`T-PC1-13`), tickets en espera `F3`/`Q` (`T-PC1-14`), clientes (`T-PC1-15`), cobro/outbox (`T-PC1-16`), impresora (`T-PC1-17`), cierres (`T-PC1-18`), ajustes/devoluciones (`T-PC1-19`).

## Riesgos
- Romper `caja-apertura.spec.ts` u `offline.spec.ts` → mitigado preservando `resumen-turno`, `Esc` sobre `aviso` y cargando ticket solo con turno abierto.
- Interbloqueo en SQLite (`MaxOpenConns = 1`) → mitigado con `CrearProductoConCodigoTx` sobre `db.Ejecutor`.
- Desbordar alcance hacia `T-PC1-11` o `T-PC1-12` → mitigado acotando teclas y avisando en `100`–`399`.
