# Revisión — T-PC6-10 Repetición de una jornada real

Revisores: alcance, dinero, seguridad, pruebas

## Ronda 1 (2026-12-15)
- **revisor-alcance:** APROBADO — 0 hallazgos. Diff acotado al plan (solo pruebas Go y fixture sintético), sin cambios en maestro, código productivo ni `frontend/`, sin `VENTAS_*.csv` versionados, `trazabilidad.py` 1/1 (`RN-22`).
- **revisor-dinero:** APROBADO — 0 bloqueantes/importantes; 1 MENOR (`parsearMilesimasExactas`: cota de desborde `int64` antes de `ent*1000`). 0 `float`, parseo exacto y verificación al centavo confirmados.
- **revisor-seguridad:** APROBADO — 0 bloqueantes/importantes; 1 MENOR (fijar `POS_LLM=falso` explícito junto a los demás `POS_*=falso`). Sin secretos, sin datos reales ni rutas fijas en `/tmp`.
- **revisor-pruebas:** APROBADO — 0 bloqueantes/importantes; 3 MENOR (acumular `+=` y verificar suma exacta de `ventas_por_medio`/`ventas_por_cuenta`; exigir `VentaConfirmada == len(j.Ventas)` y `CajaImpresionPedida == 2` en `outbox`; rechazar `arch.Sintetico` en `real_59_ventas`).

## Resolución de hallazgos menores
Los 5 hallazgos `[MENOR]` se corrigieron de inmediato en `jornada_starpos_parser_test.go` y `jornada_starpos_test.go`:
1. Cota `ent > (math.MaxInt64-fr)/1000` en `parsearMilesimasExactas`.
2. `env["POS_LLM"] = "falso"` en `reproducirJornadaStarPOS`.
3. Acumulación `+=` y chequeo exacto `totalMediosZ == int64(j.TotalCentavos)` y `totalCuentasZ == totalMPCSV`.
4. Chequeo exacto de `VentaConfirmada == len(j.Ventas)` y `CajaImpresionPedida == 2` en `outbox`.
5. Rechazo explícito de `arch.Sintetico` en `TestJornadaStarPOS/real_59_ventas`.

Re-verificado en verde: `go test ./cmd/server` sintético + real (`POS_STARPOS_VENTAS_DIR`: 59 ventas en 6.69s), `go vet` y `staticcheck`.

## Estado final
Sin hallazgos bloqueantes ni importantes abiertos. Listo para F5.
