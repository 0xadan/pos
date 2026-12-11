---
name: mercadopago-orders
description: Integración de Mercado Pago del POS — cuentas de cobro por CUIT, API de Orders para QR estático (el impreso en la caja) y Point (POST /v1/orders, GET, cancel), INTENTO_COBRO con external_reference venta-{id}-{intento} y X-Idempotency-Key UUID, estado processed, vencimiento, un poller por cuenta con espera ante 429, transferencias automáticas y cobros recibidos por payments/search, pago de uso único y modo Manual RF-77. Usala en el módulo pagos (PC-1 Manual, PC-2 integrado).
---

# Mercado Pago

Fuentes: CU-01, RF-06/07/08/53/77, RN-03/12/14, 7.3, 7.4, 10.5. **Verificar con `investigador-apis` los campos y estados vigentes** antes de implementar (la API cambia). Las decisiones vigentes están en los ADR 0029 a 0034 (`docs/decisiones/`): si esta skill y un ADR no coinciden, manda el ADR.

## PC-1: todo en modo Manual (RF-77)
- Cuentas `CUENTA_COBRO` tipo `MANUAL` (alias, CUIT). Transferencia (`2`) y QR (`3`) se confirman a mano eligiendo la cuenta.
- `PAGO` con `aprobado_manual = true`, sin `id_externo`, auditado (RN-21; PIN solo si el operador es Cajero, desde PC-4).
- No abren el cajón. Aparecen en el arqueo por cuenta.
- **No** se implementa nada de la API en PC-1.

## PC-2: Orders (QR estático y Point; ADR 0030 y 0034)
Requisitos previos por cuenta: token (cifrado), `mp_user_id`, sucursal y caja creadas (`mp_store_id`, `mp_external_pos_id`).

Crear orden:
```http
POST https://api.mercadopago.com/v1/orders
Authorization: Bearer <token de la cuenta>
X-Idempotency-Key: <UUID del INTENTO_COBRO>

{ "type": "qr",
  "external_reference": "venta-123-2",
  "expiration_time": "PT600S",
  "total_amount": "4950.00",
  "config": { "qr": { "external_pos_id": "<caja>", "mode": "static" } },
  "transactions": { "payments": [ { "amount": "4950.00" } ] } }
```
- El QR es el **impreso en la caja**: el monto va en la orden. No se dibuja ningún QR ni se usa librería de QR (propuesta 0018).
- Montos como string decimal **desde centavos sin float**.
- `GET /v1/orders/{id}` cada 2 s mientras el intento está abierto; aprobado = estado `processed`.
- Vence o se cambia de medio → `POST /v1/orders/{id}/cancel` **y** consultar el estado final (por si se pagó justo antes).
- Point: `type: "point"` y la orden asignada a la terminal en modo PDV; terminales con `GET /terminals/v1/list`; `Consultar` obligatorio antes de reintentar (ADR 0034).

## Intento de cobro (RN-03)
- Cada orden = un `INTENTO_COBRO` con número correlativo en la venta.
- `external_reference = venta-{id}-{intento}` (MP la exige **única por orden**).
- `X-Idempotency-Key` = UUID del intento. **Nunca el id de venta.**
- Intento vencido/cancelado → el próximo cobro crea un intento **nuevo** con clave y referencia nuevas (CP-36).
- Estados del intento: ver skill `maquinas-estados`.

## Confirmación
En una transacción: `PAGO` (con `id_externo` `UNIQUE`) + intento `Aprobado` + venta `Confirmada` + evento outbox. Sonido de pago aprobado.

## Poller por cuenta (ADR 0031)
- Un poller **por cuenta**, solo mientras hay un intento abierto en esa cuenta; se detiene al cerrar el cobro (T-PC2-04).
- HTTP 429 → espera acotada a lo que pida Mercado Pago; nunca más de una consulta concurrente por cuenta (candado por cuenta, compartido con el poller de cobros recibidos).
- Eventos al modal de cobro y al visor por WebSocket.

## Transferencias automáticas (ADR 0002 y 0032; la prueba de concepto de T-PC2-01 salió bien)
- `GET /v1/payments/search` en la cuenta elegida: aprobadas, monto exacto, ventana desde `transferencia_ventana.antes_min` antes de abrir el cobro hasta `despues_min` después.
- Excluir pagos ya asociados (RN-12, CP-21). 1 coincidencia → ofrecer confirmar; 2+ → elegir a mano (CP-06).
- Sin internet o sin respuesta, se sigue en modo Manual.

## Cobros recibidos sin venta (RF-80, RN-23, ADR 0033)
- Poller periódico por cuenta con `ver_cobros` activo, sobre `GET /v1/payments/search` cada 30–60 s (`config/cobros_recibidos.json`).
- Comparte la espera ante 429 y el candado por cuenta con el poller de caja.

## Aprobación manual con integración (T-PC2-07)
Sin respuesta de MP → "Aprobar manualmente" (auditado). Si después aparece el pago real, se **vincula** su ID al `PAGO` manual; no se crea otro.

## Pruebas
Servidor falso de MP (httptest) que simula: `processed`, vencimiento, respuesta perdida, 429, idempotencia (misma clave → misma orden), referencia repetida → error. Nunca tokens reales (`APP_USR-…`, `TEST-…`) en el repositorio: guardarraíles lo bloquea. La única prueba con cuenta real es `[Persona]` en T-PC2-01, fuera de `make test`.
