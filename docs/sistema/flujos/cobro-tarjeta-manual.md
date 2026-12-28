# Tarjeta a mano

El cajero cobra en una terminal que no está conectada al sistema y anota acá lo que hizo. Leelo si vas a tocar los
datos del cupón, el lote o la elección de terminal. La que recibe el monto sola es [Point](cobro-point.md). El
recorrido de base es el de [venta en efectivo](venta-efectivo.md): acá está solo lo que cambia.

## Qué hace

El sistema **no comprueba nada**: cree lo que dice el cajero. Por eso funciona sin internet, no crea un intento de
cobro y no hay ninguna espera. A cambio, el control es de personas: el PIN del Dueño cuando cobra un Cajero, la
auditoría y, si se quiere, los lotes.

Todo lo de acá vale también para un **QR a mano**, que no pide datos de tarjeta. La transferencia a mano se cuenta en
[su flujo](cobro-transferencia.md).

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant T as Terminal del banco
    participant P as Pantalla
    participant S as Servidor (pos)
    participant B as Base

    Cajero->>T: marca el monto y pasa la tarjeta
    T-->>Cajero: aprobada, sale el cupón
    Cajero->>P: Tarjeta a mano: terminal, marca y cuotas
    P->>S: POST /api/caja/ticket/cobrar
    S-->>P: si cobra un Cajero, pide el PIN del Dueño
    P->>S: el mismo pedido, con el PIN
    S->>S: controla los datos del cupón, sin red
    S->>B: en una transacción: recargo, pago, venta Confirmada, auditoría y evento
    S-->>P: venta cobrada
