# 0017 — Cobro en efectivo y fiado, PIN fuera de transacción, outbox `VentaConfirmada` y flujo de `ModalCobro`

- Estado: aceptada (2026-12-06)
- Tarea: T-PC1-16
- Requisitos: RF-05, RF-06, RF-20, RF-21, RF-26, RF-27, RF-31, RF-40, RF-46, RF-47, RF-67, RF-71, RN-08, RN-15, RN-21, RN-22, RNF-01, RNF-03, RNF-04, RNF-08, RNF-09, RNF-12, RNF-14, RNF-15, RNF-16, CP-04, CP-29, CP-31, CP-34, CP-37, CP-43, HU-01, HU-04, HU-07, HU-17, HU-18, Sec. 5, 7.2, 7.4, 10.5, 11

## Contexto
Con las tablas `venta`/`item_venta` (`0006_ventas.sql`) y `cliente`/`movimiento_cc`/`pago` (`0007_clientes_cc_pagos.sql`, ADR 0016) ya migradas, faltaba implementar el flujo de cobro en PC-1 (`Espacio`) para efectivo (`1`), fiado (`5`) y pagos mixtos entre ambos, la cancelación de tickets en curso (`F11`), la autorización con PIN del Dueño cuando el fiado supera el límite (`CP-34`, `RN-21`) y la publicación atómica del evento de confirmación en el `outbox` (`7.4`, `RNF-08`).

Al diseñar e implementar `T-PC1-16` se resolvieron cinco definiciones técnicas y de comportamiento visible:
1. **Frontera hexagonal `pos` ↔ `contabilidad` dentro de una única transacción SQLite.**
2. **Orden de ejecución de `RequierePIN` frente a `EnTransaccion` con `MaxOpenConns = 1`.**
3. **Estado del evento `VentaConfirmada` en `outbox` antes de `T-PC1-17` y `PC-3`.**
4. **Criterio de cancelación `F11` con ítems activos vs. sin ítems activos.**
5. **Flujo de `ModalCobro` (atajos vs. dígitos, mixtos, impresión `RF-47` previa a `T-PC1-17` y blindaje del subpaso de PIN).**

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Frontera `pos` ↔ `contabilidad` en el cobro | Puerto `pos/servicio.RegistradorCobros` implementado por `pos/adaptadores/contabilidad` que invoca `contabilidad/servicio.RegistrarCobroVentaEnTx(ctx, tx, pedido)` dentro de la misma `tx` de `pos` | Consultar/insertar `pago` y `movimiento_cc` directo desde `pos/adaptadores/sqlite`, o abrir dos transacciones separadas | Preserva `contabilidad` como único dueño de `cliente`, `movimiento_cc` y `pago` (ADR 0016, `RNF-07`/`RNF-08`) y garantiza atomicidad total entre `venta = Confirmada`, `pago`, `movimiento_cc`, `log_auditoria` y `outbox` |
| Verificación de PIN del Dueño (`CP-34`) con `MaxOpenConns = 1` | Pre-lectura (`EnLectura`) → `VerificadorPIN.VerificarDueno` (`usuarios.RequierePIN`) **antes** de `EnTransaccion`, y re-validación de invariantes dentro de la `tx` (`ErrTicketModificado` + re-chequeo de límite en `contabilidad`) | Llamar a `RequierePIN` dentro de `EnTransaccion` | `usuarios.Servicio.RequierePIN` registra `PIN_RECHAZADO` en una tx independiente (`RegistrarSolo`). Con `MaxOpenConns = 1` (ADR 0005), llamarlo dentro de una `tx` abierta produce deadlock ante un PIN inválido; re-validar en `tx` cierra la ventana de carrera |
| Evento `VentaConfirmada` en `outbox` antes de `T-PC1-17` y `PC-3` | Publicar `VentaConfirmada` en `PENDIENTE` en la misma `tx` que `Confirmada` y llamar `Despertar()` post-commit, sin manejador registrado hasta `T-PC1-17`/`PC-3` | Registrar un manejador temporal vacío que marque `PROCESADO` sin hacer nada | Respeta el patrón Transactional Outbox (`RNF-08`) sin descartar ni marcar como procesados eventos que la impresora (`T-PC1-17`) y el módulo fiscal (`PC-3`) deben consumir |
| Cancelación `F11` en ticket sin ítems activos | Con `>= 1` ítem activo exige motivo (`1..500` runas) y audita `TICKET_CANCELADO` (`CancelarConMotivo`); con `0` ítems activos cancela directo sin motivo ni auditoría (`CancelarVacia`) | Pedir motivo y auditar siempre que exista fila `venta` `EnCurso` (por ej. solo cliente `W` o tras `Supr`) | Cumple literal la sección 5 ("motivo si tiene ítems") y la tabla cerrada de `RN-21` ("Cancelar un ticket con ítems") |
| Flujo de `ModalCobro` (`1`/`5`, mixto, `RF-47`, PIN) | Selector inicial `1`/`5` (`2`/`3`/`4` deshabilitados); al elegir medio, foco en el monto/recibido; tramos mixtos editando el monto a cubrir; `impresion_modo`/`impresion_default` validados en `shared/flags` resuelven `imprimir` sin error físico hasta `T-PC1-17`; subpaso PIN `type="password"` aislado de atajos y protegido por `esDeRafaga` | Abrir directo en Efectivo sin selector, mostrar alerta "Impresora no disponible" con `P`/`siempre`, o compartir el handler de teclas de comando durante el PIN | Evita colisión entre `1`/`5` como atajos y como dígitos (`$5.000`, PIN), cumple literal `CP-04`/`CP-31`/`CP-29`/`CP-37`/`RF-47` sin trabar la caja offline ni exponer el PIN |

