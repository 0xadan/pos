# Cobro con Point

La terminal de tarjeta de Mercado Pago recibe el monto sola, el cliente pasa la tarjeta y la venta se cierra. Es el
mismo recorrido que [cobro con QR](cobro-qr.md): **leé ese primero**. Acá está solo lo que cambia. Una terminal de
otro banco, en la que el cajero marca el monto a mano, es [tarjeta a mano](cobro-tarjeta-manual.md).

## Qué hace

En vez de cargar el monto en el QR de la caja, la orden va a **una terminal** (`terminal_id` de la cuenta). Se
agregan dos cosas que el QR no tiene: las cuotas con su recargo, y que la terminal es un aparato con el que se
puede quedar a medio camino.

Hace falta la integración prendida, `mp_point` en la lista `terminales` y una terminal elegida en la cuenta
([Cuentas](../modulos/pagos-cuentas.md)).

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (pos)
    participant B as Base
    participant M as Mercado Pago
    participant T as Terminal

    Cajero->>P: Tarjeta, con el Point, 3 cuotas
    P->>S: POST /api/caja/ticket/cobro-point
    S->>B: intento Creado, con las cuotas y el recargo
    S->>M: crea la orden para esa terminal
    M->>T: muestra el monto
    S->>B: intento EsperandoPago
    loop cada 2 segundos
        S->>M: ¿cómo está la orden?
    end
    T->>M: tarjeta aprobada
    M-->>S: pagada, con la tarjeta y las cuotas reales
    S->>B: en una transacción: recargo, pago, venta Confirmada y evento
    S-->>P: venta cobrada
