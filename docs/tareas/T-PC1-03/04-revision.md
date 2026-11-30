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

## Parte (b): cola y auditoría — ronda 1 (2026-11-30)

| Revisor | Veredicto |
| :--- | :--- |
| revisor-alcance | APROBADO |
| revisor-datos | CAMBIOS REQUERIDOS |
| revisor-seguridad | CAMBIOS REQUERIDOS |
| revisor-pagos | CAMBIOS REQUERIDOS |

| Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- |
| IMPORTANTE (datos, pagos) | Si falla Tx2 o el registro de la falla, el evento queda EN_PROCESO hasta reiniciar. | Corregir en F3, con prueba. |
| IMPORTANTE (seguridad, pagos) | Pánico en `Preparar`/`Aplicar` tira el proceso y se repite al arrancar. | Corregir en F3, con pruebas de los tres pánicos. |
| IMPORTANTE (seguridad) | `RedactarTexto` no redacta la query de URLs con esquema. | Corregir en F3, con prueba. |
| IMPORTANTE (seguridad) | `EsSensible` no reconoce `contraseña`, `private_key`, `pass`, `passwd`, `pwd`, `cookie`, `session` ni claves con espacios. | Corregir en F3, con prueba. |
| IMPORTANTE (pagos) | `clave_idempotencia` cae como sensible en payload y auditoría. | Sin cambio de código: el payload lleva `intento_id` y la clave se lee del intento. Anotar en skill y ADR. |
| IMPORTANTE (pagos) | ADR 0005 y CHANGELOG sin la parte (b); falta anotar el orden por CUIT+PV. | F6: cerrar el ADR y dejar la cola con orden estricto para un ADR de PC-3. |
| MENOR (datos, pagos) | `SeguirEn` < 1 ms gira en bucle; reloj leído dos veces. | Corregir en F3. |
| MENOR (datos) | Auditoría guarda `null` como detalle y acepta `Entidad` vacía. | Corregir en F3. |
| MENOR (seguridad) | Errores van a slog sin `RedactarTexto`. | Corregir en F3 si es simple. |
| MENOR (pagos) | Un corte por apagado cuenta como intento. | Anotar en ADR. |
| MENOR (alcance) | Recuperación de pánico sin prueba. | Cubierto por la corrección. |
| MENOR (alcance) | ADR, CHANGELOG y commit base. | Commit base corregido; el resto en F6. |

### Parte (b): ronda 2
revisor-datos, revisor-seguridad y revisor-pagos: **APROBADO**.

| Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- |
| MENOR (seguridad) | `RedactarTexto` no redactaba `contraseña=` en texto libre (la ñ cortaba la clave). | Corregido por el orquestador, con prueba que falló primero. |
| MENOR (seguridad) | Límites de la heurística: `Cookie: a=…; b=…`, `pin=[…]`, comilla sin cerrar. | F6: anotar en ADR como límite conocido. |
| MENOR (datos, pagos) | La skill no dice el piso de `SeguirEn`, la falla de Tx2 ni las fallas en memoria; justifica mal la clave idempotente fuera del payload. | F6: corregir skill y regenerar. |
| MENOR (datos, pagos) | Con una falla sin anotar y la base sin escribir, no se entrega ningún evento. | F6: anotar en ADR (a tener en cuenta en PC-3). |
