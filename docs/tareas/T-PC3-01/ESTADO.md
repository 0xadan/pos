# Estado — T-PC3-01 CUITs, certificados y WSAA

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tandas 1, 2 y 3 hechas (verde: Vitest 48 y e2e fiscal-cuits 4/4); sigue F4 (revisión) |
| Próximo paso | F4 cerrada (2 rondas, `04-revision.md`). F5 EN CURSO: agente verificador corriendo make test/lint/test-e2e → `05-verificacion.md` (si se cortó, relanzarlo). Después F6 (ADR 0037: explicar AccionConfiguracionCambiada en vez de acciones nuevas; CLAUDE.md Stack/Red con WSAA y `POS_ARCA`; CHANGELOG con «RF-09 parcial: sin tope con vigencia»; nombrar los 2 casos sin nombre de la tanda 3; corregir nota InvalidarTA; anotar tanda 4 en 03-implementacion.md) y F7 con Dueño delegado + merge a main |
| Plan aprobado | sí (Dueño delegado, consulta 3) |
| Commit base | ea07a317161e9e707e4d5aeb75832a6b51977f63 |
| Etapa | PC-3 |
| Marcas | ninguna (T-PC2-08 cerrada salvo [Persona]; cuenta como hecha, no se necesita su resultado) |
| Revisores previstos | revisor-alcance, verificador, revisor-fiscal, revisor-seguridad, revisor-datos, revisor-pruebas (riesgo alto: cripto/migraciones) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño delegado) Se adoptan las 12 recomendaciones de 01-analisis.md (modo autónomo). Riesgo: alto (cripto, migración).

## Notas para otras tareas
- Pendiente para T-PC3-02: InvalidarTA(cuit) ante hora desfasada.
- Tope con vigencia RF-09 → T-PC3-09.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F0 | Rama tarea/T-PC3-01 creada desde main. Límite efectivo T-PC3-10 (AUTONOMO.md). |
| 2026-12-11 | Claude Code (autónomo) | F1-F2 | 01-analisis.md y 02-plan.md escritos; Parada 1 lanzada |
| 2026-12-11 | Claude Code (autónomo) | F2 | Dueño delegado: CAMBIOS (vuelta 1): TA atado al entorno, TestFirmaCMS sin skip en CI, tope RF-09 → T-PC3-09. Incorporados en 02-plan.md. Falta veredicto del abogado del diablo |
| 2026-12-11 | Claude Code (autónomo) | F2 | Abogado del diablo: CAMBIOS (8 puntos), incorporados al plan. Se reconsulta al Dueño delegado (vuelta 2) |
| 2026-12-11 | Claude Code (autónomo) | F2 | Dueño delegado: APROBADO en la 3.ª consulta (tras 2 CAMBIOS y el abogado del diablo). Riesgo alto |
| 2026-12-11 | Claude Code (autónomo) | F3 | Tanda 3 verde: DatosFiscalesCuit.svelte + Cuits/Configuracion; se corrigió el spec e2e (doble clic en el enlace Configuración). Falta F4 |