```

## Paso a paso

**1. Se elige cómo cobrar.** `frontend/src/components/cobro/PanelTarjeta.svelte` ofrece «Con el Point» y «A mano»
si la cuenta permite las dos.

**2. Se calcula el recargo por cuotas.** Si el Dueño cargó una tabla, sale de ahí y el servidor rechaza otro valor
(`recargo_distinto`). Si no, se escribe. El monto que se manda no incluye el recargo: lo suma el servidor.

**3. `IniciarCobroPoint`** (`backend/internal/pos/servicio/cobro_point.go`) guarda el intento con el total que va a
ver el cliente. El recargo **no entra todavía en la venta**: queda en `respuesta_json`. Si el cobro no sale, el
ticket sigue igual que antes.

**4. `enviarPoint` manda la orden.** Con 2 cuotas o más le fija a la terminal esa cantidad, solo crédito y el costo
a cargo del local. Con 1 cuota no fija nada.

**5. La espera** la dibuja `EsperaPoint.svelte`, con el mismo store y los mismos mensajes que el QR.

**6. Entra el pago.** `cobradoPoint` anota la marca y las cuotas que informó la terminal, y llama a
`resolverPago`. Recién ahí el recargo se agrega como un renglón `AJUSTE`.

## Lo que cambia respecto del QR

**Al primer corte pasa a `Timeout`.** El QR repite el envío hasta 4 veces; el Point no espera: enseguida ofrece
cargarlo a mano.

**Averiguar es repetir el pedido.** Si no se llegó a conocer el número de orden, `Consultar` manda otra vez el mismo
pedido con la misma clave. Si el primero había llegado, Mercado Pago devuelve esa orden (es lo que documenta; no se
probó con una terminal real). **Si no había llegado, este la crea**: la terminal puede pedir la tarjeta más tarde,
también al tocar «cargar a mano». Hay que mirarla antes de cobrar de otra forma.

**Un rechazo del primer envío devuelve un error**, no una espera: terminal ocupada, orden rechazada, token rechazado
o un dato mal cargado. En 2 cuotas o más el texto dice que no aceptó esas cuotas.

**Cancelar puede tardar.** Si la terminal ya está mostrando el cobro, Mercado Pago contesta que la cancelación quedó
pedida, y la caja muestra «Cancelando en el Point…» hasta que se confirma. Los intentos automáticos de cancelar
tienen un tope (`TopeCancelacionesPoint`). El cajero puede seguir pidiéndolo.

**La terminal puede pedir algo.** Con «requiere acción», la caja ofrece cargarlo a mano aunque haya conexión.

**Pasarlo a mano pregunta antes.** `pasarPointAManual` consulta la orden; si ya tiene resultado, lo aplica y no pasa
nada a mano. Ojo: si ese resultado es un rechazo o un vencimiento, la pantalla abre igual la ventana de tarjeta a
mano, con el motivo (salvo en una cuenta «solo Point»). **Esa tarjeta no se cobró**: no hay que anotarla. **Si no
contesta, pasa a mano igual, sin saber si se pagó.** Después, como en el QR, se sigue averiguando y se cancela la
orden que quedó sin pagar.

**Una cuenta «solo Point» se puede terminar a mano en este único caso**: el Point de esa misma venta que se pasó a
mano, mientras Mercado Pago no haya cerrado la orden (`cuentasPointAMano`).

**Si pagó en otras cuotas, la venta se cobra igual.** La plata ya entró. La caja avisa (`cobro_point_cuotas`) y
queda `CUOTAS_DISTINTAS` en la auditoría. El recargo sigue siendo el de las cuotas elegidas.

## Qué pasa si falla acá

Vale la tabla de [cobro con QR](cobro-qr.md). Lo que cambia:

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet al mandar la orden** | `Timeout` al primer corte. Se averigua con el mismo pedido y la misma clave | «Mercado Pago no responde» y que mire la terminal antes de seguir. Ya puede cargarlo a mano |
| **La terminal ya tiene otro cobro** | El intento queda `Rechazado`. No se cobró nada | «La terminal Point ya tiene otro cobro en curso.» |
| **Tarjeta rechazada** | El intento queda `Rechazado` y el ticket se libera | «El Point rechazó la tarjeta» |
| **Mercado Pago pide esperar (429) justo al mandarla** | No la tomó, y se sabe. Se reenvía cuando se puede. Si vence así, queda `Vencido`. Ese dato está en memoria: si en el medio se reinicia y vence, cierra como la última fila | Que hay que esperar |
| **Se corta la luz al mandar la orden** | Si vuelve antes de 30 segundos después del vencimiento, se repite el mismo pedido; un rechazo ahí **no** prueba que no haya orden: queda `Timeout`. Si vuelve más tarde, se cierra sin confirmar y sin preguntar (última fila) | La misma espera, o el aviso de la última fila |
| **Se corta la luz con la tarjeta pasada** | El intento está guardado. Al volver se consulta y se cobra | La venta cobrada |
| **Se repite el pedido** | Con la misma cuenta, monto, cuotas y recargo, devuelve el intento abierto. Con otros, `cobro_en_curso` | La misma espera, o un aviso |
| **No se puede cancelar** | La cuenta queda ocupada hasta que Mercado Pago contesta. **La orden sigue viva y se puede pagar.** No se cierra sola mientras se conozca la orden y el token ande | Que no se pudo cancelar. Si además Mercado Pago no contesta, puede pasarlo a mano y cobrar por otro medio, después de ver que la terminal ya no muestra el cobro |
| **Vence y 30 segundos después sigue pendiente** | El sistema la cancela y pregunta. Queda `Cancelado`, pero marcado como vencido | «El cobro en el Point venció», con cobrar de nuevo o volver al ticket |
| **Vence y nunca se supo si hubo orden** | `Cancelado` con `COBRO_QR_SIN_CONFIRMAR` y no se pregunta más | Lo mismo que en el QR: «No pudimos confirmar el cobro con tarjeta… revisá en Mercado Pago» |

La última fila es el mismo hueco del QR, con el mismo arreglo decidido y sin programar
(`docs/decisiones/0139-orden-qr-sin-confirmar.md`).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué se manda a la terminal | `backend/internal/pagos/adaptadores/mercadopago/point.go`; y el falso, `backend/internal/pagos/adaptadores/falso/point.go` |
| Qué se hace con cada respuesta | `enviarPoint`, `avanzarPoint` y `cancelarYConsultarPoint` (`cobro_point.go`) |
| El recargo por cuotas | `CalcularRecargoCuotas` y la tabla (`Resolver`), en `backend/internal/pos/dominio/` |
| El aviso de cuotas distintas | `backend/internal/pos/servicio/cuotas_distintas.go` |
| Un cambio que también vale para el QR | `resolverPago`, y revisar `aplicar` y `aplicarPoint`: son dos funciones |
| Qué terminal usa cada cuenta | `GuardarTerminalMP` (`backend/internal/pagos/servicio/mercadopago.go`) |

## Pruebas que lo cuidan

- `backend/internal/pos/servicio/cobro_point_test.go`, `cobro_revision_r1_point_test.go` y
  `cobro_point_cuotas_test.go`.
- `backend/internal/pos/servicio/solo_point_manual_test.go`: la cuenta «solo Point» que se termina a mano.
- `backend/internal/pagos/adaptadores/mercadopago/point_test.go` y `point_cuotas_test.go`: qué se manda y cómo se
  lee cada respuesta.
- `frontend/src/components/EsperaPoint.test.ts` y `frontend/e2e/cobro-point.spec.ts`.

La tabla de casos que comparten el QR de una venta y el de una deuda **no cubre el Point**.
