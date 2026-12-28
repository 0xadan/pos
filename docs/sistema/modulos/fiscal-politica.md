# fiscal: qué se factura

Qué cobro lleva factura, por cuánto, con qué CUIT y a nombre de quién; los topes y la conciliación del mes. Leelo si
vas a cambiar cualquiera de esas decisiones. Cómo se le pide el CAE a ARCA está en [Emisión](fiscal-emision.md), y cómo
se anula, en [Notas de crédito](fiscal-notas-de-credito.md). El índice es [fiscal](fiscal.md).

## Para qué está

Que cada pago que tiene que llevar factura tenga **una y solo una**. La misma plata puede llegar por dos caminos: el
cajero anota una transferencia en la venta y Mercado Pago la informa como un cobro recibido. Buena parte de este código
existe para darse cuenta.

## Servicios principales

En `backend/internal/fiscal/servicio/`: `facturacion.go` (ventas y cobros de cuenta), `facturacion_cobro.go` (cobros
recibidos), `rubros.go`, `tope.go`, `facturado_externo.go` y `conciliacion.go`. Las reglas puras están en
`fiscal/dominio/politica.go`, `cobro_recibido.go`, `receptor.go`, `tope.go` y `conciliacion.go`.

## Qué se factura

| Se cobró con | Factura | Monto | CUIT |
| :--- | :--- | :--- | :--- |
| Transferencia, QR o tarjeta en una venta | Una por cada pago | El del pago, con recargo | El de la cuenta donde entró |
| Efectivo o fiado en una venta | Solo si se pidió (tecla `C`), una por los dos juntos | La suma, menos lo ya facturado por adelantado | El que se eligió |
| Cobro de una deuda, digital | Una | Lo que cubre deudas sin facturar, más lo que sobra a favor | El de la cuenta |
| Cobro de una deuda, en efectivo | Solo si se pidió | Igual que el digital | El que se eligió |
| Cobro recibido sin venta | Una | Lo que entró. Con una parte devuelta sale solo a mano, por lo que quedó | El de la cuenta |

La regla de las ventas es `PoliticaDigitales.Decidir`. Se elige con `politica_facturacion` en `config/features.json`;
hoy hay una sola, `digitales`, y otro valor corta el arranque.

## Cómo se crea el comprobante

`ManejadorFacturacion.Manejar` calcula **dos veces**. La primera solo lee y decide si hay que esperar o si se omite por
falta de datos del cliente. La segunda corre dentro de la transacción que cierra el evento, y es la que decide qué
comprobantes se crean. Ahí mismo los inserta y publica su emisión: o queda todo, o nada.

Por cada comprobante mira, en este orden:

1. **Si hay que esperar a una persona.** Un pago que puede ser un cobro ya facturado espera a que el Dueño elija cuál
   es. Los demás pagos de la venta salen igual. Vuelve a mirar cada minuto.
2. **Si la plata ya se facturó por el otro camino.** Un pago unido a un cobro recibido que ya tiene factura, también
   rechazada o descartada, no lleva otra, salvo que esa esté anulada entera (`facturadoPorSuCobro`).
3. **Si faltan los datos del cliente.** Sin receptor y con un monto igual o mayor al tope, no se crea: el evento cierra
   con `omitido_receptor` y la venta queda a la vista en Facturas.
4. **Si ya tiene.** Una factura anterior propia, en cualquier estado, también descartada o anulada, alcanza para no
   crear otra (`yaTieneComprobante`).
5. **Si el CUIT tiene punto de venta.** Sin él, ese comprobante espera y vuelve a mirar cada 5 minutos.

Un evento que no se puede leer se cierra **sin facturar**. Un `VentaFacturacionPedida` sin `politica`, también.

### Los cobros recibidos

Tienen un control más, porque nadie los miró al cobrar. Cuando el pedido salió solo del Cierre Z, el manejador le
pregunta a Mercado Pago si hubo una devolución y, ya dentro de la transacción, vuelve a buscar dudas de duplicado.
Cuando lo pidió el Dueño con «Facturar», las dos cosas se miraron antes de encolar y no se repiten; si Mercado Pago no
contestó, el Dueño pudo seguir igual.

Ni a mano se factura un cobro ya unido a un pago o que ya cerró un cobro de la caja, con factura anterior, sobre el
tope, de una cuenta sin rubro o con un rubro no habilitado, o devuelto entero (`EvaluarCobroRecibido`). El recorrido
está en [cobros recibidos](../flujos/cobros-recibidos.md).

## El receptor y su tope

Desde cierto monto, ARCA exige identificar al cliente. Es el tope de RN-09, `arca_tope_consumidor_final_centavos` en
`config/features.json`: **igual ya cuenta**, y 0 quiere decir que no se exige nunca. Se compara contra el monto de cada
comprobante, no contra el total del ticket.

Se controla **al abrir el cobro**, con el cliente adelante (`evaluarApertura`,
`backend/internal/pos/servicio/validacion_fiscal.go`; para una deuda, en `contabilidad`). Ahí se guardan el receptor y
el tope que regía. El módulo fiscal solo verifica contra ese valor guardado, así que cambiar el tope hoy no afecta lo
que ya se empezó a cobrar. En una deuda por debajo del tope, si no se mandan datos, se usa el documento de la ficha del
cliente.

No confundirlo con el **tope del Monotributo**, que es cuánto puede facturar un CUIT en 12 meses.

## Los rubros

