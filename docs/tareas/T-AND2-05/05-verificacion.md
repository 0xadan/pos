# Verificación — T-AND2-05 (2026-12-30)

| Chequeo | Resultado |
| :--- | :--- |
| `make test` | OK: 138 paquetes de Go; Vitest 521 archivos, 8227 pruebas; pruebas del kit |
| `make lint` | OK. Después solo cambió `celular-anotar.spec.ts`, con eslint en verde |
| `make test-e2e` entera (`specs_afectadas.py` dice `TODAS`) | OK en la segunda corrida: 1177 en 4 partes |
| `guardarrailes.py --base 21b73442` | 0 errores con `POS_DOC_APROBADO=1` (propuesta 0181 aprobada por delegación) |
| `trazabilidad.py --tarea T-AND2-05` | 3/3: RN-29, CP-114 y CP-115 |

La primera e2e entera tuvo dos fallas:
- `celular-mayorista.spec.ts`: esperaba el aviso viejo. Con la app bloqueada ahora dice «Sube cuando entre el Dueño». Se corrigió la prueba.
- `transferencia-automatica.spec.ts:174`: mostró dos candidatas en vez de una. Pasó sola y en la segunda corrida entera, sin tocar nada. Es intermitente y no se buscó la causa; este cambio no toca transferencias.

`celular-anotar.spec.ts` falló una vez por recargar mientras se cerraba una hoja; ahora espera. Después pasó tres veces seguidas y en la suite entera.

## Cómo probarlo a mano
Los pasos están en `docs/tareas/PARA-EL-DUENO.md`.
