# Cierre — T-PC6-03 Agenda de proveedores

Modo backend (§12.2): backend y API cerrados; la pantalla queda en `docs/tareas/FRONTEND-PENDIENTE.md`. Riesgo alto (migración sobre `compra`, importes y estados de `PEDIDO_PROVEEDOR`).

## Qué se hizo
- Migración `0051_agenda_proveedores` (provisoria): `compra.pedido_id` (`ADD COLUMN`, FK, índice parcial), trigger que valida el pedido al crear la compra, trigger que impide anular un pedido con compras, y tabla STRICT `pago_pendiente_proveedor` con CHECKs, transiciones (`PENDIENTE` → `PAGADO` o `ANULADO`, finales) y solo agregado.
- Catálogo: comparación pedido contra recibido (pura en dominio y solo lectura; faltantes, de menos, de más, no pedidos), cierre del pedido a mano (`RECIBIDO` o `ANULADO`, este último solo sin compras), y agenda de pagos pendientes con alta idempotente, `pago_repetido` con `aceptar_repetido`, pagar, anular y avisos de vencimiento (vence hoy o mañana: advertencia; vencido: grave; día local de Buenos Aires).
- Compras manuales y de boleta aceptan `pedido_id` opcional (misma clave antes que el pedido; misma clave con otro pedido → `409 solicitud_repetida`).
- 9 rutas nuevas o cambiadas, solo Dueño (`permisos.Vedadas`), sin PIN ni `LOG_AUDITORIA`, sin eventos de WebSocket.
- Ajustes del abogado del diablo aplicados (ver `02-plan.md`, «Ajustes por el abogado del diablo»).
- ADR 0069, propuesta 0044 (para aprobar: suma `PAGO_PENDIENTE_PROVEEDOR` a 7.2 y a la lista de registros de solo agregado), entrada en CHANGELOG, entrada en `FRONTEND-PENDIENTE.md` e idea en `docs/ideas.md` (corregir el vínculo después de guardar, fuera de alcance).

## Qué quedó fuera
- Pantalla «Agenda de proveedores», selector de pedido en la compra y sus Playwright (HU-14 `@PC-6` «Faltantes al recibir la compra», CP-71 en pantalla, aviso de mañana).
- Pagar el pendiente desde caja con `Y` o vincularlo a `movimiento_caja`; agenda con «visita hoy»; vista previa de la comparación antes de guardar; cierre automático del pedido.
- Corregir el `pedido_id` de una compra después de guardarla (`docs/ideas.md`).
- Stock (T-PC6-04), tablero (T-PC6-06), RF-36/RF-45 (T-PC6-05), IA (T-PC6-09).

## Entrada de CHANGELOG
Ver `CHANGELOG.md` → T-PC6-03.

## Mensaje de commit propuesto
```text
T-PC6-03: agenda de proveedores y pedido contra recibido

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño delegado aprobó: 2026-12-16 (modo autónomo, nivel 4) · Commit: ver merge de `tarea/T-PC6-03`

## Pantalla (modo frontend, 2026-12-18)
Agenda de proveedores, «Pagos cerrados», avisos de pagos en Compras y Control con contador, «Armar pedido» (borrador vacío con buscador si no hay sugeridos), comparación del pedido contra lo recibido, «Recibido»/«Anular pedido» y selector «Pedido» en la compra manual y en la boleta. Pruebas: Vitest 5660, e2e `compras-agenda` 5/5 y 72/72 de las specs afectadas. Comparación con Almacén en `diseno-comparacion.md`. Mensaje de commit: `T-PC6-03: pantalla de la agenda de proveedores`.
