# Estado — T-PC1-20 Productos y etiquetas

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | ninguno (pasos [Persona] opcionales) |
| Plan aprobado | sí (2026-12-06) |
| Commit base | ebdf3765911820dda7fb4ab5da7848c698ead327 |
| Etapa | PC-1 |
| Marcas | ninguna ([Persona]: ninguna; [Bloquea]: ninguna) |
| Revisores previstos | revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-caja, revisor-seguridad (a confirmar) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Plan aprobado por el Dueño; margen de categoría = recargo sobre el costo: precio = costo × (1 + margen_objetivo_pb/10000), redondeado hacia arriba (RF-40).
- Dueño (2026-12-06): 1=Open Food Facts; 3=Productos y 'Crear producto ahora' (timeout 3 s); 4=Alt+E abre modal de cola de etiquetas; 5=cambio manual de precio también encola etiqueta; 6=aumento toca unitario y /kg (no libre, costo ni pack; pack se avisa en vista previa); 9=costo+margen opcional en esta tarea.
- Huecos no bloqueantes (2,7,8,10-15): se toman las recomendaciones del análisis (8: opción b, filtros combinables con vista previa); se muestran en el plan.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-06 | Claude Code | F0 | Inicio. T-PC1-19 commiteada (ebdf376). git status: solo untracked ajenos (binarios server, propuesta plan-respaldo-ia-agy, CSV StarPOS) |
| 2026-12-06 | Claude Code / analista-requisitos | F1 | 01-analisis.md listo; parada por huecos bloqueantes |
| 2026-12-06 | Claude Code | F1 | Dueño respondió huecos bloqueantes; pasa a F2 |
| 2026-12-06 | Claude Code | F2 | 01b-api-ean.md y 02-plan.md listos; PARADA 1 |
| 2026-12-06 | Claude Code | F2→F3 | Plan aprobado; arranca tanda A |
| 2026-12-06 | Claude Code | F3 | Tanda A en verde (805 Go, 1200 Vitest, lint) |
| 2026-12-06 | Claude Code | F3 | Tanda B en verde (840 Go, lint ok). Desvíos de dev-backend aceptados (EAN unitario en etiqueta, sin encolar de baja/libre, etc.) |
| 2026-12-06 | Claude Code | F3 | Backend de tanda C listo (codigos + filtros). Pendiente para F4: marca/texto sin distinguir mayúsculas solo ASCII en SQL vs EqualFold en aumento (inconsistencia con Ñ/acentos) |
| 2026-12-06 | Claude Code | F3 | Tanda C en verde (Vitest 1288, lint ok). ADR y CHANGELOG pasan a F6 |
| 2026-12-06 | Claude Code | F3→F4 | Tanda D en verde (Vitest 1296, go 844, e2e 108/108, lint ok). Arranca F4 |
| 2026-12-06 | Claude Code | F4 | Ronda 1 cerrada: sin bloqueantes; IMPORTANTES y menores corregidos y re-revisados (caja, seguridad OK). Pasa a F5. Nota: caja-espera.spec.ts:300 falló una vez bajo carga (pasó 3/3 sola y en segunda corrida) |
| 2026-12-06 | Claude Code | F5 | Verificación OK (Go 4173, Vitest 1301, e2e 109/109, lint 0). Aviso de guardarraíl resuelto con cita RF-12 |
| 2026-12-06 | Claude Code | F6 | Docs listas (CHANGELOG, ADR 0021, propuesta 0012, CLAUDE.md). PARADA 2 |
| 2026-12-06 | Claude Code | F7 | Tarea tildada y commiteada |
