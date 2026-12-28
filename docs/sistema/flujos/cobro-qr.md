# Cobro con QR

El cliente escanea el QR impreso en la caja, le aparece el monto en el celular y paga. La venta se cierra sola. Es
el primer flujo con Mercado Pago para leer: el de [Point](cobro-point.md) comparte casi todo y cuenta solo lo que
cambia. Conviene haber leído [venta en efectivo](venta-efectivo.md). Si el QR es una parte del pago, sigue en
[cobro mixto](cobro-mixto.md). Una deuda pagada con QR es [cobro de cuenta con Mercado Pago](cobro-de-cuenta-integrado.md).

## Qué hace

El QR es siempre el mismo papel. Lo que cambia es la **orden**: el sistema le dice a Mercado Pago «en esta caja hay
que cobrar tanto» y, durante unos minutos, quien escanee ese papel ve ese monto. Después el sistema pregunta cada
dos segundos si ya se pagó.

Se cobra así solo si la integración está prendida y la cuenta tiene una caja elegida
([Cuentas](../modulos/pagos-cuentas.md)). Si no, el QR se anota **a mano**, sin ninguna espera.

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (pos)
    participant B as Base
    participant M as Mercado Pago

    Cajero->>P: elige QR y aprieta Enter
    P->>S: POST /api/caja/ticket/cobro-qr
    S->>B: venta a EsperandoPago e intento Creado
    S->>M: crea la orden, con la clave del intento
    M-->>S: número de orden
    S->>B: intento EsperandoPago
    S-->>P: ventana de espera
    loop cada 2 segundos
        S->>M: ¿cómo está la orden?
    end
    M-->>S: pagada
    S->>B: en una transacción: intento Aprobado, pago, venta Confirmada y evento
    S-->>P: por WebSocket, cobro_qr Aprobado
    P-->>Cajero: venta cobrada
