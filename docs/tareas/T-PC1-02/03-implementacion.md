# Implementación — T-PC1-02

## Pruebas en rojo (antes de implementar)
Hoy el paquete `dinero` solo tiene archivos `_test.go`: `go test ./internal/shared/dinero` da `no non-test Go files … [build failed]` (los tipos y funciones del plan no existen). Para comprobar que las pruebas compilan y fallan por aserción, se corrieron en una copia descartable (fuera del repo) contra un stub con las firmas del plan que devuelve ceros.

| Prueba | Archivo | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `TestErrores_SonDistintosYNoNulos` | `dinero_test.go` | no existen los sentinelas (con stub: pasa; evita que `errors.Is(nil, nil)` dé verdes falsos) | ✅ |
| `TestMultiplicarDividir_RNF12` | `dinero_test.go` | función no existe / aserción (stub da 0) | ✅ |
| `TestImporteLinea_RN06` | `dinero_test.go` | función no existe / aserción | ✅ |
| `TestGramosPorImporte_RN06_CP40` | `dinero_test.go` | función no existe / aserción | ✅ |
| `TestPesablePorImporte_NoSeRecalcula_CP40` | `dinero_test.go` | función no existe / aserción | ✅ |
| `TestAplicarPorcentaje_RN08` | `dinero_test.go` | función no existe / aserción | ✅ |
| `TestProrratear_RN08`, `TestProrratear_Errores_RN08` | `prorrateo_test.go` | función no existe / aserción | ✅ |
| `TestProrratear_SumaExacta_Propiedad_RN08`, `FuzzProrratear_RN08` | `prorrateo_test.go` | función no existe / aserción | ✅ |
| `TestRedondearEfectivo_RF40_CP43`, `TestRedondearEfectivo_Propiedades_RF40` | `efectivo_test.go` | función no existe / aserción | ✅ |
| `TestFormatear_Vectores_RNF12` | `formato_test.go` | función no existe / aserción contra `testdata/dinero/formato.json` | ✅ |
| `TestFormatear_SoloASCII_RNF12` | `formato_test.go` | no compila el paquete (con stub: pasa, valida los vectores) | ✅ |
| `TestSinFloat_RNF12` | `sinfloat_test.go` | "no hay archivos de producción en el paquete dinero" | ✅ |

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | qa-pruebas: pruebas en `backend/internal/shared/dinero/*_test.go` y vectores `testdata/dinero/formato.json` (25 vectores: `$0,05`, `$1.250,50`, `$1.000.000`, negativos, ±2^53−1, `MinInt64`, `MaxInt64`) | `make test`: `dinero` [build failed]; el resto de los paquetes pasan |
| 2 | Copia descartable con stub de ceros | compila (`go vet` limpio); 12 pruebas fallan por aserción |
| 3 | Copia descartable con implementación de referencia (no entra al repo) para validar los números esperados | todo verde; fuzz 20 s (2,6 M ejecuciones) sin fallas |
| 4 | dev-backend: `doc.go`, `dinero.go` (tipos, sentinelas, `MultiplicarDividir` con `bits.Mul64`/`bits.Div64` y una sola división, `ImporteLinea`, `GramosPorImporte`, `AplicarPorcentaje`), `prorrateo.go`, `efectivo.go`, `formato.go` | `go test ./internal/shared/dinero`: 15 pruebas de primer nivel (116 con subpruebas y semillas del fuzz) en verde; pruebas sin modificar |
| 5 | `flags.go`: comentario de unidad en `RedondeoEfectivoMultiplo` (centavos, 5000 = $50, 0 = sin redondeo) | solo comentario |
| 6 | `make test`, `make lint` (vet, staticcheck, gofmt) | todo verde, sin avisos |
| 7 | `go test -fuzz=FuzzProrratear_RN08 -fuzztime=15s` | 1,46 M ejecuciones sin fallas; no quedó corpus en el repo |
| 8 | Corrección del hallazgo 1 de `04-revision.md` (aprobada por el Dueño): pruebas primero. `verificarProrrateo` exige que cada parte sea 0 o tenga el signo del ajuste y `\|parte\| <= \|ajuste\|`; la prueba de propiedad suma 5000 casos de 2 a 41 ítems de peso 1–3 con ajuste chico de cualquier signo; semillas de fuzz `-3`/`3` entre seis `1`, `-1` y `-63` entre 64 `1`, `-5` con un ítem de 2. Casos de tabla que cambian: `10`/`[1,1,2]` → `[2,2,6]`; `100`/`[1,3,1,1]` → `[16,52,16,16]`; `101`/`[0,1,1]` → `[0,51,50]`; `MaxInt64`/`[1,1]` → `[2^62, 2^62−1]`. Nuevos: `±3` entre seis `1` → `[±3,0,0,0,0,0]`; `-5`/`[1,1,2,1,1,1,1]` → `[0,0,-5,0,0,0,0]`; `MinInt64`/`[1,1,1]` | con el código anterior: 8 casos de tabla, la propiedad y el fuzz fallan (p. ej. `-3` → `[2,-1,-1,-1,-1,-1]`) |
| 9 | `dinero.go`: `multiplicarDividir(a, b, d, redondear)` interna; `MultiplicarDividir` (pública, sin cambios) y `multiplicarDividirTruncado` (interna, trunca hacia cero, mismo producto a 128 bits) la usan. `prorrateo.go` usa la truncada y documenta las garantías de signo | `make test` y `make lint` en verde; 15 pruebas de primer nivel (125 con subpruebas y semillas); fuzz 15 s, 1,43 M ejecuciones sin fallas, sin corpus en el repo |

### Notas de implementación
- `MultiplicarDividir`: trabaja con valores absolutos en `uint64` (así `MinInt64` no da problemas), `ErrDesborde` si `hi >= d` (el cociente no entra en 64 bits), redondeo con `r >= d − r` (equivale a `2·r >= d` sin desbordar) y control final del signo: negativo admite hasta 2^63 (`MinInt64`), positivo hasta 2^63 − 1.
- `Prorratear`: la suma de pesos se controla contra `MaxInt64` (pesos no negativos); cada parte se trunca hacia cero, así que tiene el signo del ajuste y `Σ|partes| <= |ajuste|`. Por eso la suma de las partes ya no puede dar la vuelta y el resto (`ajuste − suma`) tiene el signo del ajuste: se sacó la aritmética con envoltura y su comentario (también en `verificarProrrateo`). La parte del mayor queda en `ajuste − Σ otras`, con módulo `<= |ajuste|`.
- `RedondearEfectivo`: valida primero el importe negativo y después el múltiplo (lo exige el caso "importe negativo y múltiplo 0").
- Formato: valor absoluto en `uint64` (contempla `MinInt64`), agrupación de miles a mano con `strconv.FormatUint`; guion ASCII.

## Notas para dev-backend
- ~~El prorrateo con ajuste extremo hace que la suma intermedia pase `int64`~~: con partes truncadas ya no pasa; `MaxInt64` entre `[1, 1]` da `[2^62, 2^62−1]`. `ErrDesborde` en `Prorratear` solo cuando desborda la suma de pesos.
- `MultiplicarDividir(4294967295, 4294967297, 2)`: la mitad lleva el cociente a 2^63 → `ErrDesborde`; con signo negativo llega justo a `MinInt64` y es válido.
- ~~No se exige que cada parte tenga el signo del ajuste~~: corregido por el hallazgo 1 (ver pasos 8 y 9); ahora se exige y se prueba.

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| (ninguno) | | | |
