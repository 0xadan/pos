# Cierre — T-PC2-06 MP Point

## Qué se hizo
- **Puerto y adaptadores (`pagos`):** `TerminalTarjeta` con `PedidoTerminalEstado`/`RespuestaTerminal` (`OrdenID`, `PagoID`, `MontoCentavos`, `StatusMP`, `CancelacionPendiente`, `RequiereAccion`); adaptador real MP Point sobre Orders (`type: "point"`, `GET /terminals/v1/list`, `cancel` `200`/`202` con `x-allow-cancelable-status: at_terminal`, `refund`); adaptador falso `TerminalPoint` (`POS_MP=falso`) programable y por prefijo `TEST-point-*`; endpoints `GET /mp/terminales` y `PUT /mp/terminal` con PIN (`RN-21`).
- **Caja, recargo y validación (`pos`, `contabilidad`, `shared/flags`):** `IniciarCobroPoint` (`POST /api/caja/ticket/cobro-point`), poller 2 s y `ControlLimiteMP` compartidos, recuperación `CP-22` por `Consultar` obligatorio, `PasarCobroQRAManual` (`RN-14`, `COBRO_POINT_MANUAL`), recargo `AJUSTE` persistido solo al confirmar, `ValidarCobroVenta` para tarjeta integrada vs Manual y flag editable `terminales` (`"mp_point"`).
- **Frontend:** selector de `Terminal Point` en `ConexionMP.svelte`, flag `Mercado Pago Point` en `Flags.svelte`, flujo `Espacio` → `4` en `ModalCobro.svelte` (cuotas/recargo, **Confirmar a mano**), `EsperaPoint.svelte` y bloqueo del lector (`CP-37`).
- **Documentación:** `CHANGELOG.md`, ADR `docs/decisiones/0034-mp-point-orders.md` (y `docs/decisiones/README.md`), `CLAUDE.md` (Stack y Red), `AGENTS.md` regenerado y corrección en `03-implementacion.md` (`stores/cobroQR.test.ts`). `config/atajos.json` y `docs/analisis-funcional.md` sin cambios.
- **Revisión (F4) y Verificación (F5):** 6/6 revisores aprobados tras Ronda 2; `make test` (Go 71 paq., Vitest 1621), `make lint`, `make test-e2e` (166/166), `guardarrailes.py` (0 errores) y `trazabilidad.py` (3/3: `RF-53`, `RN-14`, `CP-22`) en verde.

## Qué quedó fuera
- "Aprobar manualmente" post-timeout vinculando pagos tardíos y pagos mixtos digitales (`T-PC2-07`); medición de 50 cobros QR (`T-PC2-08`); facturación ARCA (`PC-3`); Cajero (`PC-4`); Payway (`T-PC6-07`).

## Entrada de CHANGELOG
- `T-PC2-06`: configuración de `Terminal Point` y flag **Mercado Pago Point**, cobro con tarjeta en caja (`Espacio` → `4`) con cuotas/recargo opcional, espera en tiempo real, recuperación ante corte (`CP-22`), **Confirmar a mano** y **Pasar a Manual** (`RN-14`).

## Mensaje de commit propuesto
```text
T-PC2-06: cobro con tarjeta en Mercado Pago Point por Orders
```

## Pasos [Persona]
Ninguno obligatorio para cerrar la tarea.
- Validación manual en `make dev` (`POS_MP=falso`): ver los 5 pasos en `docs/tareas/T-PC2-06/05-verificacion.md` (flujo normal, `CP-22` con `TEST-point-timeout-ok-cp22` y pase manual `RN-14` con `TEST-point-caido-rn14`).
- Opcional (fuera de esta tarea): probar cobro, cancelación `202` y devolución reales con una terminal Point física en modo PDV sin guardar credenciales en el repo.

## Aprobación
- Dueño aprobó: pendiente · Commit: —
- Plan: sin tildar (lo hace el orquestador con la aprobación del Dueño).
