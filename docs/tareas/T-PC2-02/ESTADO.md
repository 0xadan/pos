# Estado — T-PC2-02 Cuentas de cobro MP

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | T-PC2-03. Pendientes: prueba con token real [Persona] y propuesta de cobros sin ticket |
| Plan aprobado | sí (2026-12-08) |
| Commit base | e405b0ccc6d7c616217c9d10b3ed435084d300f3 |
| Etapa | PC-2 |
| Marcas | ninguna propia; arrastra de T-PC2-01 el Paso 3 de `persona.md` (alta de sucursal y caja en las cuentas MP, [Persona]) |
| Revisores previstos | alcance, seguridad, datos, pagos, caja, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Dueño: sucursal y caja se eligen de una lista traída con el token (se crean antes en MP con la guía).
- Dueño: la cuenta Manual con token pasa a tipo MP (mismo id e historial) y sigue admitiendo cobro manual.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-08 | Claude Code | F0 | Inicio. T-PC2-01 tildada, árbol limpio |
| 2026-12-08 | Claude Code | F2 | Plan aprobado. El Dueño pide algo fuera del documento maestro (no es de esta tarea): ver los cobros que entran a la cuenta de la verdulería sin ticket en el POS, para confirmar si llegó un pago, y facturarlos automáticamente. Pendiente: sus respuestas y propuesta en `docs/propuestas/` |
| 2026-12-08 | Claude Code | F2 | Respuestas del Dueño sobre cobros sin ticket: verdulería con otro CUIT; le pagan por transferencia; facturar al instante, con nota de crédito. Falta clasificar movimientos (`clasificar_movimientos.py`, [Persona]) y aclarar el uso del otro CUIT |
| 2026-12-08 | Claude Code | F2 | Clasificación real (90 días, 180 movimientos). Entradas: 55 `account_fund/bank_transfer/cvu` (payer = la propia cuenta); 3 `money_transfer/account_money` de otro pagador (la última, probable prueba MP→MP: confirmar); 20 `regular_payment/account_money` de otro (sin identificar). No aparecen rendimientos como entradas. Sirve para T-PC2-05 (nota pendiente del ADR 0002) y para la propuesta de cobros sin ticket |
| 2026-12-08 | Claude Code | F3 | El Dueño dio el "dale". La consulta de pagos no trae todos los movimientos (faltan salidas a banco). Arranca tanda 1 |
| 2026-12-08 | Claude Code | F7 | El Dueño aprobó el cierre sin la prueba con token real, que queda pendiente. Tarea tildada y commit |
