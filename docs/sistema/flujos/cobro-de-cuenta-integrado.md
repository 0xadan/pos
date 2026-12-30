# Cobro de cuenta con Mercado Pago

Un cliente paga lo que debe con el QR de la caja o con una transferencia, y el sistema se entera solo. Leelo si vas a
tocar esa espera o los pagos que llegan tarde. Es hermano del [cobro con QR](cobro-qr.md) de una venta y usa las mismas
reglas para hablar con Mercado Pago ([pagos: Mercado Pago](../modulos/pagos-mercadopago.md)); acá está lo que cambia. Si
el cajero anota el pago a mano, es [cobro de cuenta](cobro-de-cuenta.md).

## Qué hace

Desde la ventana de `Alt+W`, según el medio:

| Medio | Qué hace el sistema | Quién confirma |
| :--- | :--- | :--- |
| QR | Carga el importe en el QR impreso de la caja y espera el pago | Nadie: se registra solo |
| Transferencia | Busca una transferencia por ese importe exacto | El cajero, eligiendo cuál es |
| Tarjeta | Nada: con una deuda se anota siempre a mano, también con Point, la terminal de Mercado Pago (ADR 0128) | El cajero |

La diferencia tiene un motivo. El QR lleva una referencia propia (`cuenta-{id}`), así que no hay dudas de qué paga. Una
transferencia solo coincide en el importe, y puede ser de otra persona.

El sistema espera solo si hay internet y la cuenta de cobro está conectada (para el QR, además, con su caja elegida). Si
no, se anota a mano.

## Diagrama

El cobro con QR:

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (contabilidad)
    participant M as Mercado Pago
    participant B as Base

    Cajero->>P: Alt+W, importe y QR
    P->>S: POST /api/clientes/{id}/cobro-integrado
    S->>B: valida todo y guarda el intento
    S->>M: carga la orden en el QR
    S-->>P: esperando
    loop cada 2 segundos
        S->>M: ¿pagó?
        P->>S: ¿cómo va?
    end
    M-->>S: pagado
    S->>B: una transacción: cobro, reparto, factura pedida e intento cerrado
    P->>S: ¿cómo va?
    S-->>P: cobrado
