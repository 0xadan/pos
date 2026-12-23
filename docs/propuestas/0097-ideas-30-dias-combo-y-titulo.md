# Propuesta 0097: ideas de combos sobre 30 días, como combo y con título de la IA

Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro.

## Cambio a RF-85 (a)
Texto actual: «el sistema analiza las ventas de los últimos 90 días y lista pares o grupos de productos que se compran juntos»
Texto nuevo: «el sistema analiza las ventas de los últimos 30 días (configurable) y lista pares o grupos de productos que se compran juntos»

Texto actual: «La IA solo redacta el título y el texto y ordena las sugerencias; los números salen del cálculo, no del modelo. Cada sugerencia se acepta como oferta en borrador, que el Dueño revisa y activa.»
Texto nuevo: «La IA, si está prendida, solo redacta el título (recibe los nombres de los productos, sin precios ni costos, dentro del cupo diario); los números salen del cálculo, no del modelo. Cada sugerencia se acepta como combo o como venta cruzada en borrador, que el Dueño revisa y activa.»

## Nota
La lámina P-Ideas muestra el selector en «Últimos 90 días»: la API acepta elegir el período, y el valor por defecto se cambia en `config/combos.json` (`dias_analisis`).
