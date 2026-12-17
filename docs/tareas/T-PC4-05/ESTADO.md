# Estado — T-PC4-05 Informe de aperturas de cajón y anulaciones

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada (pantalla; cierre APROBADO por el Dueño delegado, 2026-12-17) |
| Próximo paso | Nada. |
| Plan aprobado | sí (Dueño delegado, 2026-12-14) |
| Commit base | 7066a0f7894a6bab3c3e80e8751ea6567143eb0e (backend); ff03550e (pantalla) |
| Etapa | PC-4 |
| Marcas | ninguna |
| Modo | backend (API) · frontend nivel 4, delegado (pantalla) |
| Riesgo | normal (solo lectura de LOG_AUDITORIA; sin dinero nuevo ni outbox) |
| Diseño | aprobado (Dueño, 2026-12-15) — 5 artboards en ../pos-rediseno/bocetos/T-PC4-05/ |
| Revisores | API: alcance, datos, pruebas · Pantalla: alcance, caja, pruebas (3 mutaciones, 1 sobrevivía → corregida), comparación de diseño (1 ronda) |

## Pantalla (modo frontend)
- Plan de pantalla aprobado por el Dueño delegado (2026-12-17) tras CAMBIOS: ocultar la opción al Cajero queda para T-PC4-02 (anotado en FRONTEND-PENDIENTE); sin sonido al fallar la carga; error del e2e con `page.route`.
- Tanda 1 (97ed3fac): `lib/informesApi.ts` (`control`, `urlCsvControl`), `lib/informeControl.ts`, `components/ModalInformeControl.svelte`, `components/control/{CuerpoControl,BotonCsvControl}.svelte`, Vitest con `svelte/server` (no hay jsdom). `make test-frontend` verde: 3740 pruebas. Sin dibujo: «Completá las dos fechas.» con Otro rango incompleto y «Cargando informe…»; arranca en «Hoy» como el de ventas (el dibujo muestra «Esta semana»).
- Se compara contra `../pos-rediseno/almacen/project/Control*.dc.html`.

- Tanda 2 (e2fab323): bandera `informeControl` en la caja, opción «Informe de control» en «Caja y cierres» → Otros (oculta al Cajero: T-PC4-02 ya estaba en main), e2e `informe-control.spec.ts` y `control-diseno.spec.ts` (5 capturas), `operador-cajero` comprueba que el Cajero no la ve. `make test-frontend` 4039 ok; e2e 51/51 + operador-cajero 8/8.

## Preguntas abiertas
- (ninguna bloqueante)

## Decisiones tomadas en la tarea
- (Dueño delegado, motivo A) Fuente de datos: `LOG_AUDITORIA` (RN-21 ya registra usuario, autorizante, fecha y detalle). Sin migración.
- El «motivo» sale del detalle donde existe (devoluciones/anulaciones). `CAJON_ABIERTO` (tecla `G`) y `DESCUENTO_MANUAL` no guardan motivo hoy: se informa vacío; no se cambia el flujo de caja (alcance congelado; idea a `docs/ideas.md`).
- «Anulaciones» = `DEVOLUCION_REGISTRADA` (RF-33: devoluciones y anulaciones, ítem o venta). Descuentos = `DESCUENTO_MANUAL`.
- Sin impresión ni PIN: es lectura, igual que el informe de ventas.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-14 | Claude Code (carril c2) | F0-F2 | Contexto, análisis y plan |
| 2026-12-15 | Claude Code (carril c2) | F3-F7 | Implementado, revisión (alcance, datos, pruebas), verificación verde, cierre aprobado por el Dueño delegado |
| 2026-12-17 | Claude Code, motor claude (carril c4) | F2 pantalla | Plan de pantalla; Dueño delegado: CAMBIOS → APROBADO |
| 2026-12-17 | Claude Code, motor claude (carril c4) | F3 tanda 1 | Cliente API, modal y Vitest; queda esperando la zona `caja` (T-PC4-02) |
| 2026-12-17 | Claude Code, motor claude (carril c4) | F3 tanda 2 | Zona `caja` tomada; merge de main; menú, e2e y capturas; F4 lanzada |
| 2026-12-17 | Claude Code, motor claude (carril c4) | F4–F7 pantalla | Revisión sin bloqueantes (correcciones en 5e899130); make test y lint verdes; e2e entera 528/529 + repetición de modales-diseno-d 7/7; cierre APROBADO por el Dueño delegado; tildada e integración con `carril.sh integrar` |
