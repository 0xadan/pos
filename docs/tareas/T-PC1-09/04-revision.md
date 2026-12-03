# Revisión — T-PC1-09 (ronda 1, 2026-12-02)

| Revisor | Veredicto |
| :--- | :--- |
| revisor-alcance | APROBADO (1 IMPORTANTE documental) |
| revisor-dinero | APROBADO |
| revisor-seguridad | APROBADO (1 IMPORTANTE documental) |
| revisor-caja | CAMBIOS REQUERIDOS |
| revisor-datos | CAMBIOS REQUERIDOS |

## Hallazgos y resolución
| Sev. | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| IMPORTANTE | caja | El campo del modal pierde el foco al tocar fuera o tras un error | Vuelve a F3 (`dev-frontend`) |
| MENOR | caja | Esc/Cancelar cierran el modal con el POST en vuelo | Se corrige |
| MENOR | caja | «La caja ya está abierta.» queda fijo | Se corrige |
| MENOR | caja | Estado de error sin tecla para reintentar | Se corrige |
| MENOR | caja | «Confirmar» no muestra su tecla | Se corrige |
| IMPORTANTE | alcance | Desvíos visibles sin aprobar (pantalla de error, formato de hora) | Se muestran al Dueño en la Parada 2 |
| IMPORTANTE | seguridad | Faltan ADR 0011, propuesta 0003 y CHANGELOG | F6 |
| MENOR | dinero | Guarda anti-float solo en `shared/dinero` | Anotado, tarea futura |
| MENOR | dinero | Go redondea y TS rechaza más de 2 decimales | Anotado; el endpoint recibe un entero |
| MENOR | alcance | Archivos fuera de la tabla del plan | Justificados, sin cambios |
| IMPORTANTE | datos | `INSERT OR REPLACE` con id nuevo y `ABIERTO` borra el turno abierto si falta `recursive_triggers` | Vuelve a F3 (`dev-backend`) |
| IMPORTANTE | datos | `caja_turno_mas_usado` reemplazable por rowid | Vuelve a F3 (`WITHOUT ROWID`) |
| IMPORTANTE | datos | Faltan ADR 0011 y propuesta 0003 | F6 |
| MENOR | datos | Unicidad detectada por texto del driver | Se corrige con mensaje propio del trigger |
| MENOR | datos | `MasUsados` lee en dos consultas | Se corrige si es barato; si no, nota para T-PC1-18 |
| MENOR | datos | `fecha_hora` de auditoría lee el reloj aparte | Se acepta |

## Notas para tareas siguientes
- T-PC1-11: en el modal de fondo fijo la lectura del lector se tiene que ignorar con sonido (RN-15); hoy un EAN-8 entraría como importe válido.

## Ronda 2
- revisor-caja: APROBADO (los cinco hallazgos resueltos). Observación para el Dueño: probar el foco táctil en la PC del local (Tauri/WebKitGTK; la prueba corre en Chromium).
- revisor-datos: APROBADO. Pendiente para F6: ADR 0011 debe cubrir `WITHOUT ROWID`, `created_at`, el `RAISE` «ya hay un turno ABIERTO» y `Base.EnLectura`.

Sin bloqueantes ni importantes de código abiertos.
