# Estado — T-PC3-04 Política de facturación por pago

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 completa (backend + frontend); sigue F4 |
| Próximo paso | F4 con revisores (revisor-alcance, fiscal, datos, pagos, dinero, caja, pruebas, seguridad; revisar desvío 5: cobro 100 % integrado con C no crea la C; dudas 1–5 de «Frontend implementado» en 03-implementacion.md), correr `make test-e2e` completo (la suite no terminó en 10 min dentro del agente: correrlo en segundo plano), F5 verificador, F6 (ADR 0040, propuesta 0029, CHANGELOG, línea en CLAUDE.md), F7 cierre con Dueño delegado y merge. Actualizar encabezado «borrador v1» de 02-plan.md |
| Plan aprobado | sí (Dueño delegado, 2.ª consulta, 2026-12-11) |
| Commit base | eb173e746bf5c29207b7c8d867e92b5189ea0435 |
| Etapa | PC-3 |
| Rama | tarea/T-PC3-04 |
| Riesgo | alto (fiscal, cobros) — abogado del diablo en Parada 1; revisor-pruebas en F4 |
| Marcas | ninguna (T-PC2-08 anterior "cerrada salvo [Persona]" cuenta como hecha: esta tarea no usa su medición) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Decisiones tomadas en la tarea (Dueño delegado, 2026-12-11, APROBADO)
1. (Dueño delegado) CP-47 alcanza con medio **Manual** (RF-77): `Alt+W` suma Transferencia/QR/Tarjeta en Manual (cuenta elegida, `aprobado_manual`, PIN si es Cajero, RN-21). QR/Point en vivo en `Alt+W` → `docs/ideas.md`.
2. (Dueño delegado) FIFO con **tabla de imputaciones de solo agregado** (ADR; propuesta en `docs/propuestas/` si toca el modelo 7.2). Orden `fecha_hora, id`; se factura solo lo imputado a cargos `facturado=0`; el cargo pasa a 1 al quedar cubierto entero.
3. (Dueño delegado) CUIT sugerido para `C`: el único con certificado y PV; con varios, elige el operador. Sin clave nueva.
4. (Dueño delegado) `C`: efectivo (neto de vuelto) o fiado en comprobante aparte, siempre Consumidor Final 99/0/5; digital igual con su CUIT. Cargo de fiado facturado con `C` nace `facturado=1`.
5. (Dueño delegado) Strategy: interfaz con una implementación (RN-01 por defecto), clave en `config/`, sin pantalla.
6. (Dueño delegado) Cuenta/CUIT sin certificado o PV: se crea `PendienteCAE` y espera (ADR 0039).
7. (Dueño delegado) Receptor por defecto 99/0/5; contrato listo para que T-PC3-05 complete datos.
8. (Dueño delegado) Devolución de venta facturada: sin NC ni bloqueo; nota para T-PC3-07.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F0 | Rama creada desde main. Límite efectivo T-PC3-10 (AUTONOMO.md). |
| 2026-12-11 | Claude Code (autónomo) | F1 | `01-analisis.md` escrito (73 líneas); 3 preguntas que bloquean planificar, para el Dueño delegado |
| 2026-12-11 | Claude Code (autónomo) | F1 | Dueño delegado (fable) resolvió las 8 preguntas (ver Decisiones). Próximo: F2 |
| 2026-12-11 | Claude Code (autónomo) | F2 | arquitecto → `02-plan.md` (ADR 0040, propuesta 0029, migración 0020); qa-pruebas → sección Plan de pruebas. Parada 1 lanzada |
| 2026-12-11 | Claude Code (autónomo) | Parada 1 | 1.ª consulta: delegado CAMBIOS (3) + abogado del diablo CAMBIOS (5 puntos: PV por comprobante, índice de C con WHERE para NC, fiado C sin PV, saldo inicial sin facturar, doble factura Alt+W Manual→T-PC3-11). Plan corregido; 2.ª consulta: APROBADO |
| 2026-12-11 | Claude Code (autónomo) | F3 | qa-pruebas escribió tandas 1–3 (Go, Vitest, Playwright sin correr) con stubs mínimos; en rojo. Faltan pruebas HTTP de `PUT /api/caja/ticket/factura` y `POST /api/clientes/{id}/pagos` con medio (agregarlas al implementar). `contabilidad.Acciones()` debe incluir `COBRO_DIGITAL_MANUAL`. Commit parcial. Sigue dev-backend, luego dev-frontend |
| 2026-12-11 | Claude Code (autónomo) | F3 backend | dev-backend: migración 0020, fiscal/contabilidad/pos/HTTP implementados; `go test ./...` 65 paquetes ok. Ver 03-implementacion.md «Backend implementado». Sigue frontend |
| 2026-12-11 | Claude Code (autónomo) | F3 frontend | dev-frontend: botón/marca/tecla C, selector CUIT, Alt+W con medio. Vitest 1729 ok, lint ok, go ok; e2e facturacion 3/3, clientes+cobro 11/11; e2e completo pendiente |
