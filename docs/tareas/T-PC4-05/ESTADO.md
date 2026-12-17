# Estado — T-PC4-05 Informe de aperturas de cajón y anulaciones

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 frontend — esperando zona caja (tanda 1 hecha, 97ed3fac) |
| Próximo paso | tomar la zona `caja` (`reservar.py zona tomar caja T-PC4-05`) y hacer la tanda 2: opción «Informe de control» en «Caja y cierres» de `CajaPC.svelte` (después de «Informe de ventas», sin tecla), abrir/cerrar en `modales` (modo MODAL `ignorar`), `e2e/informe-control.spec.ts` (HU-19 @PC-4, CSV, vacío, error con page.route + Reintentar), capturas 1366×768 de los 5 estados y comparación `fable` contra `almacen/project/Control*`; CHANGELOG. Después F4 (alcance, caja, pruebas), F5 completo y cierre |
| Plan aprobado | sí (Dueño delegado, 2026-12-14) |
| Commit base | 7066a0f7894a6bab3c3e80e8751ea6567143eb0e (backend); ff03550e (pantalla) |
| Etapa | PC-4 |
| Marcas | ninguna |
| Modo | frontend (nivel 4) |
| Riesgo | normal (solo lectura de LOG_AUDITORIA; sin dinero nuevo ni outbox) |
| Diseño | aprobado (Dueño, 2026-12-15) — 5 artboards en ../pos-rediseno/bocetos/T-PC4-05/ |
| Revisores previstos | revisor-alcance, revisor-datos, revisor-pruebas, verificador |

## Pantalla (modo frontend)
- Plan de pantalla aprobado por el Dueño delegado (2026-12-17) tras CAMBIOS: ocultar la opción al Cajero queda para T-PC4-02 (anotado en FRONTEND-PENDIENTE); sin sonido al fallar la carga; error del e2e con `page.route`.
- Tanda 1 (97ed3fac): `lib/informesApi.ts` (`control`, `urlCsvControl`), `lib/informeControl.ts`, `components/ModalInformeControl.svelte`, `components/control/{CuerpoControl,BotonCsvControl}.svelte`, Vitest con `svelte/server` (no hay jsdom). `make test-frontend` verde: 3740 pruebas. Sin dibujo: «Completá las dos fechas.» con Otro rango incompleto y «Cargando informe…»; arranca en «Hoy» como el de ventas (el dibujo muestra «Esta semana»).
- Se compara contra `../pos-rediseno/almacen/project/Control*.dc.html`.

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
