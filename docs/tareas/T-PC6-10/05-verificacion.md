# Verificación — T-PC6-10 (2026-12-15, carril c2, motor claude)

| Chequeo | Resultado |
| :--- | :--- |
| `make lint` (go vet, staticcheck, gofmt, eslint, svelte-check) | verde (0 errores, 0 avisos; se corrigió un `gofmt` en `jornada_starpos_test.go`) |
| `go test ./...` (backend) | verde; `pos/servicio` pasó en 489 s con temporales en disco (con `tmp-rapido.sh` es mucho más rápido; el primer intento se pasó del timeout de 10 min por carga) |
| `TestJornadaStarPOS/sintetico` | PASS (2,7 s): 6 ventas, $32.551,00, Cierre X, arqueo y Cierre Z exactos |
| `TestJornadaStarPOS/real_59_ventas` | SKIP sin CSV; PASS (12 s) con `POS_STARPOS_VENTAS_DIR`: 59 ventas, $460.500,00 al centavo |
| `guardarrailes.py` | 3 archivos · 0 errores · 0 avisos |
| `trazabilidad.py` | 19/19 cubiertos |
| `make test` (parte Python) | 1 falla ajena: `motores_test.FrenoAgy.test_bloquea_ediciones_prohibidas` (`../otro.txt` da `allow`); depende de la ubicación de `$TMPDIR` de la iteración, `scripts/` y `.agents/` no cambian en esta rama respecto de main. No es de T-PC6-10 |
| `make test-e2e` | no corresponde (sin caja ni pantalla; modo backend) |

Sin cambios productivos: solo `backend/cmd/server/jornada_starpos*_test.go`, `testdata/starpos/sintetico/` y documentación.
