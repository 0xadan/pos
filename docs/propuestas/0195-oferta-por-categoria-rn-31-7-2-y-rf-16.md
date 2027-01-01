# Propuesta 0195 — Oferta por categoría: RN-31, 7.2 y RF-14

- Estado: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67; la lámina del cartel A4 de a 2, aprobada por el Dueño el 2027-01-01
- Detectada en: T-NUE-159 (análisis `docs/tareas/T-NUE-159/01-analisis.md`, huecos 1 a 16; decisiones en el plan).
- Sección del documento maestro: RN-31 (oferta por categoría), RF-14, 7.2 (entidad `OFERTA` y `OFERTA_PARTICIPANTE`),
  RN-18 (grupos en disputa) y RN-21 (auditoría).

## Resolución (2027-01-01)
Cada punto se comprobó contra el código. Donde el texto propuesto no coincidía, el maestro dice lo que hace el código.


- Aplicados los puntos 1 a 8. El 9 ya estaba en el maestro. El 10 es contrato de la API: está en `docs/sistema/`, no en el maestro.
- Corregido el 2: una categoría sin productos que cumplan no se **activa**, pero el borrador sí se guarda.
- Corregido el 4: se compara con el precio **normal** de hoy, no con el de la oferta.
- Corregido el 8: `costo_centavos` vale 0 sin costo real (no `NULL`), y existe el motivo `PRECIO_LIBRE` (descuento por monto).
- Las preguntas 1, 3, 4 y 5 quedan como funciona hoy.
- El Dueño aprobó la lámina del cartel A4 de a 2 por hoja, apaisado (`P-Cartel-categoria-A4-de-a-2`), el 2027-01-01.

## Motivo
El maestro ya tiene la oferta por categoría en RN-31, la entidad `OFERTA_PARTICIPANTE` en 7.2 y la acción
`OFERTA_PRODUCTO_ACEPTADO` en RN-21, pero deja sin decir varias cosas que la implementación tuvo que decidir. Algunas
son de regla de negocio (qué pasa con la comisión, con cero productos, con una línea cargada), y otras son de modelo
(columnas de la tabla). Sin aprobar estos puntos, el maestro no dice lo que hace el sistema.

## 1. RN-31: la comisión más alta y sus cambios (huecos 1 y 3)

### Texto actual
> «Participa solo el que, con el descuento, conserva el margen mínimo y además no queda por debajo del costo después de
> restar la comisión más alta cargada entre transferencia, QR y tarjeta en un pago.»
>
> «Si el costo o el precio cambian y un producto deja de cumplir, sale solo y el sistema avisa al Dueño.»

### Texto propuesto
> «La comisión más alta cargada es la mayor tarifa vigente entre las cuentas activas de transferencia, QR y tarjeta en
> un pago; sin ninguna cargada, vale 0. Si cambia esa comisión (una tarifa nueva, una que empieza a regir en una fecha
> o la baja o reactivación de una cuenta) o el margen o el porcentaje de la oferta, y un producto deja de cumplir, sale
> solo y el sistema avisa al Dueño, igual que cuando cambia el costo o el precio. Una tarifa con fecha futura se
> controla cuando empieza a regir, como máximo un minuto después.»

Opción tomada: a) (la letra dice «cargada»; se re-evalúa también al cambiar una comisión). La cuota de tarjeta en 2 o
más cuotas se muestra aparte y no entra en el piso. Cambiar solo el margen o el porcentaje, sin que cambie el costo,
también saca a los que dejan de cumplir (hueco 3, opción a).

## 2. RN-31: cero productos que cumplen (hueco 11)

### Texto propuesto
> «Una oferta por categoría no se activa si ningún producto de la categoría cumple el piso. Si después de activada
> quedan cero, sigue vigente sin aplicarse y el sistema avisa «Sacá el cartel» cuando hay un cartel impreso sin sacar.
> Una categoría sin productos no se puede guardar como oferta por categoría.»

Opción tomada: a) (no activar; si queda en 0, sigue vigente sin aplicar y avisa). Una oferta vigente sin productos
no se imprime ni se publica (`409`, ver punto 6).

## 3. RN-31: qué productos cuentan (hueco 6)

