# T-PC6-16 — Revisión

Revisores: alcance, datos, fiscal, seguridad, pruebas

## Ronda 1 (sobre c933473)
| Revisor | Veredicto | Hallazgos |
| :--- | :--- | :--- |
| alcance | CAMBIOS (solo docs) | IMPORTANTE: faltan ADR 0066, línea de CLAUDE.md y CHANGELOG → F6 (hechos). MENOR: FRONTEND-PENDIENTE → no aplica: la tarea no tiene pantalla. |
| datos | APROBADO | MENOR: `count(*)` → `EXISTS` (corregido). MENOR: `version = 46` fija en la prueba → la renumera `migraciones.py` (`version = NN`), sin cambio. |
| fiscal | APROBADO con IMPORTANTE | IMPORTANTE: un `cobro_recibido` de prueba en Recibido/ARevisar o un `intento_cobro` abierto dejaba la base «virgen» y se podía facturar en producción (RN-23, ADR 0047) → «virgen» los suma (corregido, con pruebas). IMPORTANTE: ADR/CLAUDE.md → F6. MENOR: mensaje decía solo «comprobantes» → «comprobantes o cobros pendientes» (corregido). MENOR: base de producción virgen arrancada en `falso` → anotado en ADR 0066. |
| seguridad | APROBADO | MENOR: sin prueba de `run` arrancando en `produccion` (a propósito, para no armar clientes reales; cubierto en sqlite). MENOR: mensaje «de una versión anterior» asume que no hay bases viejas en producción → ADR 0066. |
| pruebas | CAMBIOS | 6 mutaciones, 5 muertas. BLOQUEANTE: mover la guarda después de `go cola.Correr` sobrevivía → prueba de orden por AST en `cmd/server/entorno_arca_test.go`. MENOR: estados del outbox → ya cubiertos (PENDIENTE/EN_PROCESO/ERROR/PROCESADO). |

## Ronda 2
(pendiente)
