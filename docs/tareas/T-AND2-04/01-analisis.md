# Análisis — T-AND2-04 Vender sin sistema

## En alcance
| ID | Parte |
| :--- | :--- |
| RF-95 | Entero: vender con la copia, quién vende sin PIN, marcar una venta cargada por error, fiado sobre el límite, pasos del Point, pasar a la caja |
| RN-28 | Puntos 1 a 10 |
| RN-23.7 | Motivo `venta_sin_sistema` |
| RN-21 | `VENTAS_CONTINGENCIA_PASADAS`: PIN del Dueño solo con un Cajero |
| CP-109 a CP-112, CP-118, CP-120 a CP-123 | Todos |
| HU-24 | Los 3 escenarios `@AND-2` |

## Fuera de alcance
- Anotar sin conexión (T-AND2-05), escáner y calculadora de pack (T-AND2-02), compra encargada (T-AND2-03).
- [Persona]: imprimir el QR suelto y probarlo con un pago chico; probar el Point sin vincular; prueba en un celular real.

## Reglas que aplican
- Centavos y milésimas enteros. Sin sistema el celular calcula: usa los mismos vectores de prueba que Go.
- Una clave única por venta. Pasar dos veces no duplica (ni venta, ni stock, ni cargo, ni factura).
- Una sola factura por pago digital. Nunca se factura por haberlo anotado.
- Nada de red dentro de la transacción. La factura va por el outbox.
- El Encargado no vende (RN-30): no aparece entre los nombres ni pasa ventas.
- Caja, cobro y cierre: las láminas se aprueban por delegación y se le listan al Dueño.

## Huecos resueltos
| Hueco | Decisión |
| :--- | :--- |
| «Posterior a la hora de la venta»: el cliente transfiere antes de que se toque «Guardar» | La hora de la venta es cuando se abre «Cobrar», no cuando se guarda |
| Hasta cuándo un cobro es candidato | Hasta 12 h después de la venta (`ticket_max_horas`), el tope que ya se usa |
| Al volver la luz, Mercado Pago todavía no se consultó: el cobro aparece después de pasar | La venta espera y se une sola cuando llega, con las mismas condiciones |
| Dónde queda «A revisar» una venta sin cobro | En Facturas, donde ya se elige la transferencia (`transferencia_a_elegir`). Sin estados nuevos |
| Cuenta que no mira sus cobros (banco) por transferencia o QR | Espera al Dueño: RN-28.5 dice «nunca». La tarjeta de otra cuenta sí se factura al pasar (RN-28.6) |
| Una venta del lote con datos que no cierran | Se rechaza esa, con el motivo, y queda en el celular. Las demás entran |
| Cliente dado de baja, o fiado apagado, al pasar un fiado | Entra igual, como un producto dado de baja: la mercadería ya salió |
| «El efectivo ya se contó en el cierre anterior» | Se dice si hay un cierre posterior a la hora de la venta. El esperado no cambia (RN-22) |
| «El sistema estuvo apagado durante el turno» | El programa arrancó después de abrirse el turno |
