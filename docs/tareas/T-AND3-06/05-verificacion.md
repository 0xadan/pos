# Verificación — T-AND3-06 (2026-12-31)

| Chequeo | Resultado |
| :--- | :--- |
| `make test` | OK: 138 paquetes de Go; Vitest 540 archivos, 8501 pruebas; pruebas del kit |
| `make lint` | OK (la primera corrida falló por dos rutas mal citadas en `docs/sistema/`) |
| `make test-e2e` entera (`specs_afectadas.py` dice `TODAS`) | OK: 1196 en 4 partes |
| `guardarrailes.py --base HEAD` | 0 errores, con `POS_DOC_APROBADO=1` (propuesta 0186 aprobada por delegación) |
| `trazabilidad.py --tarea T-AND3-06` | 2/2: RF-98 y CP-117 |

Después de las suites solo cambiaron los documentos de esta carpeta.

**Acepta (CP-117):** en `celular-recepcion.spec.ts`, de 2 packs llega 1; la compra se abre en la PC con 1 y el pedido dice «1 pack · faltó 1».

**Sin prueba automática:** un celular real (`docs/tareas/PARA-EL-DUENO.md`) y la pantalla de un pedido marcado recibido sin cargar la última entrega.
