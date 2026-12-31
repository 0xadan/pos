# Verificación — T-AND3-04 (2026-12-31)

| Chequeo | Resultado |
| :--- | :--- |
| `make test` | OK: 138 paquetes de Go; Vitest 538 archivos, 8480 pruebas; pruebas del kit |
| `make lint` | OK |
| `make test-e2e` entera (`specs_afectadas.py` dice `TODAS`) | OK: 1192 en 4 partes, a la segunda |
| `guardarrailes.py --base HEAD` | 0 errores con `POS_DOC_APROBADO=1` (propuesta 0184 aprobada por delegación) |
| `trazabilidad.py --tarea T-AND3-04` | 1/1: RF-96 |

La primera e2e entera tuvo dos fallas. `celular-foto` fallaba porque la spec nueva dejaba un encargado con el mismo PIN: ahora lo da de baja. `gestion-diseno-d` fallaba por la hora (ver `03-implementacion.md`). Después de `make test` solo cambiaron specs de e2e y documentos.

**Acepta:** en `celular-control.spec.ts`, «No, imprimir» suma una etiqueta impresa, el control sube una sola vez y el producto deja de figurar como nunca mirado. La hora, el precio y quién fue se miran en `control_gondola_test.go`.

**Sin prueba automática:** un celular y una impresora reales (`docs/tareas/PARA-EL-DUENO.md`).