## Decisión
1. **Frontera hexagonal `pos` ↔ `contabilidad` (`RegistradorCobros`):**
   - `pos/servicio` define los puertos `RegistradorCobros`, `VerificadorPIN` y `PublicadorOutbox`, inyectados desde `cmd/server/main.go` vía `NuevoCompleto` (adaptadores reales en `pos/adaptadores/contabilidad`, `pos/adaptadores/usuarios` y `*outbox.Outbox`; dobles programables en `pos/adaptadores/falso`).
   - `contabilidad/servicio.RegistrarCobroVentaEnTx(ctx, tx, pedido)` opera sobre el `db.Ejecutor` abierto por `pos`, re-valida `fiado_enabled`, cliente activo y `SuperaLimite` (exigiendo `AutorizadoPor != nil` si supera), inserta el `CARGO` positivo en `movimiento_cc` (`facturado = 0`) y crea las filas `pago` (`EFECTIVO` neto de vuelto + `vuelto_centavos`, y `FIADO` con `autorizado_por` si aplicó).
2. **Verificación de PIN fuera de `EnTransaccion` y concurrencia:**
   - `CobrarTicket` ejecuta: (a) pre-lectura en `EnLectura` para validar turno, ítems activos, suma exacta sin redondeo (`RF-40`, `CP-43`) y si `FIADO` supera límite; (b) si supera límite y falta PIN, devuelve `409 pin_requerido` sin auditar rechazo; si vino PIN, invoca `VerificadorPIN.VerificarDueno` (`RequierePIN`) fuera de toda transacción de escritura; (c) única `EnTransaccion` que re-verifica identidad, total y cliente (`ErrTicketModificado` si cambió), aplica `ConfirmarDirecto` (`7.4`, `WHERE id = ? AND estado = 'EnCurso'`), llama a `RegistradorCobros`, audita `FIADO_SOBRE_LIMITE` si corresponde (`RN-21`) y publica `VentaConfirmada` en `outbox`.
   - En HTTP (`POST /api/caja/ticket/cobrar`), el campo `pin` se decodifica directamente como `*registro.Secreto` para evitar su exposición en logs (`RNF-04`).
3. **Evento `VentaConfirmada` en `outbox`:**
   - Se inserta en estado `PENDIENTE` con `venta_id`, `numero_ticket`, `turno_id`, `dispositivo_id`, `imprimir`, `abrir_cajon` (`true` solo si incluye `EFECTIVO`) y `facturar_manual = false`, llamando a `Despertar()` tras el `commit`. Permanece `PENDIENTE` hasta que `T-PC1-17` (impresión/cajón) y `PC-3` registren sus manejadores idempotentes.
