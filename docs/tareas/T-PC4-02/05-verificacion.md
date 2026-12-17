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

## Pantalla (modo frontend)

Verificado sobre HEAD `f338631d` (rama `tarea/T-PC4-02`, con `main` `b506f909` mergeado) · Fecha: 2026-12-17.

| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ (2.ª corrida) Go: todos los paquetes `ok`, 0 `FAIL` (`cmd/server` 119,7 s); Vitest: 142 archivos, 3918 pruebas, 0 fallas. La 1.ª corrida dio un `FAIL` de Go intermitente sin cambios de backend en la rama (conocidos: `TestRunCreaYMigraLaBase`/`TestRunApagadoOrdenado` con `pos.db-wal`) |
| `make lint` | ✅ `go vet` (normal y `-tags e2e`), staticcheck (ambos), build sin CGO; eslint 0; svelte-check 974 archivos, 0 errores, 0 avisos |
| `make test-e2e` completa (corrida final) | ✅ parte 1: 196 pasadas · parte 2: 142 · parte 3: 164 → **502 pasadas, 0 fallas** |
| Corridas anteriores de la e2e | 1.ª: 4 fallas en specs viejas que esperaban U deshabilitada y el PIN en dos renglones → actualizadas (e8c40daf). 2.ª: 1 falla en `caja-pesables:541` que pasa sola (7/7) y en la 3.ª corrida completa: intermitente |
| `operador-diseno.spec.ts` (capturas) | ✅ 11/11 con `CAPTURAS_DIR`; 22 PNG comparados en 2 rondas (`04b-comparacion.md`) |
| `guardarrailes.py --base main` | ✅ 91 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC4-02` | ✅ 4/4 (RF-32, CP-20, HU-03 y RN-21) |

**Definición de terminado (pantalla):**
- ✅ `@PC-4` HU-03 «Cambiar operador sin perder el ticket»: `e2e/operador.spec.ts` (U, PIN del cajero, Q con 4 ítems).
- ✅ `@PC-4` HU-03 «Acción sensible bloqueada para Cajero» y CP-20: `e2e/operador-cajero.spec.ts` (D, G y anulación con el PIN del Dueño).
- ✅ Dueño verificado sin ventana del PIN (caja y gestión), bloqueo con «Bloqueado hasta HH:MM», `sin_permiso` con «Cambiar operador», sección Usuarios y Configuración del Cajero: `operador*.spec.ts`, `usuarios.spec.ts` y Vitest.
- ✅ Tecla `U` habilitada en la ayuda `H` (sale del mapa; `config/atajos.json` sin cambios).
- ✅ Sin cambios en `backend/`, `config/` ni en el maestro (`git diff main...HEAD` vacío en esas rutas).
- ✅ `CHANGELOG.md`: entradas de las tandas 1, 2–3 y 4.
