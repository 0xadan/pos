# Plan — T-PC2-06 MP Point

Estado: **aprobado**

## Resumen (lo que ve el Dueño)
El cajero podrá cobrar tarjeta integrada con Mercado Pago Point desde `Espacio` → `4` (con cuotas y recargo opcional en `AJUSTE`), seguir la espera en tiempo real, cancelar con confirmación previa y pasar a carga manual por el monto completo ante caída o sin respuesta (`RN-14`). El Dueño podrá listar y elegir la terminal Point (`terminal_id`) en Configuración → Cuentas de cobro → Mercado Pago y habilitar `"mp_point"` en Opciones (`terminales`). Se verifica en `make test` y `make test-e2e` con el adaptador falso de Point (`POS_MP=falso`, incluido `CP-22`).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/pagos/dominio/terminal.go`, `intento.go`, `mercadopago.go`, `errores.go` | modif. | `TerminalTarjeta` con `PedidoTerminalEstado` y `Token`/`OrdenID`/`Vencimiento`/`StatusMP`/`CancelacionPendiente`/`RequiereAccion`; `MedioIntentoPoint`; `TerminalMP` y `ListarTerminales`; `ErrTerminalOcupada` (`409`). |
| `backend/internal/pagos/adaptadores/mercadopago/point.go`, `cliente.go` | nuevo / modif. | Adaptador real MP Point sobre Orders (`type: "point"`, `cancel` `200`/`202` + `x-allow-cancelable-status: at_terminal`, `refund`) y `GET /terminals/v1/list`. |
| `backend/internal/pagos/adaptadores/falso/point.go`, `falso.go`, `mercadopago.go` | nuevo / modif. | `TerminalPoint` falso (programable y por prefijo `TEST-point-*`: aprueba, rechaza, `409` ocupada, `action_required`, `202`, `429` y timeout recuperable por `Consultar` `CP-22`); `ListarTerminales` falso; ajustar firmas en `TerminalFalsa` y `TerminalManual`. |
| `backend/internal/pagos/adaptadores/manual/manual.go`, `sqlite/token.go`, `servicio/*`, `http/*` | modif. | `GuardarTerminalMP`, `ListarTerminalesMP`, `CobrarPoint`/`ConsultarPoint`/`CancelarPoint` (lee token fuera de tx), `GET /mp/terminales`, `PUT /mp/terminal`, conservar `terminal_id` en edición MP. |
| `backend/internal/contabilidad/dominio/clientes.go` | modif. | En `ValidarCobroVenta`, cuando `TARJETA` viene de `IntentoCobroID != nil` (`!AprobadoManual`), exige `IDExterno` y vuelve opcionales `MarcaTarjeta`/`Cuotas`/`Lote`/`Cupon` (mantiene exigencia estricta en Manual). |
| `backend/internal/pos/dominio/ajustes.go`, `servicio/cobro_point.go`, `servicio/cobro_qr.go`, `poller_qr.go`, `seguidor_qr.go`, `adaptadores/*`, `http/*` | nuevo / modif. | `IniciarCobroPoint`, integración con `pollerQR`/`ControlLimiteMP`, recuperación `CP-22` con `Consultar` obligatorio, `PasarCobroQRAManual` (`RN-14`), recargo `AJUSTE` al confirmar, `POST /api/caja/ticket/cobro-point`. |
| `backend/internal/shared/flags/catalogo.go`, `flags.go`, `http.go`, `backend/cmd/server/main.go` | modif. | Hacer editable `terminales` (`["manual","mp_point"]`), exponer `terminales` en `/api/caja/features` y cablear `ConPoint` según `POS_MP`. |
| `frontend/src/lib/cobroQR.ts`, `cuentasMP.ts`, `components/EsperaPoint.svelte`, `ModalCobro.svelte`, `ConexionMP.svelte`, `CuentasCobro.svelte`, `Flags.svelte`, `views/CajaPC.svelte` | nuevo / modif. | Selección de `terminal_id` en Configuración, flag `mp_point`, flujo integrado `Espacio` → `4` (cuotas/recargo, "Confirmar a mano", espera Point y pase a Manual `RN-14`). |
| `docs/decisiones/0034-mp-point-orders.md`, `CLAUDE.md`, `AGENTS.md` | nuevo / modif. | ADR de MP Point por Orders y actualización de Stack/Red en `CLAUDE.md` (regenerando `AGENTS.md`). |

## Diseño
- **Módulos**: `pagos` (puerto `TerminalTarjeta`, `CuentasMP.ListarTerminales`, adaptadores real y falso MP Point, lectura/elección de `terminal_id`), `pos` (flujo `POINT` en caja, poller por cuenta, `AJUSTE` de cuotas y pase a manual), `contabilidad` (persistencia de `PAGO` `TARJETA` integrado con `id_externo` único), `shared/flags` (`terminales`).
- **Puertos y adaptadores**: `TerminalTarjeta` (`Cobrar`, `Consultar`, `Cancelar`, `Devolver`) recibe `PedidoTerminalCobro` / `PedidoTerminalEstado` / `PedidoTerminalDevolucion` con `Token` (`registro.Secreto` leído fuera de tx en `pagos/servicio`) y `OrdenID`. Cableado dual en `pagos/servicio`: `ConTerminal` (`POS_TERMINAL=manual|falso` para Manual PC-1) y `ConPoint` (`POS_MP=mercadopago|falso`: `mercadopago.Cliente` real vs `falso.TerminalPoint` programable y determinista por prefijo `TEST-point-*` para `make dev`, `make test` y `make test-e2e`).
- **Datos**: **sin migración SQL nueva**. `cuenta_cobro` (`0013`+`0014`) ya posee `terminal_id` y `intento_cobro` (`0015`) ya admite `medio='POINT'`, todos los estados `7.4` y `intento_abierto_cuenta` (1 intento abierto por cuenta MP; se mantiene `F-D1` porque la caja cobra de a una venta y el `pollerQR` ya aísla por cuenta con timeout HTTP 5 s, cubriendo `I2`). `pago` (`0007`) guarda `id_externo = mp:<PagoID>` (`UNIQUE`, `RN-12`) y metadatos de tarjeta si vienen.
- **Estados (7.4)**: implementa para `Venta` `EnCurso → EsperandoPago` (`EvIniciarPagoIntegrado`), `EsperandoPago → Confirmada` (`EvConfirmarIntegrado`) y `EsperandoPago → EnCurso` (`EvPagoFallido`); para `IntentoCobro` `Creado → EsperandoPago | Rechazado | Timeout`, `EsperandoPago → Aprobado | Rechazado | Vencido | Cancelado | Timeout` y `Timeout → Aprobado | Cancelado`. Sin estados nuevos.
- **Flujo Point (`RN-03`, `RN-14`, `CP-22`)**:
  1. `IniciarCobroPoint` valida flag `mp_integracion_enabled` + `"mp_point"` en `terminales`, cuenta MP activa con `admite_tarjeta` y `terminal_id`, calcula recargo de cuotas (`shared/dinero`) sin tocar aún `item_venta`, crea `INTENTO_COBRO` (`medio='POINT'`, `monto = total + recargo`, `external_reference = venta-{id}-{n}`, `X-Idempotency-Key` UUID) guardando `{cuotas, recargo_pb, recargo_centavos}` en `respuesta_json`, y pasa la venta a `EsperandoPago`.
  2. Fuera de tx llama `POST /v1/orders` (`type: "point"`, `config.point.terminal_id`). `409 already_queued_order_for_terminal` rechaza el intento y vuelve a `EnCurso`. `429` delega en `ControlLimiteMP` compartido. Ante timeout en `Cobrar` (sin `mp_order_id`) o durante la espera (`GET`), pasa a `Timeout` y el poller/`Verificar` ejecutan `Consultar` obligatorio (reenvío idempotente de `POST` si falta `mp_order_id`, o `GET /v1/orders/{id}`).
  3. Si `Consultar` devuelve `processed`: en una sola tx (idempotente) inserta `AJUSTE` si `recargo_centavos > 0` (`ActualizarTotalesEnCobro` en `EsperandoPago`), confirma la venta, crea un único `PAGO` `TARJETA` (`id_externo = mp:<id>`) y cierra el intento `Aprobado` (sin abrir cajón).
  4. `Cancelar`: `POST /v1/orders/{id}/cancel` (`x-allow-cancelable-status: at_terminal`, clave UUIDv5) y `Consultar` siempre después; con `202` (`cancellation_requested`) sigue consultando en poller hasta estado final.
  5. Si persiste `Timeout`/`action_required`/sin red: `PasarCobroQRAManual` ejecuta `Consultar` obligatorio; si no aprobó, cierra el intento a `Cancelado`, devuelve la venta intacta a `EnCurso`, audita `COBRO_POINT_MANUAL` y abre `ModalCobro` en carga manual por el monto completo (`RN-14`).
- **Outbox**: `confirmarPoint` publica `VentaConfirmada` en la misma transacción de confirmación; manejadores idempotentes sin cambios.
- **API**: `GET /api/cuentas-cobro/{id}/mp/terminales`, `PUT /api/cuentas-cobro/{id}/mp/terminal` (con PIN `RN-21` y auditoría `CONFIGURACION_CAMBIADA`), `POST /api/caja/ticket/cobro-point` (`{cuenta_cobro_id, monto_centavos, cuotas, recargo_pb, imprimir}`). Reutiliza `GET /api/caja/ticket/cobro-qr` (incluye `POINT` tras F5/reinicio) y `/cobro-qr/{verificar,cancelar,manual}` + eventos WS `cobro_qr` y `cobro_visor`.
- **Frontend**: `ConexionMP.svelte` lista/elige `terminal_id` con controles gráficos. `ModalCobro.svelte` (`Espacio` → `4`) muestra vista Point (cuotas, recargo %, total, "Confirmar a mano" y botones gráficos `ADR 0028`) o Manual según flag/cuenta/respaldo. `EsperaPoint.svelte` muestra monto, terminal, estado, `Verificar ahora`, `Cancelar cobro (Esc)` y `Pasar a Manual`; `teclado/` mantiene lector bloqueado (`CP-37`).

## Plan de pruebas

### Tanda 1 — Dominio y adaptadores
| Prueba / Archivo | Tipo | Casos clave | Cubre |
| :--- | :--- | :--- | :--- |
| `backend/internal/pagos/dominio/terminal_test.go`, `intento_test.go` | tabla Go | Estados `TerminalTarjeta`, `MedioIntentoPoint`, recargo en PB y `ErrTerminalOcupada` | RF-53, RN-03, RN-08 |
| `backend/internal/contabilidad/dominio/clientes_test.go` | tabla Go | `ValidarCobroVenta` tarjeta integrada (`IDExterno`, cuotas/lote opcionales) vs Manual estricta | RF-06, RN-12 |
| `backend/internal/shared/flags/edicion_test.go`, `features_qr_test.go` | tabla Go | Edición de `terminales` (`manual`, `mp_point`) y exposición en `/api/caja/features` | RF-53, RF-07 |
| `backend/internal/pagos/adaptadores/mercadopago/point_test.go`, `cliente_test.go` | `httptest` | `POST /v1/orders` (`type: point`), `GET`, `cancel` (`200`/`202` + header), `refund`, `409`, `429`, `GET /terminals/v1/list` | RF-53, RF-07, RNF-13 |
| `backend/internal/pagos/adaptadores/falso/point_test.go`, `mercadopago_test.go` | unidad Go | `TerminalPoint` por prefijo `TEST-point-*` (ok, `CP-22`, `409`, `202`, `action_required`, `429`) y `ListarTerminales` | RF-53, CP-22, RN-14 |

### Tanda 2 — Integración backend
| Prueba / Archivo | Tipo | Casos clave | Cubre |
| :--- | :--- | :--- | :--- |
| `backend/internal/pagos/servicio/mercadopago_test.go`, `adaptadores/http/mercadopago_test.go` | integración (SQLite temp.) | `GET /mp/terminales` y `PUT /mp/terminal` con PIN (`RN-21`) y auditoría; conservar `terminal_id`; token fuera de tx | RF-07, RN-21, RNF-13 |
| `backend/internal/pos/servicio/cobro_point_test.go` | integración (SQLite temp.) | Flujo Point completo (`AJUSTE` al confirmar sin huérfanos, `PAGO` `TARJETA` `id_externo` único, sin cajón) y `409` ocupada | RF-53, RF-06, RN-03, RN-08, RN-12 |
| `backend/internal/pos/servicio/cobro_point_test.go`, `poller_qr_test.go` | integración (SQLite temp.) | `CP-22` timeout recuperado por `Consultar` sin segundo cobro; `202` cancelación pendiente; `429` `ControlLimiteMP`; reintento `CP-36` | RF-53, RN-14, RNF-13, CP-22, CP-36 |
| `backend/internal/pos/servicio/cobro_point_test.go`, `adaptadores/http/cobro_point_test.go` | integración HTTP + SQLite | `RN-14` pase a Manual por monto completo tras `Consultar` obligatorio + auditoría `COBRO_POINT_MANUAL`; `POST /cobro-point` y F5 | RN-14, RN-21, RF-53 |

### Tanda 3 — Pantalla
| Prueba / Archivo | Tipo | Casos clave | Cubre |
| :--- | :--- | :--- | :--- |
| `frontend/src/lib/cobroQR.test.ts`, `cuentasMP.test.ts`, `stores/cobroQR.test.ts` | Vitest | Payload Point con recargo PB, estado `EsperaPoint`, armado de terminales MP y flag `mp_point` | RF-53, RF-07, RN-08 |
| `frontend/src/teclado/cobroQR.test.ts`, `bloqueo.test.ts` | Vitest | Atajo `Espacio` → `4` en Point y bloqueo de ráfaga del lector durante espera Point | RN-15, CP-37 |
| `frontend/e2e/cuentas-mp.spec.ts`, `cobro-point.spec.ts` | Playwright E2E | Selección `terminal_id`, cobro Point `Espacio` → `4`, recuperación `CP-22`, pase a Manual `RN-14`, lector ignorado `CP-37` | RF-53, RF-07, RN-14, RN-15, CP-22, CP-37 |

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`.
- Criterio manual: en `make dev`, configurar cuenta MP con terminal `TERM-1` y prender `mp_point` + `mp_integracion_enabled`, cobrar por `Espacio` → `4` en flujo normal y simular `TEST-point-timeout-ok-` comprobando recuperación sin cobro duplicado (`CP-22`) y pase a manual (`RN-14`).
- `[Persona]`: prueba opcional fuera de `make test` con token y terminal Point física real en modo PDV (sin guardar credenciales en el repo).

## Decisiones
- ADR necesario: `docs/decisiones/0034-mp-point-orders.md` (diseño Point Orders, `TerminalTarjeta`, `ValidarCobroVenta`, actualización de `CLAUDE.md` Stack/Red y `AGENTS.md`).
- Propuestas al documento maestro: ninguna.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pagos, revisor-seguridad, revisor-caja

## Fuera de alcance
- "Aprobar manualmente" post-timeout vinculando pagos tardíos y pagos mixtos digitales (`T-PC2-07`); medición de 50 cobros QR (`T-PC2-08`); facturación ARCA / `CUIT_RUBRO` / tope `RN-09` (`PC-3`); Cajero PIN en manual (`PC-4`); Payway (`T-PC6-07`).

## Riesgos
- La API real de Point Orders (`transactions.payments[0]` y `GET /terminals/v1/list`) no se ejecuta en `make test`; sus respuestas exactas quedan como supuesto validado por contrato oficial hasta la prueba `[Persona]`.
- `intento_abierto_cuenta` (`0015`) bloquea iniciar Point si la misma cuenta tiene un QR abierto en `Timeout` hasta que el poller o el cajero lo cierren (aceptado: una venta por vez en caja).
