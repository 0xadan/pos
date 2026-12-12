# Estado — T-PC3-10 Homologación completa y paso a producción

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación |
| Próximo paso | En paralelo: dev-backend tanda C (`cmd/server/homologacion.go` + `main.go`) y documentador (ADR 0049, persona.md, runbook, CHANGELOG, CLAUDE.md, ideas, AUTONOMO «Para el Dueño», 06-cierre). Si se corta: `git status` y relanzar el que falte. Luego `make test` + `make lint`, F4 (alcance, fiscal, seguridad, datos, pruebas). |
| Plan aprobado | sí (Dueño delegado, vuelta 3) |
| Commit base | 0f4edc8 |
| Etapa | PC-3 |
| Marcas | [Persona] implícito: la corrida real en homologación y los certificados de producción los hace el Dueño (decisión del Dueño real 2026-12-12: todo lo automatizable y cerrar `cerrada salvo [Persona]`, sin tildar). T-PC2-08 cerrada salvo [Persona] no bloquea. |
| Revisores previstos | alcance, verificador, fiscal, seguridad, datos, pruebas. Riesgo: alto |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Subcomando `pos-server homologacion` que nunca abre la base del local (directorio propio, cert de homologación por archivo, clave efímera), sin PIN ni auditoría (Dueño delegado, ADR 0049 a escribir).
- Base limpia obligatoria antes de `POS_ARCA=produccion` (Dueño delegado): el tope suma por CUIT sin mirar PV.
- `--condicion-invalida` apagada por defecto, sin tocar `Validar` (Dueño delegado).
- Alcance fijado por el Dueño real (AUTONOMO.md, 2026-12-12): 100 comprobantes con cortes de red simulados contra un WSFE falso con las mismas reglas de idempotencia; guion o comando para correr contra homologación real; lista de pasos para certificados de producción. Nunca ARCA producción ni credenciales reales.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | Claude Code (autónomo) | F0 | 08:31. Rama `tarea/T-PC3-10` desde `main` 0f4edc8. Criterio PC-3 (sección 9): 100 comprobantes en homologación con cortes de red simulados y cero duplicados; luego una semana en producción. |
| 2026-12-12 | Claude Code (autónomo) | F1–F2 | 01-analisis.md y 02-plan.md escritos (6 tandas: cortes, verificador, prueba de 100, Corrida, subcomando `pos-server homologacion`, docs). Riesgo alto. Parada 1 vuelta 1 lanzada. |
| 2026-12-12 | Claude Code (autónomo) | F2 | Vuelta 1: Dueño delegado APROBADO con condiciones (a: TA a la base real con guardas; b: `--condicion-invalida` apagada, sin tocar Validar). Abogado del diablo: 9 hallazgos (misma base homologación/producción, guarda de entorno por shell, servidor levantado, migración de la base real, consultar-antes-de-reintentar no probado, verificador circular, red real en make test, credencial en disco, PIN sin auditoría) → CAMBIOS. Arquitecto revisando 02-plan.md (sugerencia: directorio de homologación propio, sin abrir la base real). |
| 2026-12-12 | Claude Code (autónomo) | F2 | 02-plan.md revisado (subcomando sin abrir la base real: `--dir` propio, `--cert`/`--clave` de homologación con clave efímera, `POS_ARCA=homologacion` obligatorio). Vuelta 2 lanzada (Dueño delegado + abogado del diablo). |
| 2026-12-12 | Claude Code (autónomo) | F2 | Vuelta 2: Dueño delegado APROBADO con 3 condiciones; abogado del diablo 5 hallazgos nuevos. Todo aplicado por el orquestador en 02-plan.md («Cambios de la Parada 1 (vuelta 2)»). Vuelta 3 (última) lanzada. |
| 2026-12-12 | Claude Code (autónomo) | F2 | Vuelta 3: APROBADO por el Dueño delegado; abogado del diablo: 5 resueltos + N1/N2 no bloqueantes → condiciones de F3 en 02-plan.md. Tandas de F3 agrupadas: A (1+2), B (3+4), C (5); la 6 (docs) en F6. |
| 2026-12-12 | Claude Code (autónomo) | F3 | Tanda A: pruebas rojas commiteadas (c6013e9); dev-backend implementando. |
| 2026-12-12 | Claude Code (autónomo) | F3 | Tanda A en verde (df02f01). Ojo para revisor-datos: la siembra quita y restituye el trigger `comprobante_fiscal_nc_alta` dentro de su transacción (solo base de homologación). Tanda B: qa lanzado. |
| 2026-12-12 | Claude Code (autónomo) | F3 | Tanda B: pruebas commiteadas (ab59b85; la de 100 pasa en 2,8 s y mata el mutante «reenvía sin consultar»). Lanzados en paralelo dev tanda B y qa tanda C. |
| 2026-12-12 | Claude Code (autónomo) | F3 | Tanda B verde y tanda C roja commiteadas (394860c). Lanzados dev tanda C y documentador (F6 adelantada). |
