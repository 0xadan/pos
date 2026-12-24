# 0004 — Dinero, cantidades y redondeos (`shared/dinero`)

- Estado: aceptada (2026-11-29). **El punto 5 (redondeo de efectivo, RF-40) fue reemplazado por la propuesta 0002 (2026-11-29)**: el redondeo es del precio de venta calculado, hacia arriba, y los cobros no se redondean. Ver «Corrección 0002» al final. Desde T-NUE-100 el redondeo es al múltiplo más cercano (ADR 0110).
- Tarea: T-PC1-02 (corregida por la propuesta 0002)
- Requisitos: RNF-12 (dinero), RN-06 (pesables), RN-08 (ajustes y prorrateo), RF-40 (redondeo de precios, propuesta 0002), CP-40 y CP-43, HU-02, HU-06 y HU-18 (solo la aritmética, `@PC-1`)

## Contexto
Todas las tareas que muestran o cobran importes dependen de la misma aritmética: líneas de venta, pesables, recargos, descuentos, redondeo de precios calculados, informes y, después, ARCA y Mercado Pago. Si cada módulo redondea por su cuenta, los totales no cierran. El documento maestro fija las reglas (RNF-12: centavos `int64`, cantidades en milésimas, porcentajes en puntos básicos, redondeo al centavo mitad lejos de cero), pero no dice cómo se implementa el prorrateo cuando hay que repartir un ajuste en partes, ni cómo se formatean los importes.

La implementación queda en `backend/internal/shared/dinero/`. Este ADR registra las decisiones tomadas en la tarea, con el Dueño, y los criterios de borde que quedaron de la revisión.

## Opciones

**Prorrateo de un ajuste total entre ítems (RN-08)**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Redondear cada parte mitad lejos de cero; el resto va al ítem de mayor importe | Coherente con RNF-12 en cada parte | Con el resto, el ítem mayor puede invertir el signo de su parte: `-3` entre seis ítems de `1` daría `[2,-1,-1,-1,-1,-1]` (hallazgo 1 de `04-revision.md`) |
| B. Truncar cada parte hacia cero; el resto va al ítem de mayor importe | Cada parte tiene el signo del ajuste y `|parte| <= |ajuste|`; la suma es exacta | El ítem mayor puede recibir hasta n−1 centavos de más (ver Consecuencias) |
| C. Método del mayor resto (repartir los centavos según la parte fraccionaria) | Reparto más "justo" entre ítems | Más complejo; el documento maestro pide que el resto vaya al ítem de mayor importe |

**Historial, reemplazado por la propuesta 0002: redondeo de efectivo cuando el importe es menor que el múltiplo (RF-40)**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. No redondear: si el importe es menor que el múltiplo, queda igual | El cliente paga lo que llevó; no hay ajuste sin sentido | Con múltiplos grandes, importes chicos no se redondean nunca |
| B. Redondear hacia abajo al múltiplo anterior (en el límite, a $0) | Aplica la regla siempre | Un importe de $30 con múltiplo de $50 quedaría en $0: el cliente se lleva la mercadería gratis |

**Formato de importes**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| Centavos siempre (`$3.000,00` en todos lados) | Uniforme | Pantalla más cargada |
| Centavos solo cuando existen (pantalla) y siempre en impresos | Pantalla limpia; el ticket es un comprobante | Dos formatos que hay que recordar |

## Decisión

1. **Tipos**: `Centavos`, `Milesimas` (1 unidad = 1000; en pesables por gramos, 1 g = 1) y `PuntosBasicos` (10000 = 100 %), todos `int64`. Ningún importe usa `float`. El paquete no importa adaptadores.
2. **Único lugar de redondeo**: `shared/dinero`. Las operaciones que mezclan escalas (`ImporteLinea`, `GramosPorImporte`, `AplicarPorcentaje`) usan `MultiplicarDividir`, que calcula el producto en 128 bits y hace una sola división, con redondeo mitad lejos de cero. Si el cociente no entra en `int64`, devuelve `ErrDesborde`.
3. **Pesables (RN-06)**: por gramos, `Subtotal = precio/kg × gramos / 1000` redondeado al centavo. Por importe, el importe pedido se respeta y la cantidad se calcula en gramos (`GramosPorImporte`), puede dar 0 g. La línea por importe no se recalcula: `TestPesablePorImporte_NoSeRecalcula_CP40` lo documenta. Esa prueba es documental; la prueba real de la línea del ticket llega con T-PC1-12.
4. **Prorrateo (RN-08)**: opción B. Cada parte se trunca hacia cero, el resto (`ajuste − Σ partes`) va al ítem de mayor importe, y ante empate gana el primero. Con esto `Σ partes = ajuste` siempre, y ninguna parte tiene signo contrario al ajuste. Lista vacía, peso negativo o suma 0 → `ErrPesosInvalidos`. Esta es la única excepción al "mitad lejos de cero", y la aprobó el Dueño.
5. **Redondeo de precios (RF-40, propuesta 0002)**: `RedondearPrecio(precio, multiplo)` redondea **hacia arriba** un precio de venta que calcula el sistema (costo + margen, o aumento masivo por %) al múltiplo. Clave `redondeo_precio_multiplo_centavos` en **centavos** (5000 = $50; 10000 = $100; 0 = sin redondeo). Un precio que ya es múltiplo no cambia: $1.150 queda en $1.150, $1.130 pasa a $1.150 y $1.180 a $1.200. Un aumento en `$` no se redondea y un precio escrito a mano se guarda tal cual. Los cobros no se redondean. Errores: precio negativo (`ErrImporteNegativo`), múltiplo negativo (`ErrMultiploInvalido`) y `ErrDesborde` si el resultado no entra en `int64`.
6. **Formato**: `FormatearImpreso` siempre con centavos (`$3.000,00`). `FormatearPantalla` oculta los centavos cuando son `,00` (`$3.000`) y los muestra cuando no (`$1.250,50`). Negativos con guion ASCII: `-$30`, en pantalla y en el ticket. Ambos usan valor absoluto en `uint64` para que `MinInt64` no rompa.
7. **Pruebas**: vectores de formato en `testdata/dinero/formato.json` (25 casos), pensados para reutilizarse en TypeScript cuando llegue el frontend. Una prueba recorre el código del paquete con `go/ast` y falla si aparece `float`.

