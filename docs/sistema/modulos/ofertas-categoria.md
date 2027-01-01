# ofertas: oferta por categoría

Un porcentaje para los productos de una categoría (RF-14), con el piso de margen producto por producto (RN-31).
Leelo si vas a tocar quién participa, cuándo sale un producto, cómo lo descuenta la caja o la lista de afuera.
El tipo general está en [ofertas](ofertas.md); el cálculo del ticket, en [El ticket](pos-ticket.md); las decisiones,
en [ADR 0155](../../decisiones/0155-oferta-por-categoria-participantes-de-solo-agregado.md).

## Para qué está

| Quiero cambiar | Dónde |
| :--- | :--- |
| El piso de un producto, el motivo por el que queda afuera, la comisión más alta | Este (`ofertas/dominio/participantes.go`, `pagos/dominio/comision_alta.go`) |
| Cuándo un producto entra, sale o vuelve (costo, precio, comisión, categoría, baja) | Este, «Cuándo se fija y cuándo sale» |
| Cuánto descuenta una línea del ticket y cómo compite con otras ofertas | [El ticket](pos-ticket.md), sección «Ofertas», y este documento |
| El cartel de 80 mm, A4 o el texto de WhatsApp | [Carteles](ofertas-carteles.md) |

## Qué hace

Al armar una oferta en «Por categoría» elegís la categoría y el porcentaje (de 0,01 % a 99,99 %), más la vigencia, los
días y el margen mínimo. Un producto **participa** si tiene costo real cargado, con el descuento conserva el margen
mínimo y, después de la comisión más alta cargada, no queda bajo el costo. Los que no cumplen quedan **afuera**, con
un motivo. Solo el Dueño la arma, en la PC. Con cero productos que cumplen no se activa.

## Quién participa

`EvaluarProducto` (`ofertas/dominio/participantes.go`) mira un producto sobre una unidad, o un kilo si es pesable.
El precio con oferta es el precio menos `DescuentoTruncado` por unidad. Los motivos salen en este orden y vale el
primero que aplica:

| Motivo | Cuándo | Lo que se ve |
| :--- | :--- | :--- |
| `SIN_COSTO` | No tiene costo real cargado (el estimado se muestra, pero no habilita) | Sin costo ni margen |
| `NO_LLEGA_AL_MARGEN` | El margen sobre el costo es menor que el mínimo de la oferta | «No llega a tu margen» |
| `NO_CUBRE_COMISION` | El precio con oferta menos la comisión más alta queda bajo el costo | «No cubre la comisión» |
| `NO_ADMITIDO` | Precio libre o sin precio | No se lista como motivo del piso |
| `OTRA_CATEGORIA` | Cambió de categoría después de participar | «Salió» |
| `DADO_DE_BAJA` | Lo dieron de baja después de participar | «Salió» |

La **comisión más alta** es `ComisionMasAlta` (`pagos/dominio/comision_alta.go`): la mayor tarifa vigente entre las
cuentas activas de transferencia, QR y tarjeta en un pago. Sin ninguna cargada vale 0. Las cuotas se muestran aparte
(`CuotasPB`) y no entran en el piso. El puerto `Comisiones` de `ofertas/servicio` la pide; la cuenta vive en `pagos`.

`evaluarCategoria` toma, para la oferta, el participante que menos deja por porcentaje: así el «Ganás» de la lista no
cambia. Una oferta por categoría **nunca se apaga entera** (`BajoCosto` devuelve «no»): si se queda sin productos sigue
vigente sin aplicar.

## Cuándo se fija y cuándo sale

