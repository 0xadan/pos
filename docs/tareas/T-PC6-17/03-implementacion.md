# T-PC6-17 — Implementación

## Tanda única — instalador
- `scripts/mint/comun.sh`: `pos_validar_modo_arca`, `pos_modo_arca_de_unidad`, `pos_elegir_modo_arca` (entorno → unidad instalada → pregunta con terminal, Enter = `homologacion` → `homologacion` con aviso).
- `scripts/instalar.sh`: paso 0 elige y valida el modo antes de tocar nada; `__POS_ARCA__` a la plantilla; paso 10 llama a `verificar-ups.sh` y solo avisa.
- `scripts/mint/pos.service`: `Environment=POS_ARCA=__POS_ARCA__`.
- `scripts/mint/verificar-ups.sh` (nuevo): lee `nut.conf` (`MODE` ≠ `none`) y `upsmon.conf` (`MONITOR` y `SHUTDOWNCMD` activos); 0 o 3, sin mostrar contenidos.
- `scripts/mint/instalacion_test.sh`: `exec </dev/null`, `unset POS_ARCA` en `preparar_entorno`, `test_instalar_modo_arca_y_ups` (A1–A5, A7–A9), A6 por `sha256sum` en éxito y rollback, línea `homologacion` en la prueba idempotente.
- `docs/runbooks/produccion-arca.md` paso 2 y `CHANGELOG.md`.

## Desvíos
- Ninguno respecto del plan. En el runbook, el reinstalar va desde la carpeta del paquete (desde `/opt/pos/scripts` el instalador no encuentra el binario).

## Cierre de F3
- `bash scripts/mint/instalacion_test.sh`: 5/5 ok (38 s). Mutación «no conservar el modo de la unidad»: muere (A5).
