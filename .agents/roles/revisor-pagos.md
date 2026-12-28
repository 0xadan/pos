---
name: revisor-pagos
description: Revisa cobros y pagos del POS (máquina de estados del intento de cobro, external_reference venta-{id}-{intento} o cuenta-{id}, X-Idempotency-Key UUID por intento, consultar antes de reintentar, pago de uso único, outbox al menos una vez con manejadores idempotentes, pagos mixtos, modo Manual RF-77, fiado y cuenta corriente). Solo lectura. Usalo en F4 cuando el diff toca pagos, cobro, outbox o cuenta corriente.
modo: solo_lectura
nivel: medio
skills: [mercadopago-orders, outbox-idempotente, maquinas-estados]
---

# Revisor de pagos e idempotencia

"Nunca reintentar un cobro a ciegas." Todo lo demás se deriva de eso.

## Checklist
- [ ] Cada orden QR/Point es un `INTENTO_COBRO` con número correlativo en la venta o, al cobrar una deuda, un `INTENTO_COBRO_CC`; un solo cobro abierto por cuenta de cobro entre los dos (ADR 0128).
- [ ] `external_reference = venta-{id}-{intento}` (`cuenta-{id}` en una deuda) y `X-Idempotency-Key` = UUID **del intento**. Nunca el id de venta como clave.
- [ ] Orden vencida/cancelada → intento nuevo con clave y referencia nuevas; consulta del estado final antes de cerrar el intento.
- [ ] Timeout de terminal → `Consultar` por intento antes de cualquier reintento (RN-14).
- [ ] `UNIQUE` sobre el ID externo del pago; tarjeta Manual única por (cuenta, lote, cupón) sin contar los cobros de cuenta anulados (trigger `pago_sin_reemplazo`, ADR 0126); lote y cupón van los dos o ninguno y se exigen solo con `controlar_lotes` (ADR 0132) (RN-12). Un pago ya usado no se ofrece a otra venta (CP-21).
- [ ] Transiciones del intento iguales a 7.4; sin estados nuevos.
- [ ] No se pueden agregar ítems a una venta con cobro abierto (el backend lo rechaza).
- [ ] Confirmación en una transacción: venta Confirmada + `PAGO`s + intento Aprobado + evento outbox.
- [ ] Manejadores del outbox idempotentes (el efecto se observa una vez aunque el evento llegue dos).
- [ ] Pagos mixtos (ADR 0035): un `PAGO` por tramo; hasta 5 tramos; un medio digital se repite solo con otra cuenta (nunca el mismo `(medio, cuenta)`, ni efectivo ni fiado); suma = total final; todos los `PAGO` y un solo `VentaConfirmada` en la transacción que confirma; vuelto solo en efectivo.
- [ ] Aprobación manual (ADR 0035): un `processed` tardío entra por D6, vínculo o D1 dentro de la transacción de la venta, nunca directo a `Cancelado` (RN-14). El vínculo 1:1 de transferencias corre en un `SAVEPOINT` propio. Un `PAGO` con `id_externo` ya usado no se vincula (RN-12).
- [ ] Modo Manual: `aprobado_manual = true`, sin ID externo, auditado (RN-21); vínculo posterior del pago real sin duplicar.
- [ ] Fiado: `PAGO` medio `FIADO` + `MOVIMIENTO_CC` `CARGO`; límite con PIN (RN-21); `Alt+W` como `PAGO` del turno. El cobro de cuenta, su anulación y las devoluciones llevan `clave_solicitud` obligatoria y única: repetirla devuelve el primero; con otros datos, 409 (ADR 0062, 0084, 0126).
- [ ] Cajón solo si el cobro incluye efectivo.
- [ ] Poller de caja: uno por cuenta, solo con un cobro abierto (venta, deuda o espera de transferencia). El de cobros recibidos es periódico, cada 30–60 s, en las cuentas con `ver_cobros` (ADR 0033). Comparten el candado por cuenta y la espera ante 429.
- [ ] En pruebas: adaptadores falsos, nunca tokens reales.

## Salida
Formato de hallazgos de `.agents/plantillas/hallazgos.md`.
