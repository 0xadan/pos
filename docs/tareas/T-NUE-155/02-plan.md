# Plan — T-NUE-155

Estado: **aprobado por delegación** (2026-12-30)

- Sin migración, estados ni dependencias nuevas. El criterio es el del ADR 0146.
- `contabilidad`: el puerto `TransferenciasCC` suma `Parecidas` y `EsperaEleccion`; las responde `pagos`.
- El control corre en la transacción que cobra, después de mirar la clave. Con un Cajero también antes de pedir el PIN.

| Ruta | Suma al pedido | Error nuevo |
| :--- | :--- | :--- |
| `POST /api/clientes/{id}/pagos` | `transferencias_vistas` | `409 transferencia_repetida` |
| `POST /api/clientes/{id}/transferencia/{eid}/confirmar` | `transferencias_vistas`, `pin` | `409 transferencia_repetida`, `pin_requerido` |

## Pantalla
`flujoCobroCC` y `esperaCC` preguntan con la ventana que ya usa la caja, que se dibuja también en la ficha del cliente.
Mientras se pregunta no queda ningún cobro guardado para reenviar solo. En el celular, `DialogoRepetida`.

## Pruebas
- Go: venta a mano y deuda a mano; venta a mano y espera; deuda y deuda; vistas viejas; clave repetida; Cajero (pregunta antes
  del PIN); 12 h, otra cuenta, otro monto, QR; candidata que espera al Dueño; auditoría; celular.
- Vitest: `flujoCobroCC`, `esperaCC`, `deuda`, `cobroDeuda`, `clientesApi`. Playwright: `transferencia-repetida.spec.ts`.
