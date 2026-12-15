# Estado — T-PC5-01 Ofertas en caja

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación, tanda 2 (integración) por empezar; tanda 1 (dominio) hecha |
| Próximo paso | Tanda 2: qa-pruebas escribe las pruebas de integración del plan (migración 0039, servicio ofertas, HTTP, pos/servicio, cmd/server, permisos) → dev-backend. Reservar antes con reservar.py numero migracion|adr T-PC5-01 (ya reservadas: 0039 y ADR 0054). Después F4 (revisores), F5, F6 (ADR 0054, CHANGELOG, ideas, FRONTEND-PENDIENTE), F7 |
| Plan aprobado | sí (Dueño delegado, vuelta 2, 2026-12-15) |
| Commit base | 7924eadaa4e2bfceac8fb6d39bca8a4002e78836 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c2) |
| Riesgo | alto (dinero en la línea de venta + migración) |
| Diseño | no aplica (modo backend: pantalla diferida) |
| Revisores previstos | revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pruebas, revisor-seguridad |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Reservas: migración 0039, ADR 0054. Zonas calientes: ninguna.
- AD-1..AD-5 (abogado del diablo) y obs. 1–3 del delegado, en 02-plan.md (Dueño delegado).
- AD-2 devolución de la oferta completa y AD-4 sin solapes: restricciones conservadoras (motivo A, Dueño delegado) → nota «Para el Dueño».

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c2, autónomo) | F0 | Inicio; tag backend-pc-4 todavía no puesto, la cola adelanta la etapa (adelanta_etapa). |
| 2026-12-15 | analista-requisitos | F1 | 01-analisis.md: 15 huecos, ninguno bloquea; opciones conservadoras recomendadas |
| 2026-12-15 | arquitecto | F2 | 02-plan.md: 20 pruebas en 2 tandas, ADR y migración a reservar, sin zonas calientes |
| 2026-12-15 | Dueño delegado (fable) | F2 | Parada 1: APROBADO. Observaciones: ADR explícito sobre pesables solo en CRUZADA (+ idea en docs/ideas.md «tomate a $X/kg»); restricciones conservadoras listadas como decisiones en el ADR; agregar flag oferta_margen_minimo_pb; sumar prueba PUT de ACTIVA bajo piso → 409 sin PIN |
| 2026-12-15 | abogado del diablo (fable) | F2 | CAMBIOS: AD-1 no cobrar de más si el precio normal baja; AD-2 devolución parcial deja juego incompleto con descuento; AD-3 todo el descuento en la línea ancla; AD-4 dos ofertas combinadas bajo el piso sin PIN. Aplicados en 02-plan.md (vuelta 1) |
| 2026-12-15 | abogado del diablo (fable) | F2 | Vuelta 2: AD-1/3/4 resueltos; CAMBIOS AD-5 (oferta con ventas no se reconfigura: solo título y acortar vigencia). Aplicado; con eso APROBADO según el propio abogado |
| 2026-12-15 | Dueño delegado (fable) | F2 | Vuelta 2: APROBADO con obs.: una oferta por línea (gana la puesta), mensaje oferta_incompleta con la salida, AD-2/AD-4 visibles (ADR, CHANGELOG, AUTONOMO, FRONTEND-PENDIENTE, ideas). Aplicadas |
| 2026-12-15 | qa-pruebas + dev-backend | F3 tanda 1 | Dominio en verde (dinero, ofertas/dominio, pos/dominio; go vet limpio). Decisiones del dev: ConOferta no asigna oferta a packs; AplicarOfertas usa el precio real de la línea (el menor si hay varios); cruzada con varios complementos: descuento por juego solo al primero (revisar en F4); AplicarOfertas devuelve ErrTransicionInvalida si la venta no está EnCurso. Falta correr go test ./internal/pos/... completo (excede 5 min en este equipo: correr con timeout 600000) |
