# Estado — T-PC5-06 Ranking, rentabilidad neta y mapa de productos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — esperando zona caja (la tiene T-PC5-01); tandas 0, 1 y 2 hechas |
| Próximo paso | tanda 3 (ítem «Rentabilidad» en el menú de caja + e2e/rentabilidad.spec.ts) en cuanto se suelte la zona caja; después F4 (revisores), F5 (make test, lint, e2e completo), comparación lado a lado y cierre |
| Plan aprobado | sí (backend: Dueño delegado 2026-12-15) · plan de pantalla: APROBADO (Dueño delegado 2026-12-17; abogado del diablo: 13 de 18 objeciones como condiciones, ver plan v2) |
| Commit base | 14243c6 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | frontend (nivel 4, carril c4); backend hecho en modo backend (carril c3) |
| Riesgo | alto (migración, dinero) |
| Diseño | aprobado (Dueño, 2026-12-16) — 17 artboards, ../pos-rediseno/bocetos/T-PC5-06/ |
| Revisores | revisor-pruebas (con dinero), revisor-datos; Dueño delegado en el cierre |

## Preguntas abiertas
- (ninguna)

## Diferencias con el lienzo
- `Rentabilidad` (almacén) es la vitrina «B · Rentabilidad» (lista con barras, sin tabla): se programa como sus hermanos (`RentabilidadRubro`, `RentabilidadAvisos`) y las decisiones 2 y 4 (Dueño delegado). Para que lo vea el Dueño.

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | carril c3 autónomo | F0 | Inicio; rama tarea/T-PC5-06 desde main |
| 2026-12-15 | carril c3 | F1–F2 | 01-analisis.md y 02-plan.md aprobados con cambios (PIN+auditoría RN-21, costo por margen, devolución proporcional, vigencia retroactiva inicial). Bloqueada: el runner no admite huecos y 0039 (T-PC5-01) y 0040 (CIERRE-PC-4-H4) no están en main. |
| 2026-12-15 | carril c3 | F3–F7 | Implementado (dominio, SQL, servicio, HTTP, config, ADR 0055); revisión ronda 1 aplicada; make test y make lint verdes |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F2 | Retomada en modo frontend. Zonas tomadas: pantalla-configuracion, pantalla-rentabilidad; caja la tiene T-PC5-01 (tanda 3 espera). Plan de pantalla escrito (arquitecto) |
| 2026-12-17 | Claude Code (carril c4) | F2–F3 | Plan de pantalla APROBADO (Dueño delegado); plan v2 con el abogado del diablo. Tanda 0 verde: texto «La comisión va de 0 % a 100 %.» (go test ./internal/pagos/... ok); zona cobro tomada para eso |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F3 | Tanda 2 retomada de una sesión cortada: ModalComisiones, comisiones(.ts/Api), botón en CuentasCobro; make test-frontend verde (161 archivos, 4211 pruebas). e2e: 11/12 verdes; el del lector usaba «04» (< 4 caracteres, LARGO_MINIMO_LECTURA): pasa a «0412» |
| 2026-12-17 | Claude Code (carril c4) | F3 | Tanda 2 verde: e2e/comisiones.spec.ts 11 pasan, 1 de capturas saltada (corre con el comparador); el tono de error son 2 osciladores (`OSC_POR_SONIDO`) |
