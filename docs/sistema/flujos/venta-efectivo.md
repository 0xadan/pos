# Venta en efectivo

El recorrido completo de la venta más común: cargar productos, cobrar en efectivo, abrir el cajón e imprimir. Es el
primer flujo para leer, porque los demás cambian solo una parte de este. No cubre el cobro con Mercado Pago
([cobro mixto](cobro-mixto.md)) ni el [fiado](fiado.md). El detalle de cada pieza está en el módulo
[pos](../modulos/pos.md).

## Qué hace

El cajero pasa productos por el lector, aprieta `Espacio`, escribe con cuánto le pagan y aprieta `Enter`. El
sistema guarda la venta, abre el cajón y muestra el vuelto. Funciona sin internet de punta a punta.

La idea que lo ordena todo: **primero se guarda la venta, después se hace lo físico**. El cajón y la impresora van
por el outbox, una cola guardada en la base. Si la impresora está apagada, la venta queda bien igual.

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (pos)
    participant B as Base
    participant C as Cola
    participant I as Impresora y cajón

    Cajero->>P: pasa un producto
    P->>S: POST /api/caja/ticket/escanear
    S->>B: guarda el renglón y recalcula ofertas
    S-->>P: el ticket entero
    Cajero->>P: Espacio, monto y Enter
    P->>S: POST /api/caja/ticket/cobrar
    S->>B: en una transacción: venta, pago, stock y evento VentaConfirmada
    S-->>P: venta cobrada y vuelto
    S->>C: despierta la cola
    C->>B: Repartidor lee VentaConfirmada y guarda los pedidos
    C->>I: abre el cajón
    C->>I: imprime el ticket, si se pidió
    C-->>P: aviso solo si algo falló
