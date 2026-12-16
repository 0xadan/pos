# Estado — T-PC4-03 Backup a Google Drive

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada salvo [Frontend] (backend hecho y verificado; la pantalla está en `docs/tareas/FRONTEND-PENDIENTE.md`) y [Persona] (app de Google Cloud) |
| Diseño | aprobado (Dueño, 2026-12-15) — 11 artboards en ../pos-rediseno/bocetos/T-PC4-03/ |
| Próximo paso | Cuando el Dueño abra la fase de frontend: `BackupDrive.svelte` en Configuración con el diseño de Claude Design, Vitest, e2e con `POS_DRIVE=falso`, revisores caja/alcance, cierre y tilde. |
| Plan aprobado | sí (Dueño, 2026-12-12): partición en (a) backend y (b) frontend+cierre; (b) espera a T-DIS-01; commits por ruta; sin make test-e2e mientras la otra sesión pueda correrlo |
| Commit base | 157d58be4ac56675759a8f17281df1e1d5868717 |
| Etapa | PC-4 |
| Marcas | posible [Persona]: crear la app de Google Cloud (modo producción, drive.file) y autorizar la cuenta / [Bloquea]: ninguna declarada en el plan |
| Revisores previstos | revisor-alcance, revisor-seguridad, revisor-datos, revisor-pruebas, verificador |

## Preguntas abiertas
- Árbol sucio por T-DIS-01 (tanda 3 sin commitear: ModalCobro, cobro/, lib/) y T-PC4-02 sin empezar. No hay dependencia declarada; se hace commit solo de los archivos de esta tarea.

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | Claude Code | F0 | Inicio. Leídos CLAUDE.md, plan, RF-25, RN-07, CP-19, HU-06 y ADR 0026 (Drive quedó fuera de PC-1) |
| 2026-12-12 | Claude Code | F1-F2 | Análisis, investigación Drive y plan (técnico + pruebas) hechos |
| 2026-12-12 | Claude Code | F2 | Plan aprobado por el Dueño con partición (a)/(b) |
| 2026-12-12 | Claude Code | F3 | Tandas A y B verdes; tanda C: pruebas rojas escritas, C1 (migración, repo, falso, registro, config, Z sin frase) en implementación. Dueño ordenó modo autónomo (AUTONOMO.md → ACTIVO, límite T-PC4-03); sin ramas por la sesión paralela de T-DIS-01 |
| 2026-12-12 | Claude Code (autónomo) | F3-F6 | Parte (a) backend: 3 commits (453ca2e, 1db97a7, 9241821), revisión 2 rondas sin bloqueantes, make test y make lint verdes, doc (ADR 0051, propuesta 0036, persona.md, CHANGELOG, CLAUDE.md). Parte (b) bloqueada por dependencia con T-DIS-01 (acordado con el Dueño). Sin tildar en el plan |
| 2026-12-14 | Claude Code | — | T-DIS-01 está tildada: la parte (b) ya no espera. No toca la caja (Configuración); puede ir en un carril propio mientras sigue T-DIS-05. |
| 2026-12-14 | Claude Code | — | Modo «backend primero» (decisión del Dueño): la tarea queda `cerrada salvo [Frontend]`; cuenta como hecha para la cola en modo backend. |
