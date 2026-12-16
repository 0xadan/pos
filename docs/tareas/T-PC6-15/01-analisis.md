# Análisis — T-PC6-15 Cobro de cuenta corriente sin pagos dobles

## En alcance (backend)
- **RF-21**: cada cobro de cuenta es un `PAGO` con su medio y turno. Un envío repetido no puede dar dos.
- **RN-22**: un cobro en efectivo duplicado infla el efectivo esperado del arqueo.
- **RN-01, RN-04, CP-47**: un cobro digital duplicado puede pedir dos facturas (`CobroCCFacturacionPedida`).
- **RN-21, RF-77**: una sola auditoría `COBRO_DIGITAL_MANUAL`; el PIN del Cajero se sigue pidiendo.
- **ADR 0040, desvío 6**: aceptaba el riesgo; esta tarea lo reemplaza.

## Criterio *Acepta* (del plan)
1. Una prueba reproduce el pago doble.
2. Repetir el mismo envío, también a la vez, devuelve el primer resultado: un `PAGO`, un movimiento, una auditoría y un evento.
3. La misma clave con otro monto, cliente o medio se rechaza.
4. Dos cobros iguales con claves distintas valen los dos.

CP relacionados: CP-29 (cobro en efectivo) y CP-47 (cobro digital). No hay escenario `@PC-6` propio.

## Pantalla diferida
- `ModalCobroCuenta.svelte` manda una clave por cobro sin resolver. Va a `FRONTEND-PENDIENTE.md`.

## Reglas de CLAUDE.md que aplican
Idempotencia; dinero en `int64`; registros de solo agregado; migraciones solo hacia adelante; outbox en la misma transacción; funciona sin internet; nunca loguear documento ni PIN.

## Cómo está hoy
- `POST /api/clientes/{id}/pagos` → `contabilidad/servicio.CobrarCuentaCorriente`, una transacción con la única conexión de escritura. Sin clave: dos envíos son dos pagos. Solo la tarjeta tiene defensa (`UNIQUE` de cuenta, lote y cupón).
- Precedente: `compra.clave_solicitud` (ADR 0022).

## Huecos
- **¿La clave es obligatoria?** La pantalla actual no la manda y en modo backend no se toca `frontend/`. Si fuera obligatoria, hoy no se podría cobrar una cuenta. Se propone opcional ahora y obligatoria cuando la pantalla la mande (queda escrito en `FRONTEND-PENDIENTE.md`).
- **7.2 no tiene la columna**: propuesta de cambio al maestro (solo `PAGO.clave_solicitud`), sin editarlo.