Los participantes se guardan en `oferta_participante` (ver [Tablas](#tablas)). Cada fila es un cambio de un producto y
manda la última. Un producto que **sale** recibe una fila nueva con `participa = 0`; nunca se hace entrar solo.

| Qué cambia | Cómo llega | Qué pasa |
| :--- | :--- | :--- |
| Costo o precio (compra, edición, aumento, grupo, importador) | `PreciosCambiados` → `RevisarCostos`, en la misma transacción | Sale si ya no cumple |
| Categoría, o baja del producto | `anotarCambio` en `catalogo`, en la misma transacción | Sale (`OTRA_CATEGORIA` o `DADO_DE_BAJA`) |
| Comisión, o baja o reactivación de una cuenta | Puerto `AlCambiarComisiones` (`pagos/adaptadores/ofertas`), dentro de `CargarComision` y `cambiarEstadoCuenta` | Sale si ya no cumple |
| Comisión con fecha futura que empieza a regir | `RevisarComisiones`, cada minuto (`tickOfertas` en `cmd/server/main.go`); solo escribe si cambió la comisión más alta | Sale, con aviso |
| Margen o porcentaje de la oferta | Al guardar (`revisarAlEditar`) | Sale los que dejan de cumplir; los que pasan a cumplir piden «Sumarlo» |
| Arranque del servidor | `RevisarTodas` (después de cablear `pagos`) | Revisa lo que cambió mientras estaba apagado |

Si la categoría o el tipo cambian en una oferta sin ventas, se fija de nuevo y los anteriores salen. Con ventas,
`modificarConVentas` no deja cambiar la categoría ni el porcentaje.

**Red de seguridad:** la caja evalúa al leer. Un producto que no cumple no se descuenta aunque la fila todavía no esté
escrita, y la revisión lo anota al rato. Con eso, una comisión que empieza a regir no deja vender bajo el margen.

**Un producto que sale no vuelve solo.** Volver a cumplir no alcanza: la lista lo muestra como `VUELVE_A_CUMPLIR`, y
entra solo con «Sumarlo». Un producto dado de alta, o que vuelve a la categoría, figura como `NUEVO` y tampoco entra
solo.

## «Sumarlo»

`AceptarParticipante` (`ofertas/servicio/participantes.go`) vuelve a evaluar el producto dentro de la transacción,
agrega la fila con `usuario_id` y audita `OFERTA_PRODUCTO_ACEPTADO` (oferta, producto, precio, costo, margen y
comisión). Solo el Dueño, **sin PIN** (RN-21). Pide que la oferta esté activa y no vencida; si el producto ya no llega
al margen, responde `409 no_cumple`. Repetirlo responde igual y no audita de nuevo. Encargado, celular y asistente no
crean ni editan este tipo (RN-30).

**No se fuerza.** `forzar_bajo_piso` no tiene efecto en esta oferta, y el PIN no aparece.

## Cómo la ve la caja

`pos/dominio/ofertas_categoria.go` y `ofertas_competencia.go`. La caja recibe solo los productos que participan y los que
alguna vez entraron (`Fuera` en `ItemOfertaTicket`), con precio de hoy. No recibe motivos, costos ni márgenes.

- **Renglón:** la línea va a precio normal, sin la etiqueta «Oferta»; el descuento va debajo en un `AJUSTE` («Oferta:
  <título>»). Solo entran el producto suelto (sin pack) y el pesable por gramos.
- **Por unidad:** el descuento es `DescuentoTruncado` de una unidad, multiplicado por las unidades (`descuentoCategoria`).
  Así ninguna unidad queda bajo el piso que se miró por unidad. Por importe tecleado, el descuento va sobre el importe.
- **Precio de hoy:** una línea cargada a un precio menor que el de hoy no toma el descuento (`precioCategoria`). Lo ya
  descontado se conserva aunque el producto salga (`puestoPorLinea`). Una unidad nueva de un producto que salió va en
  otra línea (`sinApagadas`) y paga el normal; tras «Sumarlo», todo el ticket abierto vuelve a llevar el descuento.
- **Competencia (RN-18):** la categoría no une grupos en disputa: se suma a cada grupo que ya arman las otras ofertas.
  Dentro de un grupo, cada unidad va a la mejor entre precio, categoría, cantidad, combo, cruzada y escalera; empate, la
  más reciente. Además, el reparto sin categorías es un candidato más (`mejorReparto`), así el ticket nunca sale más
  caro que sin la categoría.
- **Venta cruzada (CP-147):** un disparador consume sus unidades y no recibe el porcentaje. Si la cruzada no se aplica,
  el disparador conserva el porcentaje y lo pierde si después conviene la cruzada.
- **Por importe tecleado (RN-06):** suben los gramos, con el precio por kilo rebajado si le gana a la oferta por kilo.
  **Con etiqueta con importe impreso** la categoría no se aplica (se saca antes de `ConOfertaPorKilo`, en
  `pos/servicio/balanza.go`); con peso impreso va como por gramos.
- **Devolución:** `controlarDevolucionConOferta` saltea este tipo: una parte se devuelve por lo pagado, con el
  prorrateo de siempre. Si la misma línea tiene otra oferta con ajuste, rige la regla de esa.

## Lecturas

- **Ficha:** el selector, «Sumarlo» y la lista «Quedan afuera solos» (`Resumir`): salidos (el último primero), comisión,
  margen, sin costo y, al final, los que se pueden sumar. Con 0 que cumplan avisa «Sacá el cartel» (`cartel_colgado.go`).
- **Lista y Hoy:** «Salió N producto» mientras haya salidos sin aceptar, y el aviso «Subió el costo y N productos salieron
  solos de su oferta». La franja se apaga cuando se abre la ficha (`salidas_vistas_id`). No cuentan los que cambiaron de
  categoría o se dieron de baja.
- **Cómo le fue:** vendido y ganancia por producto que entró alguna vez, con una sola consulta. Unidades y kilos van
  separados («212 u. y 3,4 kg»; `vendidas_gramos`).
- **Búsqueda, panel, consultor y visor:** el precio rebajado, en el campo de oferta que ya existe. La ficha del producto
  nunca muestra $0.

## Carteles y WhatsApp

- **Cartel de 80 mm (vertical) y A4**, con el modelo `categoria`. Dice «OFERTA», el nombre de la categoría, el porcentaje
  y «en productos participantes», con la vigencia. No lleva precios ni la lista de productos: el papel sigue valiendo si
  sale uno. El A4 de a 2 por hoja va apaisado; esa variante no tiene lámina aprobada (pregunta 2 de la
  [propuesta 0195](../../propuestas/0195-oferta-por-categoria-rn-31-7-2-y-rf-16.md)).
- **Sin productos:** imprimir o marcar publicada da `409 oferta_no_imprimible` o `oferta_no_publicable` («Esa oferta se
  quedó sin productos.»). `GET …/cartel` y `GET …/publicacion` siguen respondiendo. Con un cartel impreso sin sacar, aparece
  el aviso `SIN_PRODUCTOS` («Sacá el cartel»).
- **WhatsApp:** «*10 % menos* en Lácteos, en productos participantes», sin precios ni costos (`TextoMensaje`).
- **Modelo subido:** se rechaza con `400` («Esta oferta usa su propio cartel.»).

## Rutas y contrato

Todas solo del Dueño (`shared/permisos/rutas.go`). Lo que cambia en las existentes: `POST /api/ofertas` y `PUT
/api/ofertas/{id}` aceptan `"tipo":"CATEGORIA"`, `categoria_id` y `descuento_pb`; `simular` devuelve `participantes`; la
lista suma `categoria`, `participan` y `salidos`, y el detalle, `categoria` y `participantes` (null en los otros tipos).

| Ruta | Para qué | Errores |
| :--- | :--- | :--- |
| `POST /api/ofertas/{id}/participantes/{producto_id}/aceptar` | «Sumarlo» | `404 no_existe`; `409 no_cumple`; `409 transicion_invalida` |
| `GET /api/ofertas/salidas` | Lo que salió sin aceptar, para Hoy y Ofertas | — |
| `POST /api/ofertas/{id}/salidas/vistas` | Apaga la franja hasta `hasta_id`; idempotente, nunca baja | `404 no_existe` |

Errores de guardar: `400 datos_invalidos` con `campo` (`categoria_id` o `descuento_pb`); `409 sin_participantes`
(«Ningún producto de <categoría> llega a tu margen con ese descuento.», o «<Categoría> no tiene productos para esta
oferta.»); `409 oferta_con_ventas`. `GET /api/ofertas/carteles/colgados` suma el aviso `SIN_PRODUCTOS`.

## Tablas

`oferta_participante` es **de solo agregado**: triggers contra `UPDATE`, `DELETE` y reemplazo, y otro que exige una
oferta `CATEGORIA` o `MONTO`. Sus columnas: `producto_id`, `participa`, `motivo` (NULL si participa), `subio_costo`,
`precio_centavos`, `costo_centavos` (NULL sin costo), `comision_pb`, `usuario_id` (solo en lo aceptado) y `creado_en`.
La vista `oferta_participante_vigente` da la última fila de cada producto y `participo` (alguna vez entró).
`oferta.categoria_id` vale solo en `CATEGORIA`; `oferta.salidas_vistas_id` es la última salida que el Dueño vio. Lista
completa: `grep 'oferta_participante' docs/sistema/generado/tablas.md`.

Un producto de otra categoría se lee con `ProductosPorID` (una sola consulta, `ActivosPorID` en `catalogo`), no uno por
uno: con 500 productos `VigentesParaCaja` tarda unos 11 ms.

## Copia para el celular

`ParaCopia` manda este tipo en `no_aplican` (RF-95), igual que la escalera: el celular no la calcula. `Vender` sin
sistema la muestra con título y vigencia. Ver [ofertas](ofertas.md#copia-para-el-celular-t-and2-01-adr-0148).

## Reglas que no se rompen

- Centavos y puntos básicos; el redondeo vive solo en `shared/dinero` (`DescuentoTruncado`). `.claude/rules/dinero.md`.
- Ningún camino mete un producto que no cumple, con PIN o sin él. Nada se vende bajo el margen ni un rato: lo que sale
  se anota en la misma transacción del cambio.
- Auditoría de «Sumarlo» en la misma transacción (RN-21). Las tablas de registro no se borran.
- La caja no recibe motivos, costos ni márgenes, y el Cajero no ve la lista de afuera.

## Trampas

- **La tabla es de solo agregado.** No hay que «corregir» una fila: se agrega otra. La última manda.
- **`Evaluar` de la categoría da el participante que menos deja** (por porcentaje); «Ganás» de la lista sale de ahí. La
  lista de afuera no cambia esa cuenta.
- **La venta como pack no recibe el descuento** (CP-146): el producto suelto sí participa en la evaluación.
- **`BajoCosto` nunca apaga esta oferta entera.** Si el costo pasa el precio de un producto, ese producto sale.
- **Una comisión con fecha futura** sale en un minuto, no al instante. La caja igual evalúa con la comisión de hoy.
- **El tope de la búsqueda del ticket** puede dejar, en tickets enormes con grupos y categorías mezclados, un reparto
  que no es el óptimo (19 de 120.000 en la prueba), aunque nunca cobra más que sin la categoría. Ver `docs/ideas.md`.

## Pruebas que lo cuidan

- Dominio: `shared/dinero/descuento_test.go`, `pagos/dominio/comision_alta_test.go`, `ofertas/dominio/categoria_test.go`,
  `pos/dominio/ofertas_categoria_test.go`, `ofertas_categoria_disputa_test.go`, `ofertas_categoria_revision_test.go` y
  `ofertas_todas_las_combinaciones_test.go` (compara contra todas las combinaciones).
- Servicio: `ofertas/servicio/categoria_revision_test.go` y `categoria_medicion_test.go` (500 productos).
- Integración: `backend/cmd/server/categoria_test.go`, `categoria_caja_test.go` (CP-134, CP-135, CP-146 y CP-147 por la
  API), `categoria_cartel_test.go` y `categoria_revision_test.go` (cada camino de la re-evaluación y la mutación de
  cada punto del piso); `backend/migrations/oferta_categoria_test.go`; `compras_ia/adaptadores/ofertas/categoria_test.go`.
- Pantalla: `frontend/src/lib/participantesOferta.test.ts`, `components/ofertas/CategoriaRevision.test.ts` y `frontend/e2e/oferta-categoria.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un motivo nuevo o su orden | `Motivo` y `Resumir` (`ofertas/dominio/participantes.go`), y `textoMotivo` (`frontend/src/lib/participantesOferta.ts`) |
| Cuándo sale un producto | `revisarParticipantes` y `revisarAlEditar` (`ofertas/servicio/participantes.go`) y el camino que cambió (ver la tabla) |
| La comisión que cuenta | `ComisionMasAlta` (`pagos/dominio/comision_alta.go`) |
| El descuento en el ticket | `descuentoCategoria` y `precioCategoria` (`pos/dominio/ofertas_categoria.go`) |
| La disputa con otras ofertas | `mejorReparto` (`pos/dominio/ofertas_competencia.go`) |
