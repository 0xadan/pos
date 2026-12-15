# Estado — T-PC5-01 Ofertas en caja

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — Parada 1 (Dueño delegado + abogado del diablo) |
| Próximo paso | Plan (arquitecto) → 02-plan.md; después Parada 1 con Dueño delegado + abogado del diablo |
| Plan aprobado | no |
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
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c2, autónomo) | F0 | Inicio; tag backend-pc-4 todavía no puesto, la cola adelanta la etapa (adelanta_etapa). |
| 2026-12-15 | analista-requisitos | F1 | 01-analisis.md: 15 huecos, ninguno bloquea; opciones conservadoras recomendadas |
| 2026-12-15 | arquitecto | F2 | 02-plan.md: 20 pruebas en 2 tandas, ADR y migración a reservar, sin zonas calientes |
| 2026-12-15 | Dueño delegado (fable) | F2 | Parada 1: APROBADO. Observaciones: ADR explícito sobre pesables solo en CRUZADA (+ idea en docs/ideas.md «tomate a $X/kg»); restricciones conservadoras listadas como decisiones en el ADR; agregar flag oferta_margen_minimo_pb; sumar prueba PUT de ACTIVA bajo piso → 409 sin PIN |
| 2026-12-15 | abogado del diablo (fable) | F2 | CAMBIOS: AD-1 no cobrar de más si el precio normal baja; AD-2 devolución parcial deja juego incompleto con descuento; AD-3 todo el descuento en la línea ancla; AD-4 dos ofertas combinadas bajo el piso sin PIN. Aplicados en 02-plan.md (vuelta 1) |
