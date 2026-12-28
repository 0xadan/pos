# Cobro mixto

Una venta que se paga con más de un medio: por ejemplo, una parte por QR y el resto en efectivo. Leelo si vas a
tocar el orden de los pagos, qué se guarda en cada paso o cómo se sale a mitad de camino. No explica cómo se
habla con Mercado Pago ni cada cuánto se consulta: eso va en los flujos de [QR](cobro-qr.md),
[Point](cobro-point.md) y [transferencia](cobro-transferencia.md).
Conviene haber leído antes [venta en efectivo](venta-efectivo.md).

## Qué hace

Cada pago es un **tramo**. Los que cobra Mercado Pago (**integrados**: QR, Point y transferencia esperada) van
primero, de a uno. El efectivo, el fiado y lo cobrado a mano se pueden anotar antes en la pantalla, pero el
servidor los recibe al final, cuando la plata de Mercado Pago ya entró. Así nunca queda una venta cerrada con un
QR que después no se pagó.

Si **ningún** tramo es integrado (mitad efectivo y mitad fiado, por ejemplo), no hay espera: es un solo pedido,
igual que la venta en efectivo pero con dos filas en `pago`.

## Diagrama

Ejemplo: $6.000 por QR y $4.000 en efectivo.

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (pos)
    participant B as Base
    participant M as Mercado Pago

    Cajero->>P: agrega QR 6.000 y efectivo 4.000
    Note over P: el plan queda en memoria
    P->>S: POST /api/caja/ticket/cobro-qr
    S->>B: venta a EsperandoPago e intento nuevo
    S->>M: crea la orden
    S-->>P: esperando el pago
    loop cada 2 segundos, por cuenta
        S->>M: ¿se pagó?
    end
    M-->>S: pagado
    S->>B: el intento queda Aprobado
    S-->>P: por WebSocket: entró, faltan 4.000
    P->>S: POST /api/caja/ticket/cobrar con el efectivo
    S->>B: en una transacción: los dos pagos, venta Confirmada y evento
    S-->>P: venta cobrada y vuelto
