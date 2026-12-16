# Implementación — T-PC6-10 Repetición de una jornada real

## Tanda 1 — Parser, descubrimiento y fixture sintético (`qa-pruebas`)
- Creado fixture sintético en Windows-1252 (`;`, 6 ventas inventadas con efectivo, MP, Vale Ofertas, pago mixto, genéricos `01`–`03`/`000000002`/`Ver1356`/`HU123467`, líneas repetidas `RF-60`, precio desactualizado y faltante):
  - `testdata/starpos/sintetico/{articulos,cabecera,detalle,detalle_cabecera,pie}.csv`
- Creado `backend/cmd/server/jornada_starpos_parser_test.go`:
  - Descubrimiento sin confundir `VENTAS_DETALLE_CABECERA_` con `VENTAS_DETALLE_`, soporte `POS_STARPOS_VENTAS_DIR` (falla si incompleto) y `testdata/starpos/` (`encontrado=false` para `t.Skip`).
  - Parseo en `int64` (`dinero.Centavos` y `dinero.Milesimas`, 0 `float`) reutilizando `dominio.ParsearCSVStarPOS`; casos negativos (resto no divisible, importe negativo, descuadre detalle/pie, medio desconocido).
- Verificación Tanda 1:
  - `go test -v ./cmd/server -run 'Test(DescubrirExportesStarPOS|ParsearJornadaStarPOS)'` → PASS (0.020s)
  - `POS_STARPOS_VENTAS_DIR=/home/arod/Projects/pos/testdata/starpos go test -v ./cmd/server -run 'TestParsearJornadaStarPOS/exportes_reales'` → PASS (0.017s, 59 ventas reales parseadas)
  - `go vet` y `staticcheck ./cmd/server` → limpios.

## Tanda 2 — Jornada completa HTTP contra `run(...)` (`qa-pruebas`)
- En curso.

## Desvíos del plan
- Ninguno (Tanda 1).
