# T-PC6-20 — Verificación (F5)

| Comprobación | Resultado |
| :--- | :--- |
| `make test` (Go, Vitest, scripts) | verde: Go 104 paquetes `ok` y ninguno en FAIL; Vitest 245 archivos, 5693 pruebas; kit de agentes 77 pruebas OK |
| `make lint` (go vet, staticcheck, eslint, svelte-check) | verde: 0 errores, 0 avisos |
| e2e afectadas (migración 0058 ya renumerada) | `costo-impuestos.spec.ts` + `compras.spec.ts`: 20/20; antes de la ronda de revisión: + `compras-boleta` y `compras-alertas`: 53/53 (suite entera: CI) |
| e2e suite entera (`specs_afectadas.py` → `TODAS`) | `make test-e2e` en 3 partes: 275 + 262 + 261 pasaron; fallaron 4 pruebas ajenas a la tarea (`caja-pesables:409`, `facturacion:138`, `mermas:180`, `modales-diseno-a:214`); repetidas aparte (`caja-pesables`, `facturacion`, `mermas`, `modales-diseno-a`): 24/24 en verde. Son las fallas por carga ya anotadas en la bitácora de la corrida. |
| Mutaciones (revisor-pruebas) | 5/5 atrapadas |
| Trazabilidad | RF-92 y CP-75 cubiertos (`trazabilidad.py`) |
| Guardarraíles | 0 errores |
| Maestro | `docs/analisis-funcional.md` sin tocar |

CP-75: $1.200 + 21 % + 3 % → $1.488 (Go y e2e); precio final → $1.200; boleta con 21 % y 10,5 % por producto, cada uno con su final. Alta rápida de caja: fuera de alcance (diseño del Dueño), anotada en `FRONTEND-PENDIENTE.md`.
