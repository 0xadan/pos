# Verificación — T-PC1-12 Caja III: genéricos, panel lateral y pesables

> Producido por `verificador` (solo lectura) y guardado por el orquestador.

Commit base: `95da1b0d3a7823d9a2624556be41fb42c5794298` · Verificado sobre: working tree sin commit · Fecha: 2026-12-03

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 37 paquetes (`go test -count=1 ./...`: 595 pruebas + 2151 subpruebas = 2746 PASS, 0 FAIL, 0 SKIP); Vitest: 23 archivos, 907/907 pruebas aprobadas; `medir-ram_test.sh`: `medir-ram: todo ok` (9/9) |
| `make lint` | ✅ `go vet ./...`, `go vet -tags e2e ./cmd/server`, `staticcheck` normal y `-tags e2e`, `CGO_ENABLED=0 go build ./...`, `eslint .` y `svelte-check --fail-on-warnings` (0 errors, 0 warnings) |
| `make test-e2e` | ✅ `go test -tags e2e -run E2ESemilla ./cmd/server` + Playwright: 46/46 pruebas aprobadas (`e2e/caja-pesables.spec.ts` 5/5, `e2e/caja-ticket.spec.ts` 4/4, resto 37/37) |
| `python3 scripts/agentes/guardarrailes.py --base 95da1b0d3a7823d9a2624556be41fb42c5794298` | ✅ 56 archivos · 0 errores · 0 avisos |
| `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-12 --estricto` | ✅ Cubiertos: 6/6 (`RF-28`, `RF-29`, `RF-59`, `RF-63`, `HU-02`, `CP-40`) |
| `python3 scripts/agentes/trazabilidad.py --etapa PC-1` | ✅ Cubiertos: 43/84 (todos los IDs de `T-PC1-12` cubiertos; los 41 faltantes corresponden a tareas posteriores `T-PC1-13`..`T-PC1-28`) |

## Definición de terminado (documento maestro §12 + `CLAUDE.md`)

### Requisitos
- [x] Cumple la descripción de la tarea y su criterio *Acepta* (`RF-28`, `RF-29`, `RF-59`, `RF-63`, `HU-02` `@PC-1`, `CP-40`).
- [x] Escenarios Gherkin de la etapa en curso cumplidos (y solo esos): `@PC-1` `HU-02` y `@PC-1` `HU-18`; `@PC-4` fuera de alcance (`T-PC4-01`).
- [x] Cada RF/CP de la tarea tiene al menos una prueba que cita su ID: `6/6` cubiertos.

### Pruebas
- [x] Pruebas del dominio (de tabla) en `shared/dinero`, `pos/dominio/{panel,ticket}_test.go`.
- [x] `make test` en verde (2746 Go + 907 Vitest + 9 `medir-ram_test.sh`).
- [x] `make lint` en verde (0 errores, 0 avisos).
- [x] `make test-e2e` en verde (46/46 Playwright E2E).
- [x] Ninguna prueba usa ARCA producción, credenciales reales de MP ni la impresora real (`guardarrailes.py` 0 errores; 0 requests externas).

### Reglas
- [x] Importes en centavos `int64`; redondeo solo en `shared/dinero` y espejo `BigInt` en `frontend/src/lib/dinero.ts` validado contra `testdata/dinero/pesables.json`; `CP-40` sin recálculo.
- [x] Funciona sin internet (`RNF-03`).
- [x] `RN-21`: `Supr` sobre `PESABLE`/`GENERICO` borra línea completa y audita `ITEM_BORRADO` sin PIN en la misma transacción.
- [x] Sin secretos en repo/logs/API; rutas protegidas con `ProtegerOrigen` + `sesion.Exigir`.
- [x] Tablas de registro de solo agregado; fronteras hexagonales (`modulos_test.go`) en verde; backend en `127.0.0.1`.
- [x] `guardarrailes.py` sin errores (56 archivos · 0 errores · 0 avisos).

### Documentación
- [x] Atajos y ayuda `H` actualizados (`Alt+1`…`Alt+5` habilitadas; etapas posteriores deshabilitadas).
- [ ] `CHANGELOG.md` con la entrada de la tarea: **pendiente de F6**.
- [ ] ADR `0014-panel-lateral-pesables.md`: **pendiente de F6** (`CLAUDE.md` no cambia).
- [x] Documento maestro (`docs/analisis-funcional.md`) sin cambios.
- [ ] `06-cierre.md`: **pendiente de F6**.

## Criterio *Acepta* — prueba manual para el Dueño
1. Arrancá el entorno (`make dev`), abrí `http://127.0.0.1:5173/`, emparejá con el PIN y abrí el turno con `F`.
2. Con un pesable de prueba (`101 Jamón cocido`, `$12.000/kg`, `Fiambrería`), mirá el panel lateral derecho (`Más usados` `Alt+1` + categorías `Alt+2`…`Alt+5`): `PLU 101`, `$12.000/kg`, `$1.200 / 100 g`, foco siempre en `Código`.
3. **HU-02 por gramos:** tocá `101` (o `101` + `Enter`) → foco en **Gramos** → `250` → `$3.000` → `Enter` agrega `0,250 kg` (sin `"x"`).
4. **HU-02 por importe y CP-40:** abrí `101`, `Tab` a **Importe**, `3000` → `250 g` (`$3.000`). Repetí con `1000` → `83 g` y línea de **`0,083 kg` por `$1.000`** exacto (no `$996`), incluso tras `F5`.
5. **Genéricos, `HU-18`, `Supr` y `RN-15`:** `Coca x3 + Jamón` → `4` unidades; `Supr` borra `1,500 kg` entero; `02 — Pan` desde panel con `2*`; `3*101` avisa que no aplica multiplicador; ráfaga del lector en recuadro de pesable suena error y muestra `"Cerrá esta ventana antes de escanear."`.

## [Persona] pendiente
- (ninguno en `T-PC1-12`)

## Veredicto
**LISTO PARA CERRAR** *(tras completar F6 y aprobación de Parada 2)*.
