# Implementación — T-PC6-14

- **Tanda 1 (dominio y paquete):** rojo por compilación (`ClaveFrase`, `ValidarFrase`, `CrearConClave` no existían) → verde. `testdata/backup-anterior.posbkp` se generó con el código de antes del cambio y se sigue restaurando.
- **Tanda 2 (integración):** `frase_test.go` de `servicio` y de `http`, `cierres_backup_test.go`, `cmd/server/frase_backup_test.go` → verde.
- La prueba de rutas encontró las dos rutas nuevas en `Permitidas` en vez de `Vedadas`: corregido.

## Desvíos del plan
- `frase_distinta` pasó a `frase_ignorada`, sin comparar la frase (aprobado por el delegado): `cierre-z` la puede usar el Cajero y la comparación le servía para probar frases.
- `BackupCierreZ` reemplaza el bloque que estaba suelto en `main.go`.
- **Fuera de la tarea, necesario para integrar:** `motores_test.py::test_bloquea_ediciones_prohibidas` fallaba en cualquier carril, también en `main`: el repositorio de prueba se crea dentro de `$TMPDIR`, donde el freno deja escribir. La prueba usa ahora un `TMPDIR` propio. El freno no cambió.

## Comandos
`make lint` verde. `make test`: Go 99 paquetes ok, Vitest 3669, kit 71 (después de corregir la prueba del kit).
