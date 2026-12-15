# Implementación — T-PC5-09

Hecho según `02-plan.md`, en modo backend (sin `frontend/`). Desvíos:
- La prueba hostil de Gemini quedó en `gemini/boleta_hostil_test.go` (el plan decía `hostiles_test.go`).
- La carpeta `boletas/` se crea al guardar la primera foto (no al arrancar): `TestRunNoCreaCarpetas` lo exige.
- Migraciones `0040`–`0043_provisoria.sql`: relleno local sin commitear (el runner no admite huecos); se borran antes del merge. La tarea espera 0041–0043 de otras tareas.
