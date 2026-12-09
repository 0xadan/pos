# 0002 — Detección de transferencias al CVU por API de Mercado Pago

> Nota (2026-12-09, T-PC2-05): el pendiente de MP→MP (`money_transfer`) pasa a T-PC2-09. T-PC2-05 solo acepta `account_fund` (CVU). Ver ADR 0032. Lo demás de este ADR sigue vigente.

- Estado: aceptada (2026-12-08)
- Tarea: T-PC2-01
- Requisitos: RF-08, RF-77, RN-03, RN-12, RNF-04

## Contexto
El documento maestro (secciones 1.3, 1.5 `[S3]`, 10.2 y `RF-08`) condiciona la detección automática de transferencias bancarias al CVU en Mercado Pago (`T-PC2-05`) a una prueba de concepto manual con cuenta real, porque la documentación oficial de Mercado Pago no garantiza que las transferencias recibidas al CVU aparezcan en `GET /v1/payments/search` ni especifica qué campos devuelven. Si la prueba daba negativo, `T-PC2-05` se cancelaba y las transferencias quedaban solo en modo Manual (`RF-77`).

El 2026-12-08 el Dueño ejecutó la prueba manual (fuera de `make test`, con token efímero no guardado en el repositorio) enviando dos transferencias reales chicas al CVU de su cuenta de Mercado Pago: una desde billetera externa (`$12,34`) y otra desde un banco (`$10`). Ambas aparecieron en segundos en `GET /v1/payments/search` con los siguientes campos observados (salida saneada en `docs/tareas/T-PC2-01/persona.md`):

- `id`: entero (`int`, único por operación).
- `status`: `"approved"` y `status_detail`: `"accredited"`.
- `operation_type`: `"account_fund"`.
- `payment_type_id`: `"bank_transfer"`.
- `payment_method_id`: `"cvu"` (en minúsculas).
- `transaction_amount`: número JSON que llega como entero (`10`) si no tiene centavos y como decimal (`12.34`) si los tiene.
- `date_created` y `date_approved`: ISO-8601 con huso `-04:00` (diferencia observada de 0–1 s entre ambas).
- `payer`: en `account_fund` devuelve datos de la **propia cuenta receptora** (no del cliente); `point_of_interaction.transaction_data.bank_info.payer` llega vacío (`{}`), `description` es fijo (`"Bank transfer"`) y `GET /v1/payments/{id}` no agrega campos extra.
- `point_of_interaction.transaction_data.e2e_id` (y `transaction_id`): código COELSA de 22 caracteres único por transferencia (visible en el comprobante del cliente).
- El query param `status=approved` respondió `HTTP 200`.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A — Mantener `T-PC2-05` usando `GET /v1/payments/search` con los filtros confirmados en producción | Detección casi inmediata en caja para transferencias al CVU; reduce carga manual y errores de importe; respaldado por evidencia real. | No hay nombre del pagador en `payer`; ante 2+ transferencias del mismo monto en la ventana (`CP-06`) se desempata por hora e ID de operación. |
| B — Cancelar `T-PC2-05` y dejar transferencias solo en modo Manual (`RF-77`) | Cero dependencia del endpoint legacy `/v1/payments/search`. | Desaprovecha la detección automática confirmada y obliga a verificar cada transferencia en el teléfono. |

## Decisión
Elegimos **Opción A**: **funciona** la detección automática de transferencias al CVU mediante `GET /v1/payments/search`, por lo que `T-PC2-05` **sigue adelante** en el plan.

### Filtros y reglas de parseo para `T-PC2-05`
1. **Parámetros de consulta (URL):**
   - `GET https://api.mercadopago.com/v1/payments/search` con `Authorization: Bearer <token>`.
   - `range=date_created`
   - `begin_date` y `end_date` en formato `yyyy-MM-dd'T'HH:mm:ss.SSSZ` (ej. `2026-12-08T19:35:00.000-03:00`), cubriendo la ventana de `RN-03` (`transferencia_ventana.antes_min` antes de abrir el cobro hasta `despues_min` después).
   - `status=approved`
   - `sort=date_created`, `criteria=desc`, `limit=30`, `offset=0`.
2. **Filtros defensivos en backend (Go):**
   - `status == "approved"` y `status_detail == "accredited"`.
   - `payment_type_id == "bank_transfer"` y `strings.EqualFold(payment_method_id, "cvu")` (tolerar mayúsculas/minúsculas).
   - `operation_type == "account_fund"` (validado para transferencias desde banco y billetera externa al CVU). **Nota para `T-PC2-05`:** antes de fijar el filtro definitivo en `T-PC2-05`, hacer una verificación manual rápida con 1 transferencia **MP→MP** usando el script saneado de `docs/tareas/T-PC2-01/persona.md` para confirmar si llega como `money_transfer` (u otro `payment_type_id`) y, de corresponder, incorporarlo en `T-PC2-05` con un ADR complementario para no descartar clientes que transfieren desde otra cuenta de MP.
   - `transaction_amount`: decodificar con `json.Decoder.UseNumber()` (`json.Number`), convertir con `dinero.ParsearCentavos` (`int64`, sin `float64`) aceptando enteros (`10`) y decimales (`12.34`), y exigir igualdad exacta `centavos == montoEsperadoCentavos`.
   - Fechas (`date_created`, `date_approved`): parsear con zona horaria (`time.RFC3339` — MP devuelve `-04:00`), normalizar a UTC y comparar `date_created` (consistente con `range=date_created`) contra la ventana de `RN-03`.
   - Exclusión por uso único (`RN-12`): decodificar `id` de MP como `int64`, persistirlo en `pago.id_externo` (`UNIQUE`) con prefijo de proveedor `mp:<id>` (evita colisiones con futuros procesadores como Payway en PC-6 y mantiene el mismo formato al vincular pagos manuales en `T-PC2-07`) y excluir pagos ya asociados.
   - Desempate sin nombre del pagador (`CP-06`): **nunca** mostrar `payer` como remitente (es la propia cuenta receptora) ni asumir `bank_info.payer` (llega vacío). Mostrar monto exacto, hora al segundo en `America/Argentina/Buenos_Aires`, últimos caracteres de `point_of_interaction.transaction_data.e2e_id` (código COELSA del comprobante del cliente) e ID de operación de MP.

## Consecuencias
- `T-PC2-05` permanece activa en `docs/PLAN_IMPLEMENTACION.md` usando exactamente estos filtros y adaptadores falsos en pruebas automáticas (`make test`).
- El modo Manual (`RF-77`) sigue disponible como respaldo si MP no responde o si se desactiva `mp_integracion_enabled`.
- **Nota operativa (Paso 3 de `persona.md`):** el Dueño decidió postergar el alta de sucursal (`POST /users/{user_id}/stores`) y caja v2 (`POST /v2/pos`, con `X-Idempotency-Key`, `config.qr.operating_mode: "pdv"` y `external_id` alfanumérico) para el momento de cargar las cuentas definitivas del local en `T-PC2-02`. La guía queda lista en `docs/tareas/T-PC2-01/persona.md`.
- Cambios en `CLAUDE.md`: ninguno.

## Cómo se revierte
Si Mercado Pago dejara de exponer transferencias al CVU en `GET /v1/payments/search` o cambiara su contrato de forma incompatible, se escribe un ADR que reemplaza al `0002`, se desactiva la detección automática de transferencias por configuración (`config/features.json`) y la caja continúa cobrando transferencias en modo Manual (`RF-77`).
