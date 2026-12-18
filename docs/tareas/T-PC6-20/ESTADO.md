# Estado — T-PC6-20 Costo con impuestos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo alta rápida (diseño del Dueño). Cierre: Dueño delegado CAMBIOS (suite e2e entera y números de Go en 05), cumplidos sin tocar código: APROBADO por la condición que él fijó |
| Próximo paso | Ninguno. Pendiente de otra tarea: pantalla de la alta rápida de caja (FRONTEND-PENDIENTE.md). |
| Plan aprobado | sí (Dueño delegado, 2026-12-18, con cambios: alta rápida fuera; ver 02-plan.md) |
| Commit base | 50753838fd23bc9b6eb3d438a2076f169e4f8441 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | frontend (nivel 4); tarea nueva: backend + pantalla (como `completo`) |
| Riesgo | alto (dinero + migración) |
| Diseño | aprobado (Dueño delegado, 2026-12-18): 20 dibujos; alta rápida fuera. Condiciones: una sola pieza de selector con medidas del canon; Guardar del proveedor queda activo con error; mensaje «Los otros impuestos van de 0 a 100 %.» (diseno.md, respuestas 1-5) |
| Revisores | alcance, dinero, datos, caja, pruebas (ronda 1, ver 04-revision.md) |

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
