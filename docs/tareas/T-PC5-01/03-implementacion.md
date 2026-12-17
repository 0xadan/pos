# Implementación — T-PC5-01

## Tanda 2a (ofertas: migración, servicio, adaptadores, rutas del ABM)
- `0039_ofertas.sql`, `ofertas/servicio`, `ofertas/adaptadores/{sqlite,catalogo,usuarios,http}`, rutas en `shared/permisos`, flag `oferta_margen_minimo_pb` (opcional en el archivo: si falta vale 1500, como `fiado_plazo_dias`) y cableado en `cmd/server`.
- Verificación con una `0038_temporal.sql` (`SELECT 1;`) local, ya borrada: sin la 0038 real (entra por merge) el runner rechaza la 0039 y toda prueba con base falla. Con ella, `ofertas`, `permisos` y `migrations -run Oferta` pasan.
- El PIN de oferta bajo el piso se pide siempre (`SiemprePIN`: no vale la exención del Dueño verificado) y el formato se valida antes de `RequierePIN` (sin auditar `PIN_RECHAZADO`).
- Sin `WITHOUT ROWID` en `oferta_item`: el orden de inserción de los ítems importa (primer disparador).
- Las rutas de aviso de caja (`/api/caja/ofertas/aviso*`) están clasificadas en `Permitidas` pero se registran en la tanda 2b (pos).

## Tanda 2b (aplicación en el ticket: pruebas rojas, qa-pruebas)
| Archivo | Pruebas | Rojo por |
| :--- | :--- | :--- |
| `pos/servicio/ofertas_test.go` | `TestCP59_SuprDisparadorQuitaElAjusteDeOferta`, `TestOfertas_VigenciaYEstados`, `TestDevolucion_ConAjusteDeOferta` | no compila: falta `pos/adaptadores/ofertas` y `Servicio.ConOfertas`; con stubs vacíos fallan por aserción (total sin oferta) |
| `cmd/server/ofertas_test.go` | `TestEscenarioOfertaSeAplicaEnCaja`, `TestEscenarioCruzadaConPiso` (incluye CP-59 por HTTP), `TestPermisos_RutasOfertas` | aserción ($3.800 ≠ $3.500) y 404 en las rutas de aviso; `TestPermisos_TodosLosPatronesClasificados` roja hasta registrar las 3 rutas |
| `pos/adaptadores/sqlite/tiene_ajuste_oferta_test.go` | `TestSQLite_TieneAjusteIgnoraAjusteDeOferta_RF60` | aserción: `tiene_ajuste` cuenta el ajuste de oferta |
- El contrato (puerto `Ofertas`, `ConOfertas`, adaptador, rutas de aviso) está al inicio de cada archivo. Con la 0038 temporal local las bases abren.

