# Plan — T-PC1-02 Dinero y cantidades

> **Nota (propuesta 0002, 2026-11-29):** RF-40 fue reemplazado. El redondeo de efectivo que describe este registro ya no aplica: el redondeo es del precio de venta calculado, hacia arriba (`RedondearPrecio`), y los cobros no se redondean. La versión vigente está en `03-implementacion.md`, sección «Corrección 0002».

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/internal/shared/dinero/doc.go` | N | Paquete de tipos y único lugar donde se redondea (RNF-12) |
| `…/dinero/dinero.go` | N | Tipos, errores, `MultiplicarDividir`, `ImporteLinea`, `GramosPorImporte`, `AplicarPorcentaje` |
| `…/dinero/prorrateo.go` | N | `Prorratear` (RN-08) |
| `…/dinero/efectivo.go` | N | `RedondearEfectivo` (RF-40) |
| `…/dinero/formato.go` | N | `FormatearImpreso`, `FormatearPantalla` |
| `…/dinero/*_test.go` | N | Pruebas |
| `testdata/dinero/formato.json` | N | Vectores de formato, a reutilizar por TS |
| `backend/internal/shared/flags/flags.go` | M | Solo comentario: `RedondeoEfectivoMultiplo` en centavos (5000 = $50) |
| `docs/decisiones/0004-dinero-y-redondeos.md` (+ índice) | N | ADR |
| `CHANGELOG.md` | M | Entrada |

Sin migraciones, puertos, API, estados ni dependencias nuevas.

## Firmas
```go
type Centavos int64
type Milesimas int64     // 1 unidad = 1000; 1 g = 1
type PuntosBasicos int64 // 10000 = 100 %

var ErrDesborde, ErrDivisorInvalido, ErrPrecioInvalido, ErrPesosInvalidos,
    ErrMultiploInvalido, ErrImporteNegativo error

func MultiplicarDividir(a, b, d int64) (int64, error)
func ImporteLinea(precio Centavos, cantidad Milesimas) (Centavos, error)
func GramosPorImporte(importe, precioKg Centavos) (Milesimas, error)
func AplicarPorcentaje(base Centavos, pb PuntosBasicos) (Centavos, error)
func Prorratear(ajuste Centavos, pesos []Centavos) ([]Centavos, error)
func RedondearEfectivo(importe, multiplo Centavos) (redondeado, diferencia Centavos, err error)
func FormatearImpreso(c Centavos) string  // "$3.000,00", "-$30,00"
func FormatearPantalla(c Centavos) string // "$3.000", "$1.250,50", "-$30"
```

## Criterios de borde
- `MultiplicarDividir`: producto a 128 bits (`math/bits`); `ErrDesborde` solo si el cociente no entra en `int64`; `a` y `b` de cualquier signo; `d <= 0` → `ErrDivisorInvalido`. Mitad lejos de cero, una sola división.
- `ImporteLinea`: precio 0 válido, negativo → `ErrPrecioInvalido`; cantidad negativa válida.
- `GramosPorImporte`: precio/kg <= 0 → `ErrPrecioInvalido`; importe negativo → `ErrImporteNegativo`; puede dar 0 g.
- `AplicarPorcentaje`: acepta `pb` negativo (el signo lo decide quien llama).
- `Prorratear`: partes truncadas hacia cero (aprobado por el Dueño tras la revisión); resto al de mayor importe, empate al primero; lista vacía, peso negativo o suma 0 → `ErrPesosInvalidos`; suma que desborda → `ErrDesborde`.
- `RedondearEfectivo`: múltiplo 0 sin cambio; múltiplo < 0 o importe < 0 → error; **importe < múltiplo: no redondea (confirmado por el Dueño)**; `diferencia = redondeado − importe` (<= 0).
- Formato: guion ASCII; contempla `math.MinInt64`.

## Pruebas
| Prueba | IDs | Casos clave |
| :--- | :--- | :--- |
| `MultiplicarDividir` (redondeo y desborde) | RNF-12 | ±2,5; 2,4; 2,6; intermedio > int64; d <= 0 |
| `ImporteLinea` | RN-06, HU-02 | $12.000/kg × 250 g = $3.000; mitades ±; desborde |
| `GramosPorImporte` | RN-06, CP-40, HU-02 | $1.000 → 83 g; $3.000 → 250 g; ,5 g; 0 g |
| Pesable por importe no se recalcula (documental) | CP-40 | 83 g × $12.000 = $996 ≠ $1.000 |
| `AplicarPorcentaje` | RN-08, RNF-12 | 10 %, mitades, base y pb negativos |
| `Prorratear` (tabla + propiedad + fuzz con semillas) | RN-08 | suma exacta siempre; empate; ítems en 0; errores |
| `RedondearEfectivo` | RF-40, CP-43, HU-18 | $4.980/$50 → $4.950, −$30; múltiplo 0 y $100; menor que múltiplo |
| Formato por vectores | RNF-12 | `$0,05`, `$1.250,50`, `$1.000.000`, negativos, extremos |
| Sin `float` en el paquete (`go/ast`) | RNF-12 | |

## Verificación
`make test`, `make lint`. Sin pantalla: el Dueño lo comprueba con las pruebas.

## ADR y propuestas
- ADR 0004: decisiones del Dueño y criterios de borde.
- Mejora posible, no incluida: renombrar la clave a `redondeo_efectivo_multiplo_centavos` (requiere cambiar el documento maestro).

## Revisores
revisor-alcance, revisor-dinero, verificador.

## Fuera de alcance
Panel de pesables (T-PC1-12), línea de redondeo y cobro (T-PC1-16), `E`/`D` (T-PC1-19), informes (T-PC5-06), formato en TS, formato de cantidades, texto para MP/ARCA, SQL.

## Riesgos
Redondear en dos pasos; `/` trunca hacia cero; unidad del múltiplo mal cargada.
