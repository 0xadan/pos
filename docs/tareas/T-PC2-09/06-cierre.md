# Cierre — T-PC2-09 Cobros recibidos

## Qué se hizo
- **Base y dominio:** migración `0016_cobros_recibidos.sql` (`cobro_recibido` `STRICT` de solo agregado, `cobro_recibido_consulta` para estado offline/última consulta, `ver_cobros` y `sonido_cobros` en `cuenta_cobro`, índice `intento_cobro_order`). Entidad, máquina 7.4 y `ClasificarPagoRecibido` (RN-23.1, sin `payer`) en `pagos/dominio/cobro_recibido.go`.
- **Poller, 429 y API:** `ControlLimiteMP` compartido entre `CorrerPollerCobros` (30–60 s) y `pos/servicio/poller_qr.go` (`CoordinadorCuentaMP`), adaptadores MP/falso/SQLite/HTTP (`GET /api/cobros-recibidos`, `POST .../actualizar`, `PUT /api/cuentas-cobro/{id}/cobros`) y `config/cobros_recibidos.json` con PIN (RN-21) y efecto inmediato.
- **Frontend:** `PanelCobrosRecibidos.svelte` (cuenta visible, filtro, resalte y sonido por cuenta sin sonar con modal de cobro abierto), `#/cobros-recibidos` (pantalla completa, offline con última consulta, lector ignorado RN-15) y controles en Configuración.
- **Documentación:** `CHANGELOG.md`, ADR `docs/decisiones/0033-cobros-recibidos.md` e índice `docs/decisiones/README.md`, `CLAUDE.md` (Stack y Red), `AGENTS.md` y adaptadores regenerados. `config/atajos.json` y `docs/analisis-funcional.md` sin cambios.
- **Verificación (F5) y Revisión (F4):** 6 revisores aprobados en 2 rondas (0 bloqueantes, 0 importantes); `make test`, `make lint`, `make test-e2e` (160/160), `guardarrailes.py` (0 errores) y `trazabilidad.py` (2/2: `RF-80`, `RN-23`) en verde.

## Qué quedó fuera
- Vínculo de cobro recibido con pago manual en caja (`pago_id`) → `T-PC2-07`.
- Facturación automática, **Pausar**, facturar a mano, "No es venta", NC y columnas fiscales de `cuenta_cobro` → `T-PC3-11`.

## Entrada de CHANGELOG
- `T-PC2-09`: panel de cobros recibidos en caja, pantalla completa **Cobros recibidos**, configuración por cuenta e intervalo 30–60 s con PIN, espera 429 compartida y soporte offline (ver `CHANGELOG.md`).

## Mensaje de commit propuesto
```text
T-PC2-09: cobros recibidos en caja y pantalla completa
```

## Pasos [Persona]
Ninguno obligatorio para cerrar la tarea.
- Validación manual en `make dev` (`POS_MP=falso`): ver los 4 pasos en `docs/tareas/T-PC2-09/05-verificacion.md` (dos cuentas, `CP-51`, modal abierto, pantalla completa y corte/offline).
- Opcional (producción): probar 1 envío real MP→MP para confirmar `operation_type = money_transfer` y `collector_id` anotado en ADR 0033.

## Aprobación
- Dueño aprobó: pendiente · Commit: —
- Plan: sin tildar (lo hace el orquestador con la aprobación del Dueño).
