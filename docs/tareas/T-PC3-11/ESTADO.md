# Estado — T-PC3-11 Facturación automática de cobros recibidos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F4 ronda 2 consolidada (0 bloqueantes; C3 a menor por el Dueño delegado); F5 en curso: make test (80 Go + 1977 Vitest) y make lint ok; make test-e2e entero corriendo (log /tmp/e2e-pc311.log); falta informe de revisor-pruebas (mutación /tmp/mut-pc3-11-r3) |
| Próximo paso | F4: revisores (alcance, pruebas con mutación a mano —obligatorio—, fiscal, pagos, datos, dinero, seguridad, caja) en un solo mensaje; máx. 2 rondas. Luego F5 (make test, lint, make test-e2e entero), F6 (CHANGELOG, ayuda, ADR 0048 si falta) y F7 (Dueño delegado, merge). Escribir 04-revision.md |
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
| 2026-12-12 | Claude Code (autónomo) | F3 | Depuración e2e cerrada: frontend `estadoFacturacionCuenta` mira `pausada` antes que `facturarAutomatico` (el backend marca pausada con auto apagado); comprobante del cobro con id/monto/cobro_recibido_id; spec con recarga (el worker emite después y la lista no se refresca sola), sin botón Facturar sin rubro (hueco 13) y espera del error del PIN malo antes de Esc. `cobros-recibidos-facturacion.spec.ts` 3/3, `make test` (Vitest 1969) y `make lint` ok. Falta e2e entero en F5. |
| 2026-12-12 | Claude Code (autónomo) | F4 | Lanzados en paralelo alcance, pruebas, fiscal, pagos, datos, dinero, seguridad y caja (ronda 1). Falta consolidar 04-revision.md. |
| 2026-12-12 | Claude Code (autónomo) | F4 | Sesión nueva: faltaba el informe de pruebas. Lanzados revisor-pruebas, dev-backend y dev-frontend con las correcciones de 04-revision.md (M1/M2 contrato de motivos, F2 tope al pedir, S1 auditoría pedido, P1 NC de cobro vinculado, P2 relectura en tx, D1 índice, F7 baja apaga facturación; frontend C2, C3, F4, M1). Si se corta: ver `git log` por commits «corrección backend/frontend (F4)»; falta ronda 2 (solo diff de correcciones), F5, F6, F7. |
| 2026-12-12 | Claude Code (autónomo) | F4 | Correcciones de ronda 1 commiteadas: frontend `0ddefb6` (Vitest 1977; el tope RN-09 se lee de `GET /api/configuracion`, revisar en ronda 2) y backend `04bc15f` (go test y lint ok; migración nueva 0032 para el índice; S2 no hecho; motivo de «a revisar» se recalcula con la config de hoy, anotar en ADR 0047). Falta: informe de revisor-pruebas (ronda 1), ronda 2 sobre el diff `230db50..HEAD`, F5, F6, F7. |
| 2026-12-12 | Claude Code (autónomo) | F4 | Sesión nueva: el informe de pruebas de ronda 1 nunca llegó. Lanzados en paralelo: revisor-pruebas sobre toda la tarea (mutación en /tmp/mut-pc3-11-r2), ronda 2 (fiscal+pagos, caja, datos+seguridad) sobre `230db50..HEAD` y documentador (F6: ADR 0047/0048, CLAUDE.md, CHANGELOG, 03-implementacion, 06-cierre). Si se corta: relanzar los que falten. |
| 2026-12-12 | Claude Code (autónomo) | F4 | Sesión nueva: 04-revision.md solo tenía la ronda 1. Relanzados en paralelo revisor-pruebas (toda la tarea, mutación en /tmp/mut-pc3-11-r3) y ronda 2 sobre `230db50..HEAD` (fiscal+pagos, caja, datos+seguridad+dinero). Al volver: consolidar en 04-revision.md y commitear enseguida. |
| 2026-12-12 | Claude Code (autónomo) | F4–F5 | Ronda 2 consolidada en 04-revision.md (fiscal+pagos APROBADO; datos/seg/dinero y caja sin bloqueantes; C3 a menor por el Dueño delegado, en docs/ideas.md). ADR 0047/0048 corregidos (R2-1..3). make test y make lint verdes. e2e entero lanzado. Si se corta: relanzar revisor-pruebas y e2e; luego 05-verificacion.md y F7. |
