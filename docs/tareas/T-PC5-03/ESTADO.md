# Estado — T-PC5-03 Carteles A4/PDF

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Frontend] |
| Próximo paso | Pantalla (botón «Cartel A4» en Ofertas) cuando el Dueño pase a modo diseño/frontend; ver FRONTEND-PENDIENTE.md |
| Plan aprobado | sí (Dueño delegado, 2.ª vuelta, 2026-12-15) |
| Commit base | 7924eadaa4e2bfceac8fb6d39bca8a4002e78836 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c2) |
| Riesgo | bajo (no toca cobros, fiscal ni datos) |
| Diseño | aprobado (Dueño, 2026-12-16) — 15 artboards, ../pos-rediseno/bocetos/T-PC5-03/; todos los formatos, ADR 0068 |
| Revisores | revisor-alcance, revisor-dinero, revisor-pruebas (5 mutaciones), verificador; Dueño delegado en Paradas 1 y 2 |

## Preguntas abiertas
- Ninguna (el motivo B se resolvió al integrarse T-PC5-01).

## Decisiones tomadas en la tarea
- Huecos con la opción conservadora (a confirmar por el Dueño delegado en F2): PDF propio con la biblioteca estándar (sin dependencias nuevas, con ADR), una oferta por página A4 vertical, sin foto ni logo, encabezado con el nombre de `config/comercio.json`, se genera aunque la oferta no esté vigente, sin PIN ni auditoría.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F0 | Inicio. `backend/internal/ofertas` vacío y sin tabla `oferta`: la hace T-PC5-01 (carril c2, en curso). |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F1 | 01-analisis.md: RF-16 sin CP ni escenario propio; endpoint PDF con escritor propio; necesita la oferta de T-PC5-01 → bloqueo motivo B. |
| 2026-12-15 | Claude Code (carril c2, autónomo) | F2 | T-PC5-01 ya en main: merge main en la rama y arranca el plan. |
| 2026-12-15 | Dueño delegado | F2 | 1.ª vuelta CAMBIOS (sacar «Antes» tachado: no lo pide RF-16; idea a docs/ideas.md); 2.ª vuelta APROBADO. ADR 0061 reservado. |
| 2026-12-15 | Claude Code (carril c2, autónomo) | F3–F5 | Pruebas primero, implementación, revisión (1 importante corregido), verificación: make test y make lint verdes. |
| 2026-12-15 | Dueño delegado | F7 | Cierre APROBADO; cerrada salvo [Frontend]. |
