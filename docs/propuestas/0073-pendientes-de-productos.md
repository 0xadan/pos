# Propuesta 0073 — Pendientes del rediseño de Productos

- Estado: decidida (2026-12-23, el Dueño delegó la decisión); ya programada, falta aplicar al maestro
- Detectada en: `docs/tareas/BACKEND-PENDIENTE.md` (lienzos 00f4 y 64be)
- Sección del documento maestro: RF-18, RF-19, RF-30, RF-36, RF-54, RF-93, RN-21, 7.2
- Detalle técnico: ADR 0086

## Motivo

El rediseño pide datos y acciones de Productos que el maestro no nombra.

## Texto

### RF-30

- Actual: «Consultor de precios (`V`) sin sumar al ticket.»
- Propuesto: «Consultor de precios (`V`) sin sumar al ticket. Muestra además el stock (si el producto lo controla), el grupo de precio y la oferta vigente; nunca el costo.»

### RF-18

- Actual: «Lista de reposición basada en ventas + sugerencias IA.»
- Propuesto: «Lista de reposición basada en ventas + sugerencias IA. Un producto que controla stock puede tener «Avisar con» (stock mínimo en unidades): con ese stock o menos entra en la lista aunque no se haya vendido, y se sugiere pedir lo mayor entre lo vendido y lo que falta para volver al mínimo.»

### RF-19

- Actual: «Control de stock opcional (global/categoría/producto). Hasta la PC-6 queda apagado.»
- Propuesto: «Control de stock opcional (global/categoría/producto). Hasta la PC-6 queda apagado. Al crear un producto, el Dueño puede cargar el stock inicial, una sola vez y solo si el producto no tuvo movimientos.»

### RF-54 (se agrega al final)

- Propuesto: «Cada rubro puede tener un color de la guía y se puede apagar su botón en la caja (por defecto prendido); apagado, sus productos siguen en «Más usados», en la búsqueda y por código. El Dueño puede borrar (baja lógica, con sus categorías vacías) un rubro sin productos activos, que ningún CUIT tenga habilitado y que ninguna cuenta de cobro activa use.»

### RF-93 (se agrega al final)

- Propuesto: «El Dueño puede juntar varios productos sueltos en un grupo nuevo eligiendo uno de sus precios (el grupo toma el costo más alto). El sistema sugiere grupos de productos con igual nombre y tamaño que cambian en el sabor, y avisa los grupos cuyo costo subió con una compra, con el precio que conserva el margen; nada se aplica solo. Al crear un producto desde la caja, el Dueño puede sumarlo a un grupo.»

### RF-36 (se agrega al final)

- Propuesto: «Productos muestra «Para revisar»: con nota de vencimiento, sin costo, con el precio sin cambiar hace más de `precio_desactualizado_dias` días (RF-45) y sin foto. La ficha muestra lo vendido en el mes y la última compra.»

### Tabla de RN-21 (fila nueva)

| Acción | PIN del Dueño | Auditoría |
| :--- | :--- | :--- |
| Borrar un rubro vacío (`RUBRO_BORRADO`; solo el Dueño) | No | Sí |

### 7.2

- `RUBRO`: actual `int id PK`, `string nombre`; propuesto, se agregan `string color "opcional; color de la guía"` y `boolean boton_en_caja "por defecto true"`.
- `PRODUCTO`: se agrega `int stock_minimo_milesimas "opcional; Avisar con"` debajo de `int stock_milesimas`.
- `MOVIMIENTO_STOCK`: sin cambios de campos. El stock inicial es un `AJUSTE` con motivo «Stock inicial».
