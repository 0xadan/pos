# ESTADO — T-PC3-06 Factura impresa y entrega digital

- Fase: F1 — análisis HECHO (`01-analisis.md`). Consulta al Dueño delegado (preguntas 1 y 2) lanzada el 2026-12-11; si no hay respuesta anotada abajo, relanzarla. Sigue F2 (plan).
- Rama: tarea/T-PC3-06 (base: 023d059)
- Riesgo: alto (fiscal, outbox, estados) — confirmar al terminar F2
- Próximo paso: (1) consultar al Dueño delegado (fable, "elegir entre opciones", motivo A) las 2 preguntas bloqueantes del análisis: a qué apunta el enlace `wa.me` (recomendación del analista: enlace verificable del QR de ARCA + datos en el texto) y cuándo se registra `impreso`/`digital`/`rechazado` (recomendación: `impreso` al imprimir bien, `digital` al abrir `wa.me`, `rechazado` si el cliente no quiere el comprobante). Anotar la elección aquí con `(Dueño delegado)` y en AUTONOMO.md "Para revisar". (2) F2: arquitecto + qa-pruebas → `02-plan.md`. (3) Parada 1 con Dueño delegado + abogado del diablo (riesgo alto).
- Preguntas abiertas: las 2 de arriba (+7 no bloqueantes con recomendación en 01-analisis.md).
- Decisiones tomadas en la tarea: ninguna todavía
- Pendiente de la iteración anterior: correr `make test-e2e` completo en main/rama antes de cerrar (F5 lo hace).
