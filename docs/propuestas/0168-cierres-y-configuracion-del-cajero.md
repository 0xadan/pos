# Propuesta 0168 — Cierres y Configuración del Cajero, y el vuelto en el visor

- Estado: aprobada por el Dueño (2026-12-28, «hacé lo que vos recomiendes») y aplicada al documento maestro (v3.46)
- Detectada en: dudas de la revisión visual completa del 2026-12-28; tarea FIX-20261228-visual-completa, ADR 0141
- Sección del documento maestro: roles (2), RF-52 y tabla de RN-21

## Motivo
El Cajero veía los cierres de todos, con lo vendido y la diferencia. Si escribía la dirección de Configuración, la veía como si pudiera cambiarla. Y al pagar en efectivo, el cliente no veía el vuelto.

| Dónde | Texto anterior | Texto nuevo |
| :--- | :--- | :--- |
| Rol Cajero | Sin acceso a costos, márgenes ni configuración fiscal. | Sin acceso a costos, márgenes ni Configuración. |
| RF-52 | (ítems, total y el aviso «Escaneá el QR de la caja» al cobrar con QR) por WebSocket, solo lectura. | (ítems, total, el aviso «Escaneá el QR de la caja» al cobrar con QR y, al cobrar con efectivo, «¡Gracias!» con el vuelto) por WebSocket, solo lectura. |
| RN-21 | Reimpresión de ticket o de cierre | Reimpresión de ticket o de cierre (el Cajero ve y reimprime solo los cierres que abrió o cerró él) |