4. **Cancelación `F11` (`CancelarTicket`):**
   - Exige dispositivo y turno `ABIERTO`. Con `>= 1` ítem activo, exige motivo no vacío (`1..500` runas tras `TrimSpace`), transiciona vía `CancelarConMotivo` y registra `TICKET_CANCELADO` (`autorizado_por = NULL`) en `log_auditoria`. Con `0` ítems activos, transiciona vía `CancelarVacia` sin motivo ni entrada en auditoría.
5. **Flujo de `ModalCobro`, impresión `RF-47` y lector (`CP-37`):**
   - `shared/flags` valida en arranque `impresion_modo` ∈ `{"siempre","nunca","preguntar"}` e `impresion_default` ∈ `{"no_imprimir","imprimir"}` y los expone junto a `fiado_enabled` en `GET /api/caja/features`.
   - `ModalCobro.svelte` opera en `ModoModal` (`tipoModal = 'cobro'`, `AVISO_COBRO`): selector `1`/`5` (`2`/`3`/`4` deshabilitados), subpaneles Efectivo (`F5`–`F8` acumulables, `J` justo, `Retroceso` limpia todo el importe entregado, exigencia de recibido `>= monto_efectivo`, cálculo de vuelto) y Fiado (cliente asignado con `W`, aviso si supera límite), tramos mixtos `1`+`5` en cualquier orden, confirmación `Enter`/`P` según configuración sin error de impresora hasta `T-PC1-17`, y subpaso PIN `type="password"` aislado de comandos y protegido contra el lector (`esDeRafaga`, cierra la deuda `CP-37` de ADR 0013).
   - Al confirmar, suena `audio.ok()`, el modal se cierra de inmediato dejando el próximo ticket listo y la caja muestra un banner no bloqueante con el resumen y vuelto de la última venta. Además, si una desconexión deja `venta === null` y no está enviando, `CajaPC.svelte` limpia el estado abierto de los modales para no quedar bloqueado en `MODAL`.

## Consecuencias
- Quedan listas la máquina de estados `EnCurso → Confirmada / Cancelada`, las filas en `pago` (`RN-22`) y `movimiento_cc` (`CARGO`), el evento `VentaConfirmada` en `outbox` para `T-PC1-17` y `PC-3`, y la prueba E2E real de `CP-37` sobre `ModalCobro`.
- Se actualizaron tres pruebas heredadas conforme al avance del plan: `backend/cmd/server/clientes_test.go` y `frontend/src/lib/clientesApi.test.ts` (ampliación de `GET /api/caja/features`), y `frontend/src/teclado/caja.test.ts` (habilitación de `Espacio`, `F11`, `F5`–`F8`, `J` y `P` en cobro en `ACCIONES_IMPLEMENTADAS`).
- `config/atajos.json`, `backend/migrations/`, `docs/analisis-funcional.md` y `docs/PLAN_IMPLEMENTACION.md` no cambian.
- Cambios en `CLAUDE.md`: ninguno.

## Cómo se revierte
1. En `backend/`: revertir el cableado de `pos.NuevoCompleto` en `cmd/server/main.go`, quitar `pos/adaptadores/usuarios`, los métodos de cobro/cancelación de `pos/adaptadores/http/cobro.go`, `pos/servicio/cobro.go`, `pos/dominio/cobro.go`, `RegistradorCobros` en `pos/adaptadores/contabilidad`, `RegistrarCobroVentaEnTx` / `InsertarPagoVenta` / `ListarPagosDeVenta` en `contabilidad`, y la validación/exposición de `impresion_modo` e `impresion_default` en `shared/flags`.
2. En `frontend/`: quitar `ModalCobro.svelte`, `ModalCancelarTicket.svelte`, `lib/cobro.ts` y el vector `testdata/dinero/cobro.json`; retirar las 8 acciones de `T-PC1-16` de `ACCIONES_IMPLEMENTADAS`; revertir `CajaPC.svelte`, `teclado/caja.ts`, `stores/ticket.svelte.ts`, `lib/ticket.ts`, `lib/clientesApi.ts` y sus pruebas asociadas.
