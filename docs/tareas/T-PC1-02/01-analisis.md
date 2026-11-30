# Análisis — T-PC1-02 Dinero y cantidades

> **Nota (propuesta 0002, 2026-11-29):** RF-40 fue reemplazado. El redondeo de efectivo que describe este registro ya no aplica: el redondeo es del precio de venta calculado, hacia arriba (`RedondearPrecio`), y los cobros no se redondean. La versión vigente está en `03-implementacion.md`, sección «Corrección 0002».

## Tarea (del plan)
> Tipos `Centavos`, `Milesimas` y `PuntosBasicos`; redondeo al centavo mitad lejos de cero; formato `$1.250,50`; pesables por gramos y por importe (RN-06); prorrateo de ajustes (RN-08); redondeo de efectivo hacia abajo (RF-40).
> *Acepta:* $12.000/kg × 250 g = $3.000; $1.000 a $12.000/kg = línea de $1.000 con 83 g; −2,5 → −3; un prorrateo siempre suma exacto; $4.980 con múltiplo $50 → $4.950.

Marcas: ninguna. Etapa PC-1.

## En alcance
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RNF-12 | Centavos, milésimas (1 g = 1), puntos básicos; mitad lejos de cero | Tipos y única función de redondeo en `backend/internal/shared/dinero` |
| RN-06 | Por gramos: precio × g / 1000. Por importe: el importe no se recalcula; los gramos son informativos | Solo el cálculo |
| RN-08 | Ajustes como líneas `AJUSTE`; un ajuste total se prorratea, resto al ítem de mayor importe | Solo prorrateo y % (pb) → importe |
| RF-40 | Redondeo de efectivo al múltiplo, siempre hacia abajo; `0` = sin redondeo | Solo la función (importe redondeado y diferencia) |
| Plan | Formato `$1.250,50` | Lado Go |

### Escenarios de la etapa (solo la aritmética)
- `@PC-1` HU-02: por gramos ($3.000), por importe ($3.000 → 250 g), gramos no exactos ($1.000 → 83 g).
- `@PC-1` HU-18: $4.980, múltiplo $50 → $4.950, diferencia −$30.

### Pruebas del *Acepta*
- CP-40, CP-43.
- Mitades negativas en la función base, pesables y porcentajes.
- Prorrateo: ajuste negativo, un ítem, ítems en 0, división no exacta, empate, propiedad `Σ partes == ajuste`.
- Redondeo: múltiplo 0 e importe ya múltiplo → diferencia 0.
- Formato: $0,50, $1.250,50, $1.000.000, negativos.

### Reglas de CLAUDE.md
Sin `float`; redondeo solo en `shared/dinero`; efectivo hacia abajo; pruebas citan IDs; nombres en español; CHANGELOG; ADR 0004 para las decisiones. No aplican idempotencia, outbox, auditoría, teclado (código puro, funciona sin red).

## Fuera de alcance
- Panel y recuadro de pesable → T-PC1-12. Línea `REDONDEO` y cobro → T-PC1-16. Líneas `AJUSTE`, `E`/`D` → T-PC1-19.
- Informes prorrateados → T-PC5-06. Etiqueta EAN de balanza → PC-4.
- `formatear` en TS → cuando exista `frontend/`. String decimal para MP/ARCA → PC-2/PC-3.
- Formato de cantidades; interpretar texto del usuario; tablas SQL.

## Dependencias
T-PC1-01. `flags.Features.RedondeoEfectivoMultiplo` ya existe (`int64`, sin unidad anotada).

## Huecos
### Bloqueantes (el Dueño los ve)
1. ¿Se muestran los centavos `,00`?
2. ¿Cómo se escribe un negativo? (U+2212 no existe en PC858)
3. Efectivo menor que el múltiplo: ¿redondea a $0?

### Con criterio por defecto (van al ADR)
4. Unidad de `redondeo_efectivo_multiplo`: centavos (5000 = $50). Posible propuesta de renombre a `_centavos`.
5. Redondeo de efectivo con negativos: error; decide T-PC1-19.
6. Precio/kg ≤ 0: error. Gramos que dan 0: devuelve 0, decide T-PC1-12.
7. Formato de cantidades: no entra.
8. Prorrateo con suma ≤ 0 o pesos negativos: error; empate lo gana el primero.
9. Desborde de `int64`: error, nunca valor envuelto.
10. `ImporteLinea` y `AplicarPorcentaje` entran, mínimos.
11. Vectores compartidos `testdata/dinero/formato.json`: sí.

## Riesgos
- Redondear en dos pasos cambia el resultado: multiplicar y dividir una sola vez.
- `/` en Go trunca hacia cero: probar negativos.
- Un "50" en `features.json` serían $0,50 si no se fija la unidad.
