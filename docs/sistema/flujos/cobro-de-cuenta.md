# Cobro de cuenta

Un cliente paga lo que debe, en efectivo o con un pago que el cajero anota a mano (transferencia, QR o tarjeta). Es el
camino que no depende de internet. Si el sistema espera el pago en Mercado Pago, es
[cobro de cuenta con Mercado Pago](cobro-de-cuenta-integrado.md). Cómo nace la deuda está en [fiado](fiado.md), y cómo
se reparte el pago, en [Cuenta corriente](../modulos/contabilidad-cuenta-corriente.md).

## Qué hace

`Alt+W` abre la ventana con lo que debe el cliente. El cajero escribe cuánto paga y elige el medio. Antes de confirmar
ve qué compras se cubren. El pago salda primero lo más viejo.

Se puede pagar una parte. También se puede pagar de más, si se confirma: lo que sobra queda a favor y baja el próximo
fiado. Lo que no se puede es cobrar por adelantado a quien no debe nada.

La idea que ordena todo: **cada cobro lleva una clave única**. Si la respuesta se pierde, repetir con la misma clave
devuelve el cobro que ya se guardó, en vez de cobrar otra vez.

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (contabilidad)
    participant B as Base
    participant C as Cola

    Cajero->>P: Alt+W, importe y medio
    P->>S: GET /api/clientes/{id}/cobro-previa
    S-->>P: qué compras se pagan
    Cajero->>P: Cobrar
    P->>P: guarda el pedido y su clave en la PC
    P->>S: POST /api/clientes/{id}/pagos
    S->>B: ¿la clave ya existe?
    alt ya se cobró
        S-->>P: 200 con el primer cobro
    else es nuevo
        S->>B: una transacción: pago, reparto y pedidos para la cola
        S-->>P: 201 con el cobro
    end
    P->>P: borra el pedido guardado
    C->>C: cajón, factura y comprobante
