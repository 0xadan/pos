# Estado — T-PC6-03 Agenda de proveedores

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — pantalla (modo frontend) |
| Próximo paso | Tandas 1–4 de pantalla commiteadas (de3f04d2, 354d42f1); e2e compras-agenda.spec.ts en escritura (qa-pruebas). Falta: e2e en verde, specs afectadas, comparación lado a lado (diseno-comparacion.md), F4 revisores (alcance, pruebas, dinero, caja, disenador), F5, F6 (CHANGELOG, ideas.md), F7. Límite conocido: DetalleCompra marca pesable solo en la compra recién guardada. Plan de pantalla APROBADO por el Dueño delegado (notas: sumar operador-cajero.spec.ts; 409 padre_inactivo sin reintento; spec compara contra `texto` del aviso; anotar diferencia «Usuario» en diseno-comparacion.md e idea en docs/ideas.md). |
| Plan aprobado | sí (Dueño delegado, vuelta 2, con ajustes del abogado del diablo) |
| Commit base | d49bb7152b8989ff35ca0d810c7c56e3462975c4 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c1, motor claude) |
| Riesgo | alto (migración sobre compra, importes, estados del pedido) |
| Diseño | aprobado (Dueño, 2026-12-16) — 33 artboards, ../pos-rediseno/bocetos/T-PC6-03/ |
| Revisores | alcance, datos, dinero, seguridad, pruebas, rendimiento; verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Parada 1 (Dueño delegado): tabla `pago_pendiente_proveedor` con ADR 0069 y propuesta aclaratoria 0044 a 7.2; aviso en ruta propia `/api/pagos-pendientes/avisos`; sin PIN ni LOG_AUDITORIA al pagar/anular; entregas parciales siguen ENVIADO. Ajustes del abogado del diablo en 02-plan.md.
- Parada 2 (Dueño delegado): APROBADO. Migración 0051 provisoria: `carril.sh integrar` la renumera (main ya tiene 0049_listas_proveedores).
- Reservas: ADR 0069, propuesta 0044, migración provisoria 0049.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (motor `claude`, carril c1, autónomo) | F0 | Inicio en rama `tarea/T-PC6-03` desde `main` (`d49bb71`). |
| 2026-12-16 | Claude Code (carril c1) | F1–F2 | 01-analisis.md y 02-plan.md (arquitecto). Riesgo alto. |
| 2026-12-16 | Dueño delegado (fable) + abogado del diablo | F2 | Parada 1: APROBADO (vuelta 2, tras CAMBIOS del abogado del diablo). |
| 2026-12-16 | Claude Code (carril c1) | F3 | Tandas 1 y 2 en verde (qa-pruebas + dev-backend). Migración 0051_agenda_proveedores. |
| 2026-12-16 | Claude Code (carril c1) | F4 | Ronda 1: alcance, datos, dinero, seguridad, pruebas (7/7 mutaciones), rendimiento. 1 importante de registro corregido. make test y make lint verdes. |
| 2026-12-16 | Claude Code (carril c1) + verificador | F5 | VERDE: Go 101 paquetes ok, Vitest 3669, kit 71, lint 0, e2e 463/0, guardarraíles 0, trazabilidad 3/3. |
| 2026-12-16 | Claude Code (carril c1) | F6 | CHANGELOG, ADR 0069, propuesta 0044, FRONTEND-PENDIENTE, idea y 06-cierre.md. |
| 2026-12-16 | Dueño delegado (fable) | F7 | Parada 2: APROBADO. Cerrada salvo [Frontend]; integra con carril.sh. |
| 2026-12-18 | Claude Code (motor `claude`, carril c2, autónomo) | Pantalla F1 | Bloqueada: `espera T-PC6-02` (botón «Agenda» en su cabecera, «Armar pedido» con su `reposicionApi`, pantalla del pedido). Se agregó «Depende de T-PC6-02.» al plan. |
| 2026-12-18 | Claude Code (motor `claude`, carril c2, autónomo) | Pantalla F1 | Segunda vuelta: la cola la ofreció de nuevo porque «Depende de T-PC6-02» solo estaba en esta rama. Bloqueada con `espera T-PC6-02` (la pantalla de T-PC6-02 sigue en c3, sin integrar). |
| 2026-12-18 | Claude Code (motor `claude`, carril c3, autónomo) | Pantalla F1–F2 | T-PC6-02 ya en main. 02-plan-pantalla.md (arquitecto) y Parada 1: APROBADO (Dueño delegado). |
