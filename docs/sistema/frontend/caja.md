# La caja

La pantalla de venta: ticket, productos rápidos, búsqueda, menús y todas las ventanas que se abren encima. Leelo antes
de tocar `views/CajaPC.svelte` o cualquier `components/Modal*.svelte`. El cobro tiene [su archivo](cobro.md), y las
teclas y el lector [el suyo](teclado-y-lector.md). Lo que pasa en el servidor está en [venta en
efectivo](../flujos/venta-efectivo.md) y [pos: el ticket](../modulos/pos-ticket.md).

Las rutas cortas cuelgan de `frontend/src/`.

## Quién manda

**El ticket lo manda el servidor.** `stores/ticket.svelte.ts` guarda la última copia que contestó. Agregar, cambiar o
quitar un renglón es un pedido, y la respuesta trae el ticket entero, que reemplaza al anterior. La pantalla nunca suma
por su cuenta. Mientras `enviando` está prendido hay un pedido en camino.

`views/CajaPC.svelte` tiene más de 2.000 líneas, pero casi todo lo que hace vive en los cinco stores de abajo. Los crea
en este orden cada vez que se entra a la caja, y al ir a Gestión se pierde lo que tenían. Se usan entre sí: a cada uno se
le pasan funciones que leen a los otros.

| Store (`stores/`) | De qué se ocupa |
| :--- | :--- |
| `modalesCaja` | Qué ventana está abierta, los avisos de la banda y la última venta cobrada |
| `cobroCaja` | Todo el cobro: [ver cobro](cobro.md) |
| `entradaCaja` | El campo «Código», el multiplicador `N*`, genéricos, pesables y el alta rápida |
| `operacionesCaja` | Abrir turno, tickets en espera, cliente, cancelar, descuento, seña, `C`, consultor y Cierre Z |
| `busquedaCaja` | Abrir y cerrar la búsqueda, y agregar el elegido |

El multiplicador `N*` es escribir `6*` antes de un código para sumar seis. Un genérico es un botón de precio libre, como
«Verdulería». Un pesable se vende por kilo. El Cierre X muestra cómo va el turno; el Z lo cierra.

En la vista quedan los efectos, el foco, los oyentes de teclas y las referencias a cada ventana. También dos acciones
sin store propio: la oferta sugerida (`agregarCruzada`) y qué hacer con un pago de deuda que llegó tarde
(`resolverPagoTardio`).

Hay además stores que viven fuera de la caja, para no perder nada al ir a Gestión y volver:

| Store | Qué tiene |
| :--- | :--- |
| `turno` | Si hay turno abierto. Sin turno no hay ticket ni se escanea; se puede buscar, ver ventas y reimprimir |
| `espera`, `descarteEspera` | Tickets en espera, y el que se está por descartar |
| `panel`, `busqueda` | Productos rápidos y resultados de la búsqueda |
| `impresora`, `saludCaja`, `avisoRetiro`, `notasTurno`, `pagosAvisos`, `facturacionPendiente` | Lo que alimenta la banda de avisos |
| `cobrosRecibidos`, `cobrosCuenta`, `esperasCuenta` | Plata que entró y nadie tomó en la caja |
| `consultaPedida` | Otra pantalla pidió abrir una venta en Ventas |
| `conteoCierre` | Lo contado en un Cierre Z a medio hacer |

## Qué componente dibuja cada parte

Los `Caja…`, `MenuCaja`, `VentanaCobrosRecibidos`, `DespuesDeCobrarDigital`, `FacturaDespues`, `ModalOperador` y
`ModalNotas` están en `components/caja/`; los demás, sueltos en `components/`.

| Parte | Componente | Lámina |
| :--- | :--- | :--- |
| Encabezado y menú «Caja y turno» | `CajaCabecera`, `MenuCaja` | C-Venta, C-Menus |
| Renglones y acciones del ticket | `CajaTicket`, `CajaAccionesTicket` | C-Venta, C-Quitar-renglon |
| Total y «Cobrar» | `CajaCobrar` | C-Venta |
| Productos rápidos | `CajaColumnaProductos`, `PanelGenericos` | C-Venta |
| Cobros recibidos (ocupa la columna de los rápidos) | `VentanaCobrosRecibidos` | C-Cobros-recibidos |
| Banda de avisos | `CajaAvisos`, con el orden en `lib/avisosCaja.ts` | C-Errores |
| Caja cerrada | `CajaSinTurno`, `ModalFondoFijo` | C-Sin-turno, Z-Abrir-turno |
| Recién cobrado; un renglón «Factura» por cada pago digital | `DespuesDeCobrarDigital`, `FacturaDespues` | C-Despues-de-cobrar |
| Búsqueda, consultor | `PanelBusqueda`, `ModalConsultor` | C-Busqueda, C-Consultor |

