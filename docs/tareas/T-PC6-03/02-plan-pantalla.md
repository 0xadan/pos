# Plan de pantalla — T-PC6-03 Agenda de proveedores (modo frontend)

Diseño aprobado por el Dueño (2026-12-16; `diseno.md`, 33 artboards). Mandan los dibujos de Almacén del mismo nombre en `../pos-rediseno/almacen/project/` (ADR 0076; los 33 existen); los PNG de Mostrador (`../pos-rediseno/bocetos/T-PC6-03/render/`) solo de referencia. Contrato: `02-plan.md` → «Contrato de la API». **Sin cambios de backend, sin teclas nuevas, sin migración, ADR ni propuesta.** Zonas: `pantalla-compras`, `pantalla-agenda`, `pantalla-panel-control` (aviso) y la barra de gestión (contador).

## Rutas (subpáginas de Compras; nada nuevo en `App.svelte`)
- `#/compras/reposicion/agenda` agenda · `#/compras/reposicion/agenda/cerrados` pagos cerrados · `#/compras/reposicion/pedidos/nuevo/<proveedorId>` borrador vacío (ver «Armar pedido»). `subvista()` suma `agenda`, `pagos-cerrados` y `pedido-nuevo`; un id inválido vuelve a la lista.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `lib/agendaApi.ts` (+test) | N | `pagos({estado, proveedorId, limite:500})`, `pago(id)`, `crearPago(cuerpo)` (201/200), `pagado(id)`, `anularPago(id)` (cuerpo `{}`), `avisos()`, `comparacion(pedidoId)`, `recibido(id)`, `anularPedido(id)` (devuelven `Pedido` con el mapeo de `reposicionApi`). camelCase, validación estricta (`situacion`, `nivel`, enteros), `ErrorApi` con el código. |
| `lib/agendaVista.ts` (+test) | N | Lógica pura (abajo). |
| `lib/reposicionVista.ts` (+test) | M | `subvista` (3 rutas nuevas); `estadoDeChip` suma «Recibidos»/«Anulados». |
| `lib/comprasApi.ts`, `lib/compra.ts` (+test) | M | `Compra.pedidoId`; `Borrador.pedidoId` (def. `null`); `pedidoCompra` manda `pedido_id`; `esLaMismaCompra` compara `pedidoId`. |
| `lib/boleta.ts` (+test) | M | `EstadoBoleta.pedidoId`; `cambiarProveedor` lo vuelve a `null`; `pedido_id` en el cuerpo de confirmar y en la comparación de «misma compra». |
| `lib/gestion.ts` (+test) | M | `ContadorNav` suma `'pagos'` (ámbar) en el ítem «Compras». |
| `stores/pagosAvisos.svelte.ts` (+test) | N | Como `ofertasAlertas`: `cargar()` descarta respuestas viejas, si falla queda lo último sin avisar; `avisos`, `cantidad`. Lo carga `MarcoGestion` solo con rol `DUENO`; se recarga tras alta, pagado o anular. |
| `components/gestion/MarcoGestion.svelte`, `BarraGestion.svelte` | M | Contador `pagos` = `pagosAvisos.cantidad` (con 0 no se ve). |
| `components/compras/agenda/Agenda.svelte` | N | Agenda (tabla con filas de grupo). |
| `…/agenda/ModalPagoNuevo.svelte` | N | «Anotar pago» con `TecladoNumerico` y `CampoGrande` (patrón `ModalPagoProveedor`). |
| `…/agenda/ModalConfirmarPago.svelte` | N | Pagado y Anular (una variante por prop). |
| `…/agenda/PagosCerrados.svelte` | N | Historial de pagos. |
| `…/agenda/AvisosPagos.svelte` | N | Líneas de aviso con «Ver agenda» (Compras y Control). |
| `…/reposicion/ComparacionPedido.svelte` | N | Tabla «Producto · Pedido · Recibido · Diferencia» (pedido y compra guardada). |
| `…/reposicion/ModalCerrarPedido.svelte` | N | Recibir y Anular pedido. |
| `…/reposicion/PedidoNuevo.svelte` | N | Borrador vacío con buscador (sin POST hasta el primer producto). |
| `…/compras/SelectorPedido.svelte` | N | Cuarto campo «Pedido» (manual y boleta). |
| `…/reposicion/Reposicion.svelte`, `ReposicionLista.svelte`, `PedidoPantalla.svelte`, `PedidoEnviado.svelte`, `PedidosLista.svelte` | M | Botón «Agenda», enrutado, estados RECIBIDO/ANULADO, comparación, cierre, chips. |
| `…/compras/FormCompra.svelte`, `RevisionBoleta.svelte`, `DetalleCompra.svelte`, `ListaCompras.svelte`, `views/PanelControl.svelte` | M | Selector, comparación tras guardar, aviso de pagos. |
| `e2e/compras-agenda.spec.ts` | N | HU-14, CP-71, RF-43. |

