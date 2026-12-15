# Verificación — T-PC4-04

- `go test ./...` (backend): 76 paquetes `ok`, 0 `FAIL` (corrida completa tras la ronda 1; repetida por el Dueño delegado).
- `make lint`: `go vet`, `staticcheck`, `eslint` y `svelte-check` sin errores (0 ERRORS 0 WARNINGS).
- `make test`: la parte Go y los scripts pasan. En este equipo `/tmp` se quedó sin cuota por una copia vieja de 4,2 GB (`/tmp/mut-pc3-11-r2`, de otra tarea; no se borró) y `scripts/mint/instalacion_test.sh` falló con «cuota de disco»; corrido con `TMPDIR` en disco: `instalacion_test: todo ok`. Con `TMPDIR` en otro filesystem `TestRunApagadoOrdenado` falla (queda el `-wal`): es del entorno, con `/tmp` pasa.
- `TestCien_CortesOutboxCeroDuplicados` falló una vez por tiempo (33 s vs 20 s) con la máquina cargada por otros carriles; solo, pasa en 6 s.
- `make test-e2e`: no corre en modo backend (§12); la respuesta de `cierre-z` suma un campo y los golden del Z no cambian.
- Trazabilidad: RF-58, RF-75 y HU-19 cubiertos.
- Vitest: 122 archivos, 3669 pruebas en verde; `medir-ram`: todo ok; kit de agentes: 20 pruebas ok.
