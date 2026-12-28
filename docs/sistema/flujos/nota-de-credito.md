# Nota de crédito

Anular una factura, entera o en parte, y volver a hacerla si estaba mal. Leelo si vas a tocar esas ventanas o si una
nota de crédito no salió. Cómo se devuelven los productos y la plata está en [devolución](devolucion.md), que usa este
mismo final. Las reglas y los cuatro caminos están en
[fiscal: notas de crédito](../modulos/fiscal-notas-de-credito.md).

## Qué hace

Una factura con CAE (el código con que ARCA la autoriza) no se borra. Se hace otro comprobante que le resta: la nota de
crédito. Hay dos situaciones, y no hay que mezclarlas:

- **Se devuelve algo.** La nota sale sola, dentro de la devolución.
- **La factura está mal y la venta está bien.** Por ejemplo, salió con otro documento. Se corrige solo la factura: no
  se mueve plata, stock ni la cuenta del cliente. Después se puede facturar de nuevo.

Este flujo sigue el segundo caso, para una venta.

## Diagrama

```mermaid
sequenceDiagram
    actor Persona
    participant P as Pantalla
    participant S as Servidor (fiscal)
    participant B as Base
    participant C as Cola
    participant A as ARCA

    Persona->>P: Alt+T, elige la venta y la factura, cuánto y el motivo
    P->>P: guarda el pedido sin el PIN
    P->>S: POST de la nota de crédito, con su clave
    S->>B: revisa estados y saldo
    S->>S: revisa el PIN del Dueño
    S->>B: en una transacción: nota en PendienteCAE, evento y auditoría
    S-->>P: nota pedida
    C->>A: autorizar la nota
    A-->>C: CAE
    C->>B: nota con CAE y factura anulada, juntas
    Persona->>P: Facturar de nuevo
    P->>S: POST /api/ventas/{id}/factura-de-nuevo
    S->>B: factura nueva en PendienteCAE
```

## Paso a paso

**1. Se elige de dónde partir.**

| Factura de | Desde dónde |
| :--- | :--- |
| Una venta | `Alt+T`, en `frontend/src/components/ModalConsultarVentas.svelte` |
| Un cobro de cuenta | La cuenta del cliente, en `frontend/src/components/clientes/CuentaClientePanel.svelte` |
| Un cobro recibido | La pantalla Cobros recibidos, en `frontend/src/views/CobrosRecibidos.svelte` |

Las dos primeras usan la misma ventana, `frontend/src/components/consultar/VentanaNotaCreditoVenta.svelte`. La tercera
tiene la suya y anula siempre el total.

En la ficha de la venta, la factura y la nota de crédito muestran los mismos botones: «Imprimir», «Mandar por WhatsApp»,
«No la quiere» y, cuando la pantalla lo ofrece, «Mostrar el QR» (`frontend/src/components/ComprobantesVenta.svelte`).

**2. Se completa** la factura, cuánto (todo lo que queda o una parte), el motivo y el PIN del Dueño, si no está ya
verificado.

**3. La pantalla guarda el pedido antes de mandarlo** (`frontend/src/lib/ncPendiente.ts`), sin el PIN y con una
`clave_solicitud`, un código al azar que identifica ese pedido. Queda en el navegador un día. Si la respuesta se
pierde, al reabrir la ventana se ve lo mismo que se había pedido y viaja la misma clave.

**4. El servidor revisa sin escribir** (`NotaCreditoVenta`, `backend/internal/fiscal/servicio/nota_credito_venta.go`).
Si la clave ya se usó con los mismos datos, saltea los controles, pide el PIN igual y devuelve la nota que ya estaba.
Si no, controla que esa venta no tenga ninguna factura ni nota en trámite o rechazada y que el monto entre en el saldo.
Recién después mira el PIN, para no pedirlo por algo que no se puede.

**5. Se guarda todo junto.** Vuelve a controlar dentro de la transacción e inserta la nota en `PendienteCAE`, su evento
de emisión y la auditoría. Desde ahí el saldo ya está ocupado, aunque ARCA no haya contestado.

