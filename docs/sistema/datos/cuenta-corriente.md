# Datos: cuenta corriente

Lo que debe cada cliente, qué pago cubrió qué fiado y qué parte ya se facturó. Leelo antes de consultar deudas o
de tocar un cobro de cuenta: es el tema con más trampas de la base. El pago en sí está en [Cobros](cobros.md) y
la factura en [Facturación](facturacion.md).

```mermaid
erDiagram
  cliente ||--o{ movimiento_cc : tiene
  venta |o--o{ movimiento_cc : "fiado o ajuste"
  movimiento_cc |o--o| pago : "si es un cobro"
  movimiento_cc ||--o{ imputacion_cc : "abono que paga"
  movimiento_cc ||--o{ imputacion_cc : "deuda que se paga"
  pago ||--o| anulacion_cobro_cc : "se anula con"
  anulacion_cobro_cc ||--o{ imputacion_cc_anulada : "suelta"
  imputacion_cc ||--o| imputacion_cc_anulada : "deja de contar"
```

## Las dos capas

**Los movimientos dicen cuánto se debe.** Cada fila de `movimiento_cc` suma o resta. El saldo es la suma de
todos los del cliente y **no se guarda en ningún lado**. Positivo es deuda; negativo, plata a favor.

| Tipo | Signo | Cuándo nace |
| :--- | :--- | :--- |
| `CARGO` | + | Una venta fiada, por la parte fiada |
| `PAGO` | − | Un cobro de cuenta. Tiene su fila en `pago` |
| `AJUSTE` | + o − | Devolución de un fiado, anulación de un cobro, corrección de la deuda inicial |
| `SALDO_INICIAL` | + | La deuda que el cliente traía al darlo de alta |

**Las imputaciones dicen qué pago cubrió qué deuda.** Imputar es asignar un pago a una deuda. Se reparte de la
deuda más vieja a la más nueva (`ImputarFIFO`, `backend/internal/contabilidad/dominio/imputacion.go`). Hacen
falta para saber qué se factura: un cobro digital, o en efectivo con factura pedida, no se factura siempre por
el total.

Ese cobro se factura por tres cosas:

- la parte que cubre fiados sin factura, que lleva `facturable = 1`;
- lo que vuelve a cubrir de un fiado cuya factura se anuló: queda en `facturable = 0` y se anota en
  `imputacion_cc_refacturada`;
- el sobrante, si lo hubo.

Por eso no alcanza con sumar `facturable = 1`: usar `cobro_cc_facturable`.

Un mismo pago puede cubrir la misma deuda en dos filas: una facturable y otra que no.

## Qué vista usar

Una vista es una consulta guardada con nombre. Estas existen porque la tabla cruda cuenta de más:

| Necesito | Usar | No usar, y por qué |
| :--- | :--- | :--- |
| Cuánto se imputó a una deuda | `imputacion_cc_vigente` | `imputacion_cc`: incluye las de cobros anulados |
| Si un fiado está facturado, o cuánto se puede volver a facturar | `cargo_cc_facturacion`, **las dos columnas** | `movimiento_cc.facturado`: pasa a 1 y no vuelve más |
| Cuánto factura un cobro de cuenta | `cobro_cc_facturable` | Sumar a mano: hay que contar el sobrante una vez y dar 0 si se anuló |
| Los movimientos que se anulan entre sí | `movimiento_cc_anulado` | Mirar solo el saldo: el cobro y su ajuste dan 0, pero siguen en la lista |
| De qué ventas se puede facturar de nuevo lo anulado | `venta_refacturable` | |

En `cargo_cc_facturacion`, `facturado` vuelve a 0 si el fiado se había facturado entero con cobros y se anula
uno. Si una parte había salido con la «C», sigue en 1 y lo que se puede facturar de nuevo aparece en
`refacturable_centavos`, igual que con una nota de crédito sobre la «C». Mirar solo `facturado` deja esa plata
sin facturar. Una nota de crédito sobre la factura de un cobro de cuenta no cambia ninguna de las dos.

`imputacion_facturable` es la pieza de abajo de esas cuentas; el servicio la usa solo en `imputaciones.go`.

Hay lecturas de `imputacion_cc` cruda a propósito: `anticipoFacturado`
(`backend/internal/fiscal/servicio/facturacion.go`), `LeerNC` (`fiscal/adaptadores/sqlite/nota_credito.go`) y,
por dentro, las vistas `cargo_cc_facturacion` y `venta_refacturable`. Lo que se facturó por adelantado sigue sin
entrar en la factura «C» aunque después se anule el cobro (ADR 0126). No «arreglarlas».

## Las tablas chicas

- **`cobro_cc_factura`**: un cobro en efectivo por el que se pidió factura, y con qué CUIT. Hace falta porque el
  efectivo no tiene cuenta de cobro de donde sacarlo.
- **`cobro_cc_excedente`**: lo que sobró de un cobro mayor que la deuda. Con `facturado = 1` se factura una sola
  vez, con ese cobro. Con 0 (efectivo sin factura) no se facturó: no sumarlo sin mirar esa columna.
- **`ajuste_cc_facturado`**: plata a favor que viene de devolver un fiado ya facturado. Evita facturarla de
  nuevo cuando cubre otro fiado.
- **`imputacion_cc_refacturada`**: qué parte de una imputación volvió a salir en una factura después de una nota
  de crédito.
- **`correccion_deuda_inicial`**: el motivo y los dos valores de una corrección. El `AJUSTE` lleva la
  diferencia.

## Cómo se corrige

| Error | Corrección |
| :--- | :--- |
| Un cobro mal cargado | `anulacion_cobro_cc`, un `AJUSTE` positivo por el total y una fila en `imputacion_cc_anulada` por cada imputación. La deuda que cubría se vuelve a abrir y, en la misma transacción, se le aplica cualquier otro saldo a favor del cliente. Se anula siempre el cobro entero |
| La deuda inicial | `correccion_deuda_inicial` y un `AJUSTE` por la diferencia. La fila `SALDO_INICIAL` no cambia |
| Una venta fiada | Devolver la venta: genera un `AJUSTE` negativo que se imputa a ese fiado hasta lo que faltaba pagar; el resto queda a favor |

## Trampas

- **`facturado` lo mueven dos caminos**: la imputación, cuando lo cobrado con factura cubre el fiado entero, y
  confirmar una venta con «C» pedida. Se pone antes de que la factura exista y queda aunque ARCA la rechace: es
  una marca, no una prueba de que haya factura.
- **Un fiado nuevo puede nacer pagado.** Si el cliente tenía plata a favor, se imputa en la misma transacción.
- **El trigger de alta de `imputacion_cc` es estricto.** Controla que sean del mismo cliente, los signos y que
  no se pase del monto. Una imputación hecha a mano en una migración tiene que cumplir todo.
- **El receptor de la factura solo va en un `PAGO`**: la base rechaza los demás tipos.
- No se da de baja a un cliente con saldo distinto de cero: lo frena un trigger, no solo el servicio.
- El límite de fiado que vale es el del cliente (`limite_centavos`), y 0 quiere decir sin límite. El general de
  `ajuste_sistema` es solo el valor con que nacen los clientes nuevos: cambiarlo no toca a los que ya están.

## Dónde se escribe

`backend/internal/contabilidad/adaptadores/sqlite/`: `clientes.go` (movimientos), `imputaciones.go`,
`anulacion_cobro.go`, `deuda_inicial.go`. Al agregar un camino que imputa, pasar por `guardarImputaciones`
(`contabilidad/servicio/clientes.go`): también marca los fiados cubiertos.
