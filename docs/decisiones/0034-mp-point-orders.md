# 0034 — Cobro con Mercado Pago Point por API de Orders, recuperación `CP-22` y tarjeta integrada

- Estado: aceptada (2026-12-11). Extiende ADR 0024, ADR 0029, ADR 0030, ADR 0031 y ADR 0033 para cobros con tarjeta en terminal Mercado Pago Point.
- Tarea: T-PC2-06
- Requisitos: RF-53, RN-14, RF-06, RF-07, RN-03, RN-04, RN-08, RN-12, RN-15, RN-21, RNF-13, CU-01 (Alt. A), CU-05, CP-22, CP-36, CP-37

## Contexto
Con las cuentas conectadas a Mercado Pago (`T-PC2-02`) y el poller compartido por cuenta con espera ante 429 (`T-PC2-04`, `T-PC2-09`), faltaba habilitar el cobro con tarjeta integrada en terminal **Mercado Pago Point** desde `Espacio` → `4` (`RF-53`, `RN-14`).

En `T-PC1-23` (ADR 0024) el puerto `TerminalTarjeta` solo contemplaba carga manual y `ValidarCobroVenta` exigía siempre `MarcaTarjeta`, `Cuotas`, `Lote` y `Cupon`. Además, el recargo opcional por cuotas es un ítem `AJUSTE` (`RN-08`), pero insertarlo al abrir la orden dejaría ajustes huérfanos si el cobro se cancela o pasa a manual (`RN-14`). Por último, en la API vigente de Mercado Pago, Point opera sobre Orders (`type: "point"`) sin búsqueda por `external_reference`, lo que exige un mecanismo idempotente para recuperar timeouts cuando aún no se recibió el `order_id` (`CP-22`).

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| API de Mercado Pago Point | API de Orders (`POST /v1/orders` con `type: "point"`, `GET /v1/orders/{id}`, `cancel`, `refund`) y `GET /terminals/v1/list` | API legacy `/point/integration-api/devices` y `/payment-intents` | Orders es la API vigente de MP, comparte cliente `net/http` y control 429 con QR (`0030`, `0031`) |
| Timeout sin `order_id` (`CP-22`) | `Consultar` reintenta `POST /v1/orders` con igual `X-Idempotency-Key` y `PedidoOriginal` | Crear una orden nueva o fallar sin consultar | Point Orders no busca por `external_reference`; repetir con igual clave e idempotencia recupera la orden sin doble cobro (`423` si sigue en curso) |
| Recargo por cuotas (`AJUSTE`) | Guardarlo en `respuesta_json` del intento y persistir `AJUSTE` solo al confirmar (`processed`) | Insertar `AJUSTE` al iniciar el cobro y borrarlo si falla | Evita ítems huérfanos y respeta el principio de tablas de solo agregado; el pase a manual vuelve al monto original |
| Validación en `ValidarCobroVenta` | Si `TARJETA` trae `IntentoCobroID != nil && !AprobadoManual`, exigir `IDExterno` y volver opcionales marca/cuotas/lote/cupón | Exigir lote y cupón también en cobros integrados | Point Orders devuelve pago/marca/cuotas y no siempre informa lote/cupón; la carga Manual sigue siendo estricta |
| Esquema y cableado falso | Reutilizar `cuenta_cobro.terminal_id` (`0013`+`0014`) e `intento_cobro` (`0015`, `medio='POINT'`); cablear `ConPoint` con `TerminalPoint` cuando `POS_MP=falso` | Migración nueva o reutilizar `POS_TERMINAL` | Sin migración SQL necesaria y permite mantener Manual (`POS_TERMINAL`) como respaldo junto a Point (`POS_MP`) |

## Decisión
Elegimos la **opción A** en todos los puntos:

