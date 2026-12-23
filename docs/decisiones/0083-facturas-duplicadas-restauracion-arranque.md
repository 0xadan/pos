# 0083 — Sin facturas duplicadas: cobro de deuda, restauración y arranque

- Estado: aceptada (2026-12-22; el Dueño delegó las decisiones de la auditoría)
- Origen: `docs/auditorias/2026-12-22-backend.md`
- Requisitos: RN-04, RN-23.3, RN-01, RF-89, RF-74, RN-19; completa los ADR 0035, 0039, 0040 (punto 10) y 0047

## 1. Cobro de deuda por transferencia y cobros recibidos
- El `PAGO` manual por transferencia de `Alt+W` es candidato a vincularse con un cobro recibido, igual que el de una venta (ADR 0035: cuenta, monto exacto, ventana de RN-03, par único).
- El vínculo se busca en la transacción del cobro y **antes** de publicar `CobroCCFacturacionPedida`. Si falla, se deshace solo el vínculo (savepoint) y queda `VINCULO_COBRO_FALLIDO`: la deuda ya se cobró.
- `planCC` no factura un pago cuyo cobro recibido ya tiene comprobante, en cualquier estado (como `planVenta`).
- Si ese ingreso se facturó entero y solo una parte de la deuda era facturable, **la factura queda como está** y la conciliación avisa con `monto_distinto`. No sale ninguna Nota de Crédito sola; con una NC hecha por el Dueño el aviso desaparece.
- La conciliación cuenta la factura del cobro vinculado como la del pago.

**Límite conocido:** la ventana es la de RN-03, y en `Alt+W` se mide desde el registro del cobro (3 minutos antes, 5 después). Una transferencia hecha mucho antes no se vincula y puede salir con dos facturas. Cambiarlo toca RN-03: necesita una propuesta. Hasta entonces, no activar la facturación automática en una cuenta que también cobra deudas.
