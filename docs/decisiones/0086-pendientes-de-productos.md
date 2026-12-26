# ADR 0086 — Pendientes del rediseño de Productos: grupos, rubros, stock, consultor y alta rápida

- Estado: aceptada (2026-12-23, el Dueño delegó las decisiones)
- Tarea: T-PC6-22 (backend de `docs/tareas/BACKEND-PENDIENTE.md`)
- Migración: `0069_rubro_caja_stock_minimo.sql`
- Cambios al maestro: propuesta 0073
- Cambiada el 2026-12-26 (propuesta 0143): el vencimiento es una fecha; `por_vencer` cuenta lo vencido y lo que vence en 7 días

## Decisiones

1. **Juntar en un grupo** usa `cambiarPreciosGrupoTx` (RF-93, ADR 0081), en una sola transacción. El precio tiene que ser el de alguno de los elegidos; el costo es el más alto. 409 si alguno ya está en un grupo, está dado de baja o no es Normal. De 2 a 200 productos.
2. **Grupos sugeridos:** heurística sin IA. Misma categoría, marca, tamaño (del nombre o del contenido neto) y mismo nombre salvo la última palabra (el sabor), con al menos dos palabras antes del sabor y precios que no difieren más de 25 %. Hasta 20.
3. **Costo nuevo:** se deduce del historial, sin tabla nueva: solo los cambios de costo por compra o boleta posteriores al último cambio de precio y con costo anterior mayor que 0; no se avisa si el costo actual del grupo no es el de esa compra. Precio sugerido = precio × costo nuevo / costo anterior, hacia arriba al múltiplo (RF-40).
4. **«Para revisar»:** `por_vencer` cuenta los productos **con nota de vencimiento** (la nota es texto libre: no hay fecha que comparar). `precio_viejo` usa `precio_desactualizado_dias` (RF-45), no un plazo nuevo. Los mismos filtros van como `?revisar=` en la lista.
5. **Rubros:** color de la guía Almacén (lista cerrada en el dominio; la base solo controla `#RRGGBB`) y `boton_en_caja`, prendido por defecto. Apagado, el rubro no tiene pestaña en el panel; sus productos siguen en «Más usados», en la búsqueda y por código. Borrar es baja lógica del rubro y de sus categorías vacías, solo sin productos activos (incluye genéricos), filas en `CUIT_RUBRO` ni cuentas de cobro activas que lo usen (`rubro_en_cuenta`), auditado (`RUBRO_BORRADO`).
6. **Stock inicial:** un movimiento `AJUSTE` con motivo «Stock inicial» y clave `stock-inicial:<producto>`, así la base impide cargarlo dos veces sin un tipo de movimiento nuevo. Solo sin movimientos previos.
7. **«Avisar con»:** `producto.stock_minimo_milesimas`, se carga en unidades. Reposición (y con ella Hoy) suma los productos en el mínimo o abajo aunque no se hayan vendido, y ese número pasa a ser su límite de aviso. En el mínimo o abajo se sugiere lo mayor entre lo vendido y lo que falta para volver al mínimo. Con el control de stock apagado no cambia nada.
8. **Alta rápida:** `iva_pb` usa el modelo de RF-92 (`costo_centavos` es el precio del proveedor y se guarda el final con su desglose). `grupo_precio_id` sigue las reglas de RF-93; sin costo escrito toma el del grupo sin preguntar. Las dos cosas son solo del Dueño.
9. **Consultor:** el stock lo ve también el Cajero porque ya lo ve con `Alt+S` y en el consultor actual. Nunca costo.

## Límites

- `por_vencer` no distingue «esta semana»: haría falta una fecha de vencimiento.
- Un rubro que un CUIT dado de baja todavía tiene en `CUIT_RUBRO` no se puede borrar.
- El «Vendiste N este mes» es del mes calendario de Argentina, neto de devoluciones.
- La sugerencia de grupos no une tamaños escritos en unidades distintas (1,5 L y 1500 ml) ni sabores de varias palabras.
