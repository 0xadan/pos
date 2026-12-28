---
name: dinero-centavos
description: Reglas y patrones de dinero del POS — Centavos int64, Milesimas y PuntosBasicos, redondeo al centavo mitad lejos de cero solo en shared/dinero, precios de venta calculados redondeados al múltiplo más cercano (los cobros no se redondean), pesables por gramos y por importe (RN-06), prorrateo de ajustes con partes truncadas (RN-08), formato $1.250,50 y conversión a string decimal para APIs. Usala siempre que el código calcule, guarde, muestre o envíe importes, cantidades o porcentajes.
---

# Dinero, cantidades y porcentajes

Fuentes: `CLAUDE.md` ("Reglas que no se rompen"), `.claude/rules/dinero.md`, RNF-12, RN-06, RN-08, RF-40 (propuesta 0115, ADR 0110), T-PC1-02.

## Unidades

| Tipo | Unidad | Ejemplo |
| :--- | :--- | :--- |
| `Centavos` (`int64`) | 1 = $0,01 | $12.000 → `1_200_000` |
| `Milesimas` (`int64`) | 1 unidad = 1000; en pesables 1 g = 1 | 3 unidades → `3000`; 250 g → `250` |
| `PuntosBasicos` (`int64`) | 1% = 100 | 10% → `1000` |

- Base de datos: `INTEGER NOT NULL`, columnas `*_centavos`, `*_milesimas`, `*_pb`.
- API JSON: enteros con el mismo sufijo. Nunca un número con decimales.
- **Nada de `float32`/`float64`** en Go ni de `parseFloat`/`toFixed`/divisiones flotantes en TS para estos valores.

## Redondeo: una sola función, en `backend/internal/shared/dinero`

Al centavo, **mitad lejos de cero**: 2,5 → 3; −2,5 → −3; 2,4 → 2.

```go
// MultiplicarDividir devuelve a×b/d redondeado mitad lejos de cero, con el producto a 128 bits.
// d no positivo da ErrDivisorInvalido; si no entra en int64, ErrDesborde. Nunca hace panic.
func MultiplicarDividir(a, b, d int64) (int64, error)

// Funciones con tipo, las que se usan desde los módulos:
func ImporteLinea(precio Centavos, cantidad Milesimas) (Centavos, error)
func GramosPorImporte(importe, precioKg Centavos) (Milesimas, error)
func AplicarPorcentaje(base Centavos, pb PuntosBasicos) (Centavos, error)
```

Desborde: `precio × cantidad` cabe holgado en `int64` para este negocio, pero las funciones públicas verifican con `math/bits.Mul64` o con límites explícitos y devuelven error, nunca un valor envuelto.

## Pesables (RN-06)

- **Por gramos:** `subtotal = ImporteLinea(precioKg, gramos)`.
  $12.000/kg × 250 g = `1_200_000 × 250 / 1000` = `300_000` → **$3.000**.
- **Por importe:** el subtotal **es** el importe pedido, sin recalcular. Gramos informativos: `GramosPorImporte(importe, precioKg)`.
  $1.000 a $12.000/kg → línea de **$1.000** con **83 g** (`100_000 × 1000 / 1_200_000 = 83,33`).
- Etiqueta de balanza con importe (PC-4): importe tal cual, gramos derivados igual.

## Redondeo de precios (RF-40, propuesta 0115, ADR 0110)