```

## Paso a paso

**1. El cajero arma los pagos** en `frontend/src/components/ModalCobro.svelte`: elige el medio, escribe el monto y
«Agregar» (`J`). Lo anotado se guarda con `frontend/src/lib/planCobro.ts`, **solo en la memoria de la pantalla**.

**2. Sale el primer tramo integrado.** La ventana lo pide a `/api/caja/ticket/cobro-qr`, `/cobro-point` o
`/cobro-transferencia`. En una transacción, el servidor (`IniciarCobroQR` y sus hermanas):

- revisa que no haya otro cobro abierto, que el monto entre en lo que falta y que la cuenta pueda facturar;
- pasa la venta a `EsperandoPago`, y desde ahí el ticket no se puede editar;
- crea la fila en `intento_cobro`, con su propia clave única.

Recién con eso guardado le pide la orden a Mercado Pago. Una transferencia no crea orden: solo empieza a buscarla.

**3. Se espera.** El servidor consulta y manda los cambios por WebSocket (mensajes `cobro_qr…`). Los recibe
`frontend/src/stores/cobroQR.svelte.ts`. En una transferencia, el cajero mira la que apareció y la confirma.

**4. Entra el pago.** Uno de QR o Point lo registra `resolverPago`
(`backend/internal/pos/servicio/cobro_parcial.go`); una transferencia, `confirmarTransferencia`
(`cobro_transferencia.go`, al lado). Las dos, en una transacción:

- si **falta plata**, el intento queda `Aprobado` y la venta sigue `EsperandoPago`. Todavía no hay filas en `pago`;
- si **cubre el total**, cierra la venta ahí mismo con `confirmarIntegrado`. Nadie tiene que apretar nada.

**5. La pantalla sigue con el plan.** Si queda otro integrado, lo pide. Si solo queda efectivo, fiado o algo a
mano, cobra el resto sola (`seguirSolo`). Se detiene si hace falta una persona: un PIN, un documento, confirmar
un rubro o elegir cliente.

**6. Se cierra la venta.** `CobrarTicket` recibe solo el resto. Junta los intentos aprobados con lo nuevo,
controla que sumen el total e inserta **todos** los `pago` a la vez, cada integrado unido a su intento. Publica
un solo `VentaConfirmada`.

**7. Sigue como cualquier venta**: cajón si hubo efectivo, factura e impresión. Sale una factura por cada pago
digital, con el CUIT de la cuenta que cobró.

### Salir a mitad de camino

El cliente pagó una parte y se arrepiente. El botón «Devolver los $… y salir» llama a
`POST /api/caja/ticket/cobro-partes/devolver` y pide el PIN del Dueño (`DevolverPartesYSalir`, en
`backend/internal/pos/servicio/devolver_partes.go`):

1. En una transacción anota una fila en `devolucion_tramo` por cada parte cobrada, saca los recargos por cuotas
   y deja la venta en `EnCurso`. El ticket ya se puede editar o cancelar.
2. Después pide el reembolso de QR y Point a Mercado Pago. Si sale, la parte queda `DEVUELTA`; si lo rechaza,
   `A_MANO`. Si no responde, queda `PENDIENTE` y **no se reintenta sola**: aparece en la lista de partes por
   devolver, con un botón. Si no hay forma de resolverla, el Dueño la pasa a mano con su PIN.
3. Una transferencia, un cobro pasado a mano o uno sin orden nacen `A_MANO`, hasta que alguien marca que ya los
   devolvió.

No deja salir sin turno abierto, con una espera abierta o si una parte ya tiene una factura vigente.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet al pedir un QR** | No se sabe si la orden se creó. Se repite el **mismo** pedido con la misma clave, hasta 4 veces; después queda `Timeout` (sin confirmar) y se sigue averiguando. Si la orden existe y no se pagó, se cancela. Si nunca se sabe, se cierra con aviso y auditoría | La espera. Tras 3 fallos seguidos aparece «pasarlo a mano». Cancelar puede fallar mientras no haya conexión |
| **Sin internet al pedir Point** | Queda `Timeout` al primer corte. Se averigua con el mismo pedido y la misma clave, pensado para no crear otra orden | «Pasarlo a mano» aparece enseguida |
| **Mercado Pago deja de responder durante la espera** | El intento sigue `EsperandoPago` y se sigue consultando | Tras 3 fallos seguidos, «pasarlo a mano». El pago que entre después no se pierde |
| **Se repite el pedido del mismo tramo** | Devuelve el intento que ya está abierto. No crea otro | La misma espera |
| **Se pide otro tramo con uno abierto** | `cobro_en_curso` | Un aviso |
| **El tramo se rechaza, vence o se cancela** | Si no hay otra parte cobrada, la venta vuelve a `EnCurso` | Si era el único pago, el ticket. Si había otros anotados o una parte cobrada, la ventana de cobro con lo anotado (`vuelveAlCobro`) |
| **Se recarga la página** | Lo cobrado está en la base. Lo anotado en la pantalla se pierde | Si había una espera, vuelve la espera. Si no, el ticket con lo que falta: se sigue con `Espacio`. En los dos casos hay que volver a anotar el efectivo |
| **Se corta la luz con un tramo cobrado** | La venta sigue `EsperandoPago`. Al arrancar se retoman los intentos abiertos | Lo mismo que al recargar |
| **Se pasó a mano y después entró el pago** | No se cobra dos veces: se une al pago anotado a mano o queda un aviso | Un aviso de que entró el pago, o un pago sin venta para revisar |
| **El pago llegó por otro monto o ya se usó** | No cierra la venta; queda marcado para revisar y en la auditoría | Que el pago no coincide |
| **Se corta entre anotar la devolución y pedirla** | La parte queda `PENDIENTE`. Repetir completa solo lo que falta | La parte en la lista de devoluciones pendientes |

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| El orden en que la pantalla pide los tramos | `frontend/src/lib/planCobro.ts` y `ModalCobro.svelte` |
| Cuántos tramos o qué medios se repiten | `backend/internal/pos/dominio/cobro.go` |
| Qué pasa cuando entra un pago | `resolverPago` (QR y Point), `confirmarTransferencia` y `confirmarIntegrado` |
| Cuándo la pantalla cierra sola la venta | `seguirSolo`, en `ModalCobro.svelte` |
| Un medio integrado nuevo | `backend/internal/pos/servicio/cobro_qr.go` como modelo, y el módulo [pagos](../modulos/pagos.md) |
| La salida a mitad de camino | `devolver_partes.go` y `frontend/src/components/cobro/DevolucionesPartes.svelte` |

## Pruebas que lo cuidan

- `backend/internal/pos/servicio/cobro_test.go`: qué se bloquea con una parte cobrada y con qué mensaje.
- `backend/internal/pos/servicio/devolver_partes_test.go` y `devolver_partes_dudas_test.go`: la salida, también sin
  respuesta de Mercado Pago.
- `backend/internal/pos/servicio/fallas_caida_test.go`: un pago que entró con el sistema apagado. El corte con
  un cobro abierto, en `backend/cmd/server/fallas_proceso_test.go`.
- `frontend/src/lib/planCobro.test.ts`: adónde vuelve la caja cuando un pago no entra.
- `frontend/e2e/cobro-mixto-digital.spec.ts` (el cierre solo y la recarga), `cobro-qr.spec.ts`,
  `cobro-point.spec.ts` y `transferencia-automatica.spec.ts`.
