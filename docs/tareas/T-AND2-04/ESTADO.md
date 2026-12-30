# Estado — T-AND2-04 Vender sin sistema

| Campo | Valor |
| :--- | :--- |
| Fase actual | F4 — ronda 1 de revisión hecha y consolidada; correcciones sin empezar |
| Próximo paso | Corregir `04-revision.md` en orden (primero las pruebas que faltan; backend y celular en paralelo), después la ronda 2, que es la última: solo quien marcó algo, sobre `git diff 5a9f3394`. Luego F5 a F7 |
| Plan aprobado | sí (por delegación, 2026-12-30) |
| Commit base | 22e1e1dd5c82bcd44e72dc4353befd8db0acd9a8 |
| Etapa | AND-2 |
| Marcas | [Persona]: QR suelto, Point sin vincular y celular real · [Bloquea]: ninguna |
| Riesgo | alto |
| Diseño | `docs/diseno/android/04h-pantallas.html` y `docs/diseno/desde-cero/propuestas-2026-12-30-sin-sistema/`, aprobadas por delegación |
| Revisores previstos | alcance, dinero, pagos, fiscal, datos, seguridad, caja, pruebas, diseñador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Ver `01-analisis.md` (huecos), `02-plan.md` y `docs/tareas/DELEGADO-20261230.md`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-30 | Claude Code | F4 | Ronda 1 con ocho revisores: todos piden cambios. Consolidado, sin corregir. No se corrieron `make test`, `make lint` ni la suite e2e; las 2 pruebas de `celular-sin-sistema` pasaron por separado, antes de los últimos retoques de «Listo» |
| 2026-12-30 | Claude Code | F3 | Pantallas del celular y de la PC, y `e2e/celular-sin-sistema.spec.ts` (HU-24, CP-109, 112, 120, 121 y 122) |
| 2026-12-30 | Claude Code | F3 | Lógica del celular: vender, guardar y pasar sin sistema, sin pantallas. Corregido el límite de fiado 0 |
| 2026-12-30 | Claude Code | F3 | Láminas aprobadas, motor de ofertas con vectores de Go, y opciones de venta en `GET /api/celular/caja` |
| 2026-12-30 | Claude Code | F3 | Backend, ADR 0149, propuesta 0178 (v3.54) y documentación. Sin revisores todavía: van en F4 sobre todo el diff desde el commit base |
| 2026-12-30 | Claude Code | F0–F2 | Análisis y plan en modo B. Las dependencias están cerradas salvo [Persona] |