```

## Paso a paso: QR

**1. Se valida con el cliente presente.** `IniciarCobroIntegrado`
(`backend/internal/contabilidad/servicio/cobro_integrado.go`) comprueba antes de mostrar el QR todo lo que podría fallar
después: turno, deuda, cuenta y datos para la factura. Con el pago hecho ya no se puede rechazar.

**2. Se guarda antes de salir a la red.** El intento (un pedido de cobro a Mercado Pago) queda en `intento_cobro_cc`.
Hay uno solo esperando por cliente y uno solo abierto por cuenta de cobro, contando también las ventas: el QR impreso
es uno. Si se pasa a mano, el cliente queda libre, pero la cuenta sigue ocupada hasta que se resuelva.

**3. Se consulta cada 2 segundos.** `VueltaCobrosIntegrados` revisa los intentos abiertos. La pantalla lee por su lado
(`frontend/src/stores/cobroIntegradoCC.svelte.ts`) y no confirma nada.

**4. Entra el pago.** `cobradoCC` llama a `cobrarEnTx`, el mismo código que un cobro a mano, y cierra el intento en la
misma transacción. No pide PIN ni abre el cajón. Si la deuda bajó mientras tanto, lo que sobra queda a favor.

**5. Si no paga.** El cajero cancela, o el QR vence solo. Cancelar siempre consulta después: el pago pudo entrar en ese
instante. `Esc` o la ✕ con el QR esperando también cancelan.

## Paso a paso: transferencia

**1. Se abre una espera.** `IniciarEsperaCC` (`backend/internal/contabilidad/servicio/espera_transferencia.go`) la
guarda en `espera_transferencia_cc`. Hay una sola por cliente.

**2. Se busca.** `VueltaTransferencias` mira una espera por cuenta cada 2 segundos y guarda las que coinciden en el
importe exacto y no están usadas en otro cobro. No guarda quién la mandó.

**3. El cajero elige.** Con una sola candidata ya viene marcada; con varias, elige. `ConfirmarEsperaCC` vuelve a mirar
que no esté usada y cobra con `cobrarEnTx`. No sale a la red. Si ya hay un cobro igual cargado a mano, pregunta
[si es la misma](cobro-de-cuenta.md#si-ya-hay-una-transferencia-igual). Pide el PIN del Dueño solo si la transferencia puede ser de
otro pago que espera que él elija.

**4. Si no aparece**, el sistema deja de buscar solo, pero la espera sigue abierta. «Buscar de nuevo» mira desde que se
abrió hasta ese momento, con un tope de 12 horas. Si aparece con la
ventana cerrada, la caja avisa (`frontend/src/stores/esperasCuenta.svelte.ts`).

## El pago que llega tarde

Solo con QR. Pasa cuando el cobro se pasó a mano («Ya pagó: cargar a mano», que aparece cuando Mercado Pago no
responde) y después el sistema se entera de que el QR se pagó. Puede ser con el turno ya cerrado.

Si después de pasarlo se anotó un cobro a mano de ese cliente, con la misma cuenta, medio e importe, se unen solos y
no se cobra dos veces. Si no, el pago queda pendiente, sin anotar ni facturar, con un aviso fijo en la caja hasta que
alguien decida (con un Cajero, pide PIN). Si en ese rato alguien lo anota a mano, también se unen.

| Opción | Qué hace | Función |
| :--- | :--- | :--- |
| «Anotarlo en su cuenta» | Lo registra como cobro. Necesita el turno abierto y que Mercado Pago conteste: antes le pregunta si no se devolvió | `ResolverPagoTardio` |
| «Lo devolví en Mercado Pago» | Lo cierra sin tocar la deuda | `ResolverPagoTardio` |
| «Es el cobro de …» | Lo une al que se anotó a mano en la cuenta de otra persona. Aparece solo si hay uno igual. **Nunca se une solo** al de otro | `UnirPagoTardio` |

## Qué pasa si falla acá

Con QR, salvo la última fila:

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet al empezar** | El intento queda guardado y se vuelve a mandar igual, con la misma clave | «Preparando el cobro…» y, después de tres fallos, «Mercado Pago no responde», con «Ya pagó: cargar a mano» |
| **Mercado Pago no responde en el medio** | Sigue consultando. No supone que no se pagó | Lo mismo |
| **Mercado Pago responde bien** | Cargarlo a mano no está disponible (`mp_responde`) | Que espere o cancele |
| **Nunca se pudo saber** | El intento se cierra sin cobrar y queda en la auditoría | «No pudimos confirmar el cobro QR…: revisá en Mercado Pago», fijo hasta tocar «Entendido» |
| **El importe pagado es otro, o ese pago ya se usó** | No se anota. El cobro sigue abierto, y traba esa cuenta y el Cierre Z hasta que se pase a mano. Queda en la auditoría (`PAGO_QR_NO_COINCIDE`) | Que lo revise en Mercado Pago |
| **Se repite el pedido** | Misma clave: devuelve el mismo cobro | El mismo QR esperando |
| **Se corta la luz esperando** | El intento está guardado y al arrancar se sigue consultando | La caja reabre la ventana una vez |
| **Se corta la luz justo al entrar el pago** | Si no llegó a guardarse, se consulta otra vez y se guarda | Cobrado |
| **Se cierra la caja con el QR esperando** | El [Cierre Z](cierre-z.md) no deja | De qué cliente es |
| **Token de Mercado Pago rechazado** | En el primer envío, el cobro se cierra: no se cobró nada. Con el cobro ya abierto, se deja de consultar hasta reconectar la cuenta; si vence así, se cierra como «Nunca se pudo saber» | El motivo, o que se puede cargar a mano |
| **Con una transferencia, se corta la luz o se cierra la caja** | La espera está guardada. No frena el Cierre Z, y no se puede confirmar con la caja cerrada | No se reabre sola: avisa cuando la plata llega, o se retoma al elegir el cliente, con su importe y su cuenta también al «cargar a mano» |

El caso «Nunca se pudo saber» tiene un hueco conocido, el mismo que en una venta: si ese pago entra después, nadie lo
detecta. Lo trata el ADR 0139 ([cobro con QR](cobro-qr.md)).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué hace un pago aprobado | `cobradoCC`. Lo que se guarda en la cuenta, `cobrarEnTx` |
| Los tiempos y reintentos del QR | Las constantes de `cobro_integrado.go`. Las de una venta están en `cobro_qr.go` y `seguidor_qr.go` (`backend/internal/pos/servicio/`) |
| Hablar con Mercado Pago | `backend/internal/pagos/adaptadores/`; el que lo conecta con este módulo es `backend/internal/contabilidad/adaptadores/integrados/` |
| Qué transferencias se ofrecen | `BuscarTransferencias` (`backend/internal/pagos/servicio/transferencias.go`), y `buscarEspera` y `sinUsar` (`espera_transferencia.go`), que sacan las ya usadas |
| Habilitar Point | Primero, el ADR 0128. Después, `IniciarCobroIntegrado` y ese mismo adaptador |
| Las ventanas de espera | `frontend/src/components/cobrocc/EsperaIntegradaCC.svelte` y `EsperaTransferenciaCC.svelte` |
| Los avisos fijos de la caja | `frontend/src/stores/cobrosCuenta.svelte.ts` y `frontend/src/components/caja/CajaAvisos.svelte` |

**Cualquier consulta sobre pagos de la caja tiene que mirar `intento_cobro` y también `intento_cobro_cc`.** Si se olvida
la segunda, un pago de deuda aparece como cobro sin venta y se puede facturar dos veces.

## Pruebas que lo cuidan

- `backend/internal/contabilidad/adaptadores/http/cobro_integrado_test.go`: el QR completo, la clave, el
  reinicio con un cobro abierto, el límite de pedidos, los pagos tardíos y el Cierre Z.
- `backend/internal/contabilidad/adaptadores/http/espera_transferencia_test.go`: la transferencia.
- `backend/cmd/server/cobro_cuenta_qr_arranque_test.go`: que `main.go` conecte todo esto.
- `backend/cmd/server/restaurar_cobro_cuenta_test.go`: que con un cobro abierto no se pueda recuperar una copia, y que
  una copia vieja con un cobro sin resolver avise.
- `backend/internal/pagos/servicio/cobro_cuenta_qr_test.go` y `espera_cc_tardia_test.go`: que no se mezclen con Cobros
  recibidos.
- `frontend/src/stores/cobroIntegradoCC.svelte.test.ts` y `frontend/src/lib/cobroIntegradoCC.test.ts`.
- `frontend/e2e/cobro-cuenta-qr.spec.ts`: la ventana y los avisos.
