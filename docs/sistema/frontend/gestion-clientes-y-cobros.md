# Gestión: clientes, cobros, conciliación y facturas

Las pantallas donde se mira y se corrige plata: Clientes, Cobros, Conciliación, Lotes de tarjeta y Facturas. Leelo
antes de tocar cualquiera. Los recorridos están en [fiado](../flujos/fiado.md), [cobro de
cuenta](../flujos/cobro-de-cuenta.md), [cobros recibidos](../flujos/cobros-recibidos.md),
[factura](../flujos/factura.md) y [nota de crédito](../flujos/nota-de-credito.md). La ventana que cobra una deuda está
en [cobro](cobro.md), y el PIN en [lo común](gestion-comun.md#el-pin). Las rutas cortas cuelgan de `frontend/src/`.

## Quién manda

| Pantalla | Quién la ve | Dónde está el estado | Se actualiza sola |
| :--- | :--- | :--- | :--- |
| Clientes | Los dos | En los componentes | No |
| Cobros | Los dos | `stores/cobrosRecibidos.svelte.ts` | Los cobros nuevos, por WebSocket; lo demás, releyendo |
| Conciliación | Dueño | En la vista; el mes y el CUIT, en la dirección | No |
| Lotes de tarjeta | Dueño | `stores/lotesTarjeta.svelte.ts` | No |
| Facturas | Los dos | `stores/facturacionPendiente.svelte.ts` | Cada 60 s |

`cobrosRecibidos` y `facturacionPendiente` son los mismos que usan la caja, el menú y otras pantallas (Hoy, Conciliación):
un cambio en esos stores se ve en todas.

## Clientes (`#/clientes`, `/<id>`, `/deudores`)

- **Componentes** (`components/clientes/`): `ClientesPantalla` (lista), `CuentaClientePanel` (ficha y movimientos, y
  desde ahí todas las ventanas), `DeudoresPanel`, `ModalCliente`, `ModalCorregirDeuda`, `ModalAnularCobro`,
  `ModalEnviarSaldo` y `ModalCobroCuenta`.
- **Rutas:** `/api/clientes…`, con `lib/clientesApi.ts` y `lib/clientesVista.ts`.
- **Láminas:** L-Clientes, L-Alta-edicion-y-baja, L-Deudores, L-Enviar-saldo y las demás `L-*`. **Servidor:** [cuenta
  corriente](../modulos/contabilidad-cuenta-corriente.md).

Trampas:

- La ficha **relee el turno antes de cobrar o anular**: puede haberse cerrado desde la caja.
- Corregir una deuda y anular un cobro llevan una clave de solicitud, que evita anotarlos dos veces y cambia si se toca
  un dato. Si un envío quedó sin respuesta, al cerrar la ventana se relee la cuenta.
- Anular un cobro con factura exige antes la nota de crédito, que se hace con la misma ventana que usa Ventas.
- En Deudores, el primer toque en el renglón elige y el segundo abre. El nombre es un enlace y abre directo.
- El límite que se propone para un cliente nuevo no se manda si nadie lo tocó.

## Cobros (`#/cobros-recibidos`, `/<id>`)

- **Componentes** (`components/cobros/`): `TablaCobros`, `FacturarCobro`, `NoEsVentaConPin`, `VentanaConPin`. Las
  pestañas Cobros, Conciliación y Lotes las pone `components/marco/PestanasCobros.svelte`.
- **La pantalla:** la búsqueda («Buscar por nombre o importe») filtra al escribir, sin botón. Un cobro marcado «No es
  venta» muestra «Deshacer», que lo vuelve a «A revisar» (`volverARevisar`, en `lib/cobrosFacturacion.ts`).
- **Rutas:** `/api/cobros-recibidos…`; la nota de crédito, `/api/fiscal/cobros-recibidos/{id}/nota-credito`; la pausa,
  `/api/cuentas-cobro/{id}/facturacion`. Con `lib/cobrosRecibidos.ts` (cliente), `cobrosFacturacion.ts` (acciones) y
  `cobrosRecibidosVista.ts` (textos).
- **Láminas:** I-Cobros-recibidos, I-Facturar-o-no-es-venta, I-Nota-de-credito-y-pausa, I-Sin-conexion-MP.
- **Servidor:** [cobros recibidos](../modulos/pagos-cobros-recibidos.md).

Trampas:

- **«Facturar» solo deja el pedido.** La factura la hace otro proceso. `seguirFactura` esconde los botones y relee cada
  1,5 s hasta que la toma o pasan 30 s. No muestres «facturado» porque el pedido salió bien.
- **El WebSocket no avisa que un cobro pasó a facturado, anulado o usado.** Solo trae cobros nuevos y el estado de las
  cuentas. Por eso el store y la vista releen después de facturar, cobrar o cerrar la caja. Una acción nueva tiene que
  releer también.
- **No hay pedido por número.** Al entrar con `<id>` se sacan los filtros, y si no está entre los que trajo la lista
  (200 más los pendientes viejos) se piden 500.
- Si llega un aviso mientras se lee la lista, `cargar` junta las dos cosas en vez de pisar.
- «No es venta» sale primero sin PIN; el servidor decide si hace falta.
- Qué cobros ya se vieron se recuerda **en este equipo**, no en el servidor. Los marca la columna de la caja al cerrarse;
  mirar esta pantalla no los marca.
- El Cajero no ve «Facturar».
- **«Facturar» un cobro «A revisar» no abre nada hasta leer sus dudas.** Mientras tanto los demás botones van apagados: si
  no, las dudas de un cobro podrían mostrarse con otro. El porqué, en su
  [flujo](../flujos/cobros-recibidos.md#facturar-a-mano).
- Con `pago_id` y sin número de venta, el cobro puede ser de una venta o de un cobro de deuda: el texto nombra los dos.

## Conciliación (`#/conciliacion/<mes>/<cuit>`)

Compara, por CUIT, lo que se cobró en el mes con lo que se facturó. Solo mira: no corrige nada.
`views/Conciliacion.svelte` con las tablas de `components/conciliacion/`, y `/api/fiscal/…` por
`lib/conciliacionApi.ts`. Lámina I-Conciliacion. Servidor: [qué se factura](../modulos/fiscal-politica.md).

- Sin mes en la dirección, un efecto pone el que corresponde. Es la razón por la que `App.svelte` desmonta la pantalla
  anterior al cambiar: si no, volvía a poner su dirección mientras te ibas.
- «Ir a la venta» deja un pedido en `stores/consultaPedida.svelte.ts` y va a la caja, que tiene 10 segundos para abrirla.
  Igual lo hace «Ver la venta», en Facturas.

## Lotes de tarjeta (`#/lotes-tarjeta`)

`views/LotesTarjeta.svelte` y `components/cobros/FichaLote.svelte`, con `/api/lotes-tarjeta…`. No encontré su lámina en
el lienzo. Un lote es el cierre que hace una terminal de tarjeta que se anota a mano; acá se compara con lo cobrado en
la caja. La pestaña aparece si está prendida la llave `controlar_lotes` y alguna vez hubo un lote. Si el lote cambió
mientras se cargaba el total, el servidor contesta `lote_cambio`, la pantalla relee sola y hay que controlarlo de
nuevo. Más en [tarjeta a mano](../flujos/cobro-tarjeta-manual.md).

## Facturas (`#/facturacion-pendiente`, `/<id>`)

- **Componentes:** la vista, y en `components/pendientes/`: `ModalReceptorReenvio` (corregir y reenviar),
  `ModalMotivoPendiente` (descartar o destrabar), `ModalConflictoArca` y `ElegirTransferencia` (de cuál de estos cobros
  es el pago).
- **Rutas:** `/api/fiscal/pendientes…`, `/api/fiscal/comprobantes/…` y `/api/transferencias-a-elegir…`, con
  `lib/pendientes.ts`, `pendientesApi.ts` y `transferenciasAElegir.ts`.
- **Láminas:** I-Facturas-pendientes, I-Corregir-y-reenviar, I-Conflicto-de-numero, I-Facturas-todo-en-orden.
- **Servidor:** [contingencia](../modulos/fiscal-contingencia.md).

Trampas:

- **Mientras se consulta a ARCA, `Esc` no sale.** La vista lo frena a propósito.
- **`Enter` en un campo de texto no envía** en `ModalMotivoPendiente` ni en `ModalConflictoArca`: son acciones que no
  se deshacen. En el campo del PIN sí envía, y en `ModalReceptorReenvio`, en todos.
- **Los botones salen de lo que contesta el servidor** para cada factura. La pantalla solo saca dos
  (`accionesVisibles`, en `lib/pendientes.ts`): «Descartar» en una nota de crédito y, al Cajero, «Corregir y reenviar»
  una factura.
- El store consulta solo mientras alguien lo mira. Un componente nuevo que lo use tiene que anotarse, como el menú o la
  caja.

## Lo que se comparte

- `FacturarCobro` y `NoEsVentaConPin` sirven también a la columna de la caja; `TablaCobros` no.
- `lib/clientesVista.ts` lo usan también la caja (elegir cliente y cobrar una deuda), Configuración, Hoy y Mermas.
  `estadoFilaCliente` devuelve dos renglones: cuánto debe y, aparte, el vencimiento.
  `lib/conciliacionVista.ts`, además de Conciliación, lo usan Configuración, Compras, Lotes, Cobros y Hoy.
- `crearPinInline` nació en Facturas y ya la usa Clientes.

## Pruebas que lo cuidan

- Vitest: `views/CobrosRecibidos.test.ts`, `views/FacturacionPendiente.test.ts`, `views/LotesTarjeta.test.ts`;
  `stores/cobrosRecibidos.svelte.test.ts`, `stores/releerCobrosRecibidos.test.ts` y
  `stores/facturacionPendiente.svelte.test.ts`; `lib/clientesApi.test.ts`, `lib/clientesVista.test.ts`,
  `lib/pendientes.test.ts` y `lib/conciliacionVista.test.ts`; los de `components/clientes/`, `cobros/` y `pendientes/`.
- `frontend/e2e/`: `clientes-*.spec.ts`, `cobro-cuenta-*.spec.ts`, `cobros-*.spec.ts`, `cierre-cobros.spec.ts`,
  `conciliacion*.spec.ts`, `lotes-tarjeta.spec.ts`, `facturacion-pendiente.spec.ts`, `elegir-transferencia.spec.ts`,
  `gestion-diseno-b.spec.ts` (Clientes) y `gestion-diseno-d.spec.ts` (Cobros y Facturas).
