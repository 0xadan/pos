# Verificación — T-AND2-03 (2026-12-30)

| Chequeo | Resultado |
| :--- | :--- |
| Partes de `make test`, corridas a la vez | OK: Go (`make test-go`) e instalación; Vitest 530 archivos, 8380 pruebas; `medir-ram`; kit de agentes 42 y documentación 24 |
| `make lint` | OK |
| `make test-e2e` entera (`specs_afectadas.py` dice `TODAS`) | OK en la primera corrida: 1182 en 4 partes |
| `guardarrailes.py --base a1e72597` | 0 errores (con el documento maestro, `POS_DOC_APROBADO=1`: propuesta 0182 aprobada por delegación) |
| `trazabilidad.py --tarea T-AND2-03` | 7/7 |

Después de esas corridas solo cambió documentación.

## Sin mirar
- La cámara de verdad en «Vi una oferta» y «Llevé otro»: es del paso [Persona].
- En vista simple, el importe de siete cifras en «Llevé otro» se corrigió sin volver a capturarlo.
- «Queda poco» sin conexión y en vista simple, y «Voy yo» desde la lista sugerida del celular, no tienen e2e.

## Cómo probarlo a mano
Los pasos están en `docs/tareas/PARA-EL-DUENO.md`.
