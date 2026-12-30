# Plan — T-NUE-154

Estado: **aprobado por delegación** (2026-12-30)

## Diseño
- **Parecido:** cobro por transferencia aprobado y sin anular, misma cuenta y monto exacto, hasta 12 h antes
  (`TicketMax` de la ventana), de una venta o de una deuda. Se suman los tramos aprobados de una venta sin cerrar.
  - Al **confirmar** la transferencia T: solo los pagos sin ID externo, desde 12 h antes de T. Los que tienen otro ID son otra plata.
  - Al **cargar a mano**: todos, porque no se sabe qué transferencia es.
- Se controla en la misma transacción que cobra. En «a mano», también antes de pedir el PIN.
- El pedido repetido nombra lo que se vio (`transferencias_vistas`): si apareció otro parecido, vuelve a preguntar.
- Sin migración, sin estados nuevos y sin dependencias.

## Contrato
| Ruta | Suma al pedido | Error nuevo |
| :--- | :--- | :--- |
| `POST /api/caja/ticket/cobrar` | `transferencias_vistas: string[]` | `409 transferencia_repetida` |
| `POST /api/caja/ticket/cobro-transferencia/confirmar` | `transferencias_vistas: string[]` | `409 transferencia_repetida` |

Detalle del error: `parecidas: [{clave, numero_ticket \| null, creado, a_mano}]`. Sin nombre de quien pagó ni del cliente.
Mensaje: «Ya hay un cobro por transferencia igual. Fijate si es la misma.»

## Pantalla
- PC: ventana sobre la espera o el cobro, «¿Es la misma transferencia?», con cada cobro parecido. «Es la misma: volver» (Esc) y
  «Es otra: cobrar». Enter no confirma: un lector o un Enter repetido no puede decidir.
- Celular: el mismo diálogo. Lámina antes de programar.

## Pruebas
Go: tres casos en rojo, decisión y auditoría, vistas viejas, tope de 12 h, otra cuenta o monto, pago ya unido, cobro anulado,
tramo del mismo ticket, celular, Cajero. HTTP: forma del 409. Vitest y Playwright: PC y celular.

## Revisores
alcance, pagos, dinero, fiscal, datos, caja, seguridad (auditoría), pruebas y disenador.
