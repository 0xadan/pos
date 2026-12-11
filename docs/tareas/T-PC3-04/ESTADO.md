# Estado — T-PC3-04 Política de facturación por pago

| Campo | Valor |
| :--- | :--- |
| Fase actual | F5 lanzada (verificador en curso; escribe 05-verificacion.md). Si no existe al retomar, relanzarlo |
| Próximo paso | Corregir los pendientes de `04-revision.md` (filas 1–5, 9, 10 y 12 con código/pruebas; 6–8 y 11 son ADR/ideas en F6). Decidir con el Dueño delegado la fila 1 (resolver CUIT en `confirmarIntegrado`) y la 6. Ronda 2 de revisores (alcance, fiscal, pagos, pruebas, caja), correr `make test-e2e` entero (resultado de la ronda 1 en `/tmp/e2e-pc3-04.log`: falló solo `caja-modos.spec.ts:403`, ya corregido en el spec; mirar si hubo más), F5, F6 (ADR 0040, propuesta 0029, CHANGELOG, CLAUDE.md, encabezado de 02-plan.md), F7 |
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
| 2026-12-11 | Claude Code (autónomo) | F4 ronda 1 | 8 revisores → `04-revision.md` (1 bloqueante, 11 importantes). e2e: falló `caja-modos` H por ayuda `alternar_factura` ('Desde PC-3'), spec corregido sin re-correr |
| 2026-12-11 | Claude Code (autónomo) | F4 e2e | Resultado: 172 pasaron, 1 falló (caja-modos:403, ya corregido), 9 sin correr tras esa falla (caja-modos 80–88). Hay que repetir el e2e completo tras las correcciones |
| 2026-12-11 | Claude Code (autónomo) | F4 correcciones | Lancé dev-backend (filas 1–5, 10) y dev-frontend (fila 9) en paralelo. Decisión del orquestador (sin consulta): fila 1 = resolver CUIT en confirmarIntegrado; fila 6 = riesgo aceptado en ADR 0040 + docs/ideas.md; filas 7, 8, 11 van al ADR en F6. Si la sesión se cortó antes de commitear, revisar el árbol y commitear `T-PC3-04: correcciones F4 ronda 1 (avance parcial)`. Sigue: ronda 2 de revisores, e2e completo, F5, F6, F7 |
| 2026-12-11 | Claude Code (autónomo) | F4 correcciones | Terminaron ambos agentes. Fila 5 (CUIT inexistente reintenta sin tope) va al ADR 0040. Falta: ronda 2 (alcance, fiscal, pagos, pruebas, caja), e2e completo, F5, F6 (ADR 0040 con filas 5–8 y 11, propuesta 0029, CHANGELOG, CLAUDE.md, encabezado 02-plan.md), F7 |
| 2026-12-11 | Claude Code (autónomo) | F4 ronda 2 | Lancé revisores alcance, fiscal, pagos, pruebas y caja (solo lectura; resultados a `04-revision.md` sección «Ronda 2»). Si la sesión se cortó sin resultados, relanzarlos. Sigue: corregir hallazgos, e2e completo, F5, F6, F7 |
| 2026-12-11 | Claude Code (autónomo) | F4 ronda 2 | Terminó: 0 bloqueantes, 3 importantes (R1 mutante vivo en `cobro_parcial.go:335`, R2 cierres sin Alt+W digitales → decidir con delegado, R3 al ADR). Próxima iteración: dev-backend corrige R1, R4, R5, R6 (sin otra ronda de revisores), consulta al delegado por R2, luego `make test`, `make lint`, `make test-e2e` completo, F5, F6 (ADR 0040 con R3, R7, filas 5–8 y 11; propuesta 0029; CHANGELOG; CLAUDE.md; encabezado de 02-plan.md), F7 |
| 2026-12-11 | Claude Code (autónomo) | F4 correcciones R | Lancé dev-backend (R1, R4, R5, R6) y consulta al delegado por R2 (opción a: sumar al cierre; b: limitación en ADR 0040 + ideas.md). Si la sesión se cortó: revisar el árbol, `go test ./...`, commitear `T-PC3-04: correcciones ronda 2 (avance parcial)`. Sigue: e2e completo, F5, F6 (ADR 0040 con R2/R3/R7 y filas 5–8, 11), F7 |
| 2026-12-11 | Claude Code (autónomo) | F4 correcciones R2 | Dueño delegado decidió R2 = (a) acotada a cuenta y lote (cierres.go; no tocar CantidadVentas ni VentasPorMedio); ADR 0040 debe decir que los cobros digitales de cuenta corriente no figuran en «ventas por medio» a propósito; línea propia en el impreso → docs/ideas.md. Lancé dev-backend para R2. |
| 2026-12-11 | Claude Code (autónomo) | F4 correcciones R | Corregidas R1 (comentario «hoy inalcanzable», sin prueba), R2 (cierres.go + prueba), R4, R5, R6. `make test` y `make lint` en verde. Sigue (próxima iteración): `make test-e2e` completo (sin servidores en 7171/7272), F5 verificador, F6 (ADR 0040 con R2 «no figuran en ventas por medio a propósito», R3, R7, filas 5–8 y 11, R1 inalcanzable; propuesta 0029; CHANGELOG; CLAUDE.md; encabezado de 02-plan.md; ideas.md: línea de cobros CC digitales en impreso), F7 con el Dueño delegado y merge |
| 2026-12-11 | Claude Code (autónomo) | F4 e2e | `make test-e2e` completo: 1.ª corrida falló caja-modos:403 (C ya existe; el spec ahora prueba U «Desde PC-4») y facturacion:190 (mock de la API dejaba content-length viejo; pausa de persona antes de C). Completo 2.ª corrida: 182 ok, 1 falla (facturacion:190, flaky por ráfaga) → pausa agregada; archivo facturacion 4/4 ok. No se repitió el completo entero (12 min): F5 debe correr `make test-e2e` final. Sigue (próxima iteración): F5 verificador (`make test`, `lint`, e2e completo, 05-verificacion.md), F6 (ADR 0040 con R2/R3/R7, filas 5–8 y 11, R1 inalcanzable; propuesta 0029; CHANGELOG; CLAUDE.md; encabezado 02-plan.md; ideas.md), F7 con Dueño delegado y merge |
| 2026-12-11 | Claude Code (autónomo) | F5 | Lancé verificador (make test, lint, e2e completo → 05-verificacion.md). Sigue: leer 05, corregir si falla; F6 (ADR 0040 con R2/R3/R7, filas 5–8 y 11, R1 inalcanzable; propuesta 0029; CHANGELOG; CLAUDE.md; encabezado 02-plan.md; ideas.md), F7 |
| 2026-12-11 | Claude Code (autónomo) | F5 | Verificador: `make test` y `make lint` verdes; e2e 182/183 (falla `informe-ventas:65`, 2 de 2 corridas completas). Causa hallada y arreglada en `e2e/ayudas.ts` (marca C heredada por venta vaciada; ver addendum de 05-verificacion.md). Sigue: repetir `make test-e2e` completo (F5 final), F6 (ADR 0040 con R2/R3/R7, filas 5–8 y 11, R1 inalcanzable; propuesta 0029; CHANGELOG; CLAUDE.md; encabezado 02-plan.md; ayuda H; PIN Alt+W Manual fila 7 en ADR; `06-cierre.md`), F7 con Dueño delegado y merge |
| 2026-12-11 | Claude Code (autónomo) | F5 final / F6 | Lancé `make test-e2e` completo (salida `/tmp/e2e-pc3-04-final.log`) y el documentador F6 en paralelo (ADR 0040, propuesta 0029, CHANGELOG, CLAUDE.md, 06-cierre.md). Si la sesión se cortó: mirar el log (183 tests) y `git status`; si F6 quedó a medias, relanzarlo. Sigue: actualizar 05-verificacion.md con el e2e final, commit, F7 con el Dueño delegado y merge |
| 2026-12-11 | Claude Code (autónomo) | F5 final / F6 hechas | e2e 183/183, `make test`/`lint` verdes, F6 completa, `// TODO PC-4` agregado. Lancé Dueño delegado (cierre). Si APROBADO: marcar T-PC3-04 en el plan, commit con el mensaje de `06-cierre.md`, merge --no-ff a main, fila en bitácora de AUTONOMO.md. Si CAMBIOS: aplicarlos. Sigue T-PC3-05 |