**6. La cola le pide el CAE a ARCA**, igual que una [factura](factura.md): mismo número guardado antes, misma consulta
antes de reenviar. La nota tiene su propia numeración, aparte de las facturas.

**7. Con el CAE cambia la factura.** En la misma transacción pasa a `ConNCParcial` o `AnuladaConNC`. Hasta ese momento
la factura sigue vigente.

**8. Facturar de nuevo**, si hace falta. `VentanaFacturaDeNuevo.svelte` (en `frontend/src/components/consultar/`)
muestra qué se puede rehacer, a nombre de quién y con qué CUIT. `FacturarDeNuevoVenta` crea la factura, también con
PIN. Hace falta que la nota ya tenga CAE y que la venta no tenga devoluciones; un pago digital, además, tiene que estar
anulado entero.

### En una devolución

`pos` pregunta primero si se puede (`PlanNCEnLectura`) y después, dentro de su propia transacción, reserva las notas
(`ReservarNCEnTx`). Qué factura le toca a cada peso lo decide `RepartirNC`. Desde el paso 6 es todo igual.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué se ve |
| :--- | :--- | :--- |
| **Sin internet** | La nota queda pedida y sale al volver | «En trámite» |
| **La respuesta del servidor no llega** | Pudo quedar hecha. Al pedir lo mismo va la misma clave y no se hace otra | Un error; al reabrir, los mismos datos cargados |
| **Se repite con otros datos** | Es otro pedido, con otra clave. Choca si la primera sigue en trámite o si no queda saldo. **Si la primera fue por una parte y ya tiene CAE, sale otra nota** | Puede no avisar: mirar la venta antes de cambiar los datos, también el motivo |
| **Se repite la de un cobro recibido** | No lleva clave. Como pide el total, la segunda no encuentra saldo o choca con la primera | Un aviso |
| **Se corta la luz antes de guardar** | No quedó nada | Se hace de nuevo |
| **Se corta la luz después** | La nota está guardada. La cola sigue al volver | «En trámite» |
| **Falla antes de guardar el número, o después** | Lo mismo que en una [factura](factura.md), caso por caso | |
| **ARCA rechaza la nota** | La factura sigue vigente y su saldo se libera. En una devolución, la plata ya se devolvió y no se deshace | Queda en Facturas, para reenviarla. No se descarta |

**Mientras la venta tenga una factura o una nota en trámite o rechazada, no se puede hacer otra nota ni devolver.** Es
a propósito.

Si la factura todavía no se creó, la devolución se frena. La excepción es una venta cuyo `VentaConfirmada` quedó en
`ERROR`: se devuelve sin nota de crédito. Está contado en [Trabajo en segundo plano](../arquitectura/segundo-plano.md).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué frena una nota | `BloqueoNC` (`backend/internal/fiscal/dominio/nota_credito.go`) y `bloqueoDeVenta` (`fiscal/servicio/nota_credito.go`) |
| A qué factura va cada peso de una devolución | `RepartirNC`, y `frontend/src/lib/notaCredito.ts`, que lo anticipa |
| Que no se repita un pedido | `frontend/src/lib/ncPendiente.ts` y `NCVentaPorClave`; la de un cobro recibido no lo tiene |
| Qué se puede corregir al facturar de nuevo | `armarCDeNuevo` y `armarPagoDeNuevo`, y `frontend/src/lib/facturaDeNuevo.ts` |
| Quién puede hacerla | Pide PIN en cada función del servicio (`verificarPINPara`) |

## Pruebas que lo cuidan

- `backend/internal/fiscal/dominio/nota_credito_test.go`: el reparto y los bloqueos.
- `backend/internal/fiscal/servicio/nota_credito_emision_test.go`: que la factura cambie solo con el CAE de la nota.
- `backend/internal/fiscal/adaptadores/http/nota_credito_venta_test.go` y `factura_de_nuevo_test.go`.
- `backend/internal/pos/servicio/nota_credito_test.go`: la nota dentro de una devolución.
- `frontend/src/lib/ncPendiente.test.ts` y `facturaDeNuevo.test.ts`.
- `frontend/e2e/nota-credito.spec.ts`, `nota-credito-repetida.spec.ts` y `factura-de-nuevo-pago.spec.ts`.
