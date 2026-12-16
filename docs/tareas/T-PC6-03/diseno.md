# Diseño — T-PC6-03 Agenda de proveedores

Bocetos en `../pos-rediseno/bocetos/T-PC6-03/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC6-03/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py` (+ `gen/base.py`, los ayudantes de T-PC6-02). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-03 PANTALLAS="…"`. **Para aprobar** (33 artboards; nada aprobado todavía).

| Artboard | Estado |
| :--- | :--- |
| `ReposicionAgenda` | Entrada: secundario «Agenda» en la cabecera de Reposición |
| `Agenda` | Con datos: pedido enviado, pago vencido, pendiente, vence mañana, vence hoy, proveedor sin teléfono y proveedor sin nada |
| `AgendaVacia` · `AgendaNoCarga` · `AgendaSinConexion` · `AgendaPagoCerrado` | Sin proveedores · 500 · sin conexión con el sistema · 409 `pago_cerrado` |
| `PagoNuevo` · `PagoNuevoRepetido` · `PagoNuevoError` · `PagoPagado` · `PagoAnular` | Alta · 409 `pago_repetido` con «Cargar igual» · 400 de fecha · confirmaciones (la de pagado aclara que no mueve la caja) |
| `PagosCerrados` · `PagosCerradosVacia` · `PedidosCerrados` | Pagados y anulados · vacío · historial de pedidos de T-PC6-02 con «Recibido» y «Anulado» |
| `ComprasAvisoPagos` | Aviso del Dueño: grave, vence hoy y vence mañana, y contador en «Compras» |
| `CompraNuevaPedido` · `CompraNuevaPedidoLista` · `CompraNuevaSinPedidos` · `CompraNuevaPedidoCerrado` | Selector elegido · lista abierta · proveedor sin pedidos enviados · 409 `pedido_cerrado` |
| `BoletaRevisionPedido` · `CompraGuardadaPedido` · `BoletaGuardadaPedido` | El selector en «Revisar boleta» · HU-14: pedido 36 y 12, compra de 30 → faltan 6 y 12 (manual · boleta) |
| `CompraGuardadaPedidoDeMas` · `CompraGuardadaPedidoRecibido` · `CompraGuardadaPedidoNoCarga` | De menos, de más y no pedido · tras «Recibido» · la comparación no carga |
| `PedidoEnviadoCierre` · `PedidoEnviadoConCompras` · `PedidoRecibir` · `PedidoAnular` | Pedido sin compras («Anular pedido» activo) · CP-71 con dos compras («Anular pedido» deshabilitado) · confirmaciones |
| `PedidoRecibido` · `PedidoAnulado` · `PedidoConCompras409` · `PedidoYaCerrado` | Solo lectura · 409 `pedido_con_compras` · 409 `pedido_cerrado` |

Base: `Reposicion`, `Pedidos`, `PedidoEnviado` (T-PC6-02, sin aprobar), `CompraNueva` y `Compras` (lienzo), `BoletaRevision` y `CompraGuardadaAlertas` (T-PC5-09), `Movimiento`/`Proveedor` (modal con teclado), `OfertaTerminar` (confirmación), `DeudoresError`. Guía: 2.1, 2.3, 3.1, 3.2, 3.4, 3.5, 3.6, 3.8, 3.9, 3.10, §7 «Desplegable» y «Subpágina».

## Decisiones
1. La agenda es una subpágina de Reposición («Compras › Reposición», botón «Agenda»), igual que «Pedidos». Una sola tabla con fila de grupo por proveedor (patrón de `Reposicion`): teléfono y días de visita al lado del nombre, «Anotar pago» y «Armar pedido» por proveedor; debajo, sus pedidos enviados y sus pagos pendientes.
2. Estado del pago con insignia: «✕ Vencido» (rojo), «! Vence hoy» y «! Vence mañana» (ámbar), «Pendiente» (neutra). «Anular» va como peligro secundario.
3. Alta en modal con teclado numérico; el proveedor viene fijo de la fila. Pagado y anular piden confirmación porque son finales: «No se puede deshacer.» + «Si fue un error, anotá otro pago.». La línea de la caja va solo en la confirmación de pagado.
4. Pagados y anulados salen de la agenda y quedan en «Pagos cerrados» (`GET /api/pagos-pendientes?estado=`).
5. Aviso de pagos: arriba de la lista de Compras, una línea por aviso con «Ver agenda», más contador ámbar en «Compras» de la navegación. No va en la caja: se comparte con el Cajero y el aviso lleva importes (misma razón por la que el contrato lo sacó de `/api/salud/avisos`). En la agenda no se repite: la insignia de cada pago ya lo dice.
6. Selector: cuarto campo «Pedido» (desplegable de §7) en la fila de proveedor, factura y fecha, con la nota debajo; por defecto «Sin pedido»; sin pedidos enviados queda deshabilitado.
7. Pedido contra recibido: sección sobre la tabla de la compra guardada y, sumando todas las compras, en la pantalla del pedido (reemplaza las columnas Sugerido/Cantidad/Pack y suma la tarjeta «Compras»). Diferencia con insignia: «! Faltan 6» (de menos), «✕ Faltan 12» (no llegó nada), «+ 2 de más», «No pedido», «✓ Completo».
8. «Recibido» y «Anular pedido» van en la línea de estado del pedido y en la cabecera de la sección; en la compra guardada «Anular pedido» siempre está deshabilitado (el pedido ya tiene esa compra). Los dos piden confirmación.
9. Sin internet la agenda anda igual (todo es local); «sin red» se dibujó como sin conexión con el sistema. Combinaciones nuevas: lista abierta del desplegable (campo + sombra de desplegable de la guía 1.3); fila de grupo con dos botones.

## Preguntas
1. ¿El aviso también en el panel del Dueño (T-PC6-05/06, sin dibujar) o en la caja cuando opera el Dueño? Sugerencia: panel sí, caja no.
2. El texto del aviso viene del contrato sin punto final («Venció el pago a …: $150.000 (…)»). Sugerencia: que la pantalla le agregue el punto.
3. «Compras» ya muestra «A pagar $28.300» y «A pagar/✓ Pagada» por compra (lienzo), que no salen de los pagos pendientes. ¿Conviven? Sugerencia: sí por ahora; unificarlos es otra tarea.
4. «Anular pedido» deshabilitado no dice por qué. Sugerencia: dejarlo así; el 409 ya trae «Ese pedido ya tiene compras: marcalo como recibido.».
5. «Armar pedido» desde la agenda sin nada sugerido: ¿abre un borrador vacío? Sugerencia: sí, con el buscador de T-PC6-02.
6. ¿Preseleccionar el pedido si el proveedor tiene uno solo enviado? Sugerencia: no, porque después no se cambia.
7. Textos míos, ¿van?: «Anotar pago», «Pagos cerrados», «Sin pedidos ni pagos.», «Todavía no hay proveedores.», «Todavía no hay pagos cerrados.», «Si fue un error, anotá otro pago.», «No saca plata de la caja: el efectivo va con «Pago a proveedor» (Y).», «Después de guardar no se puede cambiar.», «Sin pedidos enviados», «Quedan 2 productos con faltantes.», «Sin conexión con el sistema.».
8. Con alertas de costo y comparación juntas la compra guardada no entra en 768: se desplaza la página. ¿Va? Sugerencia: sí.
