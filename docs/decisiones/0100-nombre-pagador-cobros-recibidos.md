# 0100 — Nombre corto de quien pagó en los cobros recibidos

- Estado: aceptada (2026-12-23; el Dueño delegó las decisiones)
- Origen: propuesta 0100
- Requisitos: RF-80, RN-23, RN-24
- Cambia: lo de ADR 0002 y 0033 sobre no leer el pagador

- De Mercado Pago se lee solo el nombre y se guarda corto («Juan P.», `dominio.NombreCorto`): nunca documento, correo ni apellido entero. En `account_fund`, `payer` es la propia cuenta que recibe (ADR 0002): ahí solo vale `bank_info.payer.long_name`, que hasta ahora llega vacío. En los demás pagos, `payer.first_name` y `last_name` si `payer.id` no es el de la cuenta.
- Columnas `nombre_pagador` y `medio` (`qr`/`point`) en `cobro_recibido`, solo al insertar (trigger). Los cobros ya guardados quedan sin nombre.
- El nombre no va a logs, avisos por WebSocket ni al asistente de IA (sus funciones usan una lista blanca que no lo incluye). Va en el backup, que está cifrado.
- **Supuesto sin verificar contra la API real:** `point_of_interaction.type` `INSTORE` = QR, y `POINT` u `operation_type` `pos_payment` = Point. Si no coincide, solo falta el dato `medio`.
- **Corrección 2026-12-23:** con el nombre completo en un solo dato no se distingue el apellido («PÉREZ JUAN»): se guardan las iniciales («P. J.»), salvo «Apellido, Nombre». Un apellido suelto queda en su inicial.
