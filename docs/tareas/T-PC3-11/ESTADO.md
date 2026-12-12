# Estado — T-PC3-11 Facturación automática de cobros recibidos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 cerrada — plan aprobado (vuelta 3). Sigue F3 |
| Próximo paso | F3: qa-pruebas lanzados (backend → 03-pruebas.md, frontend → 03-pruebas-frontend.md). Si existen y no hay commit, revisar que estén rojas, commitear y lanzar dev-backend y dev-frontend en paralelo; luego F4 |
| Plan aprobado | sí (Dueño delegado, vuelta 3) |
| Commit base | 3665602 |
| Etapa | PC-3 |
| Marcas | ninguna (depende de T-PC2-09 cobros recibidos, T-PC2-07 vínculo, T-PC3-04 política, T-PC3-07 NC) |
| Revisores previstos | alcance, pruebas, fiscal, pagos, datos, dinero, seguridad, caja |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Hueco 11: pausa = no sale nada, ni lo ya encolado (Dueño delegado).
- Vínculo de un cobro `AFacturar` sin `pago_id` conserva el estado (Dueño delegado).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | Claude Code (autónomo) | F0 | Rama `tarea/T-PC3-11` desde `main` 3665602. Arrastres: no facturar cobros ya vinculados (ADR 0035), T-PC2-08 cerrada salvo [Persona] no bloquea. |
| 2026-12-12 | Claude Code (autónomo) | F2 | Parada 1 vuelta 1: Dueño delegado = CAMBIOS (6) y abogado del diablo = 6 hallazgos; aplicados en 02-plan.md «Cambios de la Parada 1». Hueco 11 = opción b (Dueño delegado). Falta vuelta 2. |
| 2026-12-12 | Claude Code (autónomo) | F2 | Vuelta 2: CAMBIOS (vínculo de AFacturar, NC trigger 0026, receptor); aplicados en 02-plan.md. Falta vuelta 3 (la 3.ª consulta ya fue norma en PC3-01/05/07). |
| 2026-12-12 | Claude Code (autónomo) | F2 | Vuelta 3: APROBADO por el Dueño delegado (+2 precisiones para F3). Riesgo alto. Sigue F3. |
| 2026-12-12 | Claude Code (autónomo) | F3 | Sesión retomada; lanzados qa-pruebas backend y frontend (pruebas rojas). |
