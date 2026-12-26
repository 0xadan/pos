# 0111 — «Facturar» un cobro recibido pide PIN y avisa de más pagos anotados a mano

- Estado: aceptada (2026-12-24; decisión del Dueño)
- Origen: propuesta 0116
- Requisitos: RF-81, RN-21, RN-23
- Cambia: ADR 0047 (facturar a mano era sin PIN) y ADR 0085 (el aviso miraba solo transferencias del mismo monto en la misma cuenta)

## Decisión
- `POST /api/cobros-recibidos/{id}/facturar` pide el PIN del Dueño (o Dueño verificado) y pasa a `permisos.Vedadas`: el Cajero recibe 403. `COBRO_FACTURADO_MANUAL` queda con autorizante y los pagos posibles.
- **Qué hace dudar:** pago `TRANSFERENCIA`, `QR` o `TARJETA` de una venta o de un cobro de cuenta, aprobado a mano, `APROBADO`, sin `id_externo` y sin cobro recibido unido, de cualquier cuenta, creado desde 7 días antes del cobro hasta ahora. El monto tiene que ser igual, o diferir como mucho el margen **el mismo día** (Buenos Aires) del cobro.
- **Margen:** el mayor entre `monto_cercano_pb` (1000 = 10 % del cobro) y `monto_cercano_centavos` (50000 = $ 500), en `config/cobros_recibidos.json`. Un archivo sin esas claves usa esos valores; las dos en 0 dejan solo el monto igual. No se editan desde la pantalla y guardar el intervalo las conserva.
- El 409 `pago_anotado` lleva hasta 20 candidatos, sin datos de quien pagó.
- La facturación automática no cambia, ni el motivo que muestra la lista.

## Motivo
El Dueño factura muy pocos cobros a mano: un aviso de más cuesta un toque y uno de menos cuesta dos facturas por la misma plata.

## Actualización
ADR 0114 (2026-12-24): el 409 `pago_anotado` cubre además las dudas del Cierre Z y lleva `motivos[]`.
