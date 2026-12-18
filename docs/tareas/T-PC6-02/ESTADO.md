# Estado — T-PC6-02 Lista de reposición

| Campo | Valor |
| :--- | :--- |
| Fase actual | Pantalla F3 hecha (tandas 1 y 2 en la rama, `make test-frontend` verde); sigue F4 (comparación lado a lado, revisores) y F5 |
| Próximo paso | Traer main a la rama (`git merge main`); correr la comparación con `frontend/e2e/tmp-reposicion-comparacion.spec.ts` (CAPTURAS_DIR; es temporal, se borra antes de integrar); revisores alcance y caja; e2e afectadas (`specs_afectadas.py`), `make test`, `make lint`; CHANGELOG; cierre |
| Plan aprobado | sí (Dueño delegado, CAMBIOS aplicados) |
| Commit base | 605c6593a8bf72c3f19620b183616379d00c57cc |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c3, motor claude) |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-16) — 22 artboards, ../pos-rediseno/bocetos/T-PC6-02/ |
| Revisores | alcance, datos, dinero, seguridad, pruebas (9 mutaciones), rendimiento; Dueño delegado en Parada 1 y 2 |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Las de la Parada 1 en `02-plan.md` → «Decisiones del Dueño delegado» y «Ajustes por el abogado del diablo» (Dueño delegado).
- ADR 0064; migración provisoria `0047_pedidos_proveedor`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Antigravity (`agy`, carril c3, autónomo) | F0 | Inicio en rama `tarea/T-PC6-02` desde `main` (`605c659`). |
| 2026-12-15 | Antigravity (`agy`, `analista-requisitos`) | F1 | `01-analisis.md` listo (RF-18, RF-90, HU-14, CP-70; sin bloqueos de PC-6 ni pendientes 10.6; migración nueva provisoria `0046`). |
| 2026-12-15 | Antigravity (`agy`, carril c3, autónomo) | F2 | Lanzado `arquitecto` para diseñar arquitectura y contrato de API. |
| 2026-12-15 | Antigravity (`agy`, carril c3) | F2–F3 | Plan aprobado por el Dueño delegado; tandas 1 y 2 casi completas (sesión cortada sin cupo). |
| 2026-12-15 | Claude Code (motor `claude`, carril c3, autónomo) | F3 | Retoma: corrige expectativas de la prueba SQLite, suma pruebas HTTP (HU-14/CP-70 y 403 del Cajero), ADR 0064, CHANGELOG, FRONTEND-PENDIENTE y `03-implementacion.md`. |
| 2026-12-15 | Claude Code (carril c3) | F4 | Revisores alcance, datos, dinero, seguridad: sin bloqueantes ni importantes (salvo registro desactualizado, corregido). Pruebas y rendimiento en curso. |
| 2026-12-15 | Claude Code (carril c3) | F4–F5 | Pruebas: mutación del tope acumulado sobrevivía → caso nuevo, muere. `make test` y `make lint` verdes (`05-verificacion.md`). |
| 2026-12-15 | Dueño delegado (fable) | F7 | Parada 2: APROBADO. Cerrada salvo [Frontend]; integra `carril.sh integrar`. |
| 2026-12-18 | Claude Code (carril c3, modo frontend) | Pantalla F0–F2 | Rama `tarea/T-PC6-02`; `02-plan-pantalla.md` escrito por el arquitecto. |
| 2026-12-18 | Claude Code (carril c3, motor claude) | Pantalla F3 | Esta vuelta se fue en corregir el CI rojo de main (`FIX-20261218-ci-dd0082a`, integrado). Tandas 1–2 intactas; archivo temporal de comparación restaurado sin commitear. |