```

## Paso a paso

**1. Se elige la terminal.** Cada terminal es una cuenta de cobro propia. La pantalla propone la última que se usó,
**pero nunca cambia de CUIT sola** (`terminalAMano`, en `frontend/src/lib/terminalTarjeta.ts`): el CUIT de la cuenta
es el que factura. Se recuerda solo mientras la caja está abierta.

**2. Se cargan los datos** en `frontend/src/components/cobro/PanelTarjeta.svelte`:

- **Marca y cuotas**, obligatorias. Los últimos 4 no se piden: viajan vacíos y la API los sigue aceptando.
- **Lote y cupón**, solo con la opción «Controlar lotes de tarjeta» prendida (`controlar_lotes`, en
  `config/features.json`). Viene apagada: ahí ni se muestran. El lote es el grupo de ventas que la terminal cierra
  junta; el cupón, el número de cada venta.
- **El recargo** sale de la tabla del Dueño si hay una; si no, se escribe.

**3. Se manda** a `POST /api/caja/ticket/cobrar`, la misma ruta que el efectivo.

**4. El servidor cobra.** `CobrarTicket` (`backend/internal/pos/servicio/cobro.go`):

- valida los montos, la cuenta y lo fiscal, y exige lote y cupón si se controlan;
- si opera un Cajero, pide el PIN del Dueño. La pantalla abre la ventana y **reenvía el mismo pedido** con el PIN;
- le pasa los datos a la terminal manual (`backend/internal/pagos/adaptadores/manual/`), que solo mira que estén
  bien escritos y aprueba;
- en la transacción agrega el recargo como un renglón `AJUSTE`, guarda el pago con los datos del cupón y audita
  `COBRO_DIGITAL_MANUAL`.

**5. Se mira si ese pago ya se facturó.** La misma plata pudo entrar antes como un cobro recibido. Si hay uno del mismo
monto, de cualquier cuenta y de los 7 días anteriores, con factura o con la factura pedida, la de esta venta espera a
que el Dueño elija. Pasa también con la terminal de un banco.

**6. Sigue como cualquier venta.** Factura automática con el CUIT de la cuenta, e impresión si se pidió. El cajón no
se abre.

**Los lotes se controlan después**, en Cobros › Lotes de tarjeta (`frontend/src/lib/lotesTarjeta.ts`), contra la
liquidación del banco. No cambia el cierre ya hecho.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el cajero |
| :--- | :--- | :--- |
| **Sin internet** | Nada: no la usa. La factura queda esperando | La venta sale normal |
| **La respuesta se pierde** | La venta pudo quedar cobrada. La pantalla no reintenta | Que mire Ventas antes de cobrar de nuevo |
| **El servidor falla al guardar** | Se deshace todo, pero **la tarjeta ya se pasó**. La pantalla relee el ticket | Si sigue abierto: que la venta no quedó anotada y que la anote otra vez, sin pasar la tarjeta. Si no lo pudo comprobar: que mire Ventas antes de cobrar de nuevo |
| **Se repite el pedido** | El ticket ya no está abierto: no anota otro cobro | Que el ticket cambió, o que no hay nada para cobrar |
| **Se corta la luz antes de guardar** | No quedó nada de ese cobro. **La tarjeta sí se cobró** | El ticket abierto. Hay que anotarlo de nuevo con los datos del cupón |
| **Se corta la luz después de guardar** | La venta está | La factura y el ticket siguen solos |
| **El mismo cupón dos veces** | La base lo rechaza: misma cuenta, lote y cupón | El error, en el campo del cupón |
| **El mismo cobro dos veces, sin lote ni cupón** | **Nada lo detecta**: para el sistema son dos ventas | Nada |
| **Anotó un monto o una terminal equivocados** | Queda así. Se corrige con una devolución | Nada en el momento; aparece al controlar el lote o al conciliar |

Lo que evita la penúltima fila es prender el control de lotes. Está apagado por decisión del Dueño
(`docs/decisiones/0132-lote-y-cupon-opcionales.md`).

## Trampas

- **`CobrarTicket` llama a una terminal, pero no sale a la red.** Este camino no guarda un intento, así que si la
  terminal fuera real un corte dejaría una tarjeta cobrada sin rastro. `CobrarTerminal`
  (`backend/internal/pagos/servicio/servicio.go`) rechaza cualquiera que no sea la manual o la falsa.
- **La cuenta «solo Point» no admite tarjeta a mano**, salvo para terminar un Point de esa misma venta que se pasó a
  mano.
- **Sin conectar `ConControlarLotes`, lote y cupón pasan a ser obligatorios.** Es a propósito: ante la duda, pide de
  más.
- **Los medios se mandan sin el recargo.** El servidor lo suma: mandarlo incluido lo cobraría dos veces.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un dato nuevo del cupón | `PanelTarjeta.svelte`, `frontend/src/lib/tramosCobro.ts`, `CobrarTicket`, el pago en `contabilidad` y una migración |
| Qué se exige | `ExigirLoteYCupon` (`backend/internal/pos/dominio/`) y la terminal manual |
| Qué terminal se propone | `frontend/src/lib/terminalTarjeta.ts` |
| Cuándo se pide el PIN | `CobrarTicket`; en la pantalla, `cobrarConPin` (`frontend/src/stores/cobroCaja.svelte.ts`) |
| Los textos ante una falla | `aclararFallo` (`cobroCaja.svelte.ts`) |

## Pruebas que lo cuidan

- `backend/internal/pos/servicio/cobro_test.go`: montos, recargo y auditoría.
- `backend/cmd/server/operador_modulos_test.go`: el PIN cuando cobra un Cajero.
- `backend/internal/pos/servicio/cobro_guarda_terminal_test.go`: que ninguna terminal real entre por este camino, y
  el cupón repetido.
- `backend/internal/pagos/adaptadores/manual/manual_test.go`: los datos del cupón.
- `frontend/src/lib/terminalTarjeta.test.ts` y `frontend/src/stores/cobroFallo.test.ts`.
- `frontend/e2e/tarjeta-sin-lotes.spec.ts` y `lotes-tarjeta.spec.ts`.
