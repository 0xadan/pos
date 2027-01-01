# Devolución

Un cliente trae algo de vuelta, o se anula una venta entera ya cobrada. Leelo si vas a tocar cuánto se devuelve,
por dónde vuelve la plata o qué se registra. Llega hasta que la nota de crédito queda pedida; cómo la autoriza
ARCA está en [nota de crédito](nota-de-credito.md). Para salir de un cobro a medio pagar, es [cobro mixto](cobro-mixto.md).

## Qué hace

Registra lo devuelto, la plata que sale, el stock que vuelve y, si la venta estaba facturada, la nota de crédito
que la corrige. Todo en una transacción: o queda completo, o no queda nada.

**El sistema no devuelve plata digital.** Un pago por QR, transferencia o tarjeta lo devuelve la persona, desde
la app de Mercado Pago o la terminal. El sistema lo anota y la pantalla lo recuerda.

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (pos)
    participant B as Base
    participant C as Cola
    participant A as ARCA

    Cajero->>P: Alt+T, elige la venta, los productos y escribe el PIN
    P->>S: POST /api/ventas/{id}/devoluciones
    S->>B: lee la venta y calcula
    S->>S: revisa el PIN o el permiso
    S->>B: en una transacción: devolución, plata, stock y nota de crédito
    S-->>P: devolución registrada
    S->>C: despierta la cola
    C->>C: abre el cajón, si sale efectivo
    C->>A: pide la nota de crédito, si había factura
