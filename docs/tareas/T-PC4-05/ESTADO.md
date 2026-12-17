# Estado — T-PC4-05 Informe de aperturas de cajón y anulaciones

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 frontend — tanda 1 (componente sin zona) |
| Próximo paso | tanda 1: informesApi.control + ModalInformeControl + Vitest; tanda 2 necesita la zona `caja` (la tiene T-PC4-02) |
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
