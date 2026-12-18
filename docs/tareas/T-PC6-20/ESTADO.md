# Estado — T-PC6-20 Costo con impuestos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — esperando zona pantalla-compras (tandas 1-3 y 4a hechas) |
| Próximo paso | 1) Tomar zona pantalla-compras (`reservar.py zona tomar pantalla-compras T-PC6-20`; la tenía T-PC6-02). 2) Tanda 4b: FormCompra, RevisionBoleta, ModalEditarLineaBoleta, ModalProveedor (sección «Cómo pasa los precios»), modal «Impuestos de la boleta» con «Recordarlo para…», reusando SelectorImpuestos.svelte y lib/costoImpuestos.ts; qa primero (Vitest compra/boleta), ampliar e2e/costo-impuestos.spec.ts (compra 21 %/10,5 %, recordar, boleta leída). 3) Correr e2e de la ficha (`make test-e2e SPEC="e2e/costo-impuestos.spec.ts"`; en esta sesión no pudo por puerto 7171 de c1; ya corregí los valores del campo a «1300», «1488», «1200», falta confirmar el resto de la spec). 4) F4 revisores (alcance, dinero, datos, pruebas con mutación del redondeo, caja, disenador), F5, F6, F7. Alta rápida de caja: anotar en FRONTEND-PENDIENTE.md y cerrar «salvo alta rápida (diseño del Dueño)». |
| Plan aprobado | sí (Dueño delegado, 2026-12-18, con cambios: alta rápida fuera; ver 02-plan.md) |
| Commit base | 50753838fd23bc9b6eb3d438a2076f169e4f8441 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | frontend (nivel 4); tarea nueva: backend + pantalla (como `completo`) |
| Riesgo | alto (dinero + migración) |
| Diseño | aprobado (Dueño delegado, 2026-12-18): 20 dibujos; alta rápida fuera. Condiciones: una sola pieza de selector con medidas del canon; Guardar del proveedor queda activo con error; mensaje «Los otros impuestos van de 0 a 100 %.» (diseno.md, respuestas 1-5) |
| Revisores previstos | alcance, dinero, datos, caja, pruebas |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Motor del carril c2: claude.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code (carril c2) | F0 | Inicio; CI de main corriendo (salida 3) |
| 2026-12-18 | Claude Code (carril c2) | F3 | Tandas 1-3 (Go, migración 0057, `make test` verde) y 4a (ficha, modal «Costo de…», Vitest 5509 + lint verdes). Zona pantalla-productos tomada; pantalla-compras la tiene T-PC6-02 → esperar-zona |
