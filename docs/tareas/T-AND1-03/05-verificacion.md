# Verificación — T-AND1-03 (2026-12-30)

Commit base: `0120bd44`

| Comando | Resultado |
| :--- | :--- |
| `make test` | OK, 221 s: 138 paquetes de Go, 8160 pruebas de Vitest |
| `make lint` | OK, 169 s |
| `make test-e2e` (entera, pedida por `specs_afectadas.py`) | Primera corrida: 1 falla y 1 sin correr. Segunda: OK, 899 s: 370 + 141 + 415 + 248 pasadas |
| `guardarrailes.py --base 0120bd44` | 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-AND1-03` | 2/2 |

| Criterio | Evidencia |
| :--- | :--- |
| HU-23 `@AND-1` | `cmd/server/celulares_asistente_test.go` (`TestCelular_HU23_VendidoHoyPorMedio`) y `e2e/celular-asistente.spec.ts`: el importe del celular es el del informe de la PC |
| CP-56, RN-24 | `TestCelular_AsistenteSoloDueno`: Cajero, Encargado y Dueño sin llave válida reciben 403 |
| RF-83, foto | La segunda prueba de la spec; `asistente_subida_internal_test.go` (subida lenta) |

- **La falla de la primera e2e** fue en `caracterizacion-dedupe-qr` (transferencias, tras recargar la página), que esta tarea no toca.
  Pasó sola, repetida 3 veces y en la segunda corrida entera. Causa probable, sin comprobar: la primera corrió a la vez que
  `make lint`, con la PC cargada.
- Después de `make test` solo cambió documentación.
- **No probado:** un celular real, Tailscale real y Gemini real. El tema oscuro se revisó solo en el código.
