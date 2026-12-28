# fiscal: notas de crédito y facturar de nuevo

Cómo se anula una factura, entera o en parte, y cómo se vuelve a hacer. Leelo si vas a tocar cualquiera de los cuatro
caminos que crean una nota de crédito. Cómo se devuelve la plata está en [devolución](../flujos/devolucion.md), y cómo
la autoriza ARCA, en [Emisión](fiscal-emision.md): es el mismo camino que una factura. El índice es
[fiscal](fiscal.md).

## Para qué está

Una factura con CAE no se borra ni se corrige. Se anula con una **nota de crédito**: otro comprobante que dice «de
aquella factura, restar tanto». Si estaba mal hecha, después se hace una nueva.

## Los cuatro caminos

| De dónde sale | Código | Mueve plata | Clave contra repetidos |
| :--- | :--- | :--- | :--- |
| Una devolución | `nota_credito.go`, dentro de la transacción de `pos` | Sí, la devolución | La de la devolución |
| Una venta, sin devolver | `NotaCreditoVenta` (`nota_credito_venta.go`) | No | `clave_solicitud` |
| Un cobro de cuenta | `NotaCreditoCuenta` (`nota_credito_cuenta.go`) | No | `clave_solicitud` |
| Un cobro recibido | `NotaCreditoCobro` (`nota_credito_cobro.go`) | No | **No tiene** |

Los archivos están en `backend/internal/fiscal/servicio/`. Los tres últimos corrigen solo la factura: no tocan plata,
stock ni lo que debe el cliente. Piden PIN. El motivo es obligatorio en el segundo y el tercero, y opcional en el
cuarto.

La de una devolución no pide un PIN propio: vale la autorización de la devolución. Un Cajero con ese permiso la hace sin
PIN, hasta la mitad de la venta.

Si la factura de un cobro recibido se unió después a un cobro de cuenta, también la anula el tercer camino. Si la
factura no es del cobro recibido sino de la venta o del cobro de cuenta, el cuarto la rechaza (`nc_por_devolucion`): hay
que ir por donde nació.

## Cómo se reserva el saldo

El **saldo** de una factura es su monto menos las notas que ya tiene, contando las que esperan a ARCA. Crear la nota en
`PendienteCAE` ya ocupa ese saldo, y la base no deja pasarse (`nc_supera_saldo`). Una nota rechazada lo libera, y al
reenviarla vuelve a pedirlo.

La factura cambia de estado recién cuando la nota **obtiene su CAE** (`AplicarNC`), en la misma transacción.

## Qué frena una nota

`BloqueoNC` mira en este orden: algún comprobante rechazado, una factura esperando a ARCA, otra nota esperando a ARCA.
Son de a una a propósito: así cada nota se calcula sobre algo ya resuelto.

En una devolución se suma `bloqueoDeVenta`, que mira si a la venta le falta crear alguna factura: hay que elegir la
transferencia, falta el punto de venta, hubo un error o todavía está en curso. La excepción es un `VentaConfirmada` en
`ERROR`: ahí la devolución sale **sin** nota de crédito y lo avisa. Por qué se aceptó está en
[Trabajo en segundo plano](../arquitectura/segundo-plano.md).

## Cómo se reparte una devolución

`RepartirNC` (`fiscal/dominio/nota_credito.go`) decide a qué factura le toca cada peso:

- **Devolución total:** una nota por cada factura, por todo su saldo.
- **Parcial:** lo que vuelve por un medio digital va contra la factura de ese medio. Lo que vuelve en efectivo o como
  menos deuda, contra la factura `C`, si hay.
- **Dos pagos del mismo medio, con alguna factura con saldo:** no adivina; la pantalla pide elegir la factura
  (`elegir_comprobante`) o decir que ese pago no tiene.
- **Lo que ya se había anulado sin devolver** no se repite.

## Facturar de nuevo

Para una venta cuya factura se anuló con notas de crédito autorizadas. `OpcionesFacturaDeNuevo` lista qué se puede
rehacer y `FacturarDeNuevoVenta` lo crea. Un cobro recibido y un cobro de cuenta no tienen esta acción.