### Texto propuesto
> «Participan los productos activos con precio de venta y costo real cargado, también los pesables (el piso se mira
> sobre 1 kg). Quedan afuera los de precio libre o sin precio. La venta como pack no recibe el descuento; el producto
> suelto sí participa.»

Opción tomada: a). El maestro dice «los de precio libre» y «las líneas de pack»; agrega que el pesable entra (sobre 1 kg)
y que el producto suelto sigue en la oferta.

## 4. RN-31: una línea cargada a un precio menor que el de hoy (decisión 43)

### Texto propuesto
> «Una línea cargada a un precio menor que el precio de la oferta de hoy no toma el descuento de la categoría: el piso
> se comprobó con el precio de hoy. Lo ya descontado en el ticket se conserva aunque el producto salga de la oferta; una
> unidad nueva de un producto que salió paga el precio normal.»

Hoy el maestro dice que «las unidades ya cargadas … conservan su precio; las que se sumen después, no». Este punto
agrega el caso de la línea que queda con precio menor.

## 5. RN-31 y RN-18: el descuento se trunca por unidad (decisión 55)

### Texto propuesto
> «El descuento de la oferta por categoría se calcula por unidad, truncado hacia cero al centavo, y se multiplica por
> las unidades de la línea (por peso, sobre el importe). Así una línea nunca queda por debajo del piso que se miró por
> unidad. Sin redondeo a múltiplo de ningún valor.»

Esto corrige el borrador de la tarea, que truncaba sobre el importe de la línea (hasta 99 centavos de diferencia en
100 unidades con precios con centavos). El redondeo sigue viviendo solo en `shared/dinero`.

## 6. RN-31 y RF-14: motivos, orden y rango (decisiones 51 y 16)

### Texto propuesto
> «Un producto que no participa tiene un motivo: sin costo cargado, no llega al margen mínimo o no cubre la comisión
> más alta. Si fallan varias cosas, vale el primero de esa lista. Se muestra uno solo por producto.»
> «El descuento va de 0,01 % a 99,99 %.»

El orden es el de la lámina aprobada (Leche La Martona dice «No llega a tu margen» aunque tampoco cubre la comisión).
No cambia quién participa: hay que pasar las tres. Un producto que cambió de categoría o se dio de baja sale con
su propio motivo (`OTRA_CATEGORIA`, `DADO_DE_BAJA`), que no es un motivo del piso.

## 7. RN-18: la categoría en la competencia y en la venta cruzada (decisión 56, CP-147)

### Texto propuesto
> «Una oferta por categoría no une grupos de la competencia: se compara con cada grupo que ya arman las demás ofertas.
> Con una oferta por categoría activa, el ticket nunca sale más caro que sin ella. El porcentaje de la categoría no se
> aplica a un disparador de venta cruzada que ya descuenta sus unidades; si la cruzada no se aplica, el disparador
> conserva el porcentaje y lo pierde si después conviene la cruzada.»

Opción tomada: a) del hueco 8 (las compara la competencia). Se agrega la garantía de no encarecer el ticket, que la
revisión de dinero encontró que no se cumplía en 3 de 120.000 tickets de prueba.

## 8. 7.2: columnas de `OFERTA_PARTICIPANTE` y de `OFERTA` (hueco de modelo)

### Texto actual
> ```
> OFERTA_PARTICIPANTE {
>     int oferta_id FK
>     int producto_id FK
>     boolean participa
>     string motivo "por qué queda afuera (RN-31; etapa POST)"
> }
> ```

### Texto propuesto
> ```
> OFERTA_PARTICIPANTE {
>     int id PK
>     int oferta_id FK
>     int producto_id FK
>     boolean participa
>     string motivo "NULL si participa; SIN_COSTO | NO_LLEGA_AL_MARGEN | NO_CUBRE_COMISION | NO_ADMITIDO | OTRA_CATEGORIA | DADO_DE_BAJA"
>     boolean subio_costo
>     int precio_centavos
>     int costo_centavos "NULL si no tiene costo"
>     int comision_pb
>     int usuario_id FK "NULL salvo en lo aceptado con «Sumarlo»"
>     datetime creado_en
> }
> ```
> `OFERTA` suma `categoria_id` (FK a categoría; obligatorio solo en `CATEGORIA`) y `salidas_vistas_id` (última fila de
> participante que el Dueño vio).