1. **Puerto `TerminalTarjeta` (`pagos/dominio/terminal.go`)**:
   - `PedidoTerminalCobro` agrega `Token` (`registro.Secreto`, leído fuera de transacción en `pagos/servicio`), `ReferenciaExterna` (`venta-{id}-{intento}`), `Descripcion` y `Vencimiento`.
   - `PedidoTerminalEstado` recibe `CuentaCobroID`, `OrdenID`, `ClaveIdempotencia`, `Token` y `PedidoOriginal *PedidoTerminalCobro` (para recuperar por `POST` idempotente cuando falta `OrdenID`).
   - `RespuestaTerminal` agrega `OrdenID`, `PagoID`, `MontoCentavos`, `StatusMP`, `CancelacionPendiente` y `RequiereAccion`.
   - `CuentasMP` suma `ListarTerminales(ctx, token)` (`GET /terminals/v1/list`) y el servicio expone `GuardarTerminalMP` y `ListarTerminalesMP` (`GET /api/cuentas-cobro/{id}/mp/terminales`, `PUT /api/cuentas-cobro/{id}/mp/terminal` con PIN `RN-21` y auditoría `CONFIGURACION_CAMBIADA`). `ModificarCuenta` conserva `terminal_id`.

2. **Adaptador real MP Point (`pagos/adaptadores/mercadopago/point.go`)**:
   - **`Cobrar`**: `POST /v1/orders` con `type: "point"`, `external_reference`, `expiration_time` (`PT{s}S`), `config.point.terminal_id`, `transactions.payments[0].amount` formateado desde centavos sin `float`, cabecera `X-Idempotency-Key` (UUID del intento) y token solo en `Authorization: Bearer`. `409 already_queued_order_for_terminal` mapea a `ErrTerminalOcupada` y `429` alimenta `ControlLimiteMP`.
   - **`Consultar`**: `GET /v1/orders/{id}`; si `OrdenID` está vacío y viene `PedidoOriginal`, reintenta `POST /v1/orders` con la misma `X-Idempotency-Key` y cuerpo (`CP-22`). Mapea `processed` (parseando `transactions.payments[0].amount` con `dinero.ParsearPuntoExacto` e `id_externo = mp:<PagoID>`), `failed`, `canceled`, `expired`, `refunded` y `action_required` (`RequiereAccion = true`, pendiente en PDV).
   - **`Cancelar`**: `POST /v1/orders/{id}/cancel` con `X-Idempotency-Key` (UUIDv5 derivada de la clave del intento) y cabecera `x-allow-cancelable-status: at_terminal`. Admite `200 OK` (`canceled`) y `202 Accepted` (`at_terminal` con `status_detail: cancellation_requested`, marcando `CancelacionPendiente = true` para seguir consultando en el poller hasta el estado final). Siempre se ejecuta `Consultar` detrás de cancelar.
   - **`Devolver`**: `POST /v1/orders/{id}/refund` con `X-Idempotency-Key` (sin body para devolución total; `transactions: [{id, amount}]` para parcial). *Reservado (T-PC6-13, PC-2 H5):* el método existe en el adaptador pero ninguna pantalla ni servicio lo llama hoy; se usa cuando una devolución de cobro Point lo pida.

3. **Adaptador falso `TerminalPoint` (`pagos/adaptadores/falso/point.go`)**:
   - Con `POS_MP=falso` (`make dev`, `make test`, `make test-e2e`), `cmd/server` cablea `ConPoint` con `falso.NuevaTerminalPoint` y `ConTerminal` con Manual/Falso según `POS_TERMINAL`.
   - `TerminalPoint` es programable en pruebas Go y determinista por prefijo de token (`TEST-point-timeout-ok-` para timeout en `Cobrar` recuperable por `Consultar` en `CP-22`, `TEST-point-ocupada-` para `409`, `TEST-point-action-` para `action_required`, `TEST-point-rechaza-` para `failed`, `TEST-point-caido-` para sin conexión y `TEST-point-limite-`/`TEST-point-limite5-` para `429`).