Se reusan: `CabeceraGestion`, `TablaGestion`/`FilaGestion`, `Insignia`, `AvisoGestion`, `EstadoVacio`, `Chips`, `Desplegable`, `MarcoModal`, `TecladoNumerico`, `CampoGrande`, `formatearPantalla`, `parsearCentavos`, `montoEntrada`, `fechaHoraAR`, `hoyAR`, `mensajeError`, `MENSAJE_SIN_CONEXION`, `crearAudioWeb`, `crearVigencia`, `textoCantidad`.

## Vista pura (`agendaVista.ts`)
- `insigniaPago(situacion)`: `VENCIDO` «✕ Vencido» (peligro) · `VENCE_HOY` «! Vence hoy» y `VENCE_MANANA` «! Vence mañana» (aviso) · `AL_DIA` «Pendiente» (neutra). La pantalla usa `situacion` del backend; no recalcula fechas.
- `insigniaComparacion(r)`: `COMPLETO` «✓ Completo» · `FALTA` «✕ Faltan N» · `DE_MENOS` «! Faltan N» · `DE_MAS` «+ N de más» · `NO_PEDIDO` «No pedido»; N con `textoCantidad` (pesable en kg). Pedido «—» en `NO_PEDIDO`.
- `textoFaltantes(renglones)`: cuenta `FALTA`+`DE_MENOS` → «Quedan 2 productos con faltantes.» / «Queda 1 producto con faltantes.» / `null` (sin línea).
- `textoAviso(a)`: texto del backend + «.» si no termina en punto (decisión del Dueño; el dibujo no lo muestra: se lista en la comparación).
- `armarAgenda(proveedores, pedidosEnviados, pagosPendientes)`: un grupo por proveedor en el orden de `GET /api/proveedores`; activos siempre, dados de baja solo si tienen algo abierto; los que tienen pedidos o pagos primero, los vacíos al final («Sin pedidos ni pagos.»). Dentro: pedidos por `enviadoEn`, pagos por `vence, id` (como llegan).
- `lineaProveedor(p)`: teléfono y días de visita separados por « · »; sin teléfono → insignia «Sin teléfono» + días; sin días, solo teléfono.
- `textoOpcionPedido(r)` «Pedido del 16/12 · 2 productos» (singular «1 producto»); `fechaDiaMes(vence)` «15/12»; `textoDetallePago(p)` «Factura A-… · vence 15/12».
- `mezclarCerrados(pagados, anulados)`: «Todos» = dos GET unidos por `cerradoEn` e `id` descendentes, tope 500.
- `accionErrorPago(codigo)`: `pago_cerrado` → recargar + aviso ámbar; `pago_repetido` → «Cargar igual»; `datos_invalidos` → error bajo el campo; resto → aviso rojo con el mensaje del backend. `accionErrorPedido(codigo)`: `pedido_cerrado`, `pedido_con_compras`, `pedido_no_enviado` → recargar pedido y comparación + aviso ámbar; `no_existe` → volver.
- `textoCompraPedido(c)` «16/12 · A-0003-00012398» (sin factura: «16/12»).