### Criterios de borde (hallazgos de la revisión)

- **Hallazgo 3, `MultiplicarDividir` pública con `int64` sueltos (MENOR)**: queda con firma `(a, b, d int64)`, como en el plan aprobado. Es la primitiva que usan las funciones tipadas; los llamadores de dominio deben usar `ImporteLinea`, `GramosPorImporte` o `AplicarPorcentaje`, no la primitiva. Revisar esta firma si algún módulo empieza a llamarla directo.
- **Hallazgo 4, vectores extremos en TypeScript (MENOR)**: `formato.json` incluye `±MaxInt64` y `MinInt64`, que un `number` de JavaScript no representa exacto (el límite exacto es ±2^53−1). **Decisión**: el frontend reutiliza solo los vectores dentro de ±(2^53−1). Los extremos quedan como pruebas exclusivas de Go.
- **Hallazgo 6, resto del prorrateo (MENOR)**: al truncar, el ítem de mayor importe puede recibir hasta n−1 centavos de resto, donde n es la cantidad de ítems. Es lo esperado por la opción B. Quien muestre el reparto por ítem (informes, T-PC5-06) tiene que saberlo; no se reparte ese resto entre más ítems.

## Consecuencias
- Toda operación con importes o cantidades pasa por `shared/dinero`. Un redondeo fuera de ese paquete es un error de revisión.
- El prorrateo suma exacto y conserva el signo del ajuste. Su resultado por ítem difiere del "redondeo mitad lejos de cero" por ítem, por diseño (opción B).
- Los cobros no se redondean: T-PC1-16 no genera línea `REDONDEO` ni diferencia de efectivo.
- La unidad de `redondeo_precio_multiplo_centavos` (centavos) está en `flags.go` y en la sección 10.5 del documento maestro, tal como la fijó la propuesta 0002.
- Las pruebas de la fase TypeScript no pueden usar los vectores extremos (hallazgo 4).
- Cambios en `CLAUDE.md`: la regla de redondeo pasa de «efectivo hacia abajo» a «precios calculados hacia arriba» (propuesta 0002). Centavos `int64` y redondeo en `shared/dinero` no cambian.
- Sin dependencias nuevas ni migraciones.

## Cómo se revierte
Un ADR aceptado no se edita para cambiar la decisión: se escribe otro que lo reemplaza y se marca este como `reemplazada por NNNN`.

Si el cambio es técnico y acotado (por ejemplo, otra firma de `MultiplicarDividir`):
1. Cambiar `backend/internal/shared/dinero/` y sus pruebas.
2. Correr `make test` y `make lint`.
3. Revisar los llamadores (`grep -rn "dinero\." backend/`).

Si el cambio es de regla (por ejemplo, redondear el importe menor que el múltiplo, o el prorrateo por mayor resto):
1. Aprobación del Dueño y una propuesta en `docs/propuestas/` para RF-40 o RN-08.
2. Nuevo ADR que reemplace este.
3. Actualizar los vectores de `testdata/dinero/formato.json` si cambia el formato, y las pruebas que cita RF-40, RN-08 y CP-43.

## Corrección 0002
- Fecha: 2026-11-29. Propuesta `docs/propuestas/0002-redondeo-de-precios.md` (aprobada por el Dueño, aplicada al documento maestro en f7fb6f2).
- **Reemplaza** el punto 5 de «Decisión» (redondeo de efectivo hacia abajo, `RedondearEfectivo`, clave `redondeo_efectivo_multiplo`). El redondeo se aplica al precio de venta calculado, hacia arriba. Los cobros no se redondean.
- **Se mantiene** el punto 4 (prorrateo de RN-08 con partes truncadas hacia cero, resto al ítem de mayor importe). La propuesta 0002 lo tomó de la 0001 y lo aprobó.
- Impacto en código: se borró `dinero/efectivo.go`; se agregó `dinero/precio.go` con `RedondearPrecio`; la clave y el campo pasaron a `redondeo_precio_multiplo_centavos` / `RedondeoPrecioMultiploCentavos` en `flags.go` y `config/features.json`.
- Las opciones de la tabla de redondeo de efectivo quedan arriba solo como historial; ya no aplican.
