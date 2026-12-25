# 0033 — Cobros recibidos sin venta: esquema `0016`, clasificación RN-23.1, coordinador 429 compartido e intervalo configurable

> Nota (2026-12-25, ADR 0115): el envío entre cuentas de Mercado Pago se reconoce por `operation_type == "money_transfer"`, no por el tipo de pago. Aclara la clasificación RN-23.1.

- Estado: aceptada (2026-12-09). Extiende ADR 0031 y ADR 0032 para el monitoreo periódico de ingresos sin venta.
- Tarea: T-PC2-09
- Requisitos: RF-80, RN-23 (punto 1 y unicidad `mp:<id>`), RF-07, RF-46, RN-15, RN-21, RNF-01, RNF-03, RNF-04, RNF-12, RNF-15, CP-51, 7.2, 7.4

## Contexto
La caja necesita mostrar los ingresos acreditados en las cuentas de Mercado Pago sin venta asociada (transferencias al CVU y envíos entre cuentas MP), tanto en un panel en la pantalla principal como en la pantalla completa **Cobros recibidos** (RF-80, RN-23 punto 1), con aviso visual/sonoro por cuenta sin interrumpir cobros abiertos y soporte offline conservando los cobros guardados y la última consulta.

Hasta `T-PC2-05` la regla **Red** de `CLAUDE.md` permitía consultar `GET /v1/payments/search` únicamente mientras había una transferencia abierta en caja, y los cobros de órdenes QR (`mp:PAY…`) o ventas ya cobradas en caja coexistían con las respuestas de `payments/search` (`payment.id` numérico). Además, el poller de caja (2 s) y el nuevo poller periódico (30–60 s) comparten las mismas cuentas MP y sus límites HTTP 429.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Esquema en SQLite (`0016`) | `cobro_recibido` (`STRICT`, solo agregado, `e2e_fin`, estados 7.4), `cobro_recibido_consulta` (`ultima_consulta_en` persistente) y `ver_cobros` + `sonido_cobros` en `cuenta_cobro` (sin columnas fiscales de PC-3), más índice `intento_cobro_order` | Agregar columnas fiscales de PC-3 ahora o guardar la última consulta solo en memoria | Mantiene las columnas fiscales en `T-PC3-11`, persiste el estado offline tras reinicios (RNF-03) y evita barrer `intento_cobro` al excluir cobros QR |
| Clasificación RN-23.1 y MP→MP | `account_fund` + `bank_transfer` + `cvu` → `TRANSFERENCIA_CVU` (`Recibido`); `money_transfer` con `collector_id == mp_user_id` → `ENVIO_MP` (`Recibido`, a validar opcionalmente con 1 envío real); otros ingresos con `collector_id == mp_user_id` → `OTRO_INGRESO` (`ARevisar`). Descartar salidas, no acreditados, `monto <= 0`, pagos en `pago` o vinculados a `intento_cobro` (`external_reference` / `mp_order_id`). Nunca leer/exponer `payer` | Mandar `money_transfer` a `ARevisar` hasta hacer una PoC bloqueante o mostrar todos los pagos de `payments/search` | Cumple RN-23.1 sin bloquear la tarea ni generar falsos `ARevisar` por ventas QR/transferencias ya cobradas en caja |
| Coordinación 429 y concurrencia | `ControlLimiteMP` compartido en `pagos/servicio` (espera 429 de ADR 0031 + `LockCuenta` por cuenta) usado por `CorrerPollerCobros` y por `pos/servicio/poller_qr.go` vía interfaz `CoordinadorCuentaMP` | Contadores 429 separados en `pos` y `pagos` | Evita que un poller siga pegándole a MP mientras el otro recibió 429 para la misma cuenta y serializa las llamadas por cuenta |
| Configuración del intervalo | Archivo propio `config/cobros_recibidos.json` (`intervalo_s` 30–60 s, default 30 s) editable en Configuración con PIN (RN-21) y aplicación inmediata al poller | Poner `intervalo_s` en `config/features.json` y exigir reinicio | No altera el esquema 10.5 de `features.json` y cumple la aplicación instantánea y auditoría `CONFIGURACION_CAMBIADA` |
| Teclado y atajos | Sin atajo global nuevo en `config/atajos.json`; navegación por botón visible **Ver todos** (ADR 0028) y lector ignorado en `#/cobros-recibidos` (RN-15) | Asignar una tecla global nueva para la pantalla | Evita conflictos en el mapa de teclas de Escaneo y respeta ADR 0028 |

## Decisión
Elegimos la **opción A** en todos los puntos:

