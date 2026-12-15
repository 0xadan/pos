# 0055 — Comisión real de cobro: columnas fuera del modelo 7.2

- Estado: aceptada (2026-12-15; decisión conservadora del carril, sin ampliar el maestro). Backend en T-PC5-06; pantalla pendiente (`docs/tareas/FRONTEND-PENDIENTE.md`).
- Tarea: T-PC5-06
- Requisitos: RF-22, RN-26, RN-21; CP-66, CP-67.

## Contexto
El maestro 7.2 trae `COMISION_COBRO` y `PAGO.comision_real_centavos`, pero no una columna equivalente en `COBRO_RECIBIDO`. Los cobros recibidos sin venta (RN-23) también pagan comisión y Mercado Pago la informa en `fee_details` del mismo `GET /v1/payments/search` que ya hace el poller.

## Decisión
1. `cobro_recibido.comision_real_centavos` (NULL = no llegó) se agrega en la migración 0041, escrita solo en el INSERT; el trigger de inmutabilidad la incluye. Es la única columna fuera de 7.2.
2. La comisión real sale solo de `fee_details` de `payments/search` (suma en centavos exactos de los cargos al vendedor, con `ParsearPuntoExacto`). QR y Point (Orders) no la traen: quedan estimadas. Sin consultas nuevas a MP (RN-26).
3. Sin dato real, la comisión se estima al leer con la tarifa vigente en la fecha del pago (nunca se congela ni se reescribe el pago). Cambiar una comisión crea una fila nueva con vigencia; las filas de `comision_cobro` son de solo agregado.
4. Tarjeta: fila por cuotas exactas; sin fila para esas cuotas rige la de 1 pago. La primera fila de una cuenta y medio puede ser retroactiva; las siguientes rigen desde hoy o más adelante.
5. El alta pide PIN del Dueño y audita `CONFIGURACION_CAMBIADA` en la misma transacción.

## Consecuencias
Sin ADR el cobro recibido no podría descontar su comisión real. Si el Dueño prefiere no tocar `cobro_recibido`, se descarta la columna y esos cobros quedan siempre estimados.
