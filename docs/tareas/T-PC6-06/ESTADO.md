# Estado — T-PC6-06 Tablero de auditoría

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno |
| Plan aprobado | sí (Dueño delegado, 2026-12-16, APROBADO a la primera) |
| Commit base | 5b4bf5e3dc68adbb364bbb5120800b172356e2a1 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c3, motor claude) |
| Riesgo | normal |
| Diseño | aprobado (Dueño, 2026-12-16) — 11 artboards, ../pos-rediseno/bocetos/T-PC6-06/ |
| Revisores previstos | revisaron: revisor-alcance, revisor-datos, revisor-seguridad; verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Parada 1: Dueño delegado APROBADO. Observaciones: revisor-seguridad debe repasar los `Detalle:` existentes (datos personales); sin índice nuevo; no sumar filtros más allá de accion/usuario_id.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (motor claude, carril c3) | F0 | Inicio; rama tarea/T-PC6-06 desde main 5b4bf5e |
| 2026-12-16 | analista-requisitos / arquitecto | F1–F2 | 01-analisis.md y 02-plan.md (sin migración, sin ADR) |
| 2026-12-16 | Dueño delegado (fable) | F2 | Plan APROBADO |
| 2026-12-16 | qa-pruebas / dev-backend / orquestador | F3 | Pruebas en rojo, implementación, 2 pruebas corregidas; make test y lint verdes (414df62) |
| 2026-12-16 | revisor-alcance, revisor-datos, revisor-seguridad | F4 | Ronda 1 sin bloqueantes ni importantes de código; 04-revision.md |
| 2026-12-16 | verificador / documentador | F5–F6 | make test (Go 101, Vitest 3669, kit 71) y lint verdes; e2e no aplica; CHANGELOG y FRONTEND-PENDIENTE |
| 2026-12-16 | Dueño delegado (fable) | F7 | Cierre APROBADO; integrar con carril.sh |

## Pantalla (modo frontend, carril c1, motor claude, 2026-12-18)
- La pantalla «Auditoría» es la 2.ª pestaña de la página Control (`#/control`, `PanelControl.svelte`, `PestanasConciliacion`, `lib/panelControl.ts`) que crea la pantalla de T-PC6-05 (rama `tarea/T-PC6-05-pantalla`, en curso en c2, aún sin integrar). Sin esa página no hay dónde colgarla y editar los mismos archivos choca. Se agregó «Depende de T-PC6-05.» al plan.
- Estado: sin código escrito. Cuando T-PC6-05 llegue a main: leer `docs/tareas/T-PC6-06/diseno.md`, comparar contra `../pos-rediseno/almacen/project/Auditoria*.dc.html` (11 artboards) y hacer: `lib/auditoriaApi.ts` (+test), `lib/auditoriaVista.ts` (rótulos, detalle clave/valor, rangos), `components/auditoria/*`, pestaña en `PanelControl` (la abre por defecto, «Precios desactualizados» queda segunda), e2e HU-15 (Ana devuelve con PIN del Dueño; el Dueño ve la fila).
- 2026-12-18 · Plan de pantalla (`02-plan-pantalla.md`): Dueño delegado CAMBIOS (lista propia con «De baja»; 403 sin «Reintentar») → aplicado → **APROBADO**. Tanda 1 (lib + components/auditoria, sin tocar la zona) ahora; tanda 2 (colgarlo de PanelControl, e2e, comparación, cierre) cuando T-PC6-05 esté en main.
- 2026-12-18 · Tanda 1 hecha (commit en tarea/T-PC6-06-pantalla): `lib/auditoriaApi.ts`, `auditoriaVista.ts`, `auditoriaCarga.svelte.ts`, `listaDesplegable.ts`, `components/auditoria/{PanelAuditoria,FiltrosAuditoria,TablaAuditoria,ListaDesplegable}.svelte`, token `--shadow-desplegable`. `make test-frontend` verde (Vitest 5295, eslint y svelte-check 0). `PanelAuditoria` acepta `cliente?`, `alError?`, `hoy?` y es el cuerpo entero de la pestaña. Sin jsdom en el repo: las pruebas de componente son de HTML inicial; el recorrido con clics va en la e2e.
- Para la comparación (tanda 2): «Detalle» con separación de 7 px (dibujo 6); el error de fechas queda bajo los chips (lo dibuja `PildorasPeriodo`); detalle con valor `""` no se muestra; rótulos dudosos: «Cobro que no es una venta» (`COBRO_NO_ES_VENTA`) y «Cobro facturado a mano».
- Bloqueada: `espera T-PC6-05: la página Control (views/PanelControl.svelte, lib/panelControl.ts, ruta y ítem «Control») que arma c2 en tarea/T-PC6-05-pantalla`. La zona `pantalla-panel-control` se toma recién en la tanda 2.
- 2026-12-18 · Retomada en c1 (motor claude): la pantalla de T-PC6-05 (`PanelControl`) sigue sin estar en main (en tarea/T-PC6-05-pantalla, c2, tandas 1–3 hechas); en main solo está su backend, por eso la cola me la devolvió. Sin dónde colgar la pestaña: bloqueada otra vez (sin nombrar el ID, para que no se destrabe sola con el backend). Quien integre T-PC6-05-pantalla destraba con `cola.py desbloquear T-PC6-06`; la tanda 2 arranca con `git merge main` en esta rama.
- 2026-12-18 · Retomada otra vez en c1 (motor claude): la pantalla de Control de c2 sigue sin integrarse (en `tarea/T-PC6-05-pantalla`, tandas 1–3 hechas). Sin cambios de código; bloqueada de nuevo. Quien integre esa pantalla destraba con `cola.py desbloquear T-PC6-06`; la tanda 2 arranca con `git merge main` en esta rama.

- 2026-12-18 · Pantalla cerrada (c2, motor claude): pestaña colgada de `PanelControl` (abre por defecto; pestañas iguales), e2e `auditoria.spec.ts` (5) y `auditoria-diseno.spec.ts` (11 estados), comparación en `diseno-comparacion.md`. Revisaron: alcance, caja, seguridad, diseñador (sin bloqueantes). make test y lint verdes; e2e 28/28 de las specs afectadas. La e2e simula la devolución de Ana con page.route y prueba el 403 por API. Menores sin hacer: 403 en «Ver más», testid `auditoria-error` repetido, rótulos dudosos del catálogo.
