# Propuesta 0044 — Pagos pendientes a proveedores en 7.2

- Estado: aprobada y aplicada (2026-12-16, Dueño; maestro v3.13)
- Detectada en: T-PC6-03 (ADR 0069)
- Sección del documento maestro: 7.2 (modelo de datos: entidades y lista de registros de solo agregado); RF-43

## Motivo
RF-43 pide pagos pendientes a proveedores con aviso de vencimiento, pero 7.2 no tiene la entidad que los guarda. T-PC6-03 la implementa como `pago_pendiente_proveedor` (ADR 0069). Es un hueco del modelo, no un requisito nuevo. Sin la aclaración, el maestro queda por detrás del código y la lista de registros de solo agregado no cubre la tabla.

Hay además un detalle: la lista de registros dice que los `PEDIDO_PROVEEDOR` enviados son de solo agregado. El texto no nombra la tabla nueva, y hace falta para que el criterio de RNF-14 la alcance.

## Texto actual
> **Registros** (`VENTA`, …, `LECTURA_BOLETA`, `LECTURA_BOLETA_RESULTADO` y los `PEDIDO_PROVEEDOR` enviados con sus ítems) son de solo agregado: llevan `created_at`, cambian de estado pero **nunca se borran**. Un pedido en `BORRADOR` se puede editar o descartar.

Diagrama (`erDiagram`), relaciones de proveedor:
> `PROVEEDOR ||--o{ PEDIDO_PROVEEDOR : recibe`

## Texto propuesto
En la lista de registros, después de `LECTURA_BOLETA_RESULTADO`:
> …`LECTURA_BOLETA_RESULTADO`, `PAGO_PENDIENTE_PROVEEDOR` y los `PEDIDO_PROVEEDOR` enviados con sus ítems…

En el diagrama, debajo de `PROVEEDOR ||--o{ PEDIDO_PROVEEDOR : recibe`:
> `PROVEEDOR ||--o{ PAGO_PENDIENTE_PROVEEDOR : debe`

Nueva entidad, después de `PEDIDO_PROVEEDOR_ITEM`:
> `PAGO_PENDIENTE_PROVEEDOR { int id PK; int proveedor_id FK; int usuario_id FK; string concepto; int monto_centavos; date vence "día local"; string estado "PENDIENTE | PAGADO | ANULADO"; int cerrado_por_usuario_id FK; datetime cerrado_en; string clave_solicitud UK "clave idempotente del alta (ADR 0022)"; datetime created_at }`

Nota bajo la lista de registros, junto a la de `PEDIDO_PROVEEDOR`:
> Los estados de `PAGO_PENDIENTE_PROVEEDOR` son una columna simple: `PAGADO` y `ANULADO` son finales y revertir es crear otro pendiente. Marcarlo pagado no mueve caja (el efectivo se registra con `Y`, RN-22).

`COMPRA.pedido_id` ya figura en 7.2: no cambia.

## Impacto
- Requisitos / CP: RF-43 (sin cambio de texto, solo el modelo); RNF-14 (la tabla queda en la lista de solo agregado). Sin estados nuevos en 7.4.
- Tareas del plan: T-PC6-03 (ya implementada en backend; pantalla pendiente en `docs/tareas/FRONTEND-PENDIENTE.md`).
- Código ya hecho: migración `0051_agenda_proveedores.sql` (provisoria) y prueba `TestEsquema_TablasStrict` con la tabla. Sin cambios de código si se aprueba.

## Alternativas
- No aprobar: el maestro queda sin la tabla y la lista de solo agregado queda incompleta. No bloquea nada del código.
- Aprobar solo la entidad y no la lista de registros: la tabla quedaría sin la garantía de solo agregado escrita en el maestro.
