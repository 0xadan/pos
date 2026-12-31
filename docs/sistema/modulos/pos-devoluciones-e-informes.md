# pos: devoluciones e informes

Lo que pasa con una venta ya cobrada: devolverla, volver a imprimirla y sumarla en los informes. Leelo si vas a
tocar algo de eso. El recorrido de una devolución, con la pantalla, está en [el flujo de
devolución](../flujos/devolucion.md). Las tablas, en [Datos: ventas](../datos/ventas.md). El índice, en
[pos](pos.md).

## Para qué está

Una venta cobrada no se borra, y en ella solo cambian el estado y la cantidad devuelta de cada renglón. Lo demás
se anota aparte: una devolución, una [nota de crédito](fiscal-notas-de-credito.md) o un renglón de auditoría.

## Devolver una venta

`RegistrarDevolucion` (`pos/servicio/devolucion.go`) atiende «devolver productos» y «anular toda la venta». Son
lo mismo con distinta cantidad: anular es devolver todo lo que queda.

Las cuentas son de `ValidarDevolucion` (`pos/dominio/devolucion.go`):

- Cada producto se devuelve a lo que se pagó **de verdad**: los descuentos y recargos del ticket se reparten entre
  los renglones (`ProrratearItemsVenta`).
- La plata vuelve por los medios con que se pagó, y por cada uno no más de lo que entró.

Aparte, `controlarDevolucionConOferta` (`pos/servicio/ofertas.go`) exige devolver junto todo lo que entró en una
oferta por cantidad, combo o cruzada. Si no, `oferta_incompleta`. Lo vendido con una oferta por precio se
devuelve suelto.

Qué hace cada módulo:

| Parte | Qué hace |
| :--- | :--- |
| `contabilidad` | Pago negativo en el turno abierto ahora, no en el de la venta; el fiado baja la deuda del cliente |
| `catalogo` | Repone el stock |
| `fiscal` | Reserva la nota de crédito si lo devuelto estaba facturado, en la misma transacción |
| `hardware` | Abre el cajón si sale efectivo |

**No llama a Mercado Pago.** La plata de un QR, una transferencia o una tarjeta la devuelve la persona, y la
pantalla se lo dice. Es distinto de salir de un cobro mixto a medio pagar, donde sí se le pide el reembolso de
QR y Point ([El cobro](pos-cobro.md)).

**Señas y envases** se devuelven con el ticket, como cualquier renglón, o sin ticket con
`DevolverSenaEnvaseSinTicket`: siempre en efectivo y siempre con PIN.

**El permiso «devoluciones»** de un cajero le evita el PIN solo si no anula la venta y lo devuelto en total no
pasa la mitad (`excedePermiso`).

## Consultar y reimprimir

- `ListarVentasDelPeriodo` y `DetalleVenta` alimentan la ventana de Consultar ventas (`Alt+T`).
- Al pedir la reimpresión, la caja avisa «Imprimiendo ticket Nº N» (`mensajeReimprimiendo`, `frontend/src/lib/impresora.ts`).
- `ReimprimirUltimo` (`P` y `Alt+P` en Escaneo) busca la última venta **confirmada** de esa pantalla. Una con devolución no cuenta:
  hay que buscarla en Consultar ventas.
- `ReimprimirComprobante` imprime una sola factura, y solo si ya tiene CAE (el número con que ARCA la autoriza).
- Reimprimir no pide PIN. El **primer** pedido del ticket de una venta (el del cobro, o el primero de `Alt+P`/`Alt+T` si el
  cobro no imprimió) sale sin «REIMPRESIÓN», sin auditoría y esperando el CAE si hay facturación en curso. Los siguientes
  salen con «REIMPRESIÓN» y quedan en la auditoría (`TICKET_REIMPRESO`); «Imprimir factura» también audita. Pasa por la cola, con
  120 segundos de ventana desde que se pide.
- `AbrirCajonSinVenta` (`G`) pide PIN, o el permiso «abrir cajón».

## Informes

Se calculan cada vez; no hay totales guardados. Control sale de la auditoría y los demás, de las ventas.

| Informe | Qué muestra | Función |
| :--- | :--- | :--- |
| Ventas | Por día, medio, producto y rubro; las cuatro vistas dan el mismo neto | `InformeVentas` (`pos/servicio/informe.go`) |
| Rentabilidad | Lo vendido menos el costo y las comisiones | `Rentabilidad` (`pos/servicio/rentabilidad.go`) |
| Mapa de productos | Qué se vende mucho y qué deja plata, en 30 o 60 días | `MapaProductos` |
| Control | Cajón sin venta, devoluciones, descuentos y tickets cancelados, contados por operador. Renglones quitados, retiros e ingresos solo se listan | `InformeControl` (`pos/servicio/informe_control.go`) |

- En Ventas, Rentabilidad y Mapa, las ventas se leen en tramos de 15 días (`porTramos`), dentro de una sola
  transacción: ocupa poca memoria y no mezcla dos momentos de la base. El máximo es un año.
