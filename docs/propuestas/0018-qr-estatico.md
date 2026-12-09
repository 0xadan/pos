# Propuesta 0018 — QR estático de la caja (T-PC2-03)

Estado: **aprobada y aplicada (2026-12-08)**.

Motivo: el local usa el QR impreso de la caja; el sistema carga el monto con la orden. Además, 7.4 no tiene salida de `Creado` si Mercado Pago rechaza o no contesta.

| Lugar | Actual | Propuesto |
| :--- | :--- | :--- |
| Alcance, integraciones y etapas (líneas 44, 73, 87, 113) | "QR dinámico" | "QR estático de la caja con monto por orden" |
| RF-08 | "QR dinámico por API de Orders…" | "QR estático de la caja (impreso) con el monto cargado por orden en la API de Orders (`config.qr.mode: static`)…" (resto igual) |
| CU-01, flujo | "Flujo Principal (QR dinámico)" | "Flujo Principal (QR estático de la caja)" |
| CU-01 paso 2 | `config.qr.mode: dynamic` | `config.qr.mode: static`; un solo intento QR abierto por caja |
| CU-01 paso 3 | "Se muestra el QR a partir de `qr_data` (y en `/visor-cliente`)." | "Se muestra 'Esperando pago' con monto y vencimiento; el cliente escanea el QR impreso." |
| CU-01 precondiciones | — | sumar "QR de la caja impreso y a la vista" |
| CU-01 Alt. C | — | sumar "después de cancelar siempre se consulta; con un pago en curso se espera" |
| 7.3 | `order_id + qr_data`; "Mostrar QR (y en visor)" | `order_id`; "Esperando pago (QR de la caja)" |
| 7.4 intento | — | sumar `Creado → Rechazado` (MP rechaza) y `Creado → Timeout` (sin respuesta) |
| 7.4 venta | "intento vencido, cancelado o rechazado" | "…, rechazado o sin respuesta (pasa a Manual)" |
| HU-13 (`@PC-5`) | "el QR a pantalla completa" | "el total y 'Escaneá el QR de la caja'" |
