# Análisis — T-PC2-06 MP Point

## Tarea (del plan)
> Adaptador `TerminalTarjeta` para Point por API de Orders, con `Consultar` antes de reintentar (RF-53, RN-14).
> *Acepta:* CP-22 con el adaptador falso de Point.

Marcas: ninguna (etapa PC-2).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-53 | Puerto `TerminalTarjeta` (`Cobrar`, `Consultar`, `Cancelar`, `Devolver`): Manual (PC-1), MP Point (PC-2), Payway (PC-6). | Adaptador **MP Point** por API de Orders + falso de Point en pruebas; `Consultar`/`Cancelar` integrados al flujo de intento. |
| RN-14 | Ante timeout ejecutar `Consultar`; nunca reintentar sin consultar; si no responde, pasar a carga manual por monto completo. | Total: `Consultar` obligatorio ante timeout/sin respuesta y pase a tarjeta manual por el monto completo. |
| RF-06 | Medios digitales y `PAGO` por separado (`TARJETA`). | Cobro integrado con Point por el total (mixtos digitales van en T-PC2-07). |
| RF-07 | Cuentas asociadas a CUIT con token y caja/terminal MP (`terminal_id`). | Configurar `terminal_id` Point (listando vía `GET /terminals/v1/list`) en la cuenta MP. |
| RN-03 | `INTENTO_COBRO` con `external_reference` y `X-Idempotency-Key` UUID; confirma en `processed`; cancelar y consultar al cerrar. | Total para intentos `medio = 'POINT'` (máquina 7.4). |
| RN-08 / RN-04 | Recargo por cuotas como línea `AJUSTE`, incluido en el `PAGO` de tarjeta. | Mantener `AJUSTE` por cuotas antes de enviar a Point si aplica recargo. |
| RN-12 / RNF-13 | `UNIQUE` sobre `pago.id_externo`; clave idempotente y `Consultar` antes de reintentar. | Guardar `id_externo` único del pago Point en `PAGO`; idempotencia en órdenes/consultas. |
| CU-01 Alt. A / CU-05 | `Espacio` → `4` → terminal, cuotas/recargo, `INTENTO_COBRO` (`type: point`), `EsperandoPago` → `Aprobado`/`Timeout`/etc. | Flujo integrado de tarjeta Point (Manual sigue como respaldo). |
| RN-15 / RN-21 | Lector ignorado en modal de cobro; auditoría de acciones sensibles. | Sin cambios de atajos; mantener bloqueo del lector y auditoría en pase a manual. |

### Escenarios y Casos de Prueba
- No hay escenarios Gherkin etiquetados `@PC-2` en `docs/analisis-funcional.md`.
- **CP-22** (Acepta): Timeout de terminal (aprueba y se pierde respuesta) → `Consultar` recupera la aprobación; sin segundo cobro (con adaptador falso de Point).
- Relacionados: **CP-36** (reintento con nueva clave/referencia) y **CP-37** (lector ignorado durante el cobro).

### Reglas de CLAUDE.md que aplican
- **Dinero en centavos (`int64`)**: montos y recargos en PB sin `float`; formateo decimal exacto.
- **Idempotencia**: `INTENTO_COBRO` único (`venta-{id}-{intento}` + UUID); `Consultar` antes de reintentar; `UNIQUE` en `pago.id_externo`.
- **Pruebas automáticas**: nunca credenciales ni Point reales en `make test`/`make test-e2e`; usar adaptador falso y `httptest`.
- **Red y secretos**: solo `127.0.0.1`; token cifrado (AES-256-GCM), solo en `Authorization`, nunca en logs/API; compartir `ControlLimiteMP` ante 429.
- **Estados 7.4 e interfaz (ADR 0028)**: sin estados nuevos; controles gráficos visibles además de `Espacio` → `4`; tablas de solo agregado.

## Contrato API MP Point Orders (investigación oficial 2026-12-11)
- **Crear orden**: `POST /v1/orders` (`201`) con `type: "point"`, `external_reference`, `expiration_time` (`PT15M`), `transactions.payments[0].amount`, `config.point.terminal_id`, `X-Idempotency-Key` (no requiere `total_amount`).
- **Consultar**: `GET /v1/orders/{order_id}` (`200`). Sin búsqueda por `external_reference` para Point: ante timeout en `POST` sin `order_id`, reintentar `POST` con igual `X-Idempotency-Key` y body (`423 resource_locked` si sigue en curso).
- **Estados**: `created`, `at_terminal` (en curso), `processed` (aprobada; pago en `transactions.payments[0].id` / `reference_id`), `failed`, `canceled`, `expired`, `action_required` (ambiguo en PDV: requiere verificar en terminal), `refunded`.
- **Cancelar**: `POST /v1/orders/{id}/cancel` con `X-Idempotency-Key` y `x-allow-cancelable-status: at_terminal`. Devuelve `200` (`canceled`) o `202 Accepted` (`at_terminal` con `cancellation_requested`; seguir consultando hasta estado final). `409 cannot_cancel_order` si no admite cancelación.
- **Devolver**: `POST /v1/orders/{id}/refund` con `X-Idempotency-Key` (sin body = total; `transactions: [{id, amount}]` = parcial).
- **Terminales**: `GET /terminals/v1/list` (vigente; no usar `/point/integration-api/devices`). Errores clave: `409 already_queued_order_for_terminal`, `429` con `Retry-After`.

## Fuera de alcance
- "Aprobar manualmente" (CU-01 Alt. D), vínculo posterior sin duplicar y pagos mixtos digitales → **T-PC2-07**.
- Medición de 50 cobros QR seguidos → **T-PC2-08**.
- Factura C por pago digital / `CUIT_RUBRO` / tope RN-09 → **PC-3**; Cajero → **PC-4**; Payway → **T-PC6-07**.

## Huecos a resolver en F2 (sin bloqueantes)
1. **Modelo de cuenta**: `terminal_id` sobre cuenta `MP` existente (sin duplicar token/`mp_user_id`, alineado a ADR 0029).
2. **Flags**: activar con `"mp_point"` en `features.terminales` + `mp_integracion_enabled` (Manual sigue como respaldo).
3. **Cobro por el total**: Point integrado cobra por el total hasta T-PC2-07 (mixtos digitales).
4. **`Devolver`**: implementado en el adaptador `TerminalTarjeta` sin alterar devolución local en `Alt+T`.
5. **Recargo/pase manual**: recargo previo opcional (`AJUSTE`, default 0); al pasar a carga manual por RN-14 se piden marca/cuotas/lote/cupón por el monto completo.
6. **Concurrencia QR + Point (`F-D1`)**: revisar en F2 si `intento_abierto_cuenta` sigue 1 por cuenta (una caja física cobra de a una venta).
