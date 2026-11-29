# Verificación — T-PC1-01

Base `99d9e80`, working tree. 2026-11-29. **Veredicto: LISTO PARA CERRAR** (con F6).

| Comando | Resultado |
| :--- | :--- |
| `make test` | OK (6 paquetes con pruebas) |
| `go test -count=1 -v ./...` | OK: 23 pruebas, 223 subpruebas |
| `go test -count=1 -race ./...` | OK |
| `make lint` | OK |
| `make test-e2e` | No aplica (T-PC1-08) |
| guardarraíles `--base 99d9e80` | 32 archivos, 0 errores, 0 avisos |
| trazabilidad `--tarea` | 0/0 (el plan no cita IDs) |
| `make agentes-check`, `make build`, `go mod tidy -diff` | OK |

## IDs (a mano)
RNF-04: pruebas de `registro`, `config`, `servidor`, `cmd/server` · RNF-07: `modulos_test.go` · RNF-10: `flags`, `cmd/server` · RNF-15: `TestHoraUTC`.

## Acepta
`/salud` 200 JSON; POST 405; escucha solo `127.0.0.1:7070`; SIGTERM apaga ordenado; `0.0.0.0` no arranca.

## Definición de terminado
Cumplida en lo que aplica: pruebas y lint en verde, secretos, loopback, documento maestro sin cambios, sin sistemas externos. No aplican dinero, idempotencia, outbox, auditoría, PIN ni atajos. Offline: solo usa loopback (no se probó con la red desconectada). Documentación: F6.

## Prueba manual
1. `make test` y `make lint`. 2. `make dev`. 3. `curl -i http://127.0.0.1:7070/salud`. 4. `Ctrl+C`. 5. `POS_DIRECCION=0.0.0.0:7070 make dev` no arranca.

[Persona]: ninguno.
