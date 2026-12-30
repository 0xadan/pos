# Verificación — T-AND2-02 (2026-12-30)

| Chequeo | Resultado |
| :--- | :--- |
| `make test` | OK: 138 paquetes de Go; Vitest 519 archivos, 8197 pruebas; pruebas del kit |
| `make lint` | OK. Después solo cambió `flujoCobroCC.svelte.test.ts`, con eslint y svelte-check en verde |
| `make test-e2e` entera (`specs_afectadas.py` dice `TODAS`) | OK: 1176 en 4 partes |
| `guardarrailes.py --base ae2c008d` | 0 errores con `POS_DOC_APROBADO=1` (propuesta 0180 aprobada por delegación) |
| `trazabilidad.py --tarea T-AND2-02` | 4/4: RF-42, CP-18, CP-113 y HU-10 |

La primera corrida de `make test` falló en `flujoCobroCC.svelte.test.ts`, ajena a la tarea: buscaba el PIN «1234» y la clave al azar lo traía. Se corrigió la prueba y se repitió la suite entera.

## Cómo probarlo a mano
Los pasos están en `docs/tareas/PARA-EL-DUENO.md`.
