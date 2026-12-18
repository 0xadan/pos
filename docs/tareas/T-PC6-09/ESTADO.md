# Estado — T-PC6-09 Asistente IA: borradores

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | Ninguno. Dueño: decidir propuesta 0048 |
| Plan aprobado | sí (Dueño delegado, ronda 2, 2026-12-16) |
| Commit base | 56f8e610eb28bbd1dd39aaa2476b4f66fa3057e5 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | frontend (nivel 4, plan y cierre delegados) |
| Riesgo | alto (migración, IA externa, ofertas con piso) |
| Diseño | aprobado (Dueño, 2026-12-16) — 25 artboards, ../pos-rediseno/bocetos/T-PC6-09/ |
| Revisores | alcance, datos, seguridad, dinero, pruebas (6 mutaciones, 0 vivas), verificador; pantalla: alcance, caja, disenador; abogado del diablo en el plan |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Huecos 1a, 2 (columnas en `cola_etiqueta` + traza en el paso), 3b, 4a, 5a, 6a, 7a, 8a, 9a, 10a (Dueño delegado, Parada 1).
- Desvío de 7.2 → propuesta 0048 para aprobar por el Dueño; no bloquea (Dueño delegado).
- Abogado del diablo: borradores en todo estado final, umbral 60 s, `UNIQUE(mensaje_id, numero)` en `asistente_paso`, topes diarios, errores tipados al modelo, solape y `ya_habia` dentro de la tx.
- Modelo falso entiende «cargala» (Dueño delegado).
- Reservas: ADR 0073, propuesta 0048, migración 0053 (provisoria).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (motor claude, carril c3) | F0 | Inicio; unidad asignada por la cola |
| 2026-12-16 | Claude Code / analista-requisitos | F1 | 01-analisis.md: 5 funciones de borrador, 10 huecos sin bloqueo |
| 2026-12-16 | Claude Code / arquitecto | F2 | 02-plan.md (migración 0053 provisoria, 5 funciones, ADR a reservar) |
| 2026-12-16 | Claude Code (motor claude) / Dueño delegado + abogado del diablo | F2 | Parada 1 ronda 1: CAMBIOS de ambos (10 puntos) incorporados |
| 2026-12-16 | Claude Code (motor claude) / Dueño delegado | F2 | Parada 1 ronda 2: APROBADO; ajustes menores aplicados |
| 2026-12-16 | Claude Code (motor claude) / qa-pruebas + dev-backend | F3 | Tanda 1 en verde (dominio, config, migración 0053); 4 pruebas viejas ajustadas a la migración |
| 2026-12-16 | Claude Code (motor claude) / dev-backend | F3 | Tanda 2 en verde (go test, lint); F4 lanzada con 5 revisores + documentador en paralelo |
| 2026-12-16 | Claude Code (motor claude) / 5 revisores + documentador | F4 | Ronda 1: 0 bloqueantes, 2 importantes (mensaje de datos inválidos al modelo; gancho tras rollback) corregidos con pruebas; 6 mutaciones, 0 sobreviven. 0052 corregida en el lugar (solo de la rama; commit con POS_RENUMERAR=1) |
| 2026-12-16 | Claude Code (motor claude) / verificador | F5 | make test (101 paquetes Go, Vitest 3669, Python 71), make lint y make test-e2e (463/0) en verde; guardarraíles 0/0 |
| 2026-12-16 | Claude Code (motor claude) / Dueño delegado | F6–F7 | Parada 2: APROBADO; cierre salvo [Frontend]; integración con carril.sh (0052 provisoria, main ya tiene otra 0052: la renumera integrar) |
| 2026-12-18 | Claude Code / dev-frontend | F3 pantalla | Tanda 1 (tipos, API, vista pura, fixtures; commit b8aea760 más lo que arrastró a776ccb9) y tanda 2 (adjuntar en el pie: `TiraAdjunto`, `PiePregunta`, `Conversacion`, `ModalAsistente`) con `make test-frontend` en verde. Desvío: `MensajeVista` suma `adjunto`/`borradores` y `EstadoVista` suma `compras` (estado de cada compra a revisar, con `boleta` opcional en `crearAsistente`); la miniatura de la tira es un ícono (el diseño no muestra la foto); el desplegable de proveedor fuerza 56 px de alto |
| 2026-12-18 | Claude Code (motor claude) / dev-frontend | F3 pantalla | Tanda 3 (tarjetas, commit 7f6c5857) y tanda 4 (revisión desde el asistente: `abrirLectura`, subruta `boleta/lectura/<id>`, «Vence en…», «Ver compra» ante 409, descripción en 2 renglones) con `make test-frontend` en verde (240 archivos, 5674 pruebas). Falta: tanda 5 (marca «La armó el asistente» en ColaEtiquetas, ListaOfertas, FichaOferta), spec e2e `asistente-borradores.spec.ts`, cierre (make test/lint, e2e afectadas, revisores, comparación lado a lado) |
| 2026-12-18 | Claude Code (motor claude) / dev-frontend + revisores | F3–F7 pantalla | Tanda 5 (marca en `Alt+E`, lista y ficha de ofertas) y spec `asistente-borradores.spec.ts` (4 casos). La e2e halló un bug de la tanda 4 (guardar reabría la lectura): corregido con `untrack`. Revisores alcance y caja: 0 bloqueantes; corregidos la tarjeta muerta sin respuesta y el foco al cerrar «Ver imagen»/«Cartel». Desvío en `CajaPC.svelte`: `onIr` y `volver()` del modal para el modal sobre modal. make test, lint y e2e afectadas en verde |
| 2026-12-18 | Claude Code (motor claude) / disenador + Dueño delegado | F4–F7 pantalla | Comparación con el lienzo (14 capturas): corregidas tipografía y borde de las tarjetas y la marca en la lista de ofertas; menores en `04-revision.md`. Parada 2: ronda 1 CAMBIOS (faltaba el disenador y números), ronda 2 APROBADO |