## Tanda 2b (aplicación en el ticket: implementación)
- `pos/servicio/ofertas.go`: puerto `Ofertas`, `ConOfertas` (nil = sin ofertas), `aplicarOfertas` (anula y agrega ajustes en la misma transacción), `AvisoCruzada` / `MarcarAvisoCruzada`, y el control AD-2 de la devolución (`oferta_incompleta`, antes del PIN, solo con devolución parcial). Se aplica en escanear, pesable, por ID, sumar y Supr; el alta rápida y los ajustes del cajero no reaplican.
- Desvío: `dominio.OfertaTicket` gana `Vigente bool`. Sin él pos no distingue una oferta finalizada o vencida que solo está porque hay líneas suyas (hueco 12) de una vigente, y etiquetaría líneas nuevas con ella. `ConOferta` y `AvisoCruzada` reciben solo las vigentes; `AplicarOfertas`, todas.
- `ofertas/servicio.ParaCaja(ctx, q, id)` (cualquier estado, con precios de hoy) lo usa el adaptador `pos/adaptadores/ofertas`, que traduce `aviso_no_corresponde` al error de pos.
- Rutas de aviso en `pos/adaptadores/http/ofertas.go`; «mostrado» y «aceptado» solo valen si la oferta es el candidato del ticket o ya tiene aviso en esa venta (409 `aviso_no_corresponde`; sin ticket, 404 `sin_ticket`).
- Desvío: las respuestas de «mostrado» y «aceptado» llevan `aviso_id` y también `id` (igual valor): `idDe(t, b, "")` de `cmd/server/ofertas_test.go` lee `id`, no `aviso_id` como dice el contrato. Quitar `id` si qa corrige la prueba.
- Pendiente (prueba, no se cambió): `TestDevolucion_ConAjusteDeOferta/PUT de una oferta con ventas` espera un `*pos/dominio.Error` con código `oferta_con_ventas`, pero `ofs.Modificar` devuelve `*ofertas/dominio.Error` (lo que pide `ofertas/servicio/ofertas_test.go`). Los dos tipos no se pueden satisfacer a la vez; la prueba de pos tiene que mirar el error de ofertas.
- Verde: `pos/adaptadores/sqlite`, `pos/dominio`, `ofertas/...`, `shared/permisos`, `cmd/server -run Oferta|Permisos|Cruzada`, `pos/servicio` salvo lo de arriba. Fuera de esta tarea y rojos en la suite: `cmd/server` `TestRunCreaYMigraLaBase` y `TestRunApagadoOrdenado` (queda `pos.db-wal`, punto 6 pendiente del plan de la corrida) y `fiscal/servicio` `TestCien_CortesOutboxCeroDuplicados` (30 s contra 20 s, corriendo con la suite entera en paralelo).

## Pantalla — tanda 1 y 2: pruebas
Solo archivos de prueba y fixtures. Rojo confirmado con Vitest (falta de módulo `ofertasApi` y `ofertasVista`; `gestion*` fallan por aserción).

| Archivo | Pruebas | Cubre |
| :--- | :--- | :--- |
| `src/lib/ofertasApi.test.ts` (fixture `src/lib/fixtures/oferta.json`, cita `salida.go` y `TestEscenarioNoSeGuardaBajoPiso`/`TestCP60…`) | 10 | mapeo completo de `Oferta`/`evaluacion` (H6), `margen_pb` null, enteros seguros (RNF-12), rutas de listar/alertas/crear/modificar/activar (forzar con pin)/finalizar/simular/`ventasAsociadas` (H2), errores `bajo_piso`, `pin_requerido`, `oferta_solapada`, `oferta_con_ventas`, `oferta_finalizada` con mensaje exacto (CP-58, RN-25) |
| `src/lib/ofertasVista.test.ts` | ~50 | los 7 estados y subtítulos del dibujo `Ofertas`, `textoMargenPb` (con negativos, AD-9), `marca`, `filtrar`, `textoAvisoPiso`, `inicioDiaBA`/`finDiaBA`, `parsearPb` (AD-9), `formNuevo`, `formDesdeOferta`, `cuerpoOferta` de los 4 tipos (4 hamburguesas → 4000, 100 g → 100, fechas sin tocar, margen vacío, «en $» y «en %»), `listoParaSimular`, `filasSimulador` ($420 cruzada, combo estimado $2.300, AD-10 «—»), `modoFicha` (5), forzado AD-4 |
| `src/lib/gestion.test.ts`, `gestion.cajero.test.ts`, `components/gestion/gestion.test.ts` (ajustadas) | +4 | «Ofertas» tras Productos, 3 contadores, contador ámbar, Cajero sin `ofertas` (RN-21, AD-12) |
| `e2e/ayudas.ts` | — | `ofertas` en `PantallaGestionE2E`, `PANTALLAS_GESTION` y `RUTA_GESTION` (`gestion-marco` queda cubierta por el bucle) |
| `e2e/ofertas.spec.ts` | 15 | lista con 7 filas, aviso y contador (CP-60); sin alertas y filtro vacío; vacía y error con «Reintentar»; Cajero y rutas (RN-21, AD-12); OfertaCantidad (HU-11, CP-26, $600, 20,6 %, $3.335); AD-1 doble clic y respuesta perdida; bajo el piso con PIN malo y bueno, $420 sin PIN (CP-58, AD-4, AD-10); AD-5 `/activar` falla; solapada (AD-4); terminar (AD-6, foco en «Cancelar»); con ventas con venta real (O3) y 409 `oferta_con_ventas` por route; CP-60 con compra real (O3); lector RN-15 y AD-6 |