```

## Paso a paso

**1. Se busca la venta.** `Alt+T` abre `frontend/src/components/ModalConsultarVentas.svelte`. «Deshacer esta
venta…» ofrece tres caminos: devolver productos, anular toda la venta o corregir solo la factura. El tercero no
pasa por acá: no mueve plata ni stock.

**2. Se arma la devolución** en `frontend/src/components/ModalDevolucion.svelte`: qué productos, por qué medio
vuelve la plata, el motivo y el PIN del Dueño. La pantalla la revisa con `validarDevolucion`
(`frontend/src/lib/devolucionForm.ts`) y dice qué tiene que hacer la persona con cada medio.

**3. Se manda el pedido**, con una `clave_solicitud`: un código al azar que identifica ese intento. Si no llega la
respuesta, el reenvío lleva la misma clave.

**4. El servidor revisa sin escribir.** `RegistrarDevolucion` (`backend/internal/pos/servicio/devolucion.go`):

- si la clave ya se usó con los mismos datos, saltea los controles que siguen: autoriza igual (paso 5) y devuelve
  aquella devolución sin escribir nada;
- calcula cuánto corresponde, repartiendo los descuentos del ticket;
- controla que no se parta una oferta y que cada medio no devuelva más de lo que entró;
- pregunta a `fiscal` si se puede hacer la nota de crédito. Se frena acá si la factura o una nota anterior están
  en trámite o rechazadas, si la factura todavía no se armó, si falta el punto de venta del CUIT o si un pago
  espera que se elija su transferencia;
- pide turno abierto si sale plata por algún medio. Una devolución solo de fiado no lo necesita.

**5. Se autoriza.** Hace falta el PIN del Dueño, con dos excepciones: el Dueño está operando y ya lo puso, o el
cajero tiene el permiso «devoluciones», no anula la venta y no pasa la mitad. Si faltaba, el servidor responde
`pin_requerido` y la ventana queda abierta para escribirlo.

**6. Se guarda todo junto.** Vuelve a leer y a calcular; si algo cambió, `ticket_modificado`. Después, en orden:

1. cantidad devuelta en `item_venta` y estado de la venta (`DevueltaParcial` o `Anulada`);
2. `devolucion` y `devolucion_item`, y el stock repuesto;
3. pagos negativos en `pago`, en el turno abierto **ahora**. Lo fiado baja la deuda con un ajuste en
   `movimiento_cc`;
4. la nota de crédito en `comprobante_fiscal`, como `PendienteCAE` (falta que ARCA la autorice), y su evento;
5. el pedido de abrir el cajón, si sale efectivo, y la auditoría (`DEVOLUCION_REGISTRADA`).

**7. La pantalla relee** la venta y sus comprobantes, y dice «Devolución registrada por…». No sale ningún papel.

**8. La cola termina.** Tiene dos filas independientes, los carriles. El de caja abre el cajón; el fiscal le
pide la nota de crédito a ARCA. La factura cambia de estado recién cuando ARCA la autoriza.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet** | La devolución se registra. La nota de crédito queda pendiente y sale sola después | La devolución hecha; el comprobante, en trámite |
| **La respuesta no llega** | Pudo quedar hecha. No se reenvía sola | Un error. Al confirmar otra vez, aunque haya cerrado la ventana, viaja la misma clave: «Esa devolución ya estaba registrada…» |
| **Se cambian los datos después de una respuesta perdida** | Si la primera había entrado, `clave_repetida`: no guarda nada | Un aviso. El intento siguiente ya es una devolución nueva |
| **Se recarga la página sin respuesta** | La clave se pierde: un pedido nuevo es otra devolución. No puede pasar lo que queda por devolver | Hay que mirar el detalle de la venta antes de repetir |
| **Se corta la luz antes de guardar** | No quedó nada | Se hace de nuevo |
| **Se corta la luz después de guardar** | Está completa. La cola sigue al volver | El cajón se abre solo si no pasaron 60 segundos |
| **ARCA rechaza la nota de crédito** | La devolución no se deshace | Queda en la pantalla Facturas, para reenviarla |
| **La factura de la venta no se pudo armar** | Mientras se reintenta, `facturacion_con_error`: no deja devolver. Si el evento quedó en `ERROR`, se devuelve sin nota de crédito | Un error, o la devolución hecha con un aviso |

## Con descuento por monto

Si la venta tuvo una oferta por monto, el importe lo calcula el servidor, no la pantalla ([detalle](../modulos/ofertas-monto.md)).

1. Al elegir renglones, la pantalla pide la **previa** (`POST /api/ventas/{id}/devoluciones/previa`): cuánto vuelve, lo
   pagado, el descuento que se pierde, el reparto por medio y si sale nota de crédito. No escribe ni audita.
2. Si lo que se queda ya no llega al importe de la oferta, sale el renglón «Menos el descuento que ya no corresponde» y el
   total baja. Lo que se queda ya no tiene el descuento, y el que se pierde se descuenta una sola vez.
3. Si lo que queda no vale nada, o menos: **`409 sin_plata_para_devolver`**, con el texto «Con esto no queda plata para
   devolver: devolvé más o hacé la devolución total». Nada se escribe.
4. Con dos medios de pago, la previa propone devolver primero en efectivo y después por el otro. El Cajero lo cambia antes
   de confirmar. El total no cambia con el reparto.
5. El tope de PIN (más de la mitad de la venta) se mide con lo mayor entre lo que sale y lo pagado por lo que se trae.

## Con sorteo

Si la venta dio números de un sorteo, la devolución los recalcula dentro de su misma transacción, sin savepoint: lo que
queda sigue con su parte y los números que sobran se anulan, del último al primero. Si la anulación falla, la devolución
no queda hecha y se repite con su clave. Los recargos, las señas y los envases no cuentan. Detalle en
[ofertas: sorteo](../modulos/ofertas-sorteos.md) y en el [flujo del sorteo](sorteo.md).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Cuánto corresponde devolver | `backend/internal/pos/dominio/devolucion.go` **y** `frontend/src/lib/devolucionCantidades.ts`, que repite la cuenta para mostrar el importe |
| Cuándo pide PIN | `RegistrarDevolucion` y `excedePermiso` |
| Cómo vuelve el fiado o el turno que se afecta | `RegistrarDevolucionEnTx`, en `backend/internal/contabilidad/servicio/` |
| Cuándo una factura deja devolver | `BloqueoNC` y `bloqueoDeVenta`, en [fiscal: notas de crédito](../modulos/fiscal-notas-de-credito.md) |
| Los textos por medio | `frontend/src/components/ModalDevolucion.svelte` y `frontend/src/lib/devolucionForm.ts` |
| Seña o envase sin ticket | `DevolverSenaEnvaseSinTicket` |

## Pruebas que lo cuidan

- `backend/internal/pos/dominio/devolucion_test.go`: el reparto de descuentos, centavo a centavo.
- `backend/internal/pos/servicio/devolucion_test.go`, `devolucion_clave_test.go` y `nota_credito_test.go`.
- `backend/cmd/server/permisos_cajero_test.go`: el permiso del cajero y su límite.
- `frontend/src/lib/devolucionForm.test.ts` y `frontend/src/components/ModalDevolucion.test.ts`.
- `frontend/e2e/ajustes-devoluciones.spec.ts`, `caracterizacion-devolucion-errores.spec.ts` y
  `nota-credito.spec.ts`.
