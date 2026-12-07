# Propuesta 0012 — Encolado de etiquetas por precio manual, columnas de `COLA_ETIQUETA` y margen

- Estado: aprobada por el Dueño (2026-12-07) y aplicada al documento maestro.
- Detectada en: T-PC1-20 (ADR 0021)
- Sección del documento maestro: RF-13, RF-40, 7.2 (`COLA_ETIQUETA`)

## Motivo
1. RF-13 solo manda encolar etiquetas en el aumento masivo. El Dueño aprobó (decisión 5 de T-PC1-20) que un cambio manual de precio también encole la etiqueta; si no, la góndola queda con el precio viejo.
2. 7.2 define `COLA_ETIQUETA` sin `created_at` ni `updated_at`. La tarea los agregó (orden de la cola y fecha de descarte, convención de las migraciones previas) y no hay forma de saberlo desde el maestro.
3. RF-40 dice "costo + margen". El Dueño decidió que el margen es un recargo sobre el costo (precio = costo + costo × margen).

## Texto actual
> RF-13: Aumento masivo (% o $) por categoría, rubro, marca o proveedor, enviando las etiquetas afectadas a la cola de impresión.

> `COLA_ETIQUETA { int id PK; int producto_id FK; string motivo; string estado "PENDIENTE | IMPRESA | DESCARTADA"; datetime impresa_en }`

> RF-40: … (costo + margen al crear un producto, o aumento masivo por %) …

## Texto propuesto
> RF-13: Aumento masivo (% o $) por categoría, rubro, marca o proveedor, enviando las etiquetas afectadas a la cola de impresión. Un cambio manual del precio de venta o del precio por kg de un producto también envía su etiqueta a la cola (motivo `PRECIO_MANUAL`). Como máximo hay una etiqueta pendiente por producto.

> `COLA_ETIQUETA { int id PK; int producto_id FK; string motivo "AUMENTO_MASIVO | PRECIO_MANUAL | MANUAL"; string estado "PENDIENTE | IMPRESA | DESCARTADA"; datetime impresa_en; datetime created_at; datetime updated_at }`

> RF-40: … (costo + margen al crear un producto, donde el margen es un recargo sobre el costo, o aumento masivo por %) …

## Impacto
- Requisitos / CP: RF-13, RF-40, RF-15 (etiquetas); CP-13 y el escenario de aumento de HU-06 no cambian.
- Tareas del plan: ninguna. T-PC1-20 ya lo implementa; sin esta propuesta, el código queda por encima del maestro.
- Código ya hecho: `guardar` encola `PRECIO_MANUAL`; `COLA_ETIQUETA` tiene `created_at` y `updated_at` (`backend/migrations/0010_etiquetas_ean.sql`); el precio calculado usa margen como recargo.

## Alternativas
- No cambiar el maestro y dejar todo en ADR 0021. Es válido, pero el maestro seguiría diciendo menos de lo que hace el sistema, y la próxima revisión lo marcaría otra vez.
- Encolar también en el alta de producto. Descartado: el alta no tiene precio anterior ni se imprime sin revisión.
