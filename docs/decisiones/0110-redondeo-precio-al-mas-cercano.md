# 0110 — Los precios calculados se redondean al múltiplo más cercano

- Estado: aceptada (2026-12-24; decisión del Dueño)
- Tarea: T-NUE-100
- Origen: propuesta 0115
- Requisitos: RF-40, RF-13, CP-43, RN-25
- Cambia: ADR 0004 (punto 5, «hacia arriba»), ADR 0086 (precio con el mismo margen), ADR 0089 (precio de «Armar oferta con estos») y ADR 0091 (redondeo elegido)

## Contexto
Redondear siempre hacia arriba subía de más: $110 quedaba en $150 con múltiplo $50. El Dueño pidió el más cercano.

## Decisión
- `dinero.RedondearPrecio` va al múltiplo más cercano; la mitad exacta sube. Un precio mayor que cero nunca queda en 0: como mínimo un múltiplo. Un múltiplo no cambia; con múltiplo 0 no redondea.
- **Una suba nunca queda igual ni más baja** (`dinero.RedondearPrecioDeSuba`): en un aumento masivo positivo (% o $ con redondeo elegido) y en el precio con el mismo margen tras subir el costo, si el más cercano no supera al precio anterior va el primer múltiplo mayor. Ejemplo con $50: $1.000 + 2 % = $1.020 queda en $1.050, no en $1.000. Si no, el aumento pedido no haría nada o bajaría el precio.
- **Una baja nunca sube** (se mantiene, ADR 0091). No se suma la regla simétrica: una baja chica puede dejar el precio igual.
- **Ofertas:** si el múltiplo más cercano deja un descuento mayor que el seguro, va el múltiplo siguiente (RN-25).
- El alta rápida de la caja calcula en la pantalla y redondea al peso más cercano.
- `PrecioConElMismoMargen` lleva la proporción al centavo (mitad lejos de cero), ya no hacia arriba.
- No cambian: el redondeo al centavo, los cobros, el costo ni `dinero.CostoEstimado` (ADR 0055). Los precios guardados no se recalculan.

## Consecuencias
- `redondeo_centavos` de `precio-sugerido` puede ser negativo.
- El precio de costo + margen puede quedar apenas por debajo del margen pedido, y con un margen menor que medio múltiplo sobre el costo, por debajo del costo. No se agrega un piso: la pantalla muestra «Perdés».
