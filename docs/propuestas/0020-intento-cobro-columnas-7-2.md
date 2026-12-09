# Propuesta 0020 — Columnas de `INTENTO_COBRO` que faltan en 7.2 (QR de Mercado Pago)

- Estado: propuesta (pendiente de aprobación del Dueño)
- Detectada en: T-PC2-03 (revisión ronda 1, H9, y F6)
- Sección del documento maestro: 7.2, entidad `INTENTO_COBRO` (y la nota de `PAGO.id_externo`)

## Motivo
La migración `0015_intento_cobro.sql` agrega columnas que el bloque de 7.2 no tiene. Lo que sigue documenta lo ya implementado (ADR 0030) y el maestro debería reflejarlo. Hasta que se apruebe, el maestro queda desactualizado respecto de la base.

## Texto actual
> `INTENTO_COBRO { int id PK … string respuesta_json }` (sin `imprimir`, `visto_en` ni `created_at`).
>
> `PAGO.id_externo UK` (sin formato para QR de Mercado Pago).

## Texto propuesto
> `INTENTO_COBRO` suma:
> - `int imprimir` (0/1): si el ticket se imprime al cobrar con QR. Se elige al generar el QR y se reenvía en «Generar otro QR».
> - `datetime visto_en` (nullable): se anota una sola vez, cuando el cajero toca «Entendido» en un aviso de un intento final. No cambia el estado.
> - `datetime created_at` (UTC): base del vencimiento de la orden (`expiration_time = PT{vence_en − created_at}S`), para que el cuerpo sea idéntico al reintentar.
>
> `medio` admite `QR | POINT | PAYWAY | TRANSFERENCIA` (ya en 7.2).
>
> `PAGO.id_externo` para QR de Mercado Pago: `mp:PAY…` (ID de pago de la orden), único (RN-12).

## Impacto
- Requisitos / CP: RN-03 (intento), RN-12 (ID externo único), RNF-13 (idempotencia del cuerpo), CP-36.
- Tareas del plan: T-PC2-03 (ya implementado en `0015`), T-PC2-04 (seguimiento centralizado).
- Código ya hecho: `migrations/0015_intento_cobro.sql` con `imprimir`, `visto_en`, `created_at` y triggers (sin DELETE, campos inmutables). ADR 0030.

## Alternativas
- Dejar 7.2 sin estas columnas y documentarlas solo en el ADR 0030: el maestro seguiría sin reflejar la base.
- Quitar `imprimir` y elegir la impresión desde la caja al cobrar: cambia el flujo aprobado (en T-PC2-03 la venta cobrada por QR ya sale sin «Con/Sin impresión» y se anotó como desvío).
