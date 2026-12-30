# Cobro por transferencia

El cliente transfiere desde su celular y el sistema busca ese pago en la cuenta. Cuando aparece, **el cajero
confirma que es ese**. Leelo si vas a tocar la espera, la lista de transferencias encontradas o la ventana de
tiempo. La que se anota sin que el sistema la busque está al final. Conviene haber leído
[cobro con QR](cobro-qr.md). La espera de una transferencia que paga una deuda es [otra](cobro-de-cuenta-integrado.md).

## Qué hace

Una transferencia no tiene orden: nadie le puso un número antes de que saliera. Lo único que se sabe es cuánto, a
qué cuenta y más o menos cuándo. Por eso el sistema **propone y no decide**: muestra las que coinciden y espera que
una persona elija. Dos clientes pueden transferir lo mismo en el mismo minuto.

Se busca sola si la integración está prendida y la cuenta es de Mercado Pago y admite transferencias. No hace falta
una caja elegida.

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (pos)
    participant B as Base
    participant M as Mercado Pago

    Cajero->>P: Transferencia y Enter
    P->>S: POST /api/caja/ticket/cobro-transferencia
    S->>B: venta e intento a EsperandoPago
    S-->>P: espera, con lo que ya había llegado
    loop cada 2 segundos, hasta que cierra la ventana
        S->>M: ¿qué pagos entraron?
        S->>B: guarda las que coinciden
        S-->>P: por WebSocket, la lista
    end
    Cajero->>P: elige una y confirma
    P->>S: POST /api/caja/ticket/cobro-transferencia/confirmar
    S->>B: en una transacción: intento Aprobado, pago, venta Confirmada y evento
    S-->>P: venta cobrada
