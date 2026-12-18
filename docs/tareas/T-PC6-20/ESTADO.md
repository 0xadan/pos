# Estado — T-PC6-20 Costo con impuestos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tandas 1-3, 4a y 4b hechas; falta correr e2e |
| Próximo paso | 1) Correr e2e: `make test-e2e SPEC="e2e/costo-impuestos.spec.ts"` (tandas 4a y 4b; la 4b no se corrió todavía: compra 21 %/10,5 % + «Recordar», boleta leída con route, proveedor, Cajero) y las de compras que toca (`compras.spec.ts`, `compras-boleta.spec.ts`, `compras-alertas.spec.ts`). 2) F4 revisores (alcance, dinero, datos, pruebas con mutación del redondeo, caja, disenador), F5, F6, F7. 3) Alta rápida de caja: anotar en FRONTEND-PENDIENTE.md y cerrar «salvo alta rápida (diseño del Dueño)». |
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
| 2026-12-18 | Claude Code (carril c2) | F3 | Tandas 1-3 (Go, migración 0058, `make test` verde) y 4a (ficha, modal «Costo de…», Vitest 5509 + lint verdes). Zona pantalla-productos tomada; pantalla-compras la tiene T-PC6-02 → esperar-zona |
| 2026-12-18 | Claude Code (carril c2) | F3 | Tanda 4b (compra, boleta leída y proveedor): `make test-frontend` verde (245 archivos, 5688 pruebas). e2e escrita, sin correr |
