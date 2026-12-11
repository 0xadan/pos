---
name: dinero-centavos
description: Reglas y patrones de dinero del POS — Centavos int64, Milesimas y PuntosBasicos, redondeo al centavo mitad lejos de cero solo en shared/dinero, precios de venta calculados redondeados hacia arriba (los cobros no se redondean), pesables por gramos y por importe (RN-06), prorrateo de ajustes con partes truncadas (RN-08), formato $1.250,50 y conversión a string decimal para APIs. Usala siempre que el código calcule, guarde, muestre o envíe importes, cantidades o porcentajes.
---

# Dinero, cantidades y porcentajes

Fuentes: `CLAUDE.md` ("Reglas que no se rompen"), RNF-12, RN-06, RN-08, RF-40 (propuesta 0002), T-PC1-02.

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
// dividirRedondeando devuelve num/den redondeado mitad lejos de cero. den > 0.
func dividirRedondeando(num, den int64) int64 {
	if den <= 0 {
		panic("dinero: divisor no positivo")
	}
	q, r := num/den, num%den // Go trunca hacia cero
	if r < 0 {
		r = -r
	}
	if 2*r >= den { // r < den, no desborda
		if num < 0 {
			q--
		} else {
			q++
		}
	}
	return q
}
```

Desborde: `precio × cantidad` cabe holgado en `int64` para este negocio, pero las funciones públicas verifican con `math/bits.Mul64` o con límites explícitos y devuelven error, nunca un valor envuelto.

## Pesables (RN-06)

- **Por gramos:** `subtotal = dividirRedondeando(precioKg × gramos, 1000)`.
  $12.000/kg × 250 g = `1_200_000 × 250 / 1000` = `300_000` → **$3.000**.
- **Por importe:** el subtotal **es** el importe pedido, sin recalcular. Gramos informativos: `dividirRedondeando(importe × 1000, precioKg)`.
  $1.000 a $12.000/kg → línea de **$1.000** con **83 g** (`100_000 × 1000 / 1_200_000 = 83,33`).
- Etiqueta de balanza con importe (PC-4): importe tal cual, gramos derivados igual.

## Redondeo de precios (RF-40, propuesta 0002)

- Se aplica **solo al precio de venta que calcula el sistema** (costo + margen al crear un producto; aumento masivo por %; también el precio por kg de un pesable cuando se calcula), **hacia arriba** al múltiplo `redondeo_precio_multiplo_centavos` (centavos: 5000 = $50; 0 = sin redondeo).
- `RedondearPrecio(precio, multiplo)` en `shared/dinero/precio.go`. Un precio que ya es múltiplo no cambia.
- $1.130 con múltiplo $50 → $1.150; $1.180 → $1.200; $1.150 → $1.150 (CP-43).
- Un aumento en `$` no se redondea. Un precio escrito a mano se guarda tal cual.
- **Los cobros no se redondean**: no hay línea `REDONDEO` ni diferencia de efectivo, en ningún medio de pago (tampoco en pago mixto).

## Prorrateo de ajustes (RN-08)

Para informes por producto/rubro, un ajuste total `A` se reparte entre ítems con importes `w_i` (total `W`):
1. `parte_i = truncar(A × w_i / W)`: se trunca **hacia cero**, así cada parte tiene el signo de `A` y `|parte_i| <= |A|`. Es la única excepción al redondeo mitad lejos de cero (ADR 0004, aprobada por el Dueño).
2. `resto = A − Σ parte_i`, se suma al ítem de **mayor importe** (empate: el primero).
3. Invariante probado: `Σ parte_i == A` siempre (incluido `A` negativo, `W` con un solo ítem, ítems de importe 0).

## Recargos, descuentos y otras líneas

Recargo `E`, descuento `D`, seña, envase y recargo por cuotas son **líneas** de `ITEM_VENTA` (`AJUSTE`, `SENA`, `ENVASE`), con `item_ajustado_id` si son por ítem. Porcentaje → importe con `dividirRedondeando(base × pb, 10_000)`. En pago mixto (ADR 0035), cada tramo de tarjeta calcula su recargo y el `AJUSTE` de la venta es la suma exacta de esos recargos, en centavos.

## Formato

- Pantalla e impresión: `$1.250,50` (miles con `.`, decimales con `,`). Una sola función `Formatear(c Centavos) string` en Go y su espejo en TS, con los **mismos vectores de prueba** (`testdata/dinero/formato.json`).
- Negativos: el documento muestra "−$30". Elegí el signo (U+2212 "−" o "-") en T-PC1-02 y dejalo en un ADR; el ancho en la impresora importa (PC858 no tiene U+2212: en el ticket usar "-").
- ¿Mostrar `,00`? El documento usa "$3.000" y "$1.250,50". Decidir en T-PC1-02 (propuesta: ocultar `,00` en pantalla y mostrarlo siempre en impresos) y registrar.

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
| Precio calculado $1.130, múltiplo $50 | $1.150; $1.150 no cambia |
| Múltiplo 0 | sin redondeo; el cobro nunca se redondea |
