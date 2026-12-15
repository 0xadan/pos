# Pantallas pendientes (modo «backend primero»)

Cada tarea que cierra su backend en modo `backend` (`.agents/ORQUESTADOR.md` §12) deja acá lo que falta en pantalla. Es la entrada para el diseño en Claude Design y, después, para `dev-frontend`. El contrato de cada ruta está en `docs/tareas/<ID>/02-plan.md` → «Contrato de la API».

**Primero el diseño, después el código** (§12.3): cada pantalla se dibuja en estilo Mostrador (`modo: diseno`), el Dueño la aprueba o pide cambios con `/pos:disenar`, y recién entonces se programa (`modo: frontend`). El estado del diseño está en la fila `Diseño` del `ESTADO.md` de cada tarea.

Una entrada por tarea, siempre con este formato (se agregan al final; dos carriles a la vez no chocan):

```
## <ID> — <título>
- Pantalla o sección: dónde va (pantalla nueva, sección de una existente, modal de la caja).
- Rutas: `MÉTODO /api/...` que usa.
- Teclas: atajos nuevos para `config/atajos.json` y la ayuda `H` (o «ninguna»).
- Falta probar en pantalla: escenarios `@PC-n` y CP que necesitan Vitest o Playwright.
- Notas para el diseño: estados (vacío, sin red, error), textos, lo que el Dueño ve.
```

## T-PC4-03 — Backup a Google Drive
- Pantalla o sección: sección «Backup en Google Drive» dentro de Configuración (`components/configuracion/BackupDrive.svelte`, montada en `views/Configuracion.svelte`).
- Rutas: `GET /api/backups`, `POST /api/backups/{id}/reintentar`, `GET /api/backups/drive`, `POST /api/backups/drive/conectar`, `POST /api/backups/drive/conectar/cancelar`, `POST /api/backups/drive/desconectar`.
- Teclas: ninguna.
- Falta probar en pantalla: escenario `@PC-4` «Backup del Cierre Z en Drive» y CP-19, con Playwright `configuracion-backup-drive.spec.ts` (`POS_DRIVE=falso`): conectar con PIN, ver el código y la URL, «Conectada», Z con frase y backup «Subido», Z sin red y backup «Pendiente».
- Notas para el diseño: estados Desconectada, Esperando autorización (código grande y URL), Conectada, y error; cada backup con su estado (Pendiente, Subiendo, Subido, Falló) y el botón Reintentar. Conectar y desconectar piden PIN.