- **Migración `backend/migrations/0016_cobros_recibidos.sql`**:
  - `cobro_recibido` (`STRICT`, solo agregado con triggers `cobro_recibido_sin_delete`, `cobro_recibido_sin_reemplazo`, `cobro_recibido_inmutable` y `cobro_recibido_transicion` para las 6 transiciones de 7.4 entre `Recibido`, `ARevisar`, `AFacturar` y `NoEsVenta`), con `id_externo` `UNIQUE` (`mp:<id>`), `monto_centavos > 0`, `fecha_pago` UTC, `tipo`, `estado`, `pago_id` NULL (`UNIQUE` parcial) y `e2e_fin` (6 chars COELSA).
  - `cobro_recibido_consulta` (`STRICT`): guarda `ultima_consulta_en` (último éxito, persiste ante corte de red o reinicio), `ultimo_intento_en` y `estado_consulta` (`OK` | `SIN_CONEXION` | `TOKEN_RECHAZADO`).
  - `cuenta_cobro`: suma `ver_cobros` (`0`/`1`, default `0`) y `sonido_cobros` (`0`/`1`, default `1`); `QuitarMP` apaga `ver_cobros`. Las columnas fiscales de la cuenta quedan para `T-PC3-11`.
  - Índice `intento_cobro_order` sobre `intento_cobro(mp_order_id)`.
- **Clasificación (`pagos/dominio/cobro_recibido.go`, `ClasificarPagoRecibido`)**: descarta pagos con `status != "approved"`, `status_detail != "accredited"`, `monto <= 0`, salidas (`collector_id != 0 && collector_id != mp_user_id`), pagos ya existentes en `pago(id_externo)`, pagos de órdenes de caja (`intento_cobro.external_reference` o `mp_order_id`) y duplicados en `cobro_recibido(id_externo)`. Clasifica `account_fund` + `bank_transfer` + `cvu` como `TRANSFERENCIA_CVU` (`Recibido`), `money_transfer` con `collector_id == mp_user_id` como `ENVIO_MP` (`Recibido`) y cualquier otro ingreso acreditado con `collector_id == mp_user_id` como `OTRO_INGRESO` (`ARevisar`). Nunca lee ni expone `payer`.
- **Coordinador 429 compartido (`pagos/servicio/limite_mp.go`, `ControlLimiteMP`)**: centraliza la racha de 429 (ADR 0031) y un mutex por cuenta (`LockCuenta`) compartido entre `CorrerPollerCobros` (tick 1 s, consulta cada `intervalo_s` para cuentas MP activas con `ver_cobros = 1`) y `pollerQR` de `pos/servicio` (vía `CoordinadorCuentaMP`).
- **Configuración e interfaz**: `config/cobros_recibidos.json` (`{"intervalo_s": 30}`, rango 30–60 s) editable en Configuración con PIN (RN-21) y efecto inmediato. `PanelCobrosRecibidos` en Caja y vista `#/cobros-recibidos` sin atajos nuevos en `config/atajos.json` (solo botón visible, ADR 0028); sin sonido si hay modal de cobro abierto (`CP-51`).

## Consecuencias
- **Validación pendiente de MP→MP (`money_transfer`)**: queda documentado como supuesto sin probar contra la API real de Mercado Pago; si en producción llegara con otro `operation_type` o sin `collector_id`, caerá en `OTRO_INGRESO` (`ARevisar`) sin perderse y podrá validarse opcionalmente con 1 envío real MP→MP.
- **Convivencia 429**: si una cuenta sufre 429 sostenido en el poller periódico, la espera se comparte con los cobros de caja y a los 60 s habilita **Pasar a Manual** en Caja.
- **Cambios en `CLAUDE.md`**: se actualizan la línea de Mercado Pago en **Stack** y la regla **Red** para permitir la consulta periódica cada 30–60 s sobre `GET /v1/payments/search` en cuentas con `ver_cobros` activo, compartiendo espera ante 429 y candado por cuenta (ADR 0031, ADR 0033). Se regenera `AGENTS.md` con `python3 scripts/agentes/generar.py`.

## Cómo se revierte
- Para desactivar el monitoreo sin tocar código ni base: apagar **Ver cobros** en cada cuenta desde **Configuración → Cuentas de cobro** (con PIN). El poller deja de consultar la red para esas cuentas.
- Para revertir el cambio de código: revertir el commit de `T-PC2-09` y restaurar `CLAUDE.md` / `AGENTS.md`. Si la migración `0016_cobros_recibidos.sql` ya fue aplicada, **no se edita ni se borra** (las tablas de registro son de solo agregado); si hace falta volver atrás una instalación completa, se restaura el backup previo (`scripts/volver-atras.sh` / `pos-server restaurar-backup`).
