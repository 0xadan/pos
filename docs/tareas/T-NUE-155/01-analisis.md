# Análisis — T-NUE-155

> Al cobrar una deuda por transferencia, a mano o en la espera, la caja no pregunta si ya hay una venta cobrada a mano por el
> mismo monto y cuenta.

## En alcance
| ID | Parte |
| :--- | :--- |
| RN-03, RN-12 | La misma pregunta de T-NUE-154 al cobrar una deuda: a mano y al confirmar la espera |
| RN-23 | Si la transferencia es candidata de un pago que espera al Dueño, usarla en una deuda pide su PIN |
| RN-21 | «Es otra» queda como `COBRO_OTRA_TRANSFERENCIA`, sobre el pago de la deuda |
| RF-21, RF-23, RF-77 | `Alt+W`, la ficha del cliente y el celular |

Se compara contra ventas y contra otros cobros de deuda (la consulta de T-NUE-154 ya mira los dos).

## Fuera de alcance
QR, tarjeta, otra cuenta y pasadas las 12 horas: igual que en T-NUE-154.

## Reglas que aplican
Clave de solicitud primero (repetir un cobro ya hecho no pregunta), offline, auditoría, el PIN no se guarda.
