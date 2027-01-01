# Sorteo con cupones

El camino de una compra que da números, de la confirmación al cupón en el papel, y de una devolución o un ganador que
cambian esos números. Leelo si una compra no dio números, si un cupón no salió o si el ganador no se puede elegir. La
regla de cada número está en [ofertas: sorteo con cupones](../modulos/ofertas-sorteos.md); la decisión, en
[ADR 0157](../../decisiones/0157-sorteo-con-cupones-numeros-en-la-venta-y-cupon-por-outbox.md).

## Qué hace

Una venta confirmada que alcanza el monto por número recibe sus números en la misma transacción que la venta. El cupón
se imprime después, por el outbox, aparte del ticket. Nada del sorteo frena el cobro, la factura ni la caja.

## Diagrama

```mermaid
sequenceDiagram
  participant C as Caja o celular
  participant V as pos (cobro)
  participant S as ofertas (sorteo)
  participant O as outbox
  participant H as hardware (cupón)
  C->>V: confirmar venta
  V->>S: EntregarTx (savepoint)
  S-->>V: números (o falla: venta sin números)
  V->>O: ticket y CuponSorteoImpresionPedida (misma transacción)
  O->>H: cupón (después del ticket)
  H-->>O: impreso (marca impreso_en) o Sin imprimir (reintenta)
```

## Paso a paso

### 1. La venta (cobro)

1. Los caminos de cobro confirman la venta (efectivo, mixto, fiado, manuales, celular y cobro integrado).
2. Antes de publicar la venta confirmada, `EntregarTx` busca el sorteo `ACTIVO` cuyas fechas de compra incluyen la hora
   de confirmación. Si no hay, o la llave `sorteos` está apagada, es solo una lectura por índice.
3. Cuenta la base de la compra (`BaseSorteo`) y calcula los números (`NumerosPorCompra`). Con cero números no hace nada
   más.
4. Con uno o más números guarda el cupón (`sorteo_cupon`), los números (`sorteo_numero`) con máximo más uno, y la
   impresión pendiente (`sorteo_impresion`, con `impreso_en` vacío). Todo dentro del savepoint.
5. El repartidor publica el ticket y `CuponSorteoImpresionPedida` en la misma transacción. Si el ticket espera la factura,
   el cupón puede salir antes.

### 2. El cupón (outbox)

1. El manejador del cupón lee los datos al imprimir (`DatosImpresion`). Si `impreso_en` ya tiene fecha, si hay una
   impresión más nueva del mismo cupón, si no quedan números válidos o si ya hay ganador, cierra sin imprimir.
2. Imprime con `ImpresoCuponSorteo` y la impresora del local. Si sale, `MarcarImpresoTx` marca `impreso_en` en la misma
   transacción que cierra el evento.
3. Si la impresora falla, el evento queda pendiente y la caja no avisa. Se reintenta sin tope, con una espera que
   duplica hasta 10 minutos.

### 3. Un cupón gratis o una reimpresión

- **Gratis** (`POST /api/sorteos/{id}/cupones-gratis`): un número, sin compra, mientras el sorteo está en marcha. Con
  más de 10 por día (`sorteo_gratis_por_dia`) pide el PIN del Dueño. Siempre audita.
- **Reimprimir** (`POST /api/sorteos/cupones/{id}/reimprimir`): agrega una fila en `sorteo_impresion`. Un cupón que ya
  salió pide el PIN del Dueño y audita. El papel sale con «REIMPRESIÓN» y solo con los números válidos.

### 4. Una devolución

1. `RegistrarDevolucion` calcula lo que queda de la venta: lo pagado menos todo lo devuelto, sin recargos, señas ni
   envases.
2. `AnularTx` anula los números que sobran, del último al primero, en la misma transacción de la devolución (sin
   savepoint). Una venta anulada pierde todos.
3. Si no se pueden anular, la devolución no queda hecha. Se repite con su clave.

### 5. El ganador y el retiro

1. Desde las 00:00 del día del sorteo, el Dueño elige el ganador con su PIN (siempre).
2. En una transacción: relee los números válidos en orden, elige con `crypto/rand`, guarda el resultado con su prueba y
   audita `SORTEO_GANADOR`. Con la misma clave devuelve el mismo ganador.
3. «Marcar como retirado»: el Dueño confirma en pantalla, sin PIN. En la misma transacción guarda el retiro y el consumo
   interno del premio, con motivo «Premio de sorteo».
4. Si vence el plazo sin retirar, o el número ganador quedó anulado, se puede «Elegir otro». El anterior queda registrado.

## Qué pasa si falla acá

| Falla | Qué pasa | Qué hacer |
| :--- | :--- | :--- |
| El sorteo falla al confirmar la venta | La venta se cobra igual, sin números; queda en el registro técnico sin nombres | Mirar el registro. No se reintenta sola la venta |
| La impresora está apagada | El cupón queda «Sin imprimir» en Sorteos; sale solo al prenderla, en hasta 10 minutos | Prender la impresora. Si hace falta, reimprimir desde el cupón |
| Una escritura a medias con la impresora | El papel puede repetirse con los mismos números | No da ventaja a nadie. Se puede tirar el repetido |
| La anulación de una devolución falla | La devolución no queda hecha | Repetir la devolución con la misma clave |
| Dos ganadores a la vez, o doble clic | Un solo ganador guardado; el segundo pedido devuelve el mismo | Nada |
| Se restaura una copia vieja | Pueden repetirse números ya impresos o entregados | Comparar el ticket y la fecha del ganador con el papel antes de entregar |

## Dónde tocar

- La cuenta de números: `ofertas/dominio/sorteo_numeros.go`, `pos/dominio/base_sorteo.go`.
- La venta: `ofertas/servicio/sorteo_cupones.go` (`EntregarTx`) y `pos/servicio/sorteos.go`.
- La devolución: `ofertas/servicio/sorteo_cupones.go` (`AnularTx`) y `pos/servicio/devolucion.go`.
- El cupón: `hardware/servicio/cupon_sorteo.go`, `hardware/dominio/cupon_sorteo.go`.
- El ganador: `ofertas/servicio/sorteo_ganador.go`.

## Pruebas que lo cuidan

- CP-138 y CP-148 (cuántos números), CP-139 (devolución), CP-140 (impresora apagada), CP-141 (un solo ganador),
  CP-142 (premio sin retirar), CP-149 (tope de cupones gratis). Ver `backend/cmd/server/sorteo_venta_test.go`,
  `sorteo_outbox_test.go`, `sorteo_ganador_test.go` y `hardware/dominio/golden_cupon_sorteo_test.go`.
- `frontend/e2e/sorteo.spec.ts`: crear, vender, cupón gratis, sortear y retirar, con mouse y con teclado.