Cada CUIT puede tener una lista de rubros habilitados. **Sin lista, factura todos**, y por eso guardar una lista vacía
se rechaza. En una venta el control se hace al abrir el cobro y el cajero puede confirmar igual: queda en la auditoría.
En un cobro recibido no hay a quién preguntarle, así que se usa el rubro de la cuenta: si no tiene, o no está
habilitado, no se factura.

## El tope del Monotributo

`tope.go` suma, por CUIT y en los últimos 12 meses:

- las facturas con CAE, menos sus notas de crédito. Una nota resta recién con su CAE, y solo si su factura también es
  de esos 12 meses;
- las facturas en trámite, ya creadas. Un pedido que todavía espera (por ejemplo, sin punto de venta) no suma;
- lo que el Dueño cargó como facturado por afuera del sistema, por mes (`facturado_externo.go`).

Las rechazadas y las descartadas no cuentan. Todo sale de la base: no le pregunta a ARCA. Avisa desde el 80 %
(amarillo), el 95 % (rojo) y al llegar al 100 % (superado), y sugiere el CUIT con más margen. **Avisa, no frena**: con
el tope pasado se sigue facturando.

## La conciliación

`Conciliador` cruza los cobros digitales del mes con sus comprobantes y lista lo que no cierra: sin factura, con dos,
con otro monto, con otro CUIT, rechazado, devuelto sin nota de crédito y algunos más (`Conciliar`,
`fiscal/dominio/conciliacion.go`). Solo lee la base: no consulta a ARCA ni a Mercado Pago, y no corrige nada. También
arma la planilla por CUIT y el paquete para el contador. Es la red de seguridad de todo lo demás: si aparece un caso
nuevo de factura repetida, conviene sumarlo ahí además de corregirlo.

## Puertos y adaptadores

`RevisorCobros`, que implementa `pagos`: `ComprobarDevolucion` sale a la red y va fuera de la transacción;
`FrenarSiDuplica` va adentro.

## Tablas propias

`cuit_rubro`, `tope_monotributo` y `facturado_externo`. Además lee `pago`, `venta`, `cobro_recibido`, `movimiento_cc` y
las vistas de lo facturable, que son de otros módulos ([Datos: cuenta corriente](../datos/cuenta-corriente.md)).

## Rutas

`/api/fiscal/cuits/…`, `/api/fiscal/topes`, `/api/fiscal/tope`, `/api/fiscal/conciliacion` y
`/api/fiscal/exportacion/…`.

## Eventos

Consume los tres pedidos de factura y publica `ComprobanteEmisionPedida`. El formato de los tres lo comparan con quien
los publica `contratos_test.go` y `contratos_campos_test.go`, en `backend/cmd/server/`.

## Quién depende de él

La devolución usa el mismo cálculo (`planVenta`) para saber si todavía falta crear una factura de esa venta. La lista
de Facturas, para decir qué espera cada pedido.

## Reglas que no se rompen

`.claude/rules/arca.md`, en «Qué se factura» y «Antes de cobrar». Los motivos:
`docs/decisiones/0040-politica-facturacion-imputacion-fifo.md`, `0041-cuit-rubro-receptor.md`, `0097-saldo-a-favor.md`,
`0112-facturado-fuera-del-sistema.md` y `0114-facturas-de-cobros-al-cierre.md`.

## Trampas

- **El CUIT de un pago unido a un cobro recibido es el de la cuenta donde entró la plata**, no el de la cuenta que
  eligió el cajero (`cuitDelCobro`).
- **Un pago digital sin CUIT se saltea con un aviso en el registro**; en la `C` y en un cobro de cuenta es un error que
  se reintenta. Un CUIT que no está dado de alta es un error siempre.
- **Un medio de pago nuevo hay que sumarlo en varios lugares.** Si falta en `esDigital`, se cobra y no se factura, sin
  ningún error. La lista está repetida en el SQL de `conciliacion.go` y `sin_factura.go`
  (`backend/internal/fiscal/adaptadores/sqlite/`): si falta ahí, tampoco se ve que falta la factura. Y en
  `pagos_anotados.go` y `cobros_recibidos.go` (`backend/internal/pagos/adaptadores/sqlite/`): si falta ahí, el pago no
  frena la factura de su cobro recibido y la misma plata **se factura dos veces**.
- **Un cobro de cuenta anulado no factura nada**: la vista de lo facturable da 0.

## Pruebas que lo cuidan

En `backend/internal/`: `fiscal/dominio/politica_test.go` y sus hermanas `politica_*_test.go`,
`fiscal/dominio/cobro_recibido_test.go`, `fiscal/dominio/rn09_vector_test.go`, `fiscal/servicio/facturacion_test.go`,
`fiscal/servicio/facturacion_cobro_test.go`, `fiscal/servicio/transferencia_a_elegir_test.go`,
`fiscal/servicio/tope_test.go` y `fiscal/servicio/conciliacion_test.go`. La pantalla:
`frontend/e2e/facturacion.spec.ts`, `fiscal-tope.spec.ts`, `receptor-venta-chica.spec.ts` y `conciliacion.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué pago lleva factura | `fiscal/dominio/politica.go`; la pantalla lo anticipa en `frontend/src/lib/fiscalCobro.ts` |
| Qué se factura de una deuda | La vista `cobro_cc_facturable` (migración) y `planCC` |
| Los datos del cliente | `validarReceptor` está **repetido** en `pos/servicio/validacion_fiscal.go` y en `fiscal/dominio/receptor.go`: cambiar los dos |
| El tope de identificación | `config/features.json` |
| Una inconsistencia nueva en la conciliación | `Conciliar` y `frontend/src/lib/conciliacionVista.ts` |
