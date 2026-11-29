---
name: mercadopago-orders
description: Integración de Mercado Pago del POS — cuentas de cobro por CUIT, API de Orders para QR dinámico y Point (POST /v1/orders, GET, cancel), INTENTO_COBRO con external_reference venta-{id}-{intento} y X-Idempotency-Key UUID, estado processed, vencimiento, poller central con espera ante 429, transferencias por payments/search sujetas a prueba de concepto, pago de uso único y modo Manual RF-77. Usala en el módulo pagos (PC-1 Manual, PC-2 integrado).
---

# Mercado Pago

Fuentes: CU-01, RF-06/07/08/53/77, RN-03/12/14, 7.3, 7.4, 10.5. **Verificar con `investigador-apis` los campos y estados vigentes** antes de implementar (la API cambia).

## PC-1: todo en modo Manual (RF-77)
- Cuentas `CUENTA_COBRO` tipo `MANUAL` (alias, CUIT). Transferencia (`2`) y QR (`3`) se confirman a mano eligiendo la cuenta.
- `PAGO` con `aprobado_manual = true`, sin `id_externo`, auditado (RN-21; PIN solo si el operador es Cajero, desde PC-4).
- No abren el cajón. Aparecen en el arqueo por cuenta.
- **No** se implementa nada de la API en PC-1.

## PC-2: Orders (QR dinámico y Point)
Requisitos previos por cuenta: token (cifrado), `mp_user_id`, sucursal y caja creadas (`mp_store_id`, `mp_external_pos_id`).

Crear orden:
```http
POST https://api.mercadopago.com/v1/orders
Authorization: Bearer <token de la cuenta>
X-Idempotency-Key: <UUID del INTENTO_COBRO>

{ "type": "qr",
  "external_reference": "venta-123-2",
  "expiration_time": "PT10M",
  "total_amount": "4950.00",
  "config": { "qr": { "external_pos_id": "<caja>", "mode": "dynamic" } },
  "transactions": { "payments": [ { "amount": "4950.00" } ] } }
```
- Montos como string decimal **desde centavos sin float**.
- `GET /v1/orders/{id}` cada 2 s mientras el intento está abierto; aprobado = estado `processed`.
- Vence o se cambia de medio → `POST /v1/orders/{id}/cancel` **y** consultar el estado final (por si se pagó justo antes).
- Point: `type: "point"` y la orden asignada a la terminal en modo PDV.

## Intento de cobro (RN-03)
- Cada orden = un `INTENTO_COBRO` con número correlativo en la venta.
- `external_reference = venta-{id}-{intento}` (MP la exige **única por orden**).
- `X-Idempotency-Key` = UUID del intento. **Nunca el id de venta.**
- Intento vencido/cancelado → el próximo cobro crea un intento **nuevo** con clave y referencia nuevas (CP-36).
- Estados del intento: ver skill `maquinas-estados`.

## Confirmación
En una transacción: `PAGO` (con `id_externo` `UNIQUE`) + intento `Aprobado` + venta `Confirmada` + evento outbox. Sonido de pago aprobado.

## Poller central
- Un poller **por cuenta**, solo mientras hay un intento abierto en esa cuenta; se detiene al cerrar el cobro (T-PC2-04).
- HTTP 429 → espera creciente; nunca más de una consulta concurrente por cuenta.
- Eventos al modal de cobro y al visor por WebSocket.

## Transferencias (sujetas a T-PC2-01)
- `GET /v1/payments/search` en la cuenta elegida: aprobadas, monto exacto, ventana desde `transferencia_ventana.antes_min` antes de abrir el cobro hasta `despues_min` después.
- Excluir pagos ya asociados (RN-12, CP-21). 1 coincidencia → ofrecer confirmar; 2+ → elegir a mano (CP-06).
- Si la prueba de concepto falla, todo sigue en modo Manual (T-PC2-05 se cancela).

## Aprobación manual con integración (T-PC2-07)
Sin respuesta de MP → "Aprobar manualmente" (auditado). Si después aparece el pago real, se **vincula** su ID al `PAGO` manual; no se crea otro.

## Pruebas
Servidor falso de MP (httptest) que simula: `processed`, vencimiento, respuesta perdida, 429, idempotencia (misma clave → misma orden), referencia repetida → error. Nunca tokens reales (`APP_USR-…`, `TEST-…`) en el repositorio: guardarraíles lo bloquea. La única prueba con cuenta real es `[Persona]` en T-PC2-01, fuera de `make test`.
