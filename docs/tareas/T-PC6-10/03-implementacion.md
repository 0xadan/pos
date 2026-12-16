# Implementación — T-PC6-10 Repetición de una jornada real

## Tanda 1 — Parser, descubrimiento y fixture sintético (`qa-pruebas`)
- Fixture sintético en Windows-1252 (`;`, 6 ventas inventadas con efectivo, MP, Vale Ofertas, pago mixto, genéricos `01`–`03`/`000000002`/`Ver1356`/`HU123467`, líneas repetidas `RF-60`, precio desactualizado y faltante):
  - `testdata/starpos/sintetico/{articulos,cabecera,detalle,detalle_cabecera,pie}.csv`
- `backend/cmd/server/jornada_starpos_parser_test.go`:
  - Descubrimiento sin confundir `VENTAS_DETALLE_CABECERA_` con `VENTAS_DETALLE_`, soporte `POS_STARPOS_VENTAS_DIR` y `testdata/starpos/` (`t.Skip` claro cuando faltan `VENTAS_*.csv`).
  - Parseo en `int64` (`dinero.Centavos` y `dinero.Milesimas`, 0 `float`) reutilizando `dominio.ParsearCSVStarPOS`; casos negativos de consistencia.
- Pruebas Tanda 1: `TestDescubrirExportesStarPOS` y `TestParsearJornadaStarPOS` en verde (`0.020s`; 59 reales parseadas en `0.017s`).

## Tanda 2 — Jornada completa HTTP contra `run(...)` (`qa-pruebas`)
- `backend/cmd/server/jornada_starpos_test.go`:
  - `TestJornadaStarPOS/sintetico` (siempre): 6 ventas, total `3_255_100` (`EFECTIVO` `1_565_050`, `QR` `1_195_000` en 2 facturas `FacturadaCAE`, `FIADO` `495_050`), `fondo_fijo` `2_000_000`, `esperado_efectivo` `3_565_050`, `diferencia` `0` (`1.81s`).
  - `TestJornadaStarPOS/real_59_ventas`: `t.Skip` claro sin `VENTAS_*.csv` en el árbol; con `POS_STARPOS_VENTAS_DIR=/home/arod/Projects/pos/testdata/starpos` reproduce las 59 ventas reales, total `46_050_000` (`EFECTIVO` `33_385_000` en 44 pagos, `QR` `11_895_000` en 14 facturas `FacturadaCAE`, `FIADO` `770_000` en 1 pago), `fondo_fijo` `2_000_000`, `esperado_efectivo` `35_385_000`, `diferencia` `0` (`8.51s`).
  - Verifica agrupación `RF-60`, drenado de outbox (`0` en `ERROR`), Cierre X, arqueo F2, Cierre Z (`RN-22`) y auditoría (`RN-21`).
- `go vet` y `staticcheck ./cmd/server` sin advertencias.

## Desvíos del plan
- Ninguno. Nota menor de contrato HTTP ya existente: `POST /api/caja/ticket/productos` recibe `producto_id` y `multiplicador` (no `cantidad_milesimas`); el test usa el campo real del handler.