Las ventanas, y las rutas que usan:

| Tecla de fábrica | Componente | Rutas | Documento |
| :--- | :--- | :--- | :--- |
| `Q` | `ModalEspera` | `/api/caja/espera…`, `/api/caja/ticket/espera`, `/api/ventas/{id}/descartar` | [pos: el ticket](../modulos/pos-ticket.md) |
| `W` | `ModalAsignarCliente` | `/api/caja/ticket/cliente`, `/api/clientes` | [fiado](../flujos/fiado.md) |
| `F11` | `ModalCancelarTicket` | `/api/caja/ticket/cancelar` | [pos: el ticket](../modulos/pos-ticket.md) |
| `D` (descuento), `E` (recargo) | `ModalAjuste` | `/api/caja/ticket/ajustes…` | [pos: el ticket](../modulos/pos-ticket.md) |
| `R`, `Alt+I`, `Y` | `ModalMovimientoCaja`, `ModalPagoProveedor` | `/api/caja/movimientos`, `/api/proveedores` | [contabilidad: la caja](../modulos/contabilidad-caja.md) |
| `X`, `F2`, `Z`, `F6` | `ModalCierreX`, `ModalDeclaracion`, `ModalReimprimirCierre` | `/api/caja/turno/…`, `/api/caja/cierres` | [Cierre Z](../flujos/cierre-z.md) |
| `Alt+T` | `ModalConsultarVentas`, `ModalDevolucion`, `consultar/` | `/api/ventas…` | [devolución](../flujos/devolucion.md) |
| `Alt+Z` | `ModalInformeVentas` | `/api/informes/ventas` | [hoy e informes](gestion-hoy-e-informes.md) |
| `U` | `ModalOperador` | `/api/operador` | [permisos y PIN](../flujos/permisos-y-pin.md) |
| Sin tecla | `ModalSenaEnvase`, `ModalProductoRapido` | `/api/caja/ticket/senas-envases`, `/api/caja/senas-envases/devolucion`, `/api/caja/ticket/producto-rapido` | [pos: el ticket](../modulos/pos-ticket.md) |
| Sin tecla | `ModalNotas` | `/api/notas-turno…` | [contabilidad: la caja](../modulos/contabilidad-caja.md#notas-y-mermas) |

La lista completa de rutas y quién las atiende está en [rutas.md](../generado/rutas.md).

### Las notas del turno

`ModalNotas` se abre siempre con `modales.abrirNotas()`, desde cuatro lugares, y ninguno es `MenuCaja`: el botón del
encabezado (`BotonNotas`, en `CajaCabecera`), la banda (`AvisoNota`, en `CajaAvisos`), la caja cerrada (`CajaSinTurno`) y
la ventana de abrir turno (`ModalFondoFijo`). El estado está en `stores/notasTurno.svelte.ts`, las cuentas en
`lib/notasTurno.ts` y el cliente en `lib/notasTurnoApi.ts`. Para sacarla hay que mirar además
`stores/modalesCaja.svelte.ts` (la abre y la cierra), `views/CajaPC.svelte`, `stores/turno.svelte.ts`, `lib/turno.ts`,
`stores/operacionesCaja.svelte.ts`, `teclado/modalesCaja.ts`, el tipo `nota` de la banda y, en `frontend/e2e/`,
`notas-turno.spec.ts` y `ayudas.ts`.

### Sumar un aviso a la banda

Para un texto suelto alcanza con `avisoCaja`, o `avisarBien` si es una buena noticia, los dos en `modales`
(`stores/modalesCaja.svelte.ts`). Un aviso con botones o prioridad propia lleva:

1. **`lib/avisosCaja.ts`**: su tipo en `TipoAviso` y su lugar en `PRIORIDAD_AVISOS`. Nada va antes que `qr`, que es plata
   cobrada sin ticket. El aviso del sistema no está en esa lista: se ve solo sin otro aviso, salvo `tope` y `retiro`, que le
   ceden el lugar (`repartoAvisos`).
2. **`components/caja/CajaAvisos.svelte`**: la propiedad, su renglón en `candidatos`, su nombre en `NOMBRE_AVISO` y su
   dibujo.
3. **`views/CajaPC.svelte`**: pasarle el dato, que sale de un store.
4. **Las pruebas**: `lib/avisosCaja.test.ts` y `components/caja/CajaAvisos.test.ts`.

## Lo que parece de la caja y se comparte

- `ModalInformeVentas` es también Informes › Ventas; `components/salud/ModalAvisos.svelte`, también Hoy y el Cierre Z.
- `ModalOperador` lo abren Productos y el Asistente.
- `components/consultar/VentanaNotaCreditoVenta.svelte` la usa la ficha del cliente.
- `ModalCobroCC` es el mismo cobro de deuda que abre Clientes.
- El código de la búsqueda (`stores/busqueda.svelte.ts`) lo usa además Etiquetas, con su propio estado. **El alta de
  producto no se comparte**: la caja tiene `ModalProductoRapido` y Gestión, `FormProducto`.
- `FacturarCobro` y `NoEsVentaConPin` (`components/cobros/`) sirven a la columna de la caja y a la pantalla Cobros. La
  fila no: la caja usa `FilaCobroRecibido` y la pantalla `TablaCobros`.

## Trampas

- **No desarmes los stores.** `const { abierto } = modales` copia el valor y deja de cambiar. Se usan siempre enteros.
- **El orden de los `$effect` es a propósito**, y `cobro.crearEfectos()` va después de los de carga, conexión, foco y
  espera. Un efecto nuevo va al final.
- **Antes de abrir una ventana se mira `modales.abierto`, y otra vez después de cada `await`.** En el medio pudo abrirse
  otra.
- **`avisoCaja` lo escriben muchos.** Lo que salió bien va con `avisarBien`, así se va solo con el próximo producto. Un
  error queda, pero abrir otra ventana suele borrarlo. El de «sin conexión» lo saca la reconexión.
- **La banda muestra un aviso por vez**, el más urgente, además del error del ticket y del código que no existe, que no
  quedan tapados. Los demás quedan detrás de «Ver N avisos más». Si el tuyo no aparece, mirá el orden en
  `lib/avisosCaja.ts`.
- **Un ticket que desaparece cierra el cobro y la cancelación.** Pasa cuando el cobro entró y se perdió la respuesta.
- **Los retiros, ingresos y pagos a proveedor guardan su clave en el navegador** antes de mandar
  (`lib/movimientoPendiente.ts`). Si la respuesta se pierde, el próximo envío usa la misma.
- **Salir del Cierre Z a ver los tickets en espera o los cobros** no pierde lo contado, pero al volver se pide de nuevo
  el resumen: el efectivo esperado pudo cambiar.
- **Venir de Conciliación o Facturas con una venta** funciona por 10 segundos. Si la caja no pudo abrir Ventas en ese
  rato, el pedido se descarta.
- **En Ventas, un entero busca por número y por importe a la vez.** Son dos pedidos que se unen.
- **El visor del cliente es otra ventana.** El QR de una factura le llega por el navegador (`lib/visorFactura.ts`), no
  por el servidor: las dos ventanas tienen que ser del mismo navegador, en la misma PC.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una acción con tecla | La receta [Atajo](../recetas/atajo.md) |
| Una ventana nueva | [Teclado y lector](teclado-y-lector.md#sumar-una-ventana-a-la-caja) |
| Una opción de los menús | `MenuCaja` y la acción que ya exista |
| Un aviso nuevo, o cuál gana | [Sumar un aviso a la banda](#sumar-un-aviso-a-la-banda) |
| Un renglón del ticket | `CajaTicket`; los textos, `lib/lineaTicket.ts` |
| Qué pasa con una lectura | `teclado/lecturaCaja.ts` |

## Pruebas que lo cuidan

- Vitest: `stores/operacionesCajaEspera.test.ts`, `stores/operacionesCajaAvisos.test.ts`,
  `stores/entradaCaja.svelte.test.ts`, `stores/ticket.svelte.test.ts`, `stores/espera.svelte.test.ts`,
  `stores/aperturasCaja.svelte.test.ts`, `components/caja/CajaAvisos.test.ts` y
  `components/caja/cambiosUsoCaja.test.ts`.
- `frontend/e2e/`: `caja-*.spec.ts` y `caracterizacion-*.spec.ts` (el comportamiento de siempre),
  `modales-diseno-*.spec.ts`, `consultar-ventas.spec.ts`, `notas-turno.spec.ts`, `salud.spec.ts`,
  `aviso-retiro.spec.ts`, `offline.spec.ts` y `conexion.spec.ts`.