```

## Paso a paso

**1. Se empieza a esperar.** `IniciarCobroTransferencia`
(`backend/internal/pos/servicio/cobro_transferencia.go`) guarda todo en una transacción y **no sale a la red**. El
intento pasa de `Creado` a `EsperandoPago` ahí mismo.

**2. Se fija la ventana de tiempo.** Va desde 3 minutos antes hasta 5 después de abrir el cobro
(`transferencia_ventana`, en `config/features.json`). Si el ticket es más viejo, porque estuvo en espera, arranca
cuando se creó, con un tope de 12 horas. No cambia más, aunque cambie la configuración.

**3. Se ofrece lo que ya se sabe.** Si esa cuenta muestra sus cobros, la transferencia pudo llegar antes que el
pedido. Sale de Cobros recibidos, así que aparece al instante y sin internet.

**4. El poller busca** (`avanzarTransferencia`). Filtra lo que es de verdad una transferencia entrante, con el monto
exacto (`Candidatas`, en `backend/internal/pagos/dominio/transferencias.go`), y separa las que ya están en otra
venta. Lo anterior a la ventana corta se pide una sola vez.

**5. La pantalla muestra la lista** (`frontend/src/components/EsperaTransferencia.svelte`). Con una sola, viene
marcada; con dos o más, hay que elegir. Las ya usadas se ven, con la venta o el cobro de cuenta que las usó, y no se
pueden elegir. El nombre de quien pagó llega por HTTP: el aviso por WebSocket no lo trae y la pantalla lo pide aparte.

**6. El cajero confirma.** `ConfirmarTransferencia` acepta solo una de las ofrecidas. En la transacción vuelve a
mirar que no la haya usado otra venta. Si cubre el total, cierra la venta; si no, queda como una parte cobrada
([cobro mixto](cobro-mixto.md)).

## Si ya hay un cobro igual

Un pago cargado a mano no dice qué transferencia es, así que el `UNIQUE` no evita usarla dos veces. Por eso, si hay otro
cobro por transferencia de esa cuenta y ese monto en las 12 horas anteriores, el servidor no cobra: contesta 409
`transferencia_repetida` con la lista, y la caja pregunta «¿Es la misma transferencia?».

| Al… | Se comparan |
| :--- | :--- |
| Confirmar una de la espera | Solo los cargados a mano sin unir a un pago de Mercado Pago |
| Cargar a mano | Todos, y las partes ya cobradas de una venta sin cerrar |

- **«Es la misma: volver»** no cobra nada. Enter y el lector no eligen.
- **«Es otra: cobrar»** repite el pedido con `transferencias_vistas`. Si apareció otro cobro igual, pregunta de nuevo. Queda
  `COBRO_OTRA_TRANSFERENCIA` en la auditoría.
- **Si la transferencia puede ser de un pago que espera que el Dueño elija**, confirmarla en otra venta pide además su PIN:
  usarla suelta la factura que esperaba.

El control está en `pos/servicio/transferencia_repetida.go` y corre en la misma transacción que cobra. El
[cobro de una deuda](cobro-de-cuenta.md#si-ya-hay-una-transferencia-igual) pregunta lo mismo. Los motivos, en `docs/decisiones/0146-transferencia-repetida.md`.

## Salir sin confirmar

- **Cancelar** cierra el intento. No hay nada que avisarle a Mercado Pago. Con el teclado hacen falta dos `Esc`: el
  primero avisa que, si el cliente ya transfirió, esa plata va a entrar sin venta.
- **Atender a otro mientras llega** cancela la búsqueda y deja el ticket en espera. Si la cuenta muestra sus cobros,
  la caja avisa cuando llega una por ese monto y «Retomar y cobrar» la busca otra vez (si el total del ticket cambió,
  abre la ventana de cobro). Se ofrece solo si no apareció
  ninguna y es por todo el ticket.
- **Ya pagó: cargar a mano** está siempre disponible, a diferencia del QR. El cajero vio el comprobante y la anota. La
  otra diferencia es que el intento se cierra `Cancelado` y **no se sigue buscando**: el pago real aparece después
  solo si la cuenta muestra sus cobros.

**La espera no se cierra sola.** Pasada la ventana se deja de buscar, pero el intento sigue abierto hasta que
alguien decide. «Revisar ahora» busca una vez más, **en la misma ventana**: sirve para una que tardó en figurar, no para
una que se hizo después de cerrada.

## La transferencia a mano

Es la que se usa sin internet, con una cuenta bancaria o al «cargar a mano». No hay espera: va directo a
`POST /api/caja/ticket/cobrar`, igual que el efectivo. Con un Cajero pide el PIN del Dueño, y queda en la auditoría.

Como nadie comprobó que la plata entró, al guardarla se busca un cobro recibido que sea ese mismo pago
([cómo se une](../modulos/pagos-cobros-recibidos.md)). Si hay uno parecido ya facturado, la factura de esta venta
**espera a que el Dueño elija**, para no facturar dos veces.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet** | La espera abre igual. No encuentra nada nuevo, pero ofrece lo guardado | Tras 3 fallas, «Mercado Pago no responde» y que lo mire en el celular del cliente |
| **Mercado Pago tarda en mostrar el pago** | Se sigue buscando 30 segundos después de cerrar la ventana | «No apareció»; puede revisar de nuevo o cargarla a mano |
| **Mercado Pago pide esperar (429)** | No se busca hasta que se cumple. No cuenta como falla | Cuánto falta |
| **El cliente transfirió otro monto** | No aparece: se busca el monto exacto | «No apareció». Hay que verlo en su celular |
| **Transfirió después de cerrada la ventana** | No aparece nunca en esta espera | «No apareció». Cancelar y volver a cobrar por transferencia abre otra ventana; o cargarla a mano |
| **Aparecen dos iguales** | Nunca se elige sola | La lista. Para distinguirlas: hora, nombre, operación y final del código |
| **Otra venta usó esa transferencia mientras tanto** | `transferencia_usada`. No cobra; el intento sigue abierto | Que elija otra; la usada queda marcada |
| **Ya hay un cobro igual cargado a mano** | `transferencia_repetida`. No cobra; la espera sigue abierta | La pregunta «¿Es la misma transferencia?» |
| **La respuesta de confirmar se pierde y se repite** | Si cerró la venta, devuelve la misma (`confirmadaAntes`). Si era una parte de un cobro mixto, contesta `sin_cobro_qr`, **aunque esa parte sí quedó cobrada** | Venta cobrada; o un error, y la parte figura cobrada al releer el ticket |
| **Se repite el pedido de esperar** | Devuelve la espera que ya está abierta | La misma espera |
| **Se corta la luz** | El intento y las encontradas están guardados | Al volver, la misma lista |
| **Se canceló y la transferencia llegó después** | Entra a Cobros recibidos, si esa cuenta los muestra. **Si no los muestra, el sistema no se entera** | El aviso de un cobro nuevo, o nada |

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| La ventana de tiempo | `transferencia_ventana` en `config/features.json`; el cálculo, en `IniciarCobroTransferencia` |
| Qué pago cuenta como transferencia | `EsTransferenciaCVU` y `EsEnvioMP` (`backend/internal/pagos/dominio/transferencias.go`) |
| Qué se guarda al confirmar | `confirmarTransferencia` **y** `resolverPago`: hacen la misma cuenta por separado |
| La lista y las teclas | `EsperaTransferencia.svelte` y `teclaEspera` (`frontend/src/lib/cobroQR.ts`) |
| Dejar el ticket en espera y retomarlo | `atenderAOtro` y `retomarYCobrar` (`frontend/src/stores/operacionesCaja.svelte.ts`) |

Los motivos están en `docs/decisiones/0032-transferencias-automaticas.md` y
`0113-transferencia-con-ticket-en-espera.md`.

## Pruebas que lo cuidan

- `backend/internal/pos/servicio/cobro_transferencia_test.go`, `poller_transferencia_test.go` y
  `cobro_revision_r1_transf_test.go`.
- `backend/internal/pos/servicio/transferencia_espera_test.go`: la que llega con el ticket en espera.
- `backend/internal/pagos/dominio/transferencias_test.go`: qué es una transferencia y qué no.
- `backend/internal/pos/servicio/transferencia_repetida_test.go` y `transferencia_repetida_factura_test.go`.
- `frontend/src/components/EsperaTransferencia.test.ts` y `frontend/src/stores/cobroRepetida.test.ts`.
- `frontend/e2e/transferencia-automatica.spec.ts`, `transferencia-ticket-espera.spec.ts` y `transferencia-repetida.spec.ts`.
