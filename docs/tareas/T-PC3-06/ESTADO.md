# ESTADO — T-PC3-06 Factura impresa y entrega digital

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (F7, mergeada a main) |
| Próximo paso | ninguno |

- Fase: cerrada — F7 hecha, mergeada a main (aprobada por el Dueño, 2026-12-11).
- Rama: tarea/T-PC3-06 (base: 023d059)
- Riesgo: alto (fiscal, outbox, estados) — confirmar al terminar F2
- Próximo paso: ninguno; próxima tarea del plan: T-PC3-07 (Nota de Crédito total y parcial).
- Preguntas abiertas: ninguna bloqueante (las 7 no bloqueantes quedaron resueltas por las enmiendas de la Parada 1).
- Decisiones tomadas en la tarea (Dueño delegado, 2026-12-11, consulta "elegir"):
  1. `wa.me` lleva el enlace del QR de ARCA + datos en el texto (tipo, PV-número, fecha, monto, CAE, vto). Nunca se envía solo (S9).
  2. `impreso` al imprimir bien; `digital` al abrir `wa.me`; `rechazado` solo si el cliente no lo quiere (elección explícita); sin entrega = NULL. El rechazo de ARCA no se mezcla.
  3. CORREGIDA: sobrescribir `entrega` (sin tabla `comprobante_entrega`); el rastro es `TICKET_REIMPRESO`. F2: verificar que el trigger `comprobante_fiscal_inmutable` (0019) permita actualizar `entrega`; si no, migración nueva.
  4. El modo Siempre/Nunca/Preguntar rige también para facturas.
  5. Dato faltante del emisor: se omite la línea; condición fija "Responsable Monotributo".
  6. CORREGIDA: ventana 120 s con los textos literales de RN-13 (sin texto nuevo "Factura Nº").
  7. Ticket PC-1 intacto y primero; luego facturas con un corte cada una; leyenda "Comprobante en trámite" solo si hay PendienteCAE; sin pulso de cajón.
  8. Documento del receptor completo.
  9. Con CAE se ofrece reimprimir o `wa.me` solo desde `Alt+T`; sin aviso nuevo en caja.
  Límites: sin teclas nuevas; visor (PC-5) y NC (T-PC3-07) fuera; impresión por outbox idempotente.
- Hecho en F5: `make test-e2e` 200/200 en verde sobre 1d07fa0.


## Bitácora
- 2026-12-11 — F5 verificación (1d07fa0): make test, make lint y make test-e2e (200) en verde; NO LISTO hasta F6.
- 2026-12-11 — F6 documentación: ADR 0043, CHANGELOG, CLAUDE.md (Hardware y Stack WSFEv1), AUTONOMO ("Para revisar" y "Para el Dueño"), skills arca-wsfev1 y escpos-tm-t20; generar.py corrido; 06-cierre.md escrito. Sin commit ni tildes.
- 2026-12-11 — Claude Code / orquestador — retomada en F3 (árbol coincide con el estado; la propuesta 0031 aprobada se commiteó aparte).

- 2026-12-11 — Decisión del Dueño (presente): FECAESolicitar con plazo de 8 s (wsfe.PlazoSolicitarCAE) por debajo de EsperaCAE 10 s, porque ARCA e impresión comparten worker; vencido = incierto + FECompConsultar. Anotar en ADR 0043 y "Para revisar" (renovación de TA en WSAA aún puede pasar de 10 s).
- 2026-12-11 — F3 completa: make test, lint y test-e2e (197) en verde según dev-frontend.
- 2026-12-11 — Claude Code / orquestador — F7: cierre aprobado por el Dueño; plan tildado, commit y merge --no-ff a main.
