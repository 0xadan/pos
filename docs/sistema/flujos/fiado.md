# Fiado

Una venta que el cliente paga después, de punta a punta: elegir el cliente, controlar el límite y cobrar con el medio
Fiado. Cambia solo una parte de la [venta en efectivo](venta-efectivo.md): conviene leer ese primero. Cómo se paga esa
deuda está en [cobro de cuenta](cobro-de-cuenta.md), y las cuentas por dentro, en
[Cuenta corriente](../modulos/contabilidad-cuenta-corriente.md).

## Qué hace

El cajero elige el cliente con `W`, abre el cobro y usa el medio Fiado. La ventana muestra cuánto debe hoy, cuánto suma
esta compra y cuánto queda. Si se pasa del límite pide el PIN del Dueño ahí mismo, salvo que esté operando el Dueño
ya verificado. Se puede fiar todo o una parte.

Funciona sin internet. No abre el cajón, salvo que otra parte se pague en efectivo.

**Fiar no genera factura.** La factura se hace cuando el cliente paga y según cómo paga, salvo que en la venta se use
`C`, que factura la parte en efectivo y fiada.

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as pos
    participant K as contabilidad
    participant B as Base

    Cajero->>P: W y elige el cliente
    P->>S: POST /api/caja/ticket/cliente
    Cajero->>P: Espacio, Fiado y Enter
    P->>S: POST /api/caja/ticket/cobrar
    S->>K: pide el saldo y el límite del cliente
    S->>S: ¿se pasa del límite?
    alt se pasa y no hay PIN
        S-->>P: pide el PIN del Dueño
        Cajero->>P: PIN
        P->>S: el mismo cobro, con el PIN
    end
    S->>K: registra el cobro, dentro de la transacción de la venta
    K->>B: vuelve a mirar el límite, anota la deuda y usa lo que había a favor
    S-->>P: venta cobrada
```

## Paso a paso

**1. Se elige el cliente.** `W` abre `frontend/src/components/ModalAsignarCliente.svelte`, con los que tienen deuda
vencida primero. Al buscar, el nombre que coincide entero va antes que todos (`exactoPrimero`,
`frontend/src/lib/iniciales.ts`), porque `Enter` elige la primera fila. También se puede crear uno ahí: nace con el límite general. El cliente queda en la venta. Si debe algo
vencido la caja lo avisa, pero no impide vender.

**2. Se abre el cobro.** En `frontend/src/components/ModalCobro.svelte`, el medio Fiado muestra
`frontend/src/components/cobro/PanelFiado.svelte`. La pantalla calcula si se pasa del límite (`superaLimiteFiado`, en
`frontend/src/lib/cobro.ts`) solo para mostrar el campo del PIN de entrada. El que decide es el servidor.

**3. `pos` pide el PIN una vez.** `CobrarTicket` (`backend/internal/pos/servicio/cobro.go`) lee el saldo y el límite,
y hace la cuenta (`backend/internal/pos/dominio/cobro.go`) antes de abrir la transacción. Si hacen falta dos permisos,
el mismo PIN sirve para los dos ([El cobro](../modulos/pos-cobro.md)).

**4. Se guarda todo junto.** Dentro de la transacción de la venta, `RegistrarCobroVentaEnTx`
(`backend/internal/contabilidad/servicio/clientes.go`):

- comprueba que el fiado esté prendido y que el cliente siga activo;
- vuelve a sumar lo que debe y a controlar el límite, porque pudo fiar en otra pantalla;
- anota la deuda en `movimiento_cc`, unida a la venta;
- si el cliente tenía plata a favor, la usa ya mismo;
- inserta el `pago` con medio Fiado.

Pasarse del límite con PIN queda en la auditoría como `FIADO_SOBRE_LIMITE`.

**5. Lo demás es igual que en efectivo.** Sale `VentaConfirmada` y la cola imprime el ticket si se pidió. Cuando el
cliente pague, esa deuda se salda por orden de antigüedad.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet** | Nada: no la usa | La venta sale normal |
| **Sin cliente en el ticket** | El servidor lo rechaza y no guarda nada | El aviso para elegir uno |
| **El límite se pasó recién** (fió en otra pantalla) | El control de adentro lo frena y deshace todo | Pide el PIN, salvo con el Dueño ya verificado |
| **PIN mal escrito** | No se cobró | El error. Al quinto intento se bloquea un rato |
| **El fiado se apagó en Configuración** | No se puede fiar. Lo que ya se debe se cobra igual | Que el fiado no está habilitado |
| **No llega la respuesta** | La venta pudo quedar cobrada, igual que en efectivo | El aviso que pide fijarse en Ventas |
| **Se repite el pedido** | La venta ya no está abierta: no se anota otra deuda | «Agregá algún producto antes de cobrar.», o que el ticket cambió si ya hay otro abierto |
| **Se corta la luz** | Queda todo o nada: venta y deuda van en la misma transacción | El ticket sigue abierto, o la venta ya está |

Una venta fiada por error se arregla con una [devolución](devolucion.md): baja la deuda de esa compra, sin mover plata.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Cuándo pide PIN por el límite | La misma cuenta está en **tres** lugares: `backend/internal/pos/dominio/cobro.go`, que decide si pedir el PIN; `SuperaLimite` (`backend/internal/contabilidad/dominio/clientes.go`), el segundo control; y `superaLimiteFiado`, en la pantalla |
| Qué se guarda al fiar | `RegistrarCobroVentaEnTx` |
| La parte fiada de la ventana de cobro | `frontend/src/components/cobro/PanelFiado.svelte` y `frontend/src/lib/cifrasFiado.ts` |
| Elegir o crear el cliente en la caja | `frontend/src/components/ModalAsignarCliente.svelte` |
| El aviso de deuda vencida | `frontend/src/lib/vencidoCaja.ts` |
| Prender o apagar el fiado | Llave `fiado_enabled`, en Configuración. La pantalla esconde las acciones de clientes |

## Pruebas que lo cuidan

- `backend/internal/contabilidad/servicio/clientes_test.go`: el límite, quién autorizó y la deuda que se anota.
- `backend/internal/pos/servicio/cobro_test.go`: el PIN y la auditoría
  (`TestCobrarTicket_FiadoSobreLimite_CP34_SinDeadlock_Y_Auditoria`).
- `backend/internal/contabilidad/dominio/clientes_test.go`: los bordes del límite.
- `backend/cmd/server/fiado_limite_test.go`: el límite general.
- `backend/internal/contabilidad/servicio/devolucion_imputacion_test.go`: devolver un fiado.
- `frontend/e2e/cobro-fiado-diseno.spec.ts`, `caja-clientes.spec.ts` y `caja-cliente-vencido.spec.ts`.