| | La `C` (efectivo y fiado) | Un pago digital |
| :--- | :--- | :--- |
| Cuándo | Con algo anulado, aunque sea una parte | Solo si se anuló entera |
| Por cuánto | Lo anulado que no se volvió a facturar | El del pago |
| CUIT | Se puede cambiar | El de la cuenta donde entró la plata |
| Receptor | Se puede corregir | Se puede corregir |

En los dos casos la venta no puede tener devoluciones. En un pago digital se controla además que esa plata no esté ya
facturada por un cobro recibido (`PagoPorElegir`, de `pagos`). Repetir el pedido no hace otra: devuelve la que ya
salió.

## Puertos y adaptadores

`RevisorPagos`, que implementa `pagos`. Sin conectarlo, ningún pago digital se puede facturar de nuevo.

## Tablas propias

`devolucion_nc`, `nota_credito_venta`, `nota_credito_cc` y la vista `venta_refacturable`. La nota misma es una fila más
de `comprobante_fiscal`, de tipo 13. Ver [Datos: facturación](../datos/facturacion.md).

## Rutas

- `POST /api/ventas/{id}/comprobantes/{cid}/nota-credito`: de una venta.
- `POST /api/fiscal/comprobantes/{id}/nota-credito`: de un cobro de cuenta.
- `POST /api/fiscal/cobros-recibidos/{id}/nota-credito`: de un cobro recibido.
- `GET` y `POST /api/ventas/{id}/factura-de-nuevo`.

La de una devolución no tiene ruta propia: va en la de la devolución.

## Eventos

Todos publican `ComprobanteEmisionPedida` en la misma transacción que crea el comprobante.

## Quién depende de él

`pos` llama a `PlanNCEnLectura` antes de pedir el PIN, para frenar temprano, y a `ReservarNCEnTx` al guardar. La
anulación de un cobro de cuenta exige que su factura, si tiene, esté antes anulada por el total.

## Reglas que no se rompen

`.claude/rules/arca.md`, en «Nota de Crédito». Los motivos: `docs/decisiones/0044-nota-credito.md`,
`0048-nota-credito-cobro-recibido.md`, `0093-nota-credito-venta-sin-devolucion.md`,
`0109-nota-credito-fiado-y-cobro-de-cuenta.md` y `0124-volver-a-facturar-un-pago-digital.md`.

## Trampas

- **La nota de un cobro recibido no lleva clave.** Repetir la anulación total no hace daño: la segunda no encuentra
  saldo o choca con la primera. Una **parcial** repetida cuando la primera ya tiene CAE sí haría otra. Hoy la pantalla
  solo pide el total; quien agregue la parcial tiene que sumar la clave.
- **La factura de un pago puede estar colgada del cobro recibido.** `LeerNC` busca por los dos lados. Mirar solo
  `pago_id` devuelve plata sin anular la factura.
- **`InsertarNC` copia los datos de la factura.** Una nota con otro CUIT, punto de venta o receptor no es válida.
- **Una nota rechazada traba la venta**, no solo a sí misma: mientras exista no se puede devolver ni hacer otra.

## Pruebas que lo cuidan

En `backend/internal/`: `fiscal/dominio/nota_credito_test.go` (el reparto),
`fiscal/servicio/nota_credito_emision_test.go`, `fiscal/servicio/nota_credito_cobro_test.go`,
`fiscal/servicio/nota_credito_cobro_devolucion_test.go`, `fiscal/adaptadores/http/nota_credito_venta_test.go` y
`fiscal/adaptadores/http/factura_de_nuevo_test.go`. La pantalla: `frontend/e2e/nota-credito.spec.ts`,
`nota-credito-repetida.spec.ts` y `factura-de-nuevo-pago.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Contra qué factura va una devolución | `RepartirNC`; la pantalla lo anticipa en `frontend/src/lib/notaCredito.ts` |
| Cuándo una factura deja devolver | `BloqueoNC` y `bloqueoDeVenta` |
| Cuándo se puede facturar de nuevo | La vista `venta_refacturable` (la `C`) y `completar`, en `fiscal/servicio/factura_de_nuevo.go` (un pago) |
| Qué datos lleva la nota | `InsertarNC` (`fiscal/adaptadores/sqlite/nota_credito.go`) y sus triggers |
