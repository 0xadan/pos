# Estado — T-PC3-11 Facturación automática de cobros recibidos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 cerrada — plan aprobado (vuelta 3). Sigue F3 |
| Próximo paso | F3 depuración e2e: la spec cobros-recibidos-facturacion falla (cobro $3.500 queda Recibido, no emite). Agente dev-backend depurando. Cuando pase: make test + lint, commit, F4 (revisores, revisor-pruebas obligatorio) |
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
| 2026-12-12 | Claude Code (autónomo) | F3 | qa frontend terminó (cobrosFacturacion.test.ts, cobros-recibidos-facturacion.spec.ts, 03-pruebas-frontend.md; sin commit). Backend qa aún sin confirmar. |
| 2026-12-12 | Claude Code (autónomo) | F3 | Pruebas rojas backend y frontend commiteadas. Lanzada la implementación. |
| 2026-12-12 | Claude Code (autónomo) | F3 | dev-frontend terminó (Vitest 1969, svelte-check y eslint ok; sin commit ni e2e). dev-backend en curso. Supuesto: cuentas de GET /api/cobros-recibidos traen rubro_id; pausada = facturar_automatico y pausada true. |
| 2026-12-12 | Claude Code (autónomo) | F3 | dev-backend terminó (go test ./... verde). e2e: arreglados rubro_id en cuentas de GET /api/cobros-recibidos, PIN erróneo en la spec y fecha del MP falso; sigue fallando el test 1 (no emite). Depuración delegada. |
