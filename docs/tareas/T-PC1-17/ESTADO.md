# Estado — T-PC1-17 Impresora TM-T20 y cajón

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (tildada por el Dueño el 2026-12-06; la prueba [Persona] en la TM-T20II real sigue pendiente) |
| Próximo paso | El Dueño prueba en la TM-T20II real (06-cierre.md); después se tilda la tarea en el plan |
| Plan aprobado | sí (2026-12-05) |
| Commit base | 3689851be64cef9e7b06a8f5eb37259182a96cf4 |
| Etapa | PC-1 |
| Marcas | [Persona]: imprimir un ticket de prueba en la TM-T20 real / [Bloquea]: pendiente 7 (modelo exacto) |
| Revisores previstos | revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pagos, revisor-seguridad, revisor-caja |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Impresora con falla (Dueño, 2026-12-05): ventana corta. El pulso del cajón se descarta si no sale en ~60 s; el ticket tiene pocos reintentos en ~2 min; aviso en la caja y reimpresión con `P`. La venta no se toca.
- Encabezado (Dueño, 2026-12-05): `config/comercio.json` con datos de ejemplo; los reales en `/var/lib/pos/config/` antes de la prueba [Persona]. Dato que falte, línea que no se imprime.
- Pendiente 7 resuelto por el Dueño (2026-12-05): la impresora es una **Epson TM-T20II**.
- Los cambios de agentes que estaban sin commitear se commitearon aparte antes de empezar.
- Sin seguimiento y ajenos a la tarea (no se tocan): `backend/server`, `docs/propuestas/plan-respaldo-ia-agy.md`, `testdata/starpos/VENTAS_*.csv`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-05 | Claude Code / orquestador | F0 | Inicio. T-PC1-01 a 16 tildadas. Parada por pendiente 7. |
| 2026-12-05 | Claude Code / orquestador | F0 | Pendiente 7 resuelto (TM-T20II). Commit base actualizado. Pasa a F1. |
| 2026-12-05 | Claude Code / analista-requisitos, investigador-apis | F1 | `01-analisis.md` escrito. Dos preguntas. |
| 2026-12-05 | Claude Code / orquestador | F1 | Dueño respondió las dos preguntas. Pasa a F2. |
| 2026-12-05 | Claude Code / arquitecto, qa-pruebas | F2 | `02-plan.md` listo. Parada 1. |
| 2026-12-05 | Claude Code / orquestador | F2 | El Dueño aprobó el plan. Empieza F3. |
| 2026-12-05 | Claude Code / qa-pruebas, dev-backend | F3 | Tanda 1 en verde (`make test`, `make lint`). Empieza tanda 2. |
| 2026-12-06 | Claude Code / qa-pruebas, dev-backend | F3 | Tanda 2 en verde (`make test`, `make lint`). Empieza tanda 3. |
| 2026-12-06 | Claude Code / qa-pruebas, dev-frontend | F3 | Tanda 3 hecha. Corregí a mano dos pruebas mal escritas (lista de `ACCIONES_IMPLEMENTADAS` y conteo de tonos de error). `make lint` y `make test-e2e` (84) en verde. Pasa a F4. |
| 2026-12-06 | Claude Code / revisores | F4 | Ronda 1 consolidada en `04-revision.md`. Corrijo IMPORTANTES de pagos y caja. |
| 2026-12-06 | Claude Code / revisores | F4 | Ronda 2 aprobada (caja y pagos). Pasa a F5. |
| 2026-12-06 | Claude Code / orquestador | F7 | Commit hecho. El cajón de `prueba-impresora` pide PIN (decisión del Dueño). Tarea sin tildar hasta la prueba [Persona]. |
| 2026-12-06 | Claude Code / orquestador | F7 | El Dueño pidió tildar la tarea en el plan antes de la prueba [Persona] para seguir con T-PC1-18. La prueba real queda pendiente. |
