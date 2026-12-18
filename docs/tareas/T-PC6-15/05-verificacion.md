# Verificación — T-PC6-15 (sobre 574fc71, modo backend: sin e2e por tarea)

| Comando | Resultado |
| :--- | :--- |
| `make test` | verde: Go (todos los paquetes ok), Vitest, `medir-ram`, instalación, kit de agentes 71 pruebas OK |
| `go test ./...` aparte (disco) | sin ningún FAIL |
| `make lint` | verde: go vet, staticcheck, eslint, svelte-check (924 archivos, 0 errores, 0 avisos) |
| `guardarrailes.py` | 0 archivos · 0 errores · 0 avisos |

Pruebas de la tarea: `TestCobroCC_MismoEnvioUnSoloPago`, `TestCobroCC_MismoEnvioALaVez`, `TestCobroCC_ReceptorAgregadoSinTope`, `TestEsMismoCobroCC`, `pago_clave_solicitud_test.go` (trigger e índice único) y las de HTTP (201, 200, 400, 409).
Definición de terminado: centavos e idempotencia respetados, offline, CHANGELOG, ADR 0062, propuesta 0040, `FRONTEND-PENDIENTE.md`; documento maestro sin tocar.

## Pantalla (2026-12-18)
- `make lint`: verde (eslint, svelte-check 0/0, go vet, staticcheck).
- `make test`: verde (Vitest 224+ archivos, Go, kit de agentes).
- `make test-frontend` (antes de los últimos arreglos): 224 archivos, 5204 pruebas verdes; después se sumaron 8 pruebas.
- e2e: `cobro-cuenta-clave` 10/10; `operador-cajero`, `caja-clientes`, `gestion-diseno-b`, `cobro-cc-*`, `facturacion` en verde. Suite entera (3 partes): las fallas restantes eran por carga y pasaron al repetirlas (`caja-apertura`, `ajustes-devoluciones`, `asistente`, `caja-pesables`, `mermas`, `dedupe-qr`); `caja-clientes` se corrigió (la ficha cierra el panel con «Cerrar»). `configuracion-backup-drive:241` falla sola y no toca nada de esta tarea (código idéntico a main): se anota para el CI.
