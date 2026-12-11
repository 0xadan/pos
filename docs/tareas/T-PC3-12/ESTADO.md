# Estado — T-PC3-12 Identificar al receptor en el cobro de cuenta (Alt+W)

| Campo | Valor |
| :--- | :--- |
| Fase actual | F6 — documentador (F5: test 67 pkgs Go + 1779 Vitest, lint ok, e2e 193✓ + spec facturacion corregido 4/4) |
| Próximo paso | F6 documentador (ADR 0042, CLAUDE.md, CHANGELOG, propuesta @PC-3, 06-cierre.md) → F7 cierre con Dueño delegado + merge → dev-frontend → F4 revisores (fiscal, dinero, datos, pruebas, seguridad, caja, alcance) → F5 verificador → F6 documentador (ADR 0042, CLAUDE.md, CHANGELOG, propuesta escenario @PC-3) → F7 cierre con Dueño delegado |
| Plan aprobado | sí (Dueño delegado, 3.ª consulta, 2026-12-11) |
| Commit base | da0fc27 |
| Etapa | PC-3 |
| Marcas | riesgo alto |
| Revisores previstos | fiscal, dinero, datos, pruebas, seguridad, caja, alcance, pagos |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Parada 1, vuelta 1 (Dueño delegado + abogado): CAMBIOS. (1) planCC sin receptor sobre tope: no crea, Warn solo con pago_id, evento procesado (no error/reintento); (2) precarga desde cliente.doc_nro solo si valida; (3) trigger movimiento_cc_inmutable recreado en 0022; (4) tope 0 viaja como 0, ausente = evento viejo; (5) hueco 7 → opción a: endpoint de aptitud (dry-run) antes de cobrar; (6) validar forma del receptor solo si se guarda; (7) facturableDe en la misma tx que imputar, con remanentes.
- Vuelta 2: (a) TopeReceptor/ValidarReceptor nil en camino digital = error + prueba de cableado en cmd/server; (b) evaluar `digital && facturable>0` antes de validar/guardar receptor (incl. tope 0); (c) ValidarReceptor(ctx, q, rec) con la tx; (d) inyectar ExigeIdentificacion, mutación de >= cubre contabilidad; (e) revisar si el runner migra en tx (trigger 0022 sin ventana); (f) F6: ADR 0042 + CLAUDE.md «Receptor, rubros y tope»; (g) tipo de documento editable en precarga; (h) aptitud con facturable 0 no exige. (Dueño delegado + abogado, 2.ª consulta)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F0 | Inicio; rama tarea/T-PC3-12 |
| 2026-12-11 | Claude Code (autónomo) | F1 | Análisis hecho, sin preguntas bloqueantes |
| 2026-12-11 | Claude Code (autónomo) | F2 | 02-plan.md aprobado en la 3.ª consulta (abogado del diablo: 2 vueltas de cambios) |
| 2026-12-11 | Claude Code (autónomo) | F3 | qa-pruebas: pruebas rojas en 9 archivos + 03-pruebas.md |
| 2026-12-11 | Claude Code (autónomo) | F3 | dev-backend: 0022 + contabilidad + fiscal + main.go; tocó 3 pruebas por error evidente (esquema 14 cols, helper cablear, intentos==1) |
| 2026-12-11 | Claude Code (autónomo) | F3 | dev-frontend: receptorCobroCC.ts, clientesApi, ModalCobroCC (resumen tras cobro digital, scroll interno) |
| 2026-12-11 | Claude Code (autónomo) | F4 | Ronda 1: 0 bloqueantes/importantes, 6 menores a corregir (04-revision.md); mutación 8 probadas, 2 equivalentes vivas |
| 2026-12-11 | Claude Code (autónomo) | F4 | Corregidos los 6 menores (aptitud null al consultar, faltaReceptor, reintento IVA, texto, error 500 del validador, Warn único). Sin ronda 2 |
| 2026-12-11 | Claude Code (autónomo) | F5 | Verificador: 1 e2e roja (facturacion.spec.ts:160 esperaba cierre sin resumen) → spec ajustada, 4/4 |