- Se aplica **solo al precio de venta que calcula el sistema** (costo + margen al crear un producto; aumento masivo por %; también el precio por kg de un pesable cuando se calcula), al múltiplo **más cercano** de `redondeo_precio_multiplo_centavos` (centavos: 5000 = $50; 0 = sin redondeo). La mitad exacta sube y el mínimo es un múltiplo: un precio mayor que cero nunca queda en 0.
- `RedondearPrecio(precio, multiplo)` en `shared/dinero/precio.go`. Un precio que ya es múltiplo no cambia.
- Suba: `RedondearPrecioDeSuba(precio, anterior, multiplo)`. Nunca queda igual ni más bajo que el anterior: va el múltiplo siguiente. Al bajar precios, el redondeo nunca deja uno más alto que el anterior (`CalcularAumento`).
- Piso: `RespetarCosto(redondeado, sinRedondear, costo, multiplo)`. Si el redondeo dejó el precio por debajo del costo cargado, va el primer múltiplo igual o mayor al costo. Sin costo no hay piso; si ya era menor que el costo antes de redondear, queda como está.
- El costo nunca se redondea al múltiplo.
- $1.130 con múltiplo $50 → $1.150; $1.180 → $1.200; $1.150 → $1.150 (CP-43); $1.110 → $1.100; $1.125 → $1.150 (la mitad sube); $20 → $50 (mínimo un múltiplo).
- Un aumento en `$` no se redondea, salvo que se elija un múltiplo para ese aumento (`PedidoAumento.Multiplo`, propuesta 0091). Un precio escrito a mano se guarda tal cual.
- **Los cobros no se redondean**: no hay línea `REDONDEO` ni diferencia de efectivo, en ningún medio de pago (tampoco en pago mixto).

## Prorrateo de ajustes (RN-08)

Para informes por producto/rubro, un ajuste total `A` se reparte entre ítems con importes `w_i` (total `W`):
1. `parte_i = truncar(A × w_i / W)`: se trunca **hacia cero**, así cada parte tiene el signo de `A` y `|parte_i| <= |A|`. Las excepciones al redondeo mitad lejos de cero son a propósito y no se "corrigen": este prorrateo (ADR 0004); `CostoEstimado` y `MargenRequerido`, hacia arriba (RN-17, RN-25, ADR 0055); y `ProporcionPB` y el descuento máximo seguro, truncados.
2. `resto = A − Σ parte_i`, se suma al ítem de **mayor importe** (empate: el primero).
3. Invariante probado: `Σ parte_i == A` siempre (incluido `A` negativo, `W` con un solo ítem, ítems de importe 0).

## Recargos, descuentos y otras líneas

Recargo `E`, descuento `D`, seña, envase y recargo por cuotas son **líneas** de `ITEM_VENTA` (`AJUSTE`, `SENA`, `ENVASE`), con `item_ajustado_id` si son por ítem. Porcentaje → importe con `AplicarPorcentaje(base, pb)`. En pago mixto (ADR 0035), cada tramo de tarjeta calcula su recargo y el `AJUSTE` de la venta es la suma exacta de esos recargos, en centavos.

## Formato

- Pantalla e impresión: `$1.250,50` (miles con `.`, decimales con `,`). Dos funciones en Go, `FormatearPantalla` (sin `,00`) y `FormatearImpreso` (siempre con centavos), y su espejo en TS, con los **mismos vectores de prueba** (`testdata/dinero/formato.json`).
- Negativos: `FormatearPantalla` y `FormatearImpreso` usan el guion, "-$30" (ADR 0004; PC858 no tiene U+2212). En las pantallas que dibujan el signo tipográfico "−" se usa `formatearConMenos` o `formatearRestado` (`frontend/src/lib/dinero.ts`), nunca en lo impreso.
- `,00`: se oculta en pantalla (`$3.000`) y se muestra siempre en impresos (`$3.000,00`) (ADR 0004).

## Hacia APIs externas

Mercado Pago pide montos como string decimal (`"1250.50"`). Convertir **desde centavos con aritmética entera** (`c/100`, `c%100` con dos dígitos), nunca con `float`. Lo mismo para ARCA (`ImpTotal` con dos decimales).

## Frontend

El backend es la fuente de verdad. Si el frontend calcula una vista previa (recuadro gramos ↔ importe), usa la misma aritmética entera y los vectores compartidos `testdata/dinero/*.json`, leídos por Go y por Vitest.

## Pruebas mínimas (T-PC1-02)

| Caso | Esperado |
| :--- | :--- |
| $12.000/kg × 250 g | $3.000 |
| $1.000 a $12.000/kg | línea $1.000, 83 g |
| −2,5 centavos | −3 |
| Prorrateo de −$100 entre $333, $333, $334 | suma exacta −$100 |
| Precio calculado $1.130, múltiplo $50 | $1.150; $1.150 no cambia; $1.110 → $1.100 |
| Múltiplo 0 | sin redondeo; el cobro nunca se redondea |
