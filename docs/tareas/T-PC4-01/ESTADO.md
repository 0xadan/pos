# Estado — T-PC4-01 Etiquetas de balanza y exportación de PLU

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (F7, aprobada por el Dueño) |
| Próximo paso | ninguno |
| Plan aprobado | sí (Dueño, 2026-12-12) |
| Commit base | 63237e9a56f1da08e46c5f03970940430f85a347 |
| Etapa | PC-4 |
| Marcas | ninguna (sin [Persona] ni [Bloquea] en la entrada del plan) |
| Revisores previstos | revisor-alcance, revisor-dinero, revisor-datos, revisor-caja, revisor-pruebas, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Dueño (2026-12-12): (1,2) CSV genérico `;` UTF-8 con PLU, nombre, precio/kg, tipo=pesable, golden y versión de formato; (3,4,5) carpeta configurable (clave nueva en config/, default `<datos>/balanza/plu.csv`), archivo completo vía outbox ante cambio de PLU/nombre/precio/activo, aumento masivo agrupado, botón «Exportar ahora»; (6) dígito verificador inválido = rechazo con aviso; (11) gana el producto si el EAN existe exacto en CODIGO_BARRA (se aparta de RN-20 literal → proponer ajuste al maestro). Resto: recomendaciones del análisis.
- Tanda 1: mensaje único «La etiqueta de la balanza no trae el valor.» aceptado (no se distingue importe/peso).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | Claude Code | F0 | Inicio; git limpio, sin dependencias abiertas |
| 2026-12-12 | Claude Code | F1 | 01-analisis.md listo; preguntas bloqueantes 1,2,3,4,6,11 |
| 2026-12-12 | Claude Code | F2 | 02-plan.md (arquitecto + qa-pruebas); status HTTP de etiqueta inválida = 400. Esperando aprobación |
| 2026-12-12 | Claude Code | F2 | Plan aprobado por el Dueño |
| 2026-12-12 | Claude Code | F3 | Tanda 1 (dominio, flags, outbox) en verde |
| 2026-12-12 | Claude Code | F3 | Tanda 2 (servicio, exportación PLU, outbox) en verde |
| 2026-12-12 | Claude Code | F3 | Tanda 3 en verde (Go, Vitest, 3 e2e propios). Pasa a F4 |
| 2026-12-12 | Claude Code | F4 | Ronda 1: B1 e I1-I5 resueltos (2 pruebas ajustadas por error evidente; dentroDe renombrada a rutaBajoDir); pesables más grandes en el ticket (pedido del Dueño). Pasa a F5 |
| 2026-12-12 | Claude Code | F5-F6 | e2e completo 219 verdes, guardarraíles 0 errores; docs (CHANGELOG, ADR 0050, propuesta 0035, CLAUDE.md) listas |
| 2026-12-12 | Claude Code | F7 | Cierre aprobado por el Dueño; commit hecho |