4. **Flujo Point en caja, recargo `AJUSTE` y pase a Manual (`pos/servicio/cobro_point.go`, `RN-14`)**:
   - `IniciarCobroPoint` (`POST /api/caja/ticket/cobro-point`) exige flag `mp_integracion_enabled` + `"mp_point"` en `terminales` (`shared/flags`), cuenta MP activa con tarjeta y `terminal_id`, calcula el recargo con `shared/dinero` (`AgregarRecargoCobro` al confirmar) y guarda `{cuotas, recargo_pb, recargo_centavos}` en `respuesta_json` del `INTENTO_COBRO` (`medio='POINT'`) en `Creado`, pasando la venta a `EsperandoPago`.
   - Reutiliza `pollerQR` (cada 2 s por cuenta mientras tiene un intento abierto) y `ControlLimiteMP` compartido (ADR 0031, ADR 0033). Ante timeout/corte en `Cobrar`, pasa `Creado → Timeout` y recupera vía `Consultar`. Ante `409`/rechazo definitivo o vencimiento tras `429` sin `OrdenID`, transiciona respetando 7.4 de `0015` (pasando por `EsperandoPago` cuando corresponde) y devuelve la venta a `EnCurso`.
   - Al confirmar (`processed`), `cobradoPoint` verifica `o.MontoCentavos == i.MontoCentavos` (si viene informado) y unicidad de `id_externo` (`RN-12`); en una sola transacción inserta el `AJUSTE` si `recargo_centavos > 0` (`ActualizarTotalesEnCobro` en `EsperandoPago`), confirma la venta, registra un único `PAGO` `TARJETA` y publica `VentaConfirmada` en outbox (sin abrir el cajón).
   - `PasarCobroQRAManual` ejecuta `Consultar` obligatorio (`RN-14`); si no aprobó, cierra el intento a `Cancelado`, devuelve la venta intacta (sin `AJUSTE`) a `EnCurso`, audita `COBRO_POINT_MANUAL` (`RN-21`) y habilita carga manual en `ModalCobro` por el monto completo.
   - Una cuenta «solo Point» (`admite_tarjeta_manual` apagada) cobra la tarjeta a mano únicamente en la venta cuyo Point se pasó a manual y Mercado Pago todavía no cerró, y solo esa cuenta. `GET /api/caja/ticket/aptitud-cobro` la informa en `point_a_mano`, así el cobro la ofrece también al volver a abrirse (T-NUE-108, I59).

5. **`ValidarCobroVenta` (`contabilidad/dominio/clientes.go`) e interfaz (`ADR 0028`)**:
   - En `ValidarCobroVenta`, un tramo `TARJETA` integrado (`IntentoCobroID != nil && !AprobadoManual`) exige `IDExterno` y vuelve opcionales `MarcaTarjeta`, `Cuotas`, `Lote` y `Cupon`; la carga Manual mantiene la exigencia estricta de todos los datos.
   - El frontend suma selector de `Terminal Point` en `ConexionMP.svelte`, casilla `Mercado Pago Point` en `Flags.svelte`, vista integrada en `ModalCobro.svelte` (`Espacio` → `4`, con botón **Confirmar a mano**) y `EsperaPoint.svelte` (controles gráficos visibles además de teclado, con lector bloqueado según `RN-15` / `CP-37`).

## Supuestos sin probar contra la API real
Ninguna prueba automática llama a Mercado Pago real (`POS_MP=falso` y `httptest`). Quedan sujetos a validación opcional con terminal Point física en modo PDV:
- Estructura exacta de `GET /terminals/v1/list` y de `transactions.payments[0]` en `POST /v1/orders` (`type: "point"`).
- Comportamiento en vivo de `POST /v1/orders/{id}/cancel` (`200` vs `202` con `x-allow-cancelable-status: at_terminal`), `action_required` y `POST /v1/orders/{id}/refund`.

## Consecuencias
- Sin migraciones SQL ni dependencias nuevas; tampoco cambia `config/atajos.json` ni la ayuda `H`.
- Cambios en `CLAUDE.md`: se actualizan las secciones **Stack** (Mercado Pago) y **Red** para incluir MP Point por Orders (`type: "point"`, `GET /terminals/v1/list`, `Consultar` obligatorio, `TerminalPoint` falso con `POS_MP=falso`, poller de 2 s y espera 429 compartida). Después se regenera `AGENTS.md` con `python3 scripts/agentes/generar.py`.

## Cómo se revierte
- En operación: apagar `"mp_point"` en **Configuración → Opciones → Terminales** (o `mp_integracion_enabled`); el cobro con tarjeta vuelve a Manual sin internet.
- En entorno: iniciar con `POS_MP=falso` para usar `TerminalPoint` sin red.
- En un intento abierto: **Cancelar cobro (`Esc`)** o **Pasar a Manual** (`RN-14`).
- En código: revertir el commit de `T-PC2-06` y regenerar `AGENTS.md` desde `CLAUDE.md` (no hay migración SQL que tocar).