```

## Paso a paso

**1. La tecla o la lectura llega a la caja.** `frontend/src/views/CajaPC.svelte` instala el lector
(`frontend/src/teclado/lectorDom.ts`), que distingue una lectura de alguien tecleando por la velocidad.
Según lo que haya abierto se decide adónde va (`destinoLectura`, en `frontend/src/teclado/modos.ts`). Con la caja
libre, se suma al ticket. Las lecturas entran en una fila y salen de a una, así que se puede pasar rápido.

**2. El servidor suma el producto.** El archivo que guarda el estado del ticket en la pantalla (un «store»),
`frontend/src/stores/ticket.svelte.ts`, manda `POST /api/caja/ticket/escanear`. `EscanearCodigo`
(`backend/internal/pos/servicio/ticket.go`) busca el código, crea la venta si es el primer renglón, agrega y
recalcula las ofertas. Tablas: `venta` e `item_venta`. Responde el ticket **entero** y la pantalla lo reemplaza:
no hay totales calculados en el navegador.

**3. Se abre la ventana de cobro.** `Espacio` o el botón «Cobrar» llegan a `abrirModalCobro`
(`frontend/src/stores/cobroCaja.svelte.ts`), que antes espera las lecturas pendientes. La ventana es
`frontend/src/components/ModalCobro.svelte`. Si no se escribe con cuánto pagan, se toma que pagaron justo.

**4. Se confirma.** `Enter` cobra y `P` cobra e imprime. La pantalla controla los montos (`validarCobro`, en
`frontend/src/lib/cobro.ts`) solo para avisar antes: el que decide es el servidor. `alConfirmarCobro` le agrega al
pedido el número de venta y lo manda a `POST /api/caja/ticket/cobrar`.

**5. El servidor cobra.** `CobrarTicket` (`backend/internal/pos/servicio/cobro.go`) valida, y en **una sola
transacción**:

- pasa la venta a `Confirmada` con su hora;
- inserta la fila de `pago` y su vuelto (lo hace `contabilidad`);
- descuenta el stock de los productos que lo controlan;
- guarda el evento `VentaConfirmada` en `outbox`.

O queda todo, o no queda nada. Los pasos finos están en [El cobro](../modulos/pos-cobro.md).

**6. La pantalla queda libre.** Muestra la venta cobrada con el vuelto grande (`fijarVentaAviso`) y la caja
vacía. Ya se puede atender al siguiente, aunque el ticket no haya salido.

**7. La cola reparte.** `Repartidor` (`backend/internal/pos/servicio/repartidor.go`) recibe `VentaConfirmada` y
guarda tres pedidos, en este orden: `CajonAperturaPedida`, `VentaFacturacionPedida` y, si se pidió imprimir,
`TicketImpresionPedida`. La cola los atiende de a uno.

**8. Se abre el cajón.** Lo hace `backend/internal/hardware/servicio/manejadores.go`, mandando un pulso a través
de la impresora.

**9. Se revisa si hay algo que facturar.** Lo hace `backend/internal/fiscal/servicio/facturacion.go`. El
efectivo no se factura, así que no crea nada. Si el cajero apretó la tecla `C` (hacer factura por la parte en
efectivo o fiado), la arma y sigue el flujo de [factura](factura.md).

**10. Se imprime el ticket**, si se pidió. Con una factura en camino, espera su autorización de ARCA hasta 10
segundos desde que se cobró. Si no llega, sale con la leyenda «Comprobante en trámite».

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet** | Nada: este flujo no la usa. La factura con `C` queda esperando | La venta sale normal |
| **La respuesta del escaneo no llega** | No se sabe si se sumó: escanear no lleva clave contra repetidos | Un aviso de que no hay conexión. Al volver, la pantalla relee el ticket; hay que mirarlo antes de pasar el producto otra vez |
| **Se corta la conexión al cobrar** | La venta pudo quedar cobrada. La pantalla no reintenta sola | Enseguida, un aviso que pide fijarse en Ventas antes de cobrar de nuevo |
| **El cobro queda colgado, sin respuesta** | Lo mismo. El pedido no se corta | A los 20 segundos puede salir a Ventas, con el mismo aviso |
| **El servidor falla al cobrar** | Se deshace la transacción | La pantalla relee el ticket. Dice «No se cobró nada» solo si lo comprobó |
| **Se repite el pedido** | La venta ya no está abierta: no cobra otra vez | «Agregá algún producto antes de cobrar.» o que el ticket cambió |
| **Se corta la luz antes de guardar** | No quedó nada de ese cobro | Al volver, el ticket sigue abierto |
| **Se corta la luz después de guardar** | La venta está. La cola sigue donde quedó | El cajón y el ticket salen solo si no vencieron (60 y 120 segundos) |
| **Impresora apagada o sin papel** | Reintenta hasta que vence y después descarta. La venta no cambia | Un aviso; se reimprime con `Alt+P` |
| **No se sabe si el cajón llegó a abrirse** | No se vuelve a mandar el pulso | Un aviso; se abre con `G` |

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| La tecla de una acción que ya existe | `config/atajos.json` |
| Una acción nueva con tecla | Además, `backend/internal/shared/atajos/catalogo.go`, `acciones.ts`, `caja.ts` y `despachoCaja.ts` (en `frontend/src/teclado/`) y su manejador en `CajaPC.svelte` |
| La ventana de cobro | `frontend/src/components/ModalCobro.svelte` y `frontend/src/components/cobro/` |
| Qué se valida al cobrar | `backend/internal/pos/dominio/cobro.go` y `frontend/src/lib/cobro.ts` |
| Qué se guarda al cobrar | `CobrarTicket` y `confirmarIntegrado`: [El cobro](../modulos/pos-cobro.md) |
| Si se imprime siempre, nunca o a pedido | `impresion_modo` en `config/features.json`; la regla, en `ResolverImpresion` |
| Lo que sale en el papel | `backend/internal/hardware/dominio/` |
| Los plazos del cajón y el ticket | `backend/internal/pos/servicio/eventos.go` |

## Pruebas que lo cuidan

- `backend/internal/pos/servicio/cobro_test.go`: que se guarde todo o nada, y qué lleva el evento.
- `backend/internal/pos/servicio/repartidor_test.go`: el orden y los vencimientos.
- `backend/cmd/server/fallas_proceso_test.go`: corta el programa en el medio y lo vuelve a levantar.
- `frontend/src/stores/cobroSinRespuesta.test.ts` y `cobroFallo.test.ts`: qué hace la pantalla ante la duda.
- `frontend/e2e/caja-cobro.spec.ts`, `cobro-sin-respuesta.spec.ts`, `caja-impresora.spec.ts` y `offline.spec.ts`.
