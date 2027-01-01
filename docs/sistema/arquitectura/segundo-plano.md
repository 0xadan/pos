# Trabajo en segundo plano

Lo que el servidor hace sin que haya un pedido esperando: el outbox, los pollers de Mercado Pago y la
subida a Drive. Leelo si vas a agregar un efecto posterior a una venta, o si algo quedó sin imprimir o
sin facturar. En qué orden arrancan y se paran está en [Arranque y apagado](arranque-y-apagado.md).

## El outbox

El problema que resuelve: si la venta se guarda y después se corta la luz, ¿quién imprime y factura? El
evento se guarda en la tabla `outbox` en la misma transacción que la venta. O quedan los dos o no queda
ninguno. Un worker (`shared/outbox`) los procesa después.

```mermaid
stateDiagram-v2
  PENDIENTE --> EN_PROCESO: lo toma el worker
  EN_PROCESO --> PROCESADO: salió bien
  EN_PROCESO --> PENDIENTE: falló o hay que esperar
  EN_PROCESO --> ERROR: se acabaron los intentos
```

Cada evento pasa por dos transacciones cortas, con el trabajo en el medio: una lo toma, el manejador
imprime o llama a ARCA **sin ninguna transacción abierta**, y la otra anota el resultado. Lo que el manejador
tenga que guardar lo devuelve en `Resultado.Aplicar`, que corre en esa segunda transacción. Si escribe por su
cuenta, un corte puede dejar el dato guardado y el evento sin cerrar. Si el programa
muere en el medio, el evento quedó en proceso; el próximo arranque lo devuelve a pendiente y se hace de
nuevo. Por eso un manejador puede correr dos veces con el mismo evento y tiene que dar igual.

`ERROR` es un final sin salida: no hay pantalla que lo muestre ni nada que lo reintente (la función
`Reintentar` existe, pero nadie la llama). Está aceptado en `docs/decisiones/0044-nota-credito.md`. Si le
pasa a `VentaConfirmada`, no se abre el cajón, no sale el ticket y un pago digital queda sin factura. Eso
último se ve recién en la conciliación (el control que compara lo cobrado con lo facturado), como «Cobrado
sin comprobante».

El worker mira la cola cada segundo, y también apenas alguien lo despierta (`Despertar`), para no
demorar el cajón.

### Los dos carriles

- **Caja:** cajón, impresos, la balanza y todo lo que no sale a la red.
- **Fiscal:** lo que sale a la red y puede tardar segundos. Emitir en ARCA, y pedir la factura de un cobro
  recibido, que antes le pregunta a Mercado Pago si hubo una devolución.

Van a la vez, y dentro de cada uno los eventos van de a uno. Antes había un solo carril y una factura lenta
retrasaba el ticket siguiente. Entre carriles no hay orden asegurado: un manejador que necesita algo del
otro mira si ya está y, si no, pide seguir más tarde (`SeguirEn`). Eso no cuenta como un intento fallido.
En el de la caja pasan primero los eventos que nunca fallaron, para que uno roto no tape a los demás.

### Reintentos

Una falla espera 2 segundos y el doble cada vez, hasta 10 minutos. Por defecto son 10 intentos. Los de
facturación y los de la balanza no tienen tope. Los de la impresora tienen el suyo y, además, vencen: un
cajón que se abre minutos tarde es peor que uno que no se abre. Qué carril y qué tope tiene cada evento
está en [`generado/eventos.md`](../generado/eventos.md).

**Si la hora de la PC estuvo adelantada y se corrige**, un próximo intento puede quedar en una fecha falsa. Como ninguna
espera pasa de 10 minutos (`EsperaMaxima`), lo que esté más lejos se toma como vencido y sale solo (`DeHoraCorregida`,
`backend/internal/shared/outbox/outbox.go`). La excepción es `Detenido` (año 9999), que nunca sale solo. La subida a
Drive, la espera de Mercado Pago y los pedidos de la impresora aplican la misma idea con su propio máximo. Una espera
nueva tiene que respetar ese máximo: si no, se adelantaría.

### Qué pasa al confirmar una venta