Pendiente de cubrir (anotado): AD-12 «sesión que pasa a Cajero con la ficha abierta» (no hay forma estable de cambiar de operador dentro de gestión en e2e); AD-1 con `sin_conexion` solo en alta; AD-5 con forzado real (el borrador bajo el piso ya devuelve 409 en el alta). `playwright test --list` compila las 21 de `ofertas` + `gestion-marco`; la e2e no se corrió (la pantalla no existe).

## Pantalla — tanda 3: pruebas (caja con ofertas)
Rojo confirmado: `pnpm exec vitest run` de los 3 archivos da 9 fallas (`./cruzadaCaja` no existe; `esAjusteOferta`/`ordenarTicket` no son funciones; `controlesLinea` da `quitar` y no `ninguno`; `ofertaId` sin mapear) y 24 que ya pasaban. `playwright test --list e2e/caja-ofertas.spec.ts` compila (7 pruebas); la e2e no se corrió (no hay código de pantalla).

| Archivo | Pruebas | Cubre |
| :--- | :-: | :--- |
| `src/lib/ticket.test.ts` (+ `fixtures/ticketOferta.json`) | +3 | `ofertaId` en línea y ajuste, importe −30000, total 350000 (CP-26, RF-84); ítem sin oferta; ajuste anulado con cantidad 0 (AD-8) |
| `src/lib/lineaTicket.test.ts` | +9 | `esAjusteOferta`; `ordenarTicket` (filas en el medio, ajuste del cajero no se mueve, dos ofertas, sin mutar, línea ausente, descarta cantidad 0); `controlesLinea` `ninguno` (CP-59, AD-7, AD-8) |
| `src/lib/cruzadaCaja.test.ts` (N, + `fixtures/avisoCruzada.json`) | 18 | cliente `aviso/mostrado/aceptado` (404/409 tal cual, sin reintento); `tarjetaVisible` 6 casos + memoria por venta; `debeMarcarMostrado`; respuesta vieja descartada; `multiplicadorComplemento` (RF-84, CP-61) |
| `e2e/caja-ofertas.spec.ts` (N) | 7 | 1 CP-26 (CajaOferta/1920, sin «Precio de oferta», cobro y `oferta_id`); 2 cruzada pesable (texto del backend, sin sonido, un `mostrado`, 100 g y $1.300, ajuste −$300, total $7.600); 3 ✕/cobro abierto/cliente; 4 CP-59 + AD-2 (doble clic) + AD-7; 5 neto ≤ 0; 6 CP-61 sin internet; 7 DevolucionOferta |

**Contrato verificado en Go (sin tocar backend)**
- Ítem del ticket (`itemVentaSalida`, `http/ticket.go` l. 16): manda `oferta_id` (puntero, `null` sin oferta) e `item_ajustado_id`; la línea y su AJUSTE llevan el mismo `oferta_id`.
- Aviso (`avisoSalida`, `http/ofertas.go`): `{aviso: null | {oferta_id, titulo, texto, descuento_centavos, ya_mostrado, complemento{producto_id, nombre, tipo, plu, cantidad_milesimas}}}`. `mostrado` y `aceptado`: POST `{oferta_id}`, idempotentes, responden `{aviso_id}`.
- AD-3: `GET /api/caja/ticket/codigo/{codigo}` (`consultarCodigo` → `ConsultarCodigoCaja`) corre en `EnLectura` y solo clasifica y busca: no agrega nada al ticket. Sirve para validar `producto_id` contra `aviso.complemento.producto_id`. Con código genérico responde el producto sin PLU; si no coincide, va a la búsqueda.
- AD-8: el ticket en curso solo manda ítems con `cantidad_milesimas > 0` (`leerItemsActivos`); pero `ventaHTTP` de Go ya filtra `Cantidad == 0` porque el detalle de una venta (`GET /api/ventas/{id}`) puede traer ajustes de oferta anulados. Por eso `ordenarTicket` los descarta.
- Mensajes literales (`dominio/ofertas.go`, `servicio/ofertas.go` l. 157): `MsgOfertaNetoCero`, `MsgAjusteOfertaSupr` y el 409 `oferta_incompleta` con el título de la oferta.

