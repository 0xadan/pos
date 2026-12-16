# Verificación — T-PC6-15 (sobre 574fc71, modo backend: sin e2e por tarea)

| Comando | Resultado |
| :--- | :--- |
| `make test` | verde: Go (todos los paquetes ok), Vitest, `medir-ram`, instalación, kit de agentes 71 pruebas OK |
| `go test ./...` aparte (disco) | sin ningún FAIL |
| `make lint` | verde: go vet, staticcheck, eslint, svelte-check (924 archivos, 0 errores, 0 avisos) |
| `guardarrailes.py` | 0 archivos · 0 errores · 0 avisos |

Pruebas de la tarea: `TestCobroCC_MismoEnvioUnSoloPago`, `TestCobroCC_MismoEnvioALaVez`, `TestCobroCC_ReceptorAgregadoSinTope`, `TestEsMismoCobroCC`, `pago_clave_solicitud_test.go` (trigger e índice único) y las de HTTP (201, 200, 400, 409).
Definición de terminado: centavos e idempotencia respetados, offline, CHANGELOG, ADR 0062, propuesta 0040, `FRONTEND-PENDIENTE.md`; documento maestro sin tocar.