```mermaid
flowchart TD
  V[Venta y VentaConfirmada en la misma transacción] --> R[Repartidor]
  R --> C[CajonAperturaPedida]
  R --> F[VentaFacturacionPedida]
  R --> T[TicketImpresionPedida]
  F --> E[ComprobanteEmisionPedida, carril fiscal]
  E -. el ticket espera un rato la factura .-> T
```

El repartidor (`pos/servicio/repartidor.go`) convierte un evento en varios, cada uno con sus reintentos.
Van en ese orden para que facturar no demore el cajón. No todas las ventas publican los tres: el cajón
sale solo si corresponde abrirlo y el ticket solo si se pidió imprimir.
`VentaFacturacionPedida` no habla con ARCA: decide qué facturas corresponden y las crea pendientes. La que
sale a la red es `ComprobanteEmisionPedida`.

Un cupón de sorteo (`CuponSorteoImpresionPedida`) sale después del ticket, en la misma transacción que la venta. A
diferencia del ticket, no vence a los 120 s: reintenta hasta que la impresora lo saca. Ver
[ofertas: sorteo](../modulos/ofertas-sorteos.md).

## Los pollers

Todos consultan a Mercado Pago, porque Mercado Pago no puede avisarle a una PC que escucha solo en su
propia dirección.

| Tarea | Ritmo | Cuándo sale a la red | Código |
| :--- | :--- | :--- | :--- |
| Cobros de la caja (QR, Point, transferencia) | 2 s | Solo por cuentas con un cobro abierto | `CorrerPollerQR` en `pos/servicio` |
| Deuda que se paga con QR | 2 s | Solo con un cobro de cuenta abierto | `VueltaCobrosIntegrados` en `contabilidad/servicio` |
| Transferencia de un cobro de cuenta | 2 s | Con una espera abierta, y 30 s más por si la transferencia aparece tarde | `VueltaTransferencias` en `contabilidad/servicio` |
| Cobros recibidos sin venta | 30 a 60 s por cuenta | Siempre, en las cuentas marcadas para verlos | `CorrerPollerCobros` en `pagos/servicio` |

Los cuatro comparten un control (`pagos.NuevoControlLimiteMP`): un candado por cuenta, para no consultar
la misma dos veces a la vez, y la espera cuando Mercado Pago contesta que hay demasiados pedidos. Un
poller nuevo que no lo use rompe la espera de los otros.

Lo que hace falta seguir está en la base, no en memoria. Después de un reinicio cada poller lee qué quedó
abierto y sigue, aunque la integración se haya apagado en el medio.

**La revisión de ofertas** no sale a la red. `RevisarComisiones` corre cada minuto (`cadaTick` con `tickOfertas`, en
`cmd/server/main.go`): mira si cambió la comisión más alta cargada y, solo si cambió, anota las salidas de las ofertas
por categoría ([detalle](../modulos/ofertas-categoria.md#cuándo-se-fija-y-cuándo-sale)). Una comisión con fecha que
empieza a regir sin que nadie guarde nada se ve en un minuto.

## La subida a Drive

No va por el outbox: tiene su propia cola y su propio worker, porque un archivo grande con internet lento
ocuparía el carril durante minutos. La copia local se crea después de guardar el Cierre Z, nunca adentro
de esa transacción, y si hay una cuenta de Drive conectada entra en la cola.

## Para agregar un evento

1. La constante con su nombre, en el servicio que lo publica.
2. `Publicar` dentro de la transacción del dato, y `Despertar` después de guardarla si tiene que ser ya.
3. Un manejador que tolere correr dos veces, registrado en `run` antes de que arranque el worker, con su
   carril y su tope. El manejador repite el nombre del evento en una constante propia, porque un módulo no
   importa al otro: sumá el par a `TestContrato_EventosDelOutbox` (`backend/cmd/server/contratos_test.go`) y
   los campos a las listas de `contratos_campos_test.go`, en la misma carpeta.
4. Regenerar las listas. Si nadie maneja el evento, el generador corta con un error.

Con ejemplos y lo que más se olvida, en la receta [Evento del outbox](../recetas/evento-del-outbox.md).

En los datos del evento van identificadores, no secretos: `Publicar` rechaza claves que parecen sensibles.

## Qué lo controla

Las pruebas de `backend/internal/shared/outbox/` y las de cada manejador. Las reglas están en
`.claude/rules/base-de-datos.md`.