La tabla es de solo agregado (como `OFERTA_APAGADA`): cada fila es un cambio y manda la última. La vista
`oferta_participante_vigente` da la última fila de cada producto. No se reemplaza ni se borra nada.

## 9. RN-21: aceptar un producto (ya en el maestro)

El maestro ya dice «Aceptar un producto en una oferta por categoría o por monto (`OFERTA_PRODUCTO_ACEPTADO`; solo el
Dueño) | No | Sí». La implementación audita en la misma transacción, con oferta, producto, precio, costo, margen y
comisión en el detalle. Repetir «Sumarlo» responde igual y no audita de nuevo. No hay cambio de texto: se deja
constancia.

## 10. Respuestas de la API que el maestro no dice (hueco de contrato)

- `409 sin_participantes` al guardar o activar una categoría sin productos que cumplan («Ningún producto de <categoría>
  llega a tu margen con ese descuento.»), o si la categoría no tiene productos («<Categoría> no tiene productos para
  esta oferta.»).
- `409 no_cumple` al aceptar un producto que ya no llega al margen («Ese producto ya no llega a tu margen.»).
- `409 oferta_no_publicable` o `oferta_no_imprimible` de una oferta por categoría sin productos.
- `400 datos_invalidos` con `campo` (`categoria_id` o `descuento_pb`).
- `400` al subir un modelo de cartel propio para una oferta por categoría («Esta oferta usa su propio cartel.»).

## Impacto
- Requisitos / CP: RF-14, RF-16, RF-30, RF-84, RF-95, RN-18, RN-21, RN-31; CP-134, CP-135, CP-146 y CP-147 (ya cubiertos
  por pruebas con sus importes exactos).
- Tareas del plan: T-NUE-159 (hecha en código, pendiente del cierre de la tarea). T-NUE-160 reutiliza el evaluador y la
  comisión más alta.
- Código ya hecho: `ofertas/dominio/participantes.go`, `pagos/dominio/comision_alta.go`, `shared/dinero/dinero.go`
  (`DescuentoTruncado`), `pos/dominio/ofertas_categoria.go`, migración `0149_oferta_categoria.sql`.
- Documentos que cambian al aprobarla: maestro (RN-31, RN-18, 7.2, API), `docs/sistema/` (ya lo dice), y
  `.claude/rules/dinero.md` (ver el punto «Pedido de regla» del cierre de la tarea).

## Preguntas abiertas para el Dueño
1. **Rótulos de «Cómo le fue»** (decisión 57). La app deja los rótulos que usan todas las ofertas («Vendidas en 7
   días», «Antes de la oferta»). Los de la lámina aprobada («Vendidas en 6 días de oferta», «Antes, en 6 martes y
   jueves») salen de que esa oferta rige martes y jueves, no del tipo. ¿Cuáles querés?
2. **Cartel A4 «de a 2 por hoja»** (decisión 58). Se programó apaisado, como los demás modelos, y tiene una lámina
   propia (`P-Cartel-categoria-A4-de-a-2`). ¿Lo aprobás así?
3. **Orden de los motivos** (decisión 51). Propuesto: sin costo, no llega al margen, no cubre la comisión. ¿Confirmás?
4. **Botón «Publicar en WhatsApp» del cartel** (hueco 15). La pieza dice «10 % menos en <categoría>, en productos
   participantes», sin precios ni costos. ¿Se deja así?
5. **Límite conocido de la búsqueda del ticket** (decisión 60). Con ofertas de grupo y categorías mezcladas, la caja
   puede no encontrar el reparto óptimo (19 de 120.000 tickets generados), aunque nunca cobra más que sin la
   categoría. Anotado en `docs/ideas.md`. ¿Lo aceptás para esta etapa?

## Alternativas
- Tener los productos en `oferta_item` en lugar de una tabla de participantes: descartado (no guarda motivo ni fecha).
- Sacar a los productos sin un cambio de fila (tabla que se actualiza en el lugar): descartado (pierde la historia).
- Recalcular al leer, sin guardar nada: descartado (el producto que sale vuelve solo, sin aceptación).
- Truncar sobre el importe de la línea: descartado (punto 5).
