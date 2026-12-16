# Estado — Un archivo de informes inválido dejaba la caja cerrada

Fase actual: cerrada (Dueño, 2026-12-16) · rama `corregir/outbox-carriles` · flujo corregir

- **Qué era:** `rentabilidad.json`, `combos.json` o `salud.json` inválidos cortaban el arranque.
- **Prueba:** `cmd/server/salud_test.go` → `TestArranque_ConfigDeInformesInvalidaNoCierraLaCaja`. Reemplaza a `TestArranque_SaludJSONInvalido`, que exigía lo contrario.
- **Arreglo:** `oPorDefecto` en `cmd/server/configjson.go`. ADR 0075.
