# Estado — T-PC3-02 Cliente WSFEv1 en homologación

| Campo | Valor |
| :--- | :--- |
| Fase actual | F4 — ronda 2 (fiscal y pruebas re-revisan) |
| Próximo paso | Consolidar 04-revision.md; F5 verificador (make test/lint); F6 documentador (ADR 0038, CLAUDE.md Stack+Red, CHANGELOG, 06-cierre); Parada 2 con Dueño delegado; merge a main; AUTONOMO.md |
| Plan aprobado | sí (Dueño delegado, vuelta 2) |
| Commit base | 378b59d90d522b09de984432af0b590d6689d5c1 |
| Etapa | PC-3 |
| Marcas | ninguna (T-PC2-08 cerrada salvo [Persona]; cuenta como hecha) |
| Riesgo | alto (fiscal) — abogado del diablo en Parada 1; revisor-pruebas en F4 |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño delegado) Plan aprobado en la 2.ª consulta tras CAMBIOS del abogado del diablo (7 puntos, incorporados). Precisiones para F3: el falso devuelve ErrFaltaCondicionIVA sin condición (10245 solo con perilla Rechazar); agregar caso Resultado=R por fecha (RN-19) en TestFECAESolicitar_Respuestas; no absorber otros menores de T-PC3-01.

## Notas heredadas de T-PC3-01
- Menores diferidos a esta tarea: ver `docs/tareas/T-PC3-01/ESTADO.md` (InvalidarTA en puerto WSAA, TA de respaldo sin huella, error SQL de LeerTA, 409 para certificado vencido).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F0 | Rama creada. Límite efectivo T-PC3-10 (AUTONOMO.md). |
| 2026-12-11 | Claude Code (autónomo) | F1-F2 | Análisis, investigación WSFEv1, plan; Parada 1: CAMBIOS (abogado) → APROBADO v2 |
| 2026-12-11 | Claude Code (autónomo) | F3-F4 | 3 tandas verdes; F4 ronda 1: alcance (ADR/CHANGELOG = F6, ConWSFE sin cablear = desvío → T-PC3-03), fiscal (4 importantes), pruebas (6 mutantes vivos) corregidos. Decisión orquestador: Resultado=R con correspondencia → siempre RechazoARCA. Ronda 2 lanzada |
