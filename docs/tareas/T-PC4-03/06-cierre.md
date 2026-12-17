# Cierre — T-PC4-03 (parte b, pantalla) — cerrada salvo [Persona]

La pantalla queda hecha. La tarea no se tilda en el plan: sigue pendiente el paso [Persona] (crear la app de Google Cloud y autorizar la cuenta real, `persona.md`).

## Qué se hizo
- Sección «Backup» en Configuración, antes de «Opciones» (61da2662 plan, a8c6c1a5 lógica y cliente, 7305a047 sección y e2e, e8703d4c ronda 1).
- 11 estados comparados contra los dibujos de Almacén (`04b-comparacion.md`); diferencias para el Dueño en `04-revision.md` (b6).
- Pruebas: Vitest 3784 (62 nuevas de backups: 55 + 7), `configuracion-backup-drive.spec.ts` 4/4 (+1 de capturas, omitida sin variable), Go 105 paquetes, lint limpio; e2e completa 458/3/2 con 3 intermitentes ajenas que pasan al reintento (`05-verificacion.md`).
- Sin teclas nuevas, sin cambios en backend ni en el maestro. CHANGELOG (parte b) y `FRONTEND-PENDIENTE.md` marcado como programado.

## Para el Dueño
- Fila de backup sin frase («✕ Sin backup» + «Turno N») y aviso de código vencido: no tenían dibujo; se resolvieron sin texto nuevo.
- Tras «Google no aceptó esos datos» el secreto se borra del campo (seguridad); el dibujo lo mostraba con puntos.

## Mensaje de commit
T-PC4-03: cierre de la pantalla de Backup en Google Drive

# Cierre — T-PC4-03 (parte a, backend) — PARCIAL

La tarea sigue abierta: falta la parte (b) (pantalla de Configuración, e2e y aviso de RF-75). Esta parte no tilda la tarea en el plan.

## Qué se hizo
- Parte (a) backend en 453ca2e (puertos, adaptadores `google` y `falso`, cola `backup_subida`, servicio, API, cableado), 1db97a7 y 9241821 (rondas 1 y 2 de la revisión).
- ADR 0051 (`docs/decisiones/0051-backup-google-drive.md`): device flow, secretos con AAD, cola propia, ID remoto, backoff, REAUTORIZAR, PIN de Conectar, carpeta fuera de la tx, `Deps.InvalidarToken`, migraciones 0033 y 0034, `backup_subida` no es una máquina de 7.4.
- Propuesta 0036 (`docs/propuestas/0036-modelo-backup-drive.md`): tablas `BACKUP`, `BACKUP_SUBIDA` y `DRIVE_CONEXION` en 7.2, y aclaración en 7.4. El maestro no se editó.
- `CLAUDE.md` (Stack/Backend, Red, Pruebas, `make dev`) y `AGENTS.md` regenerado con `scripts/agentes/generar.py`.
- Guía [Persona] (`docs/tareas/T-PC4-03/persona.md`), sin credenciales.
- CHANGELOG, `docs/ideas.md` (retención en Drive; reencolar CREADOs y tope de intentos) y los índices de decisiones y propuestas.
- `03-implementacion.md` compactado a 41 líneas y corregido: la migración 0034 se agregó en la ronda 1; 0033 no se editó.
- Revisión de skills: `grep` en `.agents/skills/` y `.agents/roles/` no encontró contradicciones con la decisión; no se cambió nada.
- Pruebas: `go test` de `backups`, `contabilidad`, `shared/config`, `migrations` y `cmd/server` en verde. No se cambió código en esta documentación.

## Qué quedó fuera
- Parte (b): pantalla de Configuración, lista de backups con su estado, botón «Reintentar» en la UI, e2e con `POS_DRIVE=falso` y aviso de RF-75.
- Decisiones a revisar (ADR 0051): PIN solo al empezar Conectar (decisión 3); backup CREADO con Drive desconectada no se reencola (decisión 13); reintentar sin PIN (decisión 4); sin tope de intentos (decisión 8).
- Propuesta 0036 pendiente de aprobación del Dueño.
- Revisión pendiente de los diferidos de 04-revision.md («carpeta tras reconectar bloquea con subida larga», `time.Now()` en `Retry-After`).

## Nota para T-PC4-04
Un Z con Drive desconectada **no crea fila de subida**. La pantalla tiene que distinguir «sin Drive» (estado de la conexión) de «pendiente» (fila PENDIENTE). No puede deducir el estado de Drive a partir de la subida. Ver ADR 0051, decisión 13.

## Entrada de CHANGELOG
```markdown
- T-PC4-03 (parte a): el backup del Cierre Z ya tiene lo necesario para subirse a Google Drive, en una carpeta «POS Backups». Una vez conectada la cuenta, cada Z con internet sube solo el archivo cifrado; sin internet queda pendiente y sale al volver la red. Por ahora no se sube nada: la conexión se hace desde Configuración, y esa pantalla llega en la segunda parte de esta tarea.
```

## Mensaje de commit propuesto
```text
T-PC4-03: backup a Google Drive, parte (a) con ADR 0051 y propuesta 0036
```

## Pasos [Persona]
- Ver `docs/tareas/T-PC4-03/persona.md`. Los pasos 1 a 4 (proyecto de Google Cloud, pantalla de consentimiento, API de Drive y cliente OAuth) se pueden hacer ya. Los pasos 5 a 8 esperan la parte (b).

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
