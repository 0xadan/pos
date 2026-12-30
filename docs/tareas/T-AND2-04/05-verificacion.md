# Verificación — T-AND2-04 (2026-12-30)

Commit base: `22e1e1dd` · Verificado sobre `f95b12d4` más las correcciones de la ronda 2.

| Comando | Resultado |
| :--- | :--- |
| `make test` | OK, 242 s: 138 paquetes de Go, 8138 pruebas de Vitest |
| `make lint` | OK, 190 s |
| `make test-e2e` (entera, pedida por `specs_afectadas.py`) | Primera corrida: 1 falla y 3 sin correr. Segunda: OK, 884 s: 371 + 138 + 421 + 241 pasadas |
| `guardarrailes.py --base 22e1e1dd` | 1 error, el esperado: el documento maestro cambió por las propuestas 0178 y 0179, aprobadas por delegación |
| `trazabilidad.py --tarea T-AND2-04` | 8/8 |

| Criterio | Evidencia |
| :--- | :--- |
| CP-109, CP-112, CP-121 y HU-24 | `e2e/celular-sin-sistema.spec.ts` (sin red, y con la respuesta perdida al pasar); `cmd/server/contingencia_*_test.go` |
| CP-110, CP-111, CP-118 y CP-123 | `cmd/server/contingencia_cobros_test.go`, `contingencia_test.go` y `vistas/sinSistema.test.ts` |
| CP-120 y CP-122 | La segunda prueba de la spec; `stores/sinSistema.svelte.test.ts` |

- **La falla de la primera e2e** era de la prueba `cobro-cuenta-clave`, no de esta tarea: buscaba el PIN `8642` en lo guardado, y esos
  dígitos estaban en la hora usada como sufijo del nombre. Ahora el sufijo va en letras; el control es el mismo.
- **La falla suelta de `make test-go`** (el acceso de celulares no arrancó) no se repitió. Causa probable, sin comprobar: otro proceso
  tomaba el puerto elegido. `puertoLibre` ahora lo busca fuera del rango que reparte el sistema.
- Pasar 200 transferencias, cada una con su cobro: 0,9 s en esta PC. En la del local no se midió.
- Después de `make test` solo cambiaron la spec `cobro-cuenta-clave` y documentación; `make lint` se repitió al final.
- **No probado:** un celular real, un QR suelto real, el Point sin vincular y Mercado Pago real.
