# Propuesta 0015 — Líneas de cada devolución en el modelo de datos (7.2 DEVOLUCION_ITEM)

- Estado: aprobada en contenido por el Dueño (2026-12-07, al aprobar el plan de T-PC1-22); pendiente de aplicar al documento maestro en commit aparte.
- Detectada en: T-PC1-22 (análisis, riesgo 1 de `01-analisis.md`; revisión de datos ronda 1; ADR 0023)
- Sección del documento maestro: 7.2 (Modelo de Datos, lista de registros de solo agregado y `erDiagram`). Relacionado: RF-64, RN-08, RN-22.

## Motivo
1. **Para el informe por producto y rubro hacen falta las líneas de cada devolución.** RF-64 pide ventas por día, medio, producto y rubro, y RN-08 reparte los ajustes entre los ítems. Una devolución parcial resta de cada producto el valor que se devolvió en su fecha. `DEVOLUCION` guarda solo `monto_centavos`, así que no alcanza para eso. `ITEM_VENTA.devuelto_milesimas` es acumulado y no dice en qué día se devolvió cada parte.
2. **El código ya tiene la tabla.** Migración `backend/migrations/0012_devolucion_items.sql`: `devolucion_item (id, devolucion_id FK, item_venta_id FK, cantidad_milesimas > 0, monto_centavos, created_at)`, `UNIQUE (devolucion_id, item_venta_id)`, de solo agregado (triggers `sin_reemplazo`, `sin_update`, `sin_delete`). Sin esta propuesta, el maestro no refleja una tabla de registro que el código ya usa, y la lista de registros de solo agregado quedaría incompleta.
3. Las devoluciones anteriores a 0012 no se rellenan (ADR 0023): el informe las muestra como «Devoluciones sin detalle».

## Texto actual
> Lista de registros (inicio de la sección 7.2):
> > **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `COMPROBANTE_FISCAL`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `HISTORIAL_PRECIO`, `OUTBOX`, `LOG_AUDITORIA`) son de solo agregado: …
>
> Diagrama (`erDiagram`):
> ```
> VENTA ||--o{ DEVOLUCION : tiene
> DEVOLUCION ||--o{ PAGO : reintegra
> ```

## Texto propuesto
> Lista de registros (inicio de la sección 7.2):
> > **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `DEVOLUCION_ITEM`, `COMPROBANTE_FISCAL`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `HISTORIAL_PRECIO`, `OUTBOX`, `LOG_AUDITORIA`) son de solo agregado: …
>
> Diagrama (`erDiagram`):
> ```
> VENTA ||--o{ DEVOLUCION : tiene
> DEVOLUCION ||--o{ DEVOLUCION_ITEM : detalla
> ITEM_VENTA ||--o{ DEVOLUCION_ITEM : se_devuelve_en
> DEVOLUCION ||--o{ PAGO : reintegra
> ```
>
> Entidad nueva:
> ```
> DEVOLUCION_ITEM {
>     int id PK
>     int devolucion_id FK
>     int item_venta_id FK
>     int cantidad_milesimas "> 0"
>     int monto_centavos "puede ser negativo (ajustes prorrateados)"
>     datetime created_at
> }
> ```
> Restricción: `UNIQUE (devolucion_id, item_venta_id)`. La suma de `monto_centavos` de las líneas de una devolución de venta es igual a `DEVOLUCION.monto_centavos`, salvo el monto sin detalle de devoluciones anteriores a esta entidad (ADR 0023).

## Impacto
- Requisitos / CP: RF-64 y CP-42 (el informe por producto y rubro se arma con estas líneas); RN-08 y RN-22 no cambian; RN-21 no cambia.
- Tareas del plan: T-PC1-22 (implementada, pendiente de cierre). Sin tareas nuevas.
- Código ya hecho: `backend/migrations/0012_devolucion_items.sql`, `backend/internal/pos/servicio/devolucion.go` (`InsertarDevolucionItems` en la misma transacción), `backend/internal/pos/adaptadores/sqlite/informe.go`, `backend/migrations/devolucion_item_test.go`.
- Documento maestro: **no se edita en esta tarea.** La aplicación va en un commit aparte: `POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta 0015"`.

## Alternativas
- Recalcular las devoluciones por producto desde `item_venta.devuelto_milesimas`. Descartada: no dice en qué día se devolvió cada parte, y el informe por día necesita esa fecha.
- Guardar solo el detalle en `LOG_AUDITORIA`. Descartada: la auditoría es para RN-21, no para totales; consultar el informe tendría que parsear texto.
- Agregar `created_at` también a `COMPRA` y `COMPRA_ITEM` en esta propuesta. No se incluye: es el tema de la propuesta 0013 y se trata por separado si el Dueño lo quiere.
