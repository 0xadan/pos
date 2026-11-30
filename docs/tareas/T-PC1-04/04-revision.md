# Revisión — T-PC1-04

## Parte (a): cifrado y arranque — ronda 1 (2026-11-30)

| Revisor | Veredicto | Hallazgos |
| :--- | :--- | :--- |
| revisor-alcance | APROBADO | 4 MENOR |
| revisor-datos | APROBADO | 1 IMPORTANTE, 2 MENOR |
| revisor-seguridad | APROBADO | 1 IMPORTANTE, 3 MENOR |

| Sev. | Quién | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| IMPORTANTE | seguridad | x/crypto sin ADR 0006 ni versión en CLAUDE.md | Se hace en F6, antes del commit de (a) |
| IMPORTANTE | datos | En (b), `HayDueno` con filtro de bajas podría regenerar la clave | Se corrige: contrato explícito y caso en a32 |
| MENOR | datos | `-wal`/`-shm` sin `pos.db` no se verifican | Se corrige |
| MENOR | seguridad | `DerivarClaveFrase` sin topes | Se corrige |
| MENOR | alcance | `make dev` no ajusta carpetas ya creadas | Se corrige |
| MENOR | alcance | Dos mensajes y la ubicación de a29 sin anotar | Se corrige en la bitácora |
| MENOR | seguridad | Pueden quedar temporales `.clave-datos-*.tmp` (0600) | Se acepta; ADR 0006 |
| MENOR | datos | La base se crea antes de validar la clave | Se acepta (orden del plan); ADR 0006 |
| MENOR | seguridad | En (a) nadie crea el Dueño: la clave se regeneraría | Lo cierra (b); no se usa con datos reales antes |
| MENOR | alcance | `hayDueno` difiere del filtro del plan | Decisión: cuenta también las bajas; ADR 0006 |
| MENOR (ronda 2) | datos | El subcaso de baja no confirmaba la baja | Corregido en main_test.go |

Ronda 2 (2026-11-30): revisor-datos APROBADO.

## Parte (b): Dueño y PIN — ronda 1 (2026-11-30)

| Revisor | Veredicto | Hallazgos |
| :--- | :--- | :--- |
| revisor-alcance | APROBADO | 1 IMPORTANTE, 4 MENOR |
| revisor-datos | APROBADO | 3 MENOR |
| revisor-seguridad | APROBADO | 1 IMPORTANTE, 3 MENOR |

| Sev. | Quién | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| IMPORTANTE | seguridad (y alcance, datos como MENOR) | Un Dueño con `activo = 0` autorizaba | Corregido: `ErrSinDueno`, sin auditoría; `TestDuenoInactivo_NoAutoriza` |
| IMPORTANTE | alcance | Mensajes nuevos y argumento desconocido con código 1, no fijados en el plan | Se muestran al Dueño en la parada de cierre |
| MENOR | datos | Error de `RowsAffected` tapado como "ya configurado" | Corregido |
| MENOR | alcance, seguridad | `hayDueno` y `HayDueno` con nombres parecidos | Corregido: `huboDueno` |
| MENOR | seguridad | El semáforo de Argon2 no mira `ctx` | Se acepta hasta que haya API (AND-1); ADR 0006 |
| MENOR | seguridad | `OperadorID` inexistente: rechazo sin fila de auditoría (el error se devuelve) | Se acepta; ADR 0006 |
| MENOR | datos | b34 no genera contención real entre procesos | Se acepta |
| MENOR | alcance | Argumento desconocido sin prueba automática | Se verifica a mano en F5 |
| MENOR | alcance | Ctrl+C y lectura sin eco sin probar en terminal real | Criterio manual del Dueño (P6) |
| MENOR (ronda 2) | seguridad | Comentarios decían "Dueño activo" | Corregido |

Ronda 2 (2026-11-30): revisor-seguridad APROBADO.
Conocido y no corregido: con el Dueño inactivo y sin PIN (solo editando la base a mano), `dueno-pin` pide el PIN y falla al guardar sin escribir.
