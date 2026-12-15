# T-PC4-02 — Verificación (F5)

| Comprobación | Resultado |
| :-- | :-- |
| `make lint` (go vet, staticcheck, eslint, svelte-check) | verde; svelte-check 924 archivos, 0 errores, 0 avisos |
| `go test ./...` | todos los paquetes en verde salvo `cmd/server`: `TestRunCreaYMigraLaBase` y `TestRunApagadoOrdenado` («quedó pos.db-wal»). **Fallan igual en `main` sin los cambios de la tarea** (probado en un worktree de `main`), no son de T-PC4-02 |
| `pnpm test` (Vitest) | verde |
| `medir-ram_test.sh`, `instalacion_test.sh`, pruebas del kit (17) | verdes |
| `make test-e2e` | no corre: modo backend, `frontend/` sin cambios (diff vacío); las rutas nuevas se prueban por API en `cmd/server` |
| Pruebas nuevas de la ronda 1 | claves de costo en mayúsculas, lista fija de vedadas, reimpresión a nombre del Cajero (verdes) |

Trazabilidad: RF-26, RF-32, CP-20 y HU-03 con pruebas que los citan (`trazabilidad.py` 4/4).
Pantalla: diferida, entrada en `docs/tareas/FRONTEND-PENDIENTE.md`.