**Contrato de código asumido (el plan no da nombres; confirmarlo al implementar)**: `crearClienteCruzada(api)`, `claveAviso(ventaId, ofertaId)` = `"v:o"`, `tarjetaVisible(aviso, ventaId, mostradas: ReadonlySet<string>, cerradas: ReadonlySet<string>, cobroAbierto)`, `debeMarcarMostrado(aviso, ventaId, mostradas)`, `crearConsultaAviso(pedir)` → `consultar()` devuelve `{vigente, aviso}` (falla = sin aviso vigente). Está escrito en la cabecera de `cruzadaCaja.test.ts`.
**Huecos**: el AD-3 (PLU ≠ `producto_id` → búsqueda) y los «dos ofertas/F3-Q con memoria por venta» no tienen e2e (no hay forma estable de forzar un PLU repetido); queda un caso Vitest de memoria por venta en `tarjetaVisible`. Las e2e arman productos y PLU propios (`200 + …`).

## Pantalla — tanda 3: implementación (caja con ofertas)
Resultado: Vitest 157 archivos / 4169 pruebas, eslint y svelte-check limpios (`make test-frontend`). e2e: 30/30 (`caja-ofertas` 7, `caja-ticket` 4, `caja-pesables` 7, `caja-diseno-ticket-almacen` 5, `ajustes-devoluciones` 7).

| Archivo | Cambio |
| :--- | :--- |
| `src/lib/ticket.ts` | `ofertaId` en `ItemTicket` y `oferta_id` en el JSON. |
| `src/lib/lineaTicket.ts` | `esAjusteOferta`, `ordenarTicket` (ajuste pegado a su línea; descarta cantidad 0, AD-8) y `controlesLinea` → `'ninguno'` para el ajuste de oferta. |
| `src/lib/cruzadaCaja.ts` (N) | Cliente del aviso, `claveAviso`, `tarjetaVisible`, `debeMarcarMostrado`, `crearConsultaAviso`, `multiplicadorComplemento`, con los nombres de la cabecera de la prueba. |
| `src/components/caja/TarjetaCruzada.svelte` (N) | Tarjeta azul (info), «Agregar» de 56 px y ✕, sin foco. |
| `src/components/caja/CajaTicket.svelte` | Itera `ordenarTicket`; fila de ajuste de oferta (`data-oferta="true"`, sin cantidad ni insignia ni Quitar, «− $700»); el último agregado nunca es el ajuste. |
| `src/components/caja/CajaColumnaProductos.svelte` | Snippet `cruzada` arriba de «Pagos que no pasaron por la caja». |
| `src/views/CajaPC.svelte` | Efecto del aviso (por venta, firma de ítems, estado y cobro), `mostrado` una vez, ✕, «Agregar» con bloqueo al primer toque (AD-2); NORMAL con multiplicador; PESABLE con `consultarCodigo(plu)` y chequeo de `producto_id` (AD-3), si no coincide o no hay PLU de 3 cifras abre la búsqueda. |
| `src/stores/ticket.svelte.ts` | `agregarProductoPanel(id, multiplicador?)`; selección (flechas, Supr, por defecto) con el orden de `ordenarTicket` y por id (AD-7). |
| `src/stores/entradaCaja.svelte.ts`, `src/components/ModalPesable.svelte` | `gramosIniciales?`: el recuadro arranca «Por peso» con esos gramos (se aplica en `onMount`). |

Desvíos: ninguno de pantalla. Ajustes a pruebas: ninguno. Notas: un PLU fuera de 100–399 (no tecleable) manda a la búsqueda; si el aviso falla o un `mostrado` falla, la caja sigue sin tarjeta/sin error. `ModalDevolucion` sin cambios (solo probado).
