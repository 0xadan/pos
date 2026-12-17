# Estado — T-PC5-12 Combos sugeridos y resultado de ofertas

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — pantalla: tanda 1 hecha; esperando zona pantalla-ofertas |
| Próximo paso | tanda 2 (Ofertas.svelte, ListaOfertas, FichaOferta, Simulador, e2e/ofertas.spec.ts; al tomar la zona anotar que incluye Simulador.svelte; CombosSugeridos recibe `cliente` = crearClienteCombosApi(api)); luego tanda 3 e2e `combos.spec.ts`, F4–F7 |
| Plan aprobado | pantalla: APROBADO (Dueño delegado 2026-12-17; abogado del diablo: 11 objeciones en «Condiciones v2» de 02-plan-pantalla.md) · backend: sí (Dueño delegado, vuelta 2: cambios aplicados; abogado del diablo: 8 objeciones incorporadas) |
| Commit base | 5b02f987b1aa8db152252e1ce189b668ea657e07 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | backend (c1, hecho); pantalla: frontend (nivel 4, carril c3, motor claude) |
| Riesgo | alto (dinero: piso de margen y descuentos) |
| Diseño | aprobado (Dueño, 2026-12-16) — 16 artboards, ../pos-rediseno/bocetos/T-PC5-12/ |
| Revisores | dinero, datos, pruebas, alcance; 1 ronda |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | carril c1 autónomo | F0 | Inicio; rama tarea/T-PC5-12 desde main |
| 2026-12-15 | analista, arquitecto, Dueño delegado (fable), abogado del diablo (fable) | F1–F2 | Plan aprobado en la vuelta 2; sin migración; ADR reservado |
| 2026-12-15 | qa, dev-backend, revisores, verificación | F3–F7 | Implementado; revisión sin bloqueantes; make test y lint verdes; ADR 0060 |
| 2026-12-17 | carril c3 (motor claude) | F2 | Retomada en modo frontend; plan de pantalla (arquitecto) APROBADO por el Dueño delegado con condiciones v2 |
| 2026-12-17 | carril c3 (motor claude) | F3 | Tanda 1 hecha (make test-frontend verde: 193 archivos, 4754 pruebas); zona pantalla-ofertas ocupada por T-PC5-03 → espera |
