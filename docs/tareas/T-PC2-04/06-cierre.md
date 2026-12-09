# Cierre — T-PC2-04 Poller central por cuenta y eventos por WebSocket

Commit base: `bbb879e` · Etapa: PC-2 · Fase: F6 (documentación) completa.

## Qué se hizo
- **Poller por cuenta** (`pollerQR`, en `pos/servicio`): reemplaza el seguidor global. Una consulta por cuenta de Mercado Pago cada 2 s, solo mientras esa cuenta tiene un cobro abierto. Sin cobros abiertos no sale nada a internet. Con dos cobros en la misma cuenta hay un solo poller.
- **Espera ante 429**: si Mercado Pago pide esperar, la cuenta espera lo que indique `Retry-After` (acotado a 2–120 s en el servicio; el adaptador lo recorta a 24 h) o 4, 8, 16 y 30 s si no viene. Un 429 ya no cuenta como «sin conexión» ni como fallo. A los 60 s de espera seguidos se habilita **Pasar a Manual**.
- **Verificar y Cancelar** durante la espera responden «Probá en N s» sin salir a la red.
- **Lock por intento (M3)**: `Iniciar` toma el lock dentro de la transacción; el poller usa `TryLock` y relee antes de actuar. Se quitó el bloque global `muQR`.
- **R2-1**: un intento `Timeout` sin orden, con token rechazado, sin conexión o 429, y pasado su vencimiento más 30 s, se cierra solo como `Cancelado` con aviso «revisá en Mercado Pago».
- **WebSocket**: `cobro_qr` suma `limitado` y `reintento_en`, y se publica al entrar y salir de la espera y al cruzar los 60 s. Nuevo `cobro_visor` (`venta_id`, `monto_centavos`, `estado`, `vence_en`) para la pantalla de cliente de PC-5; la caja lo ignora. Sin pantalla nueva.
- **Frontend**: el modal de cobro muestra el aviso de espera con la cuenta regresiva, como estado de aviso y no de error.
- **Documentación de F6**:
  - ADR `docs/decisiones/0031-poller-por-cuenta-429.md`: reemplaza el punto 6 de 0030 y ajusta el 12. El encabezado de 0030 lo anota.
  - `CLAUDE.md`: Stack y regla **Red** actualizadas. `scripts/agentes/generar.py` regenerado (`AGENTS.md`, único archivo que cambió).
  - `CHANGELOG.md`: entrada T-PC2-04 en «Agregado».
- Verificación de F5 (`05-verificacion.md`): `make test`, `make lint` y `make test-e2e` (151 pruebas, `cobro-qr` 13/13) en verde, sobre el working tree antes de esta fase. Esta fase solo toca documentación.

## Qué quedó fuera
- **Pendientes (no bloquean el cierre):**
  - T-PC2-05 usa el mismo poller por cuenta para la detección de transferencias.
  - T-PC2-06 revisa F-D1 (índice «un abierto por cuenta» para todos los medios) y la decisión I2 de 0031 (una cuenta lenta demora la vuelta de las demás), si Point suma operaciones lentas.
  - PC-5 implementa la pantalla del visor sobre `cobro_visor`, con el dispositivo `VISOR` y el flag `visor_cliente_enabled`.
  - T-PC2-09 usa la propuesta 0021 (ver abajo).
- **Límite de 429 no probado con Mercado Pago real.** Las pruebas usan `httptest` y el adaptador falso. Queda como supuesto de ADR 0031.
- **Visor del cliente (RF-52):** sin pantalla, dispositivo ni flag (PC-5).
- **Archivos que no son de esta tarea y no entran en el commit:**
  - `docs/tareas/T-PC2-02/clasificar_movimientos.py` y `docs/tareas/T-PC2-02/listar_movimientos.py`: sin seguir, de T-PC2-02.
  - `docs/propuestas/0021-panel-cobros-recibidos-caja.md`: propuesta del Dueño, aprobada y **sin aplicar** al documento maestro. No se toca acá.
- **Documento maestro:** sin cambios. `docs/analisis-funcional.md` no se editó.
- **Plan:** no se tildó la tarea. Lo hace el orquestador con la aprobación del Dueño. `ESTADO.md` (fase y bitácora de F6) también lo actualiza el orquestador.

## Entrada de CHANGELOG
```markdown
- T-PC2-04: el cobro con QR aguanta mejor los límites de Mercado Pago.
  - Si Mercado Pago pide esperar, el cobro muestra «Mercado Pago pide esperar. Volvemos a consultar en N s.» y sigue solo. Recién aparece **Pasar a Manual** si la espera dura 60 segundos seguidos.
  - Mientras hay espera, **Verificar** y **Cancelar** te dicen cuánto falta («Probá en N s»).
  - La caja consulta Mercado Pago cada 2 segundos solo para la cuenta con un cobro abierto. Si una cuenta tiene espera, no frena a las demás.
  - Si un cobro quedó sin orden en Mercado Pago y ya pasó su vencimiento, se cierra solo y te avisa «revisá en Mercado Pago» hasta que toques **Entendido**.
  - La caja ya emite los datos del cobro para una futura pantalla de cliente (RF-52), que llega en PC-5.
```

## Mensaje de commit propuesto
```text
T-PC2-04: poller central por cuenta y eventos por WebSocket

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno: el plan no marca pasos [Persona] en T-PC2-04)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
