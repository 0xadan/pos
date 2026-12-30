# Análisis — T-NUE-154 Una transferencia no confirma dos ventas

## Tarea (del plan)
> Dos ventas del mismo monto y cuenta con una sola transferencia: la segunda no queda pagada sin que alguien lo decida.

## Reproducción
`pos/servicio/transferencia_repetida_test.go`, con Mercado Pago y ARCA falsos: a mano y después espera; las dos a mano;
espera y después a mano. En los tres quedan 2 ventas confirmadas y **2 facturas**.

Causa: `pago.id_externo` es único, pero un pago a mano no lo tiene. Nadie compara el pago nuevo con los ya anotados.

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| RN-03 | Aviso al confirmar una transferencia o cargarla a mano |
| RN-12 | El uso único también se cuida cuando el pago no tiene ID externo |
| RN-23, RN-04 | Un posible duplicado no se factura solo: sin decisión no hay venta ni factura |
| RN-21 | La decisión queda en `LOG_AUDITORIA` (propuesta 0175) |
| RF-08, RF-23, RF-77 | PC y celular |

## Fuera de alcance
- Cobro de una deuda (`Alt+W`) como cobro **nuevo**: no se probó. Los cobros de deuda ya anotados sí hacen dudar a una venta.
- QR y tarjeta a mano, y transferencias a otra cuenta.

## Reglas que aplican
Idempotencia, centavos, offline (se decide solo con la base local), auditoría, mouse y teclado.
