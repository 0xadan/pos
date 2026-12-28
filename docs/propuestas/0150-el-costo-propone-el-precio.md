# Propuesta 0150 — En un producto ya guardado, el costo propone el precio en vez de cambiarlo

- Estado: aprobada por el Dueño (2026-12-26): **opción A**; aplicada al maestro (v3.38) y programada (auditoría, Tanda 2)
- Detectada en: auditoría del 2026-12-26, U-125 y U-126 (decisión D2 del Dueño: «que lo proponga»)
- Sección del documento maestro: RF-40
- Lámina del lienzo «POS desde cero» que cambia: P-Productos (ficha del producto, bloque del precio)
- Toca precios ($): se programa con prueba y revisor de dinero

## Motivo

Hoy, en la ficha de un producto que ya existe, escribir el costo cambia el precio de venta solo. En la auditoría, Chocolinas bajó de $180 a $150 sin que nadie lo pidiera y así quedó guardada. El Dueño quería anotar un costo, no cambiar el precio.

Además el campo «Margen» no dice lo mismo que el renglón de abajo: el campo muestra «30» y abajo dice «Ganás $20 (15,4 %)».

No es un descuido: es lo que dibuja la lámina aprobada («se calcula solo»). Por eso va como propuesta y no se programa hasta que el Dueño elija.

## Qué no cambia, en las tres opciones

- **Producto nuevo:** sigue como hoy. Cargás costo y margen y el precio se calcula solo (RF-40).
- **Cargar compra, aumento masivo y grupos de precio:** no se tocan.
- **El redondeo:** el de siempre (al múltiplo más cercano, nunca bajo el costo).
- **Tipear el costo ya no traba el guardado** (U-124). Ese arreglo no depende de esta propuesta y se hace igual.

## Antes (hoy)

Producto guardado a $180, sin costo. El Dueño escribe costo 100.

```
┌ Precio de venta ─────── Calculado: costo + margen ┐
│ $ 150                                             │   ← cambió solo (era $180)
└───────────────────────────────────────────────────┘
 Costo [100 $]   Impuestos [Incluidos ▾]   Margen [30 %]
 Costo $100 · Ganás $50 (50 %)                          ← el campo dice 30 y acá 50
```

## Opción A — El costo propone y el Dueño acepta (recomendada)

Escribir el costo o cambiar los impuestos no toca el precio. Abajo aparece el precio sugerido con un botón. El campo «Margen» muestra siempre lo que se gana de verdad con el precio que está arriba.

```
┌ Precio de venta ──────────────────────────────────┐
│ $ 180                                             │   ← no cambia
└───────────────────────────────────────────────────┘
 Costo [100 $]   Impuestos [Incluidos ▾]   Margen [80 %]
 Costo $100 · Ganás $80 (80 %)
 Con 30 % de margen (Almacén) daría $150.   [ Usar $150 ]
```

- **Qué margen usa la sugerencia:** el que el producto tenía antes de cambiar el costo. Si no tenía costo, el de su categoría. Si tampoco hay, no sugiere nada.
  - Ejemplo con costo anterior: costaba $100 y se vendía a $150 (50 %). El costo pasa a $120. Dice «Para seguir ganando 50 % daría $180. [Usar $180]».
- **«Usar $…»** escribe el precio arriba. Recién se guarda con «Guardar», como siempre.
- **Escribir en «Margen»** sigue calculando el precio solo: ahí el Dueño lo está pidiendo.
- Si el precio sugerido es el mismo que ya tiene, no aparece nada.

## Opción B — Todo propone, nada escribe el precio

Igual que la A, pero escribir en «Margen» tampoco cambia el precio: también lo propone con «Usar $…». El precio de un producto guardado solo cambia si lo escribís o si tocás «Usar».

- A favor: una sola regla, imposible cambiar un precio sin querer.
- En contra: un paso más cada vez que querés calcular el precio desde el margen.

## Opción C — Se sigue calculando solo, pero avisa y se puede deshacer

El precio cambia solo como hoy, y abajo queda un aviso mientras la ficha no se guarde:

```
 El precio pasó de $180 a $150.   [ Volver a $180 ]
```

- A favor: es el cambio más chico y no toca la costumbre de «se calcula solo».
- En contra: el precio igual cambia sin que lo pidas; si no ves el aviso, se guarda cambiado. Es lo que pasó en la auditoría.

## Texto actual (RF-40, la parte que importa)

> Redondeo configurable del **precio de venta calculado** (costo + margen al crear un producto, donde el margen es un recargo sobre el costo, o aumento masivo por %) al múltiplo `redondeo_precio_multiplo_centavos` **más cercano** …

## Texto propuesto (opción A; se agrega una oración al final de RF-40)

> … En un producto ya guardado, cambiar el costo o sus impuestos no cambia el precio: la ficha muestra el precio que saldría con el margen que el producto tenía (o con el de su categoría si no tenía costo) y el Dueño lo acepta o no. Escribir el margen sí calcula el precio.

Con la opción B, la última oración sería: «Escribir el margen tampoco lo cambia: también lo propone.» Con la opción C no cambia el texto de RF-40.

## Impacto

- **Requisitos / CP:** RF-40. No cambia ningún CP existente; se agrega una prueba que cite RF-40 con los casos de arriba.
- **Lámina:** P-Productos, solo el bloque del precio (un renglón nuevo con el botón). P-Producto-nuevo no cambia.
- **Código:** `frontend/src/components/productos/BloquePrecioProducto.svelte` y su lógica en `frontend/src/lib/precioProducto.ts`. El backend no cambia: el precio sugerido ya lo calcula `precio-sugerido`.
- **Pruebas que cambian:** las de Vitest del bloque de precio y las specs de la ficha del producto que hoy esperan que el precio cambie solo en un producto guardado.
- **Esfuerzo:** A y B, mediano. C, chico.

## Alternativas descartadas

- Dejarlo como está: es el hallazgo de más gravedad de la auditoría de uso (U-125) y ya cambió un precio sin que nadie lo pidiera.
- Preguntar con una ventana («¿Cambiar el precio a $150?») cada vez que cambia el costo: interrumpe al cargar varios costos seguidos.
