# Verificación — T-AND3-03 (2026-12-30)

| Chequeo | Resultado |
| :--- | :--- |
| `make test` | OK: 138 paquetes de Go; Vitest 536 archivos, 8469 pruebas; pruebas del kit |
| `make lint` | OK |
| `make test-e2e` entera (`specs_afectadas.py` dice `TODAS`) | OK: 1190 en 4 partes, a la tercera |
| `guardarrailes.py --base HEAD` | 0 errores |
| `trazabilidad.py --tarea T-AND3-03` | 1/1: RF-79 |

Las dos primeras corridas de la e2e entera fallaron en `celular-publicar.spec.ts` («Compartir» quedaba apagado). Se arregló `aPng` (ver `03-implementacion.md`) y la tercera pasó. Como la falla era intermitente, una sola corrida en verde no prueba por sí sola que era eso; la prueba de `lienzo.test.ts` sí cubre que siempre haya respuesta. Después de las suites solo cambiaron documentos.

**Acepta:** los totales coinciden con el Cierre X, en Go (`tablero_test.go`, `celulares_tablero_test.go`) y en `celular-tablero.spec.ts`. Si el día no es un solo turno, coincide «Este turno».

**Sin prueba automática:** un celular real (`docs/tareas/PARA-EL-DUENO.md`).