## Mapeo artboard → componente (textos literales de los dibujos)
- **ReposicionAgenda** → `ReposicionLista`: secundario «Agenda» después de «Pedidos».
- **Agenda** → `Agenda`: `h1` «Agenda de proveedores», miga «Compras › Reposición», «Volver a Reposición», «Pagos cerrados». Columnas «Pedidos y pagos · Vence · Monto · Estado» + acciones. Fila de grupo: nombre, `lineaProveedor`, «Anotar pago», «Armar pedido». Pedido: «Pedido del 16/12 · 2 productos», «✓ Enviado», «Ver pedido». Pago: concepto, vence, monto en negrita, insignia, «Pagado», «Anular» (peligro secundario). Sin aviso arriba (decisión 5).
- **AgendaVacia** «Todavía no hay proveedores.» · **AgendaNoCarga** «Algo falló. Probá de nuevo.» + «Reintentar» · **AgendaSinConexion** «Sin conexión con el sistema.» + «Reintentar» (`mensajeError`) · **AgendaPagoCerrado** 409 → aviso ámbar «Ese pago ya está cerrado.» con ✕ y la agenda recargada.
- **PagoNuevo** → `ModalPagoNuevo`: título «Anotar pago», «Para» (proveedor fijo), «Concepto» (hasta 120), «Monto» (teclado numérico, `parsearCentavos`, sin float), «Vence» (`type=date`), primario «Anotar $150.000» (con `formatearPantalla`; sin monto, «Anotar»). `clave_solicitud = crypto.randomUUID()` al abrir el modal; se reusa en todo reintento del mismo modal (incierto, 409 repetido); un modal nuevo lleva clave nueva. Locales: concepto vacío y monto 0 se marcan sin llamar.
- **PagoNuevoRepetido**: 409 `pago_repetido` → aviso ámbar con el mensaje del backend y «Cargar igual» (mismo cuerpo y clave, `aceptar_repetido:true`). **PagoNuevoError**: 400 → «✕ La fecha de vencimiento no es válida.» bajo «Vence»; los otros 400 bajo su campo; 404/409 `padre_inactivo`/`solicitud_repetida` en aviso rojo.
- **PagoPagado** → `ModalConfirmarPago`: «¿Marcar como pagado?», proveedor, `textoDetallePago`, monto, «No se puede deshacer.», «Si fue un error, anotá otro pago.», «No saca plata de la caja: el efectivo va con «Pago a proveedor» (Y).», primario «Marcar pagado». **PagoAnular**: «¿Anular el pago?», mismas dos líneas sin la de la caja, peligro «Anular pago».
- **PagosCerrados**/**PagosCerradosVacia** → `PagosCerrados`: `h1` «Pagos cerrados», miga «Compras › Reposición › Agenda», «Volver a la agenda», chips «Todos · Pagados · Anulados», desplegable «Proveedor», columnas «Cerrado · Proveedor · Concepto · Monto · Estado · Usuario» («✓ Pagado» éxito / «Anulado» neutra); vacía «Todavía no hay pagos cerrados.».
- **PedidosCerrados** → `PedidosLista`: chips «Todos · Borradores · Enviados · Recibidos · Anulados»; insignia «✓ Recibido» (éxito) y «Anulado» (neutra); «Ver».
- **ComprasAvisoPagos** → `AvisosPagos` arriba de las tarjetas de `ListaCompras`: una `AvisoGestion` por aviso (grave rojo «✕», advertencia ámbar «!»), `textoAviso`, acción «Ver agenda»; contador ámbar en «Compras». Solo con rol `DUENO` (el Cajero no entra a Compras; igual no se pide).
- **Panel Control** (decisión del Dueño, sin artboard; imita `ComprasAvisoPagos`): el mismo `AvisosPagos` entre la cabecera «Control» y las pestañas.
- **CompraNuevaPedido/Lista/SinPedidos/PedidoCerrado** → `SelectorPedido` en `FormCompra`: grilla de 4 columnas (Proveedor · Factura · Fecha · Pedido), `Desplegable` «Pedido» con «Sin pedido» (def., sin preselección aunque haya uno solo) y `textoOpcionPedido` de `GET /api/pedidos?estado=ENVIADO&proveedor_id=`; nota «Después de guardar no se puede cambiar.»; sin pedidos: deshabilitado «Sin pedidos enviados» y sin nota; sin proveedor: deshabilitado. Cambiar de proveedor vuelve a «Sin pedido». 409 `pedido_cerrado`/`pedido_no_enviado`/`pedido_otro_proveedor` y 400 «Ese pedido no existe.» → aviso rojo con el mensaje, recarga la lista y vuelve a «Sin pedido».
- **BoletaRevisionPedido** → mismo `SelectorPedido` en `RevisionBoleta`.
- **CompraGuardadaPedido/BoletaGuardadaPedido/…DeMas/…Recibido/…NoCarga** → `DetalleCompra` con `pedidoId !== null` (siempre, también al abrirla después): sección «Pedido del 16/12 contra lo recibido» sobre la tabla de la compra, insignia de estado, «Anular pedido» **siempre deshabilitado**, «Recibido» (solo `ENVIADO`) → `ModalCerrarPedido`; tras recibir, «✓ Recibido» sin botones. No carga: «Algo falló. Probá de nuevo.» + «Reintentar» dentro de la sección. El `main` se desplaza en 768.
- **PedidoEnviadoCierre** (sin compras: tabla original «Sugerido · Cantidad · Pack» y «Anular pedido» activo) · **PedidoEnviadoConCompras** (con compras: `ComparacionPedido` + tarjeta «Compras» con `textoCompraPedido` y total, «Anular pedido» deshabilitado sin motivo) → `PedidoEnviado`, botones en la línea de estado. La comparación se pide al abrir todo pedido `ENVIADO` o `RECIBIDO`.
- **PedidoRecibir** → `ModalCerrarPedido`: «¿Marcar el pedido como recibido?», «No se puede deshacer.», `textoFaltantes`, primario «Marcar recibido». **PedidoAnular**: «¿Anular el pedido?», «No se puede deshacer.», peligro «Anular pedido».
- **PedidoRecibido** («✓ Recibido 18/12 16:20», comparación, «Compras», «Copiar texto» y sin WhatsApp) · **PedidoAnulado** («Anulado 17/12 09:10», tabla original, sin comparación: el backend da 409) → `PedidoEnviado`.
- **PedidoConCompras409** / **PedidoYaCerrado** → aviso ámbar con el mensaje del backend («Ese pedido ya tiene compras: marcalo como recibido.» / «Ese pedido ya está cerrado.») y pedido y comparación recargados.

## «Armar pedido» desde la agenda
Como en Reposición (cambio 4 de T-PC6-02): botón apagado mientras trabaja; pide `GET /api/pedidos?estado=BORRADOR&proveedor_id=` y si hay borrador lo abre. Si no, `GET /api/reposicion?proveedor_id=&dias=7`: con sugeridos, `POST /api/pedidos` con `cuerpoDesdeGrupo` y abre; sin sugeridos va a `PedidoNuevo` (decisión del Dueño: borrador vacío con buscador). **Hueco resuelto en pantalla**: el backend rechaza un pedido sin productos («Cargá al menos un producto.»), así que `PedidoNuevo` muestra la cabecera del borrador y el buscador sin POST, y el primer producto elegido hace `POST /api/pedidos` con 1 unidad (1 kg en pesable) y abre `#/compras/reposicion/pedidos/<id>`. Lector: `destinoLectura` lo trata como borrador abierto (RN-15).

## Pruebas
- **Vitest** (`make test-frontend` por tanda): `agendaApi` (mapeos, `situacion`/`nivel` inválidos rechazados, cuerpos y query, `aceptar_repetido`, 201/200); `agendaVista` (las 4 insignias de pago desde `situacion`; las 5 de comparación con pesable «Faltan 0,5 kg»; `textoFaltantes` 0/1/2; `textoAviso` agrega «.» una sola vez; `armarAgenda` orden, baja sin nada oculta, vacíos al final; `lineaProveedor` 3 casos; `mezclarCerrados`; `accionErrorPago/Pedido`; `textoOpcionPedido` singular); `compra.test.ts` y `boleta.test.ts` (`pedido_id` en el cuerpo, `cambiarProveedor` lo limpia, `esLaMismaCompra` con otro pedido = falso); `reposicionVista` (`subvista` nuevas, chips); `gestion.test.ts` (contador `pagos`); `pagosAvisos` (descarta respuesta vieja, falla sin cambiar). Importes y cantidades solo enteros.
- **e2e `compras-agenda.spec.ts`** (`@PC-6`, serie, datos por `page.request` con nombres únicos, API real con `make dev`/adaptadores falsos):
  - (a) **HU-14 «Faltantes al recibir la compra»**: proveedor, «Yerba 1kg» y «Azúcar 1kg»; pedido 36/12 creado y enviado por API. UI: Compras › Cargar compra, proveedor, «Pedido» → «Pedido del dd/mm · 2 productos», yerba 30 a $3.300, guardar → sección con «! Faltan 6» (yerba) y «✕ Faltan 12» (azúcar), «Anular pedido» deshabilitado; por API, `ultimo_costo` de yerba = 3.300 y azúcar sin cambio («costos solo por lo cargado»).
  - (b) **CP-71**: otro pedido 36/12; compra 1 (20 yerba) por la UI con el selector y compra 2 (10 yerba + 6 aceite) por la UI de boleta (`POS_LLM=falso`) o por API con `pedido_id`; la pantalla del pedido muestra «! Faltan 6», «✕ Faltan 12», «No pedido» (aceite) y la tarjeta «Compras» con dos filas; «Anular pedido» deshabilitado; precio, costo y stock de los productos iguales antes y después de abrir la comparación. «Recibido» → modal con «Quedan 2 productos con faltantes.» → «✓ Recibido dd/mm hh:mm», sin botones; el selector de una compra nueva ya no lo ofrece.
  - (c) **RF-43 «vence mañana»**: pagos por API con `vence` = ayer, hoy, mañana y pasado mañana en día de Buenos Aires (`Intl.DateTimeFormat('en-CA', {timeZone:'America/Argentina/Buenos_Aires'})`). Compras muestra «Venció el pago a <P>: $150.000 (<concepto>).» (rojo), «Vence hoy…», «Vence mañana…» (ámbar) y nada del de pasado mañana; contador de «Compras» = `GET /api/pagos-pendientes/avisos`.length; agenda con las 4 insignias. **Fecha**: el backend no admite reloj falso en e2e (`s.ahora()` real); la spec calcula «hoy» antes y después y, si cambió el día local en el medio, repite el caso una vez. El borde exacto de medianoche (02:59Z/03:00Z) lo cubre `TestHTTP_PagoQueVenceMananaApareceEnAvisos_RF43` en Go.
  - (d) Pagos: «Anotar pago» → 409 repetido → «Cargar igual» crea el segundo (2 filas); «Pagado» con la línea de la caja → sale de la agenda y aparece en «Pagos cerrados» «✓ Pagado»; el saldo de caja (`GET` del turno) no cambia; 409 `pago_cerrado` con dos pestañas.
  - (e) Pedido sin compras: «Anular pedido» → confirmación → «Anulado»; 409 `pedido_con_compras` con dos pestañas; «Armar pedido» desde la agenda sin sugeridos abre el borrador vacío y el primer producto lo crea.
  - (f) Cajero: sin «Compras», sin contador y 403 en `/api/pagos-pendientes/avisos` (suma a `operador-cajero.spec.ts`).
- **Specs afectadas** (`scripts/agentes/specs_afectadas.py <base> T-PC6-03`; tocar `BarraGestion`/`MarcoGestion` puede dar `TODAS`): `compras-reposicion`, `compras`, `compras-boleta`, `compras-alertas`, `panel-control`, `panel-control-diseno`, `gestion-marco`, `gestion-diseno-*`, `operador-cajero`. Al cierre: `make test`, `make lint` y esas e2e. Comparación lado a lado 1366×768 contra Almacén (`make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="…"`, rol `disenador`) en `diseno-comparacion.md`.

## Tandas (≤4)
1. **Lógica**: `agendaApi`, `agendaVista`, `compra`/`boleta`/`comprasApi`/`reposicionVista`/`gestion`, store `pagosAvisos` + Vitest.
2. **Agenda y pagos**: `Agenda`, modales, `PagosCerrados`, botón «Agenda», rutas, `PedidoNuevo`, «Armar pedido»; avisos en Compras y Control, contador. e2e (c), (d), (e-parte agenda), (f).
3. **Pedido**: `ComparacionPedido`, `ModalCerrarPedido`, `PedidoEnviado`/`PedidoPantalla` (4 estados, 409), `PedidosLista` chips. e2e (b) parte pedido, (e).
4. **Compra**: `SelectorPedido` en `FormCompra` y `RevisionBoleta`, sección en `DetalleCompra`. e2e (a), (b) completa; specs afectadas, comparación lado a lado, cierre.

## Riesgo y revisores
Riesgo normal (pantalla sobre contrato cerrado; importes solo mostrados). Revisores: alcance, pruebas, dinero (formato y teclado de monto), caja (lector RN-15 en Compras y `PedidoNuevo`), disenador.

## Decisiones mínimas no dibujadas (para el Dueño delegado)
1. Punto final del aviso: lo agrega la pantalla (Dueño, 2026-12-16), aunque el dibujo no lo muestre. 2. Aviso en Control con el mismo componente, sin artboard. 3. Orden de la agenda: el de la API, vacíos al final. 4. Dados de baja solo con algo abierto. 5. «Usuario» de Pagos cerrados = quien lo anotó (`usuario_nombre`; el contrato no trae el nombre de quien cerró). 6. «Todos» en Pagos cerrados = dos GET (el backend filtra un estado). 7. `PedidoNuevo` sin POST hasta el primer producto (el backend rechaza pedidos vacíos). 8. «Armar pedido» abre el borrador existente si hay. 9. La comparación sale también al abrir una compra vieja con pedido. 10. Compra sin factura en la tarjeta «Compras»: solo la fecha.
