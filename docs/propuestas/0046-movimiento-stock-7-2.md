# Propuesta 0046 — `MOVIMIENTO_STOCK` en 7.2 y en los registros de solo agregado

- Estado: aprobada y aplicada (2026-12-16, Dueño; maestro v3.13)
- Detectada en: T-PC6-04 (stock opcional, plan aprobado por el Dueño delegado, ADR 0071)
- Sección del documento maestro: 7.2 (Modelo de datos, `erDiagram`), nota de registros de solo agregado (después del diagrama de 7.2) y RNF-14 (durabilidad, solo agregado)

## Motivo
RF-19 y RN-05 piden control de stock, y la sección 7.2 ya tiene las columnas `producto.controla_stock`, `producto.stock_milesimas` y `categoria.controla_stock`. Pero el maestro no tiene la tabla que registra cada movimiento: sin ella no hay trazabilidad del saldo, no hay forma de comprobar que el saldo es la suma de los movimientos y no hay idempotencia por origen (venta, devolución, compra o ajuste) al reintentar.

Sin esa tabla, el saldo solo se podría cambiar con un `UPDATE` directo y se perdería el rastro del ajuste manual, que el Dueño pidió con motivo. La tabla es de solo agregado porque el saldo se reconstruye sumando sus filas (RNF-14: nunca se borran registros). El diseño está en `docs/decisiones/0071-stock-opcional-movimientos.md`.

## Texto actual
> En la nota de registros de solo agregado (después de 7.2): «Registros (`VENTA`, `ITEM_VENTA`, `PAGO`, … `LECTURA_BOLETA_RESULTADO` y los `PEDIDO_PROVEEDOR` enviados con sus ítems) son de solo agregado: llevan `created_at`, cambian de estado pero **nunca se borran**.»

> En 7.2, `PRODUCTO` tiene `boolean controla_stock` e `int stock_milesimas`; `CATEGORIA` tiene `boolean controla_stock`; no existe entidad de movimientos de stock.

## Texto propuesto
> En 7.2, agregar la entidad:
> ```
> MOVIMIENTO_STOCK {
>     int id PK
>     int producto_id FK
>     string tipo "VENTA | DEVOLUCION | COMPRA | AJUSTE"
>     int item_venta_id FK "VENTA y DEVOLUCION"
>     int devolucion_id FK "DEVOLUCION"
>     int compra_id FK "COMPRA"
>     int delta_milesimas "distinto de 0"
>     int stock_anterior_milesimas
>     int stock_nuevo_milesimas "= anterior + delta"
>     int usuario_id FK
>     int dispositivo_id FK "nullable"
>     string motivo "solo AJUSTE, 1 a 200 letras"
>     string clave_solicitud "solo AJUSTE, única"
>     datetime created_at
> }
> PRODUCTO ||--o{ MOVIMIENTO_STOCK : mueve_stock
> ```
> En la nota de registros, agregar `MOVIMIENTO_STOCK` a la lista de registros de solo agregado (junto a `ITEM_VENTA`, `DEVOLUCION`, `COMPRA`), con la aclaración: «El saldo `producto.stock_milesimas` solo lo cambia un movimiento: es la suma de los `delta_milesimas`.»

## Impacto
- Requisitos / CP: RF-19, RN-05, RNF-14, HU-14 (sin CP propio de stock; las pruebas citan RF-19 y RN-05).
- Tareas del plan: T-PC6-04 (ya implementada en backend; la pantalla queda diferida en `docs/tareas/FRONTEND-PENDIENTE.md`).
- Código ya hecho: migración `0054_stock_opcional` (`backend/migrations/0054_stock_opcional.sql`), con triggers de saldo y de solo agregado; pruebas en `backend/migrations/stock_opcional_test.go`.
- Si se rechaza: la migración queda igual (es de solo hacia adelante); el maestro sigue sin la tabla y ADR 0071 pasa a «reemplazada» o se ajusta.

## Alternativas
- Guardar solo el saldo, sin registro de movimientos: descartada, sin trazabilidad del ajuste ni del saldo.
- Calcular el saldo como Σ al leer, sin columna: descartada, lenta para la búsqueda de caja.
- Registrar los movimientos en `LOG_AUDITORIA`: descartada, mezcla el registro de stock con la auditoría de RN-21 y el ajuste no pide PIN.