- Los días son los de Buenos Aires, aunque las fechas se guarden en UTC.
- El costo sale del que se congeló en el renglón al vender. Si no había, se estima y el informe lo aclara.
- La comisión es la que informó Mercado Pago. Si no llegó, se calcula con la tarifa cargada. Sin tarifa cuenta
  como cero y el informe lo avisa.
- Imprimir un informe sale directo a la impresora, sin pasar por la cola. Si falla, se ve en el momento.
- **La hora pico** (`/api/informes/ventas/hora-pico`) sale del mismo cálculo y devuelve solo la mejor franja de dos
  horas seguidas, con su porcentaje del neto. Las 24 horas ya se suman (`horas`, en `acumInforme`,
  `pos/dominio/informe.go`), pero no salen de ahí: para «ventas por hora» falta exponerlas. Una devolución resta en la
  hora en que se hizo.

**Ventas lo ve el Cajero**, con su planilla (CSV) y su impreso; los demás informes son solo del Dueño. El filtro
(`ClavesCosto`) saca del JSON solo las claves de su lista, por nombre exacto: hay costos y márgenes, **ninguna de
ganancia**. La planilla y el papel no los toca. Una ganancia nueva le llegaría al Cajero por los tres lados, y un costo,
por la planilla y el papel (también por el JSON, si su clave no está en la lista). Hoy no va ninguno. Una columna
nueva en la planilla hace fallar `informes_test.go`, que fija las columnas, pero en las pruebas del informe no se vio
ninguna que mire qué ve el Cajero. Hay que sacarlo a mano según quién pide, como hace `veCostos` en mermas.

Para mostrar la ganancia en Ventas: el costo de cada renglón vendido ya se lee (`VentasInforme`), pero el de las
devoluciones no. Rentabilidad ya hace esa cuenta, con costo estimado y comisiones, por producto y por rubro
(`pos/dominio/rentabilidad.go`): conviene partir de ahí y no escribir otra.

## Reglas que no se rompen

`.claude/rules/cobros.md` (clave de solicitud en las devoluciones), `.claude/rules/arca.md` (nota de crédito),
`.claude/rules/dinero.md` (costo real y estimado) y `.claude/rules/seguridad.md` (qué pide PIN).

## Trampas

- **La cantidad devuelta se escribe antes que el estado.** Un trigger de `item_venta` rechaza el cambio si la venta
  ya figura anulada.
- **Repetir una devolución con la misma `clave_solicitud` devuelve la primera** (200 en vez de 201). Con otros
  productos, medios, montos o motivo da `clave_repetida`. No compara qué factura se eligió para la nota de
  crédito.
- **Si no se pudo armar la factura de la venta, casi siempre no deja devolver** (`facturacion_con_error`),
  porque el pedido se sigue reintentando. Solo si ese evento quedó en `ERROR` se devuelve sin nota de crédito,
  con un aviso.
- **Una seña cobrada no es ganancia.** Los informes de ventas la separan; un informe nuevo tiene que hacer lo
  mismo.
- **Los umbrales del mapa** (`config/rentabilidad.json`) se leen al arrancar. Uno inválido no frena nada: usa
  los de fábrica y lo anota en el registro.

## Pruebas que lo cuidan

En `backend/internal/pos/`: `pos/dominio/devolucion_test.go` (reparto de descuentos),
`pos/servicio/devolucion_test.go`, `pos/servicio/devolucion_clave_test.go`, `pos/servicio/nota_credito_test.go`,
`pos/servicio/reimpresion_test.go`, `pos/servicio/informe_tramos_test.go`, `pos/dominio/rentabilidad_test.go` y
`pos/dominio/mapa_productos_test.go`. Del informe de Ventas, además: `pos/dominio/informe_test.go`,
`pos/dominio/informe_hora_pico_test.go`, `pos/adaptadores/http/informes_test.go` (que la planilla diga lo mismo que la
pantalla) e `informe_imprimir_test.go`. En el navegador, `ajustes-devoluciones`, `consultar-ventas`,
`informe-ventas`, `informe-control` y `rentabilidad` (`frontend/e2e/`).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Cuánto se puede devolver y por qué medio | `ValidarDevolucion` y `frontend/src/lib/devolucionForm.ts` |
| Qué pide PIN en una devolución | `RegistrarDevolucion` y `excedePermiso` |
| Qué ofertas se devuelven enteras | `controlarDevolucionConOferta` |
| Una columna de un informe | El cálculo en `pos/dominio/informe.go` o `pos/dominio/rentabilidad.go`; el JSON y el CSV, campo por campo, en el archivo del mismo nombre de `pos/adaptadores/http/`; el tipo en `frontend/src/lib/informesApi.ts` o `rentabilidadApi.ts` |
| Una acción nueva en el informe de control | `pos/dominio/informe_control.go` **y** la lista fija de acciones del SQL, en `pos/adaptadores/sqlite/informe_control.go`. Si falta ahí, no aparece y no da error |
| El ticket impreso | `backend/internal/hardware/`; los datos los arma `pos/servicio/ticket_impreso.go` |
| Un informe impreso | `pos/servicio/informe_impreso.go`, `pos/servicio/listados_impresos.go` y `pos/adaptadores/impresora/` |
