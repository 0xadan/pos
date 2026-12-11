# Propuesta 0029 — Tabla de imputaciones de la cuenta corriente (FIFO) y `C` sin venta

- Estado: **aprobada por el Dueño y aplicada al documento maestro (2026-12-11, v3.5)**
- Detectada en: T-PC3-04 (plan aprobado por el Dueño delegado, 2.ª consulta, 2026-12-11)
- Sección del documento maestro: 7.2 (`erDiagram`: entidad nueva, relaciones, registros de solo agregado y dos campos de `COMPROBANTE_FISCAL`). Sin cambios en 7.4.

## Motivo
RN-01 dice que los cobros digitales de cuenta corriente (`Alt+W`) «se imputan a los cargos más viejos (FIFO) y se factura la parte imputada a cargos que no se facturaron». El modelo 7.2 no tiene dónde guardar esa imputación: `MOVIMIENTO_CC` solo tiene `facturado` en el cargo, y no alcanza para saber qué parte de cada pago cubrió qué cargo. Sin esa tabla no se puede facturar el monto exacto (CP-47) ni evitar facturar dos veces un cargo que se pagó en partes.

La implementación de T-PC3-04 (migración 0020) ya crea la tabla y la regla de la `C` única por venta. Esta propuesta la lleva al maestro, para que el diagrama siga siendo la fuente de verdad (CLAUDE.md, «Documentos que mandan»).

Además, `COMPROBANTE_FISCAL` tiene dos casos nuevos: la `C` que cubre efectivo y fiado de una venta (`pago_id` NULL, `venta_id` cargado) y el comprobante de un pago de cuenta corriente (`pago_id` cargado, `venta_id` NULL). El comentario actual de `venta_id` no los cubre.

## Texto actual
> **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `DEVOLUCION_ITEM`, `CONCILIACION_LOTE`, `COMPROBANTE_FISCAL`, `COBRO_RECIBIDO`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `HISTORIAL_PRECIO`, `OUTBOX`, `LOG_AUDITORIA`, …) son de solo agregado: llevan `created_at`, cambian de estado pero **nunca se borran**.

> ```
>     MOVIMIENTO_CC ||--o| PAGO : cobrado_con
> ```

> ```
>     COMPROBANTE_FISCAL {
>         int id PK
>         int venta_id FK "una venta o un cobro recibido"
>         int cobro_recibido_id FK "una venta o un cobro recibido"
>         int pago_id FK "null si factura efectivo con C"
>         …
>     }
> ```

## Texto propuesto

**Registros de solo agregado:** agregar `IMPUTACION_CC` a la lista (después de `MOVIMIENTO_CC`).

**Relaciones:**
> ```
>     MOVIMIENTO_CC ||--o| PAGO : cobrado_con
>     MOVIMIENTO_CC ||--o{ IMPUTACION_CC : abona
>     MOVIMIENTO_CC ||--o{ IMPUTACION_CC : se_cubre_con
> ```

**Entidad nueva** (después de `MOVIMIENTO_CC`):
> ```
>     IMPUTACION_CC {
>         int id PK
>         int abono_movimiento_id FK "MOVIMIENTO_CC tipo PAGO o AJUSTE negativo"
>         int cargo_movimiento_id FK "MOVIMIENTO_CC tipo CARGO, SALDO_INICIAL o AJUSTE positivo"
>         int monto_centavos "mayor que 0"
>         boolean facturable "1 solo si el abono es un PAGO digital y el cargo es un CARGO sin facturar"
>         datetime created_at
>     }
> ```
> Restricciones: `UNIQUE(abono_movimiento_id, cargo_movimiento_id)`. La suma por cargo no supera su monto y la suma por abono no supera el saldo del abono. Solo agregado (sin UPDATE ni DELETE).

**`COMPROBANTE_FISCAL`:** reemplazar los comentarios de `venta_id` y `pago_id`:
> ```
>         int venta_id FK "null en comprobantes de cuenta corriente (usa pago_id)"
>         int pago_id FK "null si la C factura efectivo o fiado de una venta"
> ```

**Regla de unicidad (cambio de la migración, para que conste en el maestro):** una sola `C` por venta: `tipo_cbte = 11`, `pago_id` y `cobro_recibido_id` NULL, `venta_id` cargado, estado distinto de `Descartado`. Las NC (tipo 13) no cuentan.

**Mecánica del FIFO** (para la descripción de RN-01; no cambia el texto de RN-01):
> Deudas = movimientos de CC mayores que 0, en orden `fecha_hora, id`. Abonos = movimientos menores que 0. Antes de imputar un abono nuevo, se imputan los remanentes de abonos anteriores con `facturable = 0`. Un cargo pasa a `facturado = 1` cuando la suma de sus imputaciones facturables iguala su monto.

## Impacto
- Requisitos / CP: RN-01 (FIFO, ya descrito), RN-04, RN-23 (punto 3: defensa para T-PC3-11), CP-47 (factura por $5.000 con cargos de $3.000 y $5.000). Sin cambio en los CP ni en 8.1.
- Tareas del plan: T-PC3-04 (migración 0020, ya hecha en la rama). T-PC3-07 (NC sobre comprobantes de CC y de `C`). T-PC3-11 (vinculación de cobros recibidos, que la tabla deja preparada).
- Código ya hecho: `backend/migrations/0020_imputacion_cc.sql` y `contabilidad/adaptadores/sqlite/imputaciones.go`. No hay que cambiarlos si se aprueba la propuesta. Si el Dueño pide otro nombre o una restricción distinta, cambia la migración (que aún no está aplicada en producción).

## Alternativas
- **Guardar la imputación como columnas en `MOVIMIENTO_CC`** (un abono apuntando a un cargo): no sirve para pagos que cubren varios cargos (CP-47). Descartada.
- **Imputar solo cargos enteros**: contradice CP-47. Descartada.
- **No registrar imputaciones y facturar por el saldo**: no permite el monto exacto ni evita facturar dos veces. Descartada.
- **No llevar la propuesta al maestro** (dejar el diagrama por detrás del código): contradice la regla de CLAUDE.md de que el maestro manda. Descartada.
