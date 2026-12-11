# ESTADO — T-PC3-06 Factura impresa y entrega digital

- Fase: F2 hecha — plan APROBADO con enmiendas (ver final de 02-plan.md; Dueño delegado + abogado del diablo). Sigue F3: qa-pruebas (pruebas primero que fallan) → dev-backend → dev-frontend → F4 revisores (riesgo alto: fiscal, datos, pagos, caja, dinero, seguridad, pruebas, alcance) → F5 → F6 → F7.
- Rama: tarea/T-PC3-06 (base: 023d059)
- Riesgo: alto (fiscal, outbox, estados) — confirmar al terminar F2
- Próximo paso: F3 — qa-pruebas escribe las pruebas que fallan (plan de pruebas de 02-plan.md + enmiendas 1–8), luego dev-backend, dev-frontend, F4 revisores (alcance, fiscal, datos, pagos, caja, dinero, seguridad, pruebas), F5, F6, F7. Las 2 preguntas bloqueantes del análisis ya están resueltas (decisiones 1 y 2).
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
- Pendiente de la iteración anterior: correr `make test-e2e` completo en main/rama antes de cerrar (F5 lo hace).


## Bitácora
- 2026-12-11 — Claude Code / orquestador — retomada en F3 (árbol coincide con el estado; la propuesta 0031 aprobada se commiteó aparte).
