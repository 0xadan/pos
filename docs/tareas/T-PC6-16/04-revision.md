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

## Ronda 2 (sobre fcca652, solo el diff de la corrección)
| Revisor | Veredicto | Notas |
| :--- | :--- | :--- |
| fiscal | resuelto | IMPORTANTE y MENOR de la ronda 1 resueltos; la corrección no rompe nada fiscal. Dos MENOR en el ADR 0066 («Límites» decía que los cobros sin facturar no frenan; nota vieja de «hasta que entre») → corregidos, y el runbook alineado (tercer `SELECT`). |
| pruebas | resuelto | Mutación 6 (guarda después de `go cola.Correr`) ahora muere (5 errores en `TestArranque_OrdenVerificacionEntornoARCA`); mutaciones 7 (`ARevisar`) y 8 (`Timeout`) mueren. MENOR: la prueba de orden es por AST (avisa si no encuentra las llamadas). |

Sin BLOQUEANTE ni IMPORTANTE abiertos.
