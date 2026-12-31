# Verificación — T-AND3-01 (2026-12-30)

| Chequeo | Resultado |
| :--- | :--- |
| `make test` | OK: 138 paquetes de Go; Vitest 531 archivos, 8398 pruebas; pruebas del kit |
| `make lint` | OK |
| `make test-e2e` entera (`specs_afectadas.py` dice `TODAS`) | OK: 1185 en 4 partes |
| `guardarrailes.py --base 44b2cfd9` | 0 errores con `POS_DOC_APROBADO=1` (propuesta 0183 aprobada por delegación) |
| `trazabilidad.py --tarea T-AND3-01` | 1/1: RF-56 |

**Acepta:** la foto queda en el producto escaneado y la PC la tiene (`celular-foto.spec.ts`, con y sin conexión).

**Sin prueba automática:** la linterna con el modo Foto, la nitidez en un teléfono y «Atrás» después de ocultar la app con la hoja abierta. Las dos primeras las prueba el Dueño (`PARA-EL-DUENO.md`).
