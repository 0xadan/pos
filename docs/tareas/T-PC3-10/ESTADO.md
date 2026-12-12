# Estado — T-PC3-10 Homologación completa y paso a producción

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — esperando aprobación (Parada 1, vuelta 3) |
| Próximo paso | Consultar Dueño delegado + abogado del diablo sobre 02-plan.md; aplicar CAMBIOS si los hay |
| Plan aprobado | no |
| Commit base | 0f4edc8 |
| Etapa | PC-3 |
| Marcas | [Persona] implícito: la corrida real en homologación y los certificados de producción los hace el Dueño (decisión del Dueño real 2026-12-12: todo lo automatizable y cerrar `cerrada salvo [Persona]`, sin tildar). T-PC2-08 cerrada salvo [Persona] no bloquea. |
| Revisores previstos | alcance, pruebas, fiscal, seguridad, datos (a confirmar en F2) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Alcance fijado por el Dueño real (AUTONOMO.md, 2026-12-12): 100 comprobantes con cortes de red simulados contra un WSFE falso con las mismas reglas de idempotencia; guion o comando para correr contra homologación real; lista de pasos para certificados de producción. Nunca ARCA producción ni credenciales reales.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | Claude Code (autónomo) | F0 | 08:31. Rama `tarea/T-PC3-10` desde `main` 0f4edc8. Criterio PC-3 (sección 9): 100 comprobantes en homologación con cortes de red simulados y cero duplicados; luego una semana en producción. |
| 2026-12-12 | Claude Code (autónomo) | F1–F2 | 01-analisis.md y 02-plan.md escritos (6 tandas: cortes, verificador, prueba de 100, Corrida, subcomando `pos-server homologacion`, docs). Riesgo alto. Parada 1 vuelta 1 lanzada. |
| 2026-12-12 | Claude Code (autónomo) | F2 | Vuelta 1: Dueño delegado APROBADO con condiciones (a: TA a la base real con guardas; b: `--condicion-invalida` apagada, sin tocar Validar). Abogado del diablo: 9 hallazgos (misma base homologación/producción, guarda de entorno por shell, servidor levantado, migración de la base real, consultar-antes-de-reintentar no probado, verificador circular, red real en make test, credencial en disco, PIN sin auditoría) → CAMBIOS. Arquitecto revisando 02-plan.md (sugerencia: directorio de homologación propio, sin abrir la base real). |
| 2026-12-12 | Claude Code (autónomo) | F2 | 02-plan.md revisado (subcomando sin abrir la base real: `--dir` propio, `--cert`/`--clave` de homologación con clave efímera, `POS_ARCA=homologacion` obligatorio). Vuelta 2 lanzada (Dueño delegado + abogado del diablo). |
| 2026-12-12 | Claude Code (autónomo) | F2 | Vuelta 2: Dueño delegado APROBADO con 3 condiciones; abogado del diablo 5 hallazgos nuevos. Todo aplicado por el orquestador en 02-plan.md («Cambios de la Parada 1 (vuelta 2)»). Vuelta 3 (última) lanzada. |
