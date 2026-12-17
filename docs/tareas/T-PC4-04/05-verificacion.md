# Verificación — T-PC4-04

## Pantalla (modo frontend, 2026-12-17, carril c4)
- `make test`: verde (salida 0). Go: 105 paquetes `ok`, 0 `FAIL`; Vitest 150 archivos, 4019 pruebas; `instalacion_test`: 71 pruebas OK.
- `make lint`: verde (salida 0): `go vet`, `staticcheck`, `eslint`, `svelte-check` 999 archivos, 0 errores, 0 avisos. Tras las correcciones de F4, `vitest` (4019), `svelte-check` y `eslint` repetidos en verde.
- `make test-e2e` completo (con la última versión): verde, 197 + 153 + 173 = 523 pasadas, 0 fallidas. En la primera corrida falló `salud-diseno.spec.ts` (el cuerpo de la previa crecía con las ventas de otras specs del mismo backend): la prueba arranca ahora con un turno nuevo (`cerrarTurnoPorAPI`).
- Escenario «Aviso de backup fallido» (b): con `backups` en `0500` el Z cierra y deja el backup `FALLIDO`; la carpeta vuelve a `0700` en el `finally`. Sin cambios en el backend.
- Trazabilidad: RF-58, RF-75, HU-19 cubiertos (3/3).
- Comparación lado a lado: 13 dibujos de `almacen/`; correcciones 1, 2 y 5 hechas, deliberadas listadas en `04b-comparacion.md`.

## API (modo backend, 2026-12-15)

- `go test ./...` (backend): 76 paquetes `ok`, 0 `FAIL` (corrida completa tras la ronda 1; repetida por el Dueño delegado).
- `make lint`: `go vet`, `staticcheck`, `eslint` y `svelte-check` sin errores (0 ERRORS 0 WARNINGS).
- `make test`: la parte Go y los scripts pasan. En este equipo `/tmp` se quedó sin cuota por una copia vieja de 4,2 GB (`/tmp/mut-pc3-11-r2`, de otra tarea; no se borró) y `scripts/mint/instalacion_test.sh` falló con «cuota de disco»; corrido con `TMPDIR` en disco: `instalacion_test: todo ok`. Con `TMPDIR` en otro filesystem `TestRunApagadoOrdenado` falla (queda el `-wal`): es del entorno, con `/tmp` pasa.
- `TestCien_CortesOutboxCeroDuplicados` falló una vez por tiempo (33 s vs 20 s) con la máquina cargada por otros carriles; solo, pasa en 6 s.
- `make test-e2e`: no corre en modo backend (§12); la respuesta de `cierre-z` suma un campo y los golden del Z no cambian.
- Trazabilidad: RF-58, RF-75 y HU-19 cubiertos.
- Vitest: 122 archivos, 3669 pruebas en verde; `medir-ram`: todo ok; kit de agentes: 20 pruebas ok.