```

## Paso a paso

**1. Se elige el medio.** En `frontend/src/components/ModalCobro.svelte`; el panel es `PanelQR.svelte`, en `cobro/`.
`esIntegradoTramo` (`frontend/src/lib/tramosCobro.ts`) decide si ese pago va por Mercado Pago o a mano.

**2. Se pide.** `pedirIntegrado` controla los montos y llama a `pedirQR` (`frontend/src/stores/cobroCaja.svelte.ts`),
que agrega el número de venta y manda `POST /api/caja/ticket/cobro-qr`.

**3. Se guarda antes de salir a la red.** `IniciarCobroQR` (`backend/internal/pos/servicio/cobro_qr.go`), en una
transacción:

- si ya hay un cobro igual abierto, lo devuelve y termina ahí;
- valida turno, monto, cuenta y lo fiscal, igual que cualquier cobro ([El cobro](../modulos/pos-cobro.md));
- pasa la venta a `EsperandoPago`, y desde ese momento no se puede editar;
- crea la fila de `intento_cobro` con su clave.

**4. Recién ahí crea la orden** (`enviarOrden`, en `seguidor_qr.go`). Con la respuesta, el intento pasa a
`EsperandoPago`.

**5. La caja muestra la espera.** El cobro vive en `frontend/src/stores/cobroQR.svelte.ts`, fuera de la pantalla
de la caja, para que un aviso no se pierda si se está en otra. Lo dibuja `EsperaQR.svelte`. Los textos salen de
`estadoVisualEspera` y los botones de `botonesDe` (`frontend/src/lib/`): la pantalla no adivina, traduce lo que
manda el servidor.

**6. El servidor pregunta.** `SeguirCobrosQR` (`poller_qr.go`) hace una consulta por cuenta y por vuelta. Cómo se
reparte con las demás consultas está en [Intentos y Mercado Pago](../modulos/pagos-mercadopago.md).

**7. Entra el pago.** `cobrado` abre una transacción y **vuelve a leer** el intento y la venta: si otra vuelta ya
lo resolvió, no hace nada. `resolverPago` (`cobro_parcial.go`) controla que el monto sea exacto y que ese pago no
esté en otra venta. Si cubre el total, `confirmarIntegrado` cierra la venta.

**8. La pantalla se entera por WebSocket**, con un mensaje `cobro_qr`. `accionCobro`
(`frontend/src/lib/cobroCajaPuro.ts`) decide qué hacer una sola vez por cada cambio de estado, llegue por el aviso
o por la respuesta de un botón. Después sigue como cualquier venta: factura e impresión. El cajón no se abre.

## Los botones de la espera

Los tres trabajan con el intento tomado, así que no se pisan con la consulta automática (`operar`, en
`cobro_qr.go`).

- **Revisar ahora** pregunta en el momento.
- **Cancelar** le pide a Mercado Pago que cancele y pregunta cómo quedó. Si el cliente pagó justo antes, la venta se
  cobra en lugar de cancelarse. **Puede no cancelar**: sin conexión, mientras Mercado Pago pide esperar (429) o con un
  pago que no coincide; tampoco si el cliente está pagando en ese momento o la orden sigue pendiente. En todos esos
  casos da un error y el cobro sigue abierto. `Esc` hace lo mismo.
- **Ya pagó: cargar a mano** aparece cuando Mercado Pago no contesta: tras 3 fallas seguidas, 60 segundos de
  pedidos frenados, el token rechazado o un intento en `Timeout`. La venta vuelve a `EnCurso` y se abre la ventana
  de cobro en QR a mano. El intento queda en `Timeout` y **se sigue averiguando**: si aparece pagado se resuelve como
  dice la tabla de abajo, y si sigue sin pagar se cancela la orden para que nadie la pague después.

### Si se pasó a mano y después aparece el pago

| Cómo está la venta | Qué hace `resolverPago` |
| :--- | :--- |
| Todavía sin cobrar | Avisa que el cliente ya pagó y no deja cambiarla ni cancelarla. Al cobrarla a mano con esa misma cuenta, medio y monto, se unen |
| Cobrada a mano, misma cuenta, medio y monto | Une el pago con el que se anotó. Nadie tiene que hacer nada |
| Cobrada de otra forma, o cancelada | Aviso para devolverlo desde Mercado Pago, hasta tocar «Entendido» |

Mientras tanto, esa venta y esa cuenta no admiten otro cobro integrado (`exigirSinResolver`). El efectivo y lo
cobrado a mano, sí.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet al crear la orden** | No se sabe si se creó. Se repite el **mismo** pedido, con la misma clave. A los 4 envíos sin respuesta queda `Timeout`, y de ahí no vuelve a la espera normal: cuando Mercado Pago contesta, si está pago se cobra; si no, se cancela la orden y el ticket se libera | «Preparando el cobro…» y, tras 3 fallas, «Mercado Pago no responde» |
| **Mercado Pago rechaza la orden, la primera vez** | Nunca hubo orden. El intento queda `Rechazado` y el ticket se libera | El motivo, y «Cobrar de nuevo con QR» |
| **La rechaza al repetir el pedido** | Ya no prueba nada: el primero pudo entrar. Va a `Timeout`, no a `Rechazado`. Si la vuelve a rechazar, se cierra sin confirmar (última fila), y eso puede pasar a los 2 segundos | «Mercado Pago no responde», o el aviso de la última fila |
| **Sin respuesta mientras se espera** | El intento sigue abierto y se sigue preguntando | Tras 3 fallas, puede cargarlo a mano |
| **Mercado Pago pide esperar (429)** | No cuenta como falla. Nadie consulta esa cuenta hasta que se cumple. En ese rato tampoco se puede cancelar ni empezar otro QR o Point en ella. A los 60 segundos se puede cargar a mano | «Mercado Pago pide esperar un momento» |
| **El token no anda** | En el primer envío, el intento queda `Rechazado`. Con el cobro ya abierto, se deja de consultar esa cuenta hasta reconectarla; si el cobro vence así, se cierra sin confirmar (última fila) | En el primer envío, que Mercado Pago rechazó el token, con cobrar de nuevo o volver al ticket. Con el cobro abierto, puede cargarlo a mano |
| **Se corta la luz** | El intento está guardado. Al arrancar, el poller lo retoma | Al volver, la misma espera |
| **Se repite el pedido** (doble toque, respuesta perdida) | Con la misma cuenta y monto y el intento abierto, devuelve ese intento. No crea otra orden. Con otros datos, `cobro_en_curso` | La misma espera, o un aviso |
| **La orden vence y Mercado Pago lo informa** | El intento queda `Vencido` y el ticket se libera | «El QR venció sin pago», y «Cobrar de nuevo con QR» |
| **Vence y 30 segundos después sigue pendiente** | El sistema la cancela y pregunta. Queda `Cancelado` | La espera se cierra y sale «No se cobró» con el motivo |
| **El monto no coincide, o el pago es de otra venta** | No cierra la venta. Queda `Timeout`, marcado, y en la auditoría (`PAGO_QR_NO_COINCIDE`). Cancelar y revisar repiten el motivo | «Revisá el pago». Se sale con «Ya pagó: cargar a mano», después de mirar Mercado Pago |
| **Nunca se sabe si se pagó** | Se cierra `Cancelado` con `COBRO_QR_SIN_CONFIRMAR` en la auditoría y **no se vuelve a preguntar** | «No pudimos confirmar el cobro… revisá en Mercado Pago». Hoy sale además con «No se cobró:» adelante, que es un error anotado en [hallazgos](../HALLAZGOS.md) |

**«Cobrar de nuevo» nunca reusa nada**: crea un intento nuevo, con clave y referencia nuevas.

### El hueco conocido: un cobro sin confirmar que sí se pagó

La última fila es la única en la que se puede perder plata de vista. Si el cliente pagó y el sistema no llegó a
saberlo, lo esperable es que ese pago **no aparezca en ningún lado**: el intento ya está cerrado, y Cobros recibidos
descarta los pagos de las órdenes de la caja sin mirar cómo terminaron. Si además se le cobra de nuevo, paga dos
veces. La única señal es el aviso, y por eso hay que mirar Mercado Pago antes de cobrar otra vez.

Se cierra así en estos casos:

- no se conoce la orden, ya pasaron 30 segundos del vencimiento y el pedido repetido tampoco tuvo respuesta (el Point
  cierra ahí sin volver a preguntar);
- se repitió el pedido después de quedar en `Timeout` y Mercado Pago lo rechazó, o contestó que la clave ya se usó y
  el cobro ya venció;
- el token no anda y pasaron 30 segundos del vencimiento.

Con la orden conocida y el token sano no se cierra solo: se sigue preguntando.

El arreglo está **decidido y sin programar** (`docs/decisiones/0139-orden-qr-sin-confirmar.md`): seguir preguntando
durante 24 horas y avisar si aparece, sin anotarlo ni facturarlo solo.

**Qué recibe la pantalla.** Dos mensajes. En `cobro_qr` el estado es `Cancelado`, igual que en una cancelación común: lo
único distinto es el texto de `mensaje`. No hay ninguna marca. Si hace falta, se suma a `CobroQR`, en el servidor
(`vistaQR`, en `cobro_qr.go`) y en la pantalla (`cobroDeJSON`, en `frontend/src/lib/cobroQR.ts`), en vez de comparar el
texto. `vistaQR` la puede sacar de lo que ya se guarda: un intento `Cancelado` con `Aviso` en su respuesta solo sale de
`sinConfirmar`. El otro mensaje, `cobro_qr_sin_venta`, trae el aviso correcto, que queda hasta tocar «Entendido».

**Cómo provocarlo sin Mercado Pago.** En desarrollo, con una cuenta cuyo token empiece con `TEST-qr-caido-` (o
`TEST-point-caido-`): el Mercado Pago falso no responde nunca y el cobro se cierra solo 30 segundos después de vencer,
que de fábrica son 10 minutos. Los demás prefijos están en `backend/internal/pagos/adaptadores/falso/`. Sin esperar, la
prueba `TestSeguidor_TimeoutSinOrden_PasadoVenceMasMargen_Cierra_R21` (`seguidor_qr_test.go`) adelanta el reloj.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué se controla antes de pedir la orden | `IniciarCobroQR`, y sus hermanas de Point y transferencia |
| Qué se hace con cada respuesta | `enviarOrden`, `avanzar` y `aplicar` (`backend/internal/pos/servicio/seguidor_qr.go`) |
| Qué pasa cuando entra el pago | `resolverPago` y `confirmarIntegrado` (`cobro_parcial.go`) |
| Cuándo aparece «cargar a mano» | `vistaQR` (`cobro_qr.go`) y `botonesDe` (`frontend/src/lib/cobroQR.ts`) |
| Los textos de la espera | `frontend/src/lib/estadoVisualEspera.ts` |
| El mismo cambio en una deuda | `backend/internal/contabilidad/servicio/cobro_integrado.go`: es otro motor, con las mismas reglas |

## Pruebas que lo cuidan

- `backend/internal/pos/servicio/cobro_qr_test.go`, `seguidor_qr_test.go` y `poller_qr_test.go`: cada respuesta de
  Mercado Pago y lo que deja.
- `backend/internal/pos/servicio/serie_qr_test.go`: 50 cobros seguidos, vencimientos y el mismo pago en dos ventas.
- `backend/internal/pos/servicio/tabla_cobro_mp_test.go`: los casos que comparte con el cobro de una deuda.
- `backend/internal/pos/servicio/fallas_caida_test.go`: un pago que entró con el sistema apagado.
- `frontend/src/lib/cobroQR.test.ts`, `frontend/src/stores/cobroQR.test.ts` y `cobroDeNuevo.test.ts`.
- `frontend/e2e/cobro-qr.spec.ts`, `cobro-qr-serie.spec.ts` y `caracterizacion-dedupe-qr.spec.ts`.
