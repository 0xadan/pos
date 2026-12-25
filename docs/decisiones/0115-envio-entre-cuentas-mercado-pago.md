# 0115 — El envío entre cuentas de Mercado Pago se reconoce por `operation_type` y se ofrece al esperar una transferencia

- Estado: aceptada (2026-12-25; el Dueño aprobó el punto I23 de la auditoría). Falta validarla con un envío real **[Persona]**
- Tarea: T-NUE-111 (I23)
- Requisitos: RF-08, RF-21, RF-80, RF-81, RN-03, RN-12, RN-23 (punto 1)
- Cambia: los filtros de ADR 0032 (la búsqueda de la caja solo aceptaba el CVU) y la clasificación de ADR 0033

## Contexto
RN-23.1 cuenta como transferencia recibida la que llega al CVU y el envío desde otra cuenta de Mercado Pago. ADR 0032 dejó el envío para T-PC2-09, y ADR 0033 lo resolvió solo para los cobros recibidos y mirando el campo equivocado: `payment_type_id == "money_transfer"`. En los movimientos reales del Dueño (`docs/tareas/T-PC2-02/ESTADO.md`, 90 días) los 3 envíos vinieron con `operation_type = money_transfer` y `payment_type_id = account_money`. Con esa forma quedaban como «otro ingreso», A revisar, y no se ofrecían ni en la caja ni en el cobro de cuenta.

## Opciones
- **A (elegida):** reconocer el envío por `operation_type`, en una sola función para los cobros recibidos, la caja y el cobro de cuenta.
- **B:** exigir también `payment_type_id = account_money`. Descartada: no suma seguridad (la entrada la prueba `collector_id`) y un envío pagado de otra forma se perdería.
- **C:** dejarlo en modo Manual. Descartada: el cobro queda «A revisar» y hay que mirar el celular.

## Decisión
1. `dominio.EsEnvioMP`: `status = approved`, `status_detail = accredited`, `operation_type = money_transfer` y `collector_id` igual al `mp_user_id` de la cuenta. Sin `collector_id` se descarta, porque no se sabe si la plata entra o sale (en el CVU, sin ese dato, se sigue aceptando).
2. `BuscarTransferencias` (caja y «Esperar transferencia» del cobro de cuenta) acepta `EsTransferenciaCVU` o `EsEnvioMP`. No cambian el monto exacto, la ventana, el pago de uso único (`mp:<id>`) ni que lo confirme una persona. No hay consultas nuevas.
3. `ClasificarPagoRecibido` usa la misma función para `ENVIO_MP`. Un pago con `regular_payment` (QR) sigue siendo «otro ingreso».
4. El adaptador falso y las pruebas usan la forma real.

## Consecuencias
- **Fiscal:** en las cuentas con facturación automática, estos envíos pasan de «A revisar» a poder facturarse solos en el Cierre Z, con todas las dudas, plazos y topes de RN-23 (ADR 0047, 0114). Es lo que pide RN-23.1. Un envío entre cuentas propias del Dueño tampoco se distingue: hay que marcarlo «No es venta» antes del cierre o hacer la Nota de Crédito (ADR 0048).
- Los cobros ya guardados como `OTRO_INGRESO` no cambian (el tipo es inmutable): se resuelven a mano.
- Un envío no trae código COELSA: la candidata se distingue por monto, hora y número de operación.
- **Pendiente [Persona], antes de instalar:** con la cuenta conectada, cobrar un ticket de poca plata por Transferencia y mandarla desde **otra** cuenta de Mercado Pago (envío común, sin CVU). Tiene que aparecer en la espera en unos segundos; repetirlo en un cobro de cuenta. Si no aparece, mirar `operation_type`, `status_detail` y `collector_id` de ese pago con el script de `docs/tareas/T-PC2-01/persona.md` y corregir `EsEnvioMP`. Mientras tanto queda el modo Manual (RF-77).

## Cómo se revierte
Revertir el commit. Sin migración ni configuración nueva; los cobros ya guardados como `ENVIO_MP` siguen siendo válidos.