```

## Paso a paso

**1. Se abre la ventana.** Es `frontend/src/components/ModalCobroCC.svelte`, la misma desde la caja y desde la ficha del
cliente. Si el ticket no tiene cliente, o el que tiene no debe, hay que elegir uno: nunca toma otro por su cuenta.
La excepción es un cobro que quedó sin resolver: sin cliente en el ticket, abre en ese.

**2. Muestra qué se paga.** `cobro-previa` hace la cuenta real sin guardar nada (`PrevisualizarCobroCC`).

**3. La pantalla anota el pedido antes de mandarlo.** `frontend/src/stores/flujoCobroCC.svelte.ts` guarda en el
navegador de la PC el pedido exacto con su clave, sin el PIN. **Si no lo puede guardar, no lo manda.** Así, aunque se
cierre la ventana o se corte la luz, sabe qué quedó sin respuesta.

**4. El servidor pide el PIN si hace falta.** Con un Cajero, anotar a mano un pago que no es efectivo pide el PIN del
Dueño: nadie comprobó que esa plata entró. Si lo pide, no se guardó nada: la pantalla borra el pedido anotado y lo
vuelve a anotar al mandarlo con el PIN. Así, sin el PIN no se manda solo después.

**Antes del PIN**, si es una transferencia, puede preguntar si es la misma que otro cobro
([abajo](#si-ya-hay-una-transferencia-igual)).

**5. El servidor cobra**, en `cobrarEnTx` (`backend/internal/contabilidad/servicio/clientes.go`), en una transacción:

- mira la clave. Si ya existe, devuelve ese cobro y termina;
- comprueba que no haya un QR de ese cliente esperando, que el turno esté abierto y que el cliente exista;
- valida el importe contra lo que se debe **ahora**, y que la cuenta de cobro acepte ese medio;
- si hay que facturar, comprueba que estén los datos que pide ARCA;
- si es una transferencia, vuelve a mirar que no haya otro cobro igual sin decidir;
- anota el pago en la cuenta y en la caja, y lo reparte entre las deudas;
- si el pago fue digital, busca si esa plata ya figura en
  [Cobros recibidos](../modulos/pagos-cobros-recibidos.md) y los une;
- guarda los pedidos para la cola (el outbox, que se atiende después de guardar): abrir el cajón (solo en efectivo),
  facturar (si hay algo para facturar) e imprimir (si se pidió);
- si había una transferencia esperada de ese cliente, deja de esperarla.

**6. La pantalla muestra el resultado** y borra el pedido guardado. Si salió factura, relee el detalle cada 2 segundos
hasta que tenga la autorización de ARCA. El comprobante impreso la espera hasta 10 segundos.

**Qué se factura.** Un pago digital factura solo lo que cubre compras **sin factura**, más lo que queda a favor. El
efectivo no se factura, salvo con «Hacer factura por este pago». Los detalles están en
[Qué se factura](../modulos/fiscal-politica.md).

## Si ya hay una transferencia igual

Una transferencia no paga una venta y una deuda, ni dos deudas, sin que alguien lo decida. Es la misma regla que
[al cobrar una venta](cobro-transferencia.md#si-ya-hay-un-cobro-igual): misma cuenta, mismo monto y 12 horas. El control está en
`backend/internal/contabilidad/servicio/transferencia_repetida.go`.

- Si la clave ya tiene un cobro, lo devuelve y no pregunta.
- Mientras se pregunta no queda nada guardado en la PC: el servidor no cobró. «Es otra» repite el pedido con la misma clave.
- Cerrar la ventana del cobro contesta «Es la misma».

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet** | El cobro se guarda igual. La factura espera en la cola | Normal |
| **No llega la respuesta** (15 segundos) | Pudo guardarse o no. El pedido sigue anotado en la PC | «No sabemos si se registró. Reintentá. No se cobra dos veces.» |
| **Se cierra la ventana sin saber** | Al abrirla otra vez, la pantalla manda sola el mismo pedido. Si el ticket tiene otro cliente, recién al elegir al del cobro pendiente | «Revisando el cobro anterior». Con un Cajero y un medio que no es efectivo hace falta tocar «Reintentar» y poner el PIN |
| **Se repite el pedido** | Misma clave: no se cobra otra vez, aunque el turno ya esté cerrado | «El cobro ya estaba registrado» |
| **La misma clave con otros datos** | `clave_repetida`: no se guarda nada | Que mire la cuenta |
| **Se corta la luz antes de guardar** | No quedó nada, salvo el pedido anotado en la PC | Al abrir la ventana se manda solo, como en la fila de arriba sobre cerrarla |
| **Se corta la luz después de guardar** | El cobro está. La cola sigue | El cajón abre solo si pasaron menos de 60 segundos. Si no había llegado la respuesta, al abrir la ventana sale «El cobro ya estaba registrado» |
| **La deuda bajó mientras tanto** | Rechaza si paga más de lo que debe, salvo que se haya confirmado dejar el resto a favor | «El monto a cobrar no puede superar la deuda actual.» La ventana sigue con el saldo viejo: hay que cerrarla y abrirla |
| **Ya hay otra transferencia igual** | `transferencia_repetida`: no se guarda nada | «¿Es la misma transferencia?» |
| **Falta el documento para la factura** | No se cobra | Los campos para cargarlo |
| **No se pudo unir con el cobro recibido** | El cobro queda igual y el problema va a la auditoría | Nada |

Un cobro mal cargado se corrige con «Anular», desde la ficha del cliente
([Cuenta corriente](../modulos/contabilidad-cuenta-corriente.md)).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué se guarda al cobrar | `cobrarEnTx`. Lo usan también los cobros con Mercado Pago |
| Un dato nuevo en el pedido | `PedidoCobroCC` y `EsMismoCobroCC` (`backend/internal/contabilidad/dominio/clientes.go`), y lo que guarda la pantalla, en `frontend/src/lib/cobroCuentaPendiente.ts` |
| Un rechazo nuevo del servidor | `backend/internal/contabilidad/dominio/errores.go` **y** `CODIGOS_RECHAZO`, en `cobroCuentaPendiente.ts` |
| Los estados de la ventana | `frontend/src/components/cobrocc/PanelCobroCC.svelte` y `frontend/src/stores/flujoCobroCC.svelte.ts` |
| La tabla «Qué se paga» | `frontend/src/components/cobrocc/TablaQueSePaga.svelte` |
| El comprobante impreso | `backend/internal/hardware/dominio/` |

**`CODIGOS_RECHAZO` es la lista de respuestas que aseguran que no se cobró.** Un código que falta ahí se trata como
«no sabemos» y la pantalla vuelve a mandar el pedido. Hoy falta uno que puede darse en la caja: está en
[HALLAZGOS](../HALLAZGOS.md).

## Pruebas que lo cuidan

- `backend/internal/contabilidad/servicio/cobro_cc_clave_test.go`: repetir, a la vez, con otros datos y tras cerrar.
- `backend/internal/contabilidad/servicio/cobro_cc_digital_test.go`, `cobro_cc_receptor_test.go`,
  `cobro_cc_cajon_test.go` y `cobro_cc_vinculo_test.go`.
- `backend/internal/contabilidad/adaptadores/http/cobro_cc_clave_test.go`: la clave es obligatoria.
- `backend/internal/contabilidad/adaptadores/http/transferencia_repetida_test.go` y
  `backend/cmd/server/transferencia_deuda_test.go`: la misma transferencia en una venta y una deuda.
- `frontend/src/lib/cobroCuentaPendiente.test.ts`: qué es un rechazo y qué es «no sabemos».
- `frontend/e2e/cobro-cuenta-clave.spec.ts`, `cobro-cc-receptor.spec.ts` y `cobro-cc-diseno.spec.ts`.
