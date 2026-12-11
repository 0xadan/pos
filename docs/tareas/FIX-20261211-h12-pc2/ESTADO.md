# Estado — Corrección H12 de PC-2 (auditoría `AUDITORIA-PC-2.md`)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Mergeada. Sigue: importantes del cajero (incluye H12e) |
| Rama | `corregir/pc-2-3` |
| Commit base | `27c28bd` |
| Riesgo | alto (cobros, auditoría) |
| Alcance | (a) bucle `cubierto > total` en `cobro_transferencia.go`; (b) vínculo fallido sin auditoría; (c) tope de reintentos en `cancelarYConsultarPoint`; (d) 401/403 de MP = token rechazado y poller de caja sin más consultas. (e) `ConexionMP.svelte` `.catch(() => [])` queda para la corrección de importantes del cajero (frontend) salvo que sea trivial |

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | autónomo | F0 | Rama creada. |
| 2026-12-11 | revisor-pagos | F4 | 0 bloqueantes; 1 importante (contador de cancelaciones Point compartido con el cajero) corregido; menor (motivo propio en auditoría) corregido. `make test` y `make lint` ok (71 paquetes Go). Cierre aprobado por criterio del autónomo (corrección chica, sin cambios visibles de datos). |
- Decisiones (Dueño delegado no consultado: sin duda de negocio): (a) conservador, a revisar sin cobrar; (c) tope 10 propio; (d) mensaje por campo `mensaje` existente. Sin prueba específica del reinicio del contador de (c).
