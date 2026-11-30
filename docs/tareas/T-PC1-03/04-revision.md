# Revisión — T-PC1-03

## Parte (a): base — ronda 1 (2026-11-29)

| Revisor | Veredicto |
| :--- | :--- |
| revisor-alcance | APROBADO |
| revisor-datos | CAMBIOS REQUERIDOS |
| revisor-seguridad | CAMBIOS REQUERIDOS |

| Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- |
| BLOQUEANTE (seguridad) / IMPORTANTE (datos) | Sin `recursive_triggers`, `INSERT OR REPLACE` reescribía auditoría y outbox. | Triggers `*_sin_reemplazo` (BEFORE INSERT) y `CHECK (id > 0)`; prueba con conexión aparte (`migrations/reemplazo_test.go`). |
| IMPORTANTE (datos) | La base aceptaba cualquier texto como fecha. | CHECK GLOB en todas las columnas de fecha, incluida `schema_migraciones`; prueba. |
| IMPORTANTE (datos) | Faltan ADR 0005, versiones en CLAUDE.md y skill. | Se hace en F6, antes del commit de (a). |
| MENOR (datos) | Una migración futura no puede reconstruir tablas padre (`foreign_keys` dentro de la tx). | Anotar en ADR y skill (F6). |
| MENOR (datos) | "Caja PC" usa `strftime`, no `Reloj`. | Anotar en ADR. |
| MENOR (alcance) | Rechazar `-wal`/`-shm` abiertos y enlaces simbólicos va más allá del plan. | Informar al Dueño en el cierre; ADR. |
| MENOR (seguridad) | No se verifica dueño del archivo ni permisos de la carpeta. | Queda para T-PC1-04 o la instalación; ADR. |

### Ronda 2
revisor-datos y revisor-seguridad: **APROBADO**.
- MENOR (seguridad): la prueba ahora verifica que `recursive_triggers` esté apagado. Corregido.
- MENOR (datos): la prueba de fechas ahora exige el patrón completo en cada columna. Corregido.
- MENOR (datos): `INSERT OR IGNORE` por `id` ahora da error en outbox y auditoría. Anotar en ADR y skill; tenerlo en cuenta en (b).
