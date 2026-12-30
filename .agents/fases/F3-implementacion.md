# F3 — Implementación con pruebas primero (qa-pruebas → dev-backend / dev-frontend)

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice. Además: `delegar.md` (§3) y, si hay pantalla, `pantallas.md` (§11).

**Por tandas**, en este orden y salteando las que la tarea no tenga: (1) dominio (Go, pruebas de tabla), (2) integración (SQLite, API, adaptadores, golden), (3) pantalla (Vitest y Playwright). Cada tanda hace los pasos 1 a 3 antes de empezar la siguiente.
- Cada tanda usa un **subagente nuevo** de qa-pruebas y de dev-*: no se continúa el de la tanda anterior (así el contexto no se acumula).
- Las tandas van **en cadena** (§3): qa-pruebas de la tanda N+1 corre a la vez que dev-* de la tanda N. Si la tarea tiene backend y frontend, las dos cadenas corren a la vez (la de pantalla arranca con la API de su tanda ya en verde o con su contrato escrito en `02-plan.md`).
- El encargo nombra la tanda, los archivos a leer y a tocar, las secciones de `02-plan.md` y los IDs del documento maestro que hacen falta.
- Al cerrar cada tanda, anotar en `03-implementacion.md` qué quedó hecho; la siguiente arranca desde esa bitácora.
- En modo B: hacer las tandas igual, una por vez.

1. qa-pruebas escribe las pruebas de la tanda. Correrlas y comprobar que **fallan por el motivo correcto** (no por un error de compilación ajeno).
2. dev-* implementa lo mínimo para ponerlas en verde, respetando la arquitectura hexagonal y las reglas de `CLAUDE.md`.
3. Refactor con las pruebas en verde.
4. `make test` al cerrar cada tanda (y `make lint` al final). **Tandas de pantalla** (el diff no toca `backend/`): `make test-frontend` (Vitest, eslint y svelte-check) en vez de `make test`; `make test` completo y `make lint` se corren una sola vez, en F5 (decisión del Dueño, 2026-12-17). Capturas: solo los estados que la tanda cambia, no `make capturas-diseno` entero. Mientras se itera, se corren solo los paquetes tocados (`go test ./internal/<módulo>/...`, `pnpm vitest run <archivo>`).
   - Playwright en F3 y en las correcciones de F4: **solo las specs tocadas o afectadas**, con `make test-e2e SPEC="e2e/<a>.spec.ts e2e/<b>.spec.ts"`. En F5 de una pantalla tampoco se corre la suite entera, salvo que el núcleo cambie (sección F5).
   - **Un solo `make test-e2e` a la vez** en la máquina (usa puertos fijos desde 7171 y recompila la interfaz embebida): lo corre el orquestador o un único subagente. Lo garantiza un candado (`scripts/agentes/candado.sh`): si ya hay otra corriendo en la PC, `make test-e2e` espera su turno.
5. Bitácora en `03-implementacion.md`: qué prueba, rojo → verde, desvíos.
- Si el plan aprobado tiene que cambiar **en algo que el Dueño vería** (alcance, tablas, teclas, mensajes, dependencias nuevas) → parada (motivo C).
- Dependencias nuevas fuera del stack de `CLAUDE.md` → ADR + parada.
