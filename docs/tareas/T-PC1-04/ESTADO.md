# Estado — T-PC1-04 Secretos, usuario Dueño y PIN

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | ninguno; sigue T-PC1-05 en otra sesión |
| Plan aprobado | sí (2026-11-30) |
| Commit base | 62aa1dc292d658e12a162d6b72f1aae27b106bff |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, revisor-seguridad, revisor-datos, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- PIN del primer arranque: el servidor crea el Dueño sin PIN y un subcomando por terminal lo pide dos veces, sin eco; sin PIN, las acciones sensibles se rechazan. (Dueño)
- PIN: solo números, de 4 a 8 dígitos. (Dueño)
- La frase no se pide ahora: queda solo la función de derivación; se pide en T-PC1-25. (Dueño)
- Falta la clave de datos con la base ya inicializada: no arranca y sugiere restaurar un backup. (Dueño)
- Huecos 4 y 6 a 15 de 01-analisis.md: criterio recomendado (se confirma al aprobar el plan).
- Problemas P1–P6 del plan de pruebas: criterio del orquestador (se confirma con el plan): costuras sin exportar para uid, aleatoriedad y cálculo de Argon2 (P1, P2); `RequierePIN` dentro de una transacción falla al vencer el contexto (P3); acción vacía y hash dañado dan error sin auditoría (P4); sumar un vector de referencia de Argon2id sin secret/ad (P5); el chequeo de terminal va en el lector real y Ctrl+C se prueba a mano (P6).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-11-30 | Claude Code | F0 | Inicio. Árbol limpio, T-PC1-01 a 03 tildadas, sin bloqueos. |
| 2026-11-30 | Claude Code | F1 | Análisis hecho; 4 preguntas bloqueantes al Dueño. |
| 2026-11-30 | Claude Code | F2 | El Dueño respondió las 4 bloqueantes. Empieza el plan. |
| 2026-11-30 | Claude Code | F2 | Plan y plan de pruebas listos (dos partes); se espera aprobación. |
| 2026-11-30 | Claude Code | F3 | Plan aprobado en dos partes. Empieza la parte (a). |
| 2026-11-30 | Claude Code | F3→F4 | Parte (a) implementada en verde (35 pruebas, make test y lint). Empieza la revisión. |
| 2026-11-30 | Claude Code | F4→F6 | Parte (a) aprobada (2 rondas) y verificada. Pasa a documentación. |
| 2026-11-30 | Claude Code | F7 | Documentada la parte (a); se espera aprobación del commit. |
| 2026-11-30 | Claude Code | F7 | El Dueño aprobó el commit de (a). La tarea no se tilda hasta cerrar (b). |
| 2026-11-30 | Claude Code | F3 | Retomada la parte (b). Árbol limpio, make test en verde. |
| 2026-11-30 | Claude Code | F3 | Pruebas de (b) escritas (39 funciones, rojas). Empieza dev-backend. PIN_DUENO_CONFIGURADO lleva entidad=usuario y entidad_id=Dueño. |
| 2026-11-30 | Claude Code | F3→F4 | Parte (b) implementada en verde (39 funciones, make test, lint y -race). Empieza la revisión. |
| 2026-11-30 | Claude Code | F4→F5 | Parte (b) aprobada (2 rondas). Empieza la verificación. |
| 2026-11-30 | Claude Code | F5→F7 | Parte (b) verificada y documentada; se espera aprobación del commit. |
| 2026-11-30 | Claude Code | F7 | El Dueño aprobó los 3 puntos y el commit de (b). Tarea tildada y cerrada. |
