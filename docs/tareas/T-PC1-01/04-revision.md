# Revisión — T-PC1-01

Revisores: revisor-alcance (APROBADO), revisor-seguridad (CAMBIOS REQUERIDOS → APROBADO en ronda 2).

| Nivel | Hallazgo | Resolución |
| :--- | :--- | :--- |
| IMPORTANTE | Filtro de logs sin `sign`, `credencial`, `credenciales` | Corregido, con pruebas |
| IMPORTANTE | `mp_api_key`, `x_api_key`, `accessToken` salían sin redactar | Corregido, con pruebas (api+key y camelCase) |
| MENOR | `go.sum` sin ordenar | `go mod tidy` |
| MENOR | Desvíos sin resolver en 03 | Aceptados |
| MENOR | `backend/migrations/` no existe | Anotar en ADR 0003 (llega en T-PC1-03) |
| MENOR | `.gitignore` sin `secretos/` | Corregido; patrón de backups cuando se defina |
| MENOR | Sin validación de `Host`/`Origin` (DNS rebinding) | Deuda: anotar en ADR 0003 (F6), antes de la primera ruta con efectos (T-PC1-03/04) |

Correcciones de la ronda 1 hechas por el orquestador (modo secuencial).
