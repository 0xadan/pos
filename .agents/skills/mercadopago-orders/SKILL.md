---
name: mercadopago-orders
description: Integración de Mercado Pago del POS — cuentas de cobro por CUIT, API de Orders para QR estático (el impreso en la caja) y Point (POST /v1/orders, GET, cancel), INTENTO_COBRO con external_reference venta-{id}-{intento} (cuenta-{id} al cobrar una deuda) y X-Idempotency-Key UUID, estado processed, vencimiento, un poller por cuenta con espera ante 429, transferencias automáticas y cobros recibidos por payments/search, pago de uso único y modo Manual RF-77. Usala en el módulo pagos (PC-1 Manual, PC-2 integrado).
---

# Mercado Pago

Fuentes: CU-01, RF-06/07/08/53/77, RN-03/12/14, 7.3, 7.4, 10.5. **Verificar con `investigador-apis` los campos y estados vigentes** antes de implementar (la API cambia). Las decisiones vigentes están en los ADR 0029 a 0035, 0084, 0094, 0102, 0113 a 0115, 0123 y 0128 (`docs/decisiones/`): si esta skill y un ADR no coinciden, manda el ADR.

## PC-1: todo en modo Manual (RF-77)
- Cuentas `CUENTA_COBRO` tipo `MANUAL` (alias, CUIT). Transferencia (`2`) y QR (`3`) se confirman a mano eligiendo la cuenta.
- `PAGO` con `aprobado_manual = true`, sin `id_externo`, auditado (RN-21; PIN solo si el operador es Cajero, desde PC-4).
- No abren el cajón. Aparecen en el arqueo por cuenta.
- La API ya está implementada (PC-2); el modo Manual sigue como respaldo.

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
- Point: `type: "point"` y la orden asignada a la terminal en modo PDV; terminales con `GET /terminals/v1/list`; `Consultar` obligatorio antes de reintentar (ADR 0034). Con 2 cuotas o más la orden lleva `config.payment_method` (solo crédito, esa cantidad e `installments_cost: seller`); con 1 no se manda (ADR 0123).
- Devolver una parte de un cobro mixto: `POST /v1/orders/{id}/refund` con `X-Idempotency-Key` propia derivada del intento, consultando la orden antes. Sin respuesta queda `PENDIENTE`, sin reintento automático (ADR 0094).

## Intento de cobro (RN-03)
- Cada orden = un `INTENTO_COBRO` con número correlativo en la venta.
- `external_reference = venta-{id}-{intento}` (MP la exige **única por orden**).
- Una deuda con QR usa `INTENTO_COBRO_CC`, con `external_reference = cuenta-{id}` y su propio UUID. Hay un solo cobro abierto por cuenta de cobro entre ventas y deudas, y toda consulta sobre si un pago es de la caja mira `intento_cobro` e `intento_cobro_cc`. Un pago tardío sin anotar no se registra ni se factura hasta que alguien decida (ADR 0128).
- `X-Idempotency-Key` = UUID del intento. **Nunca el id de venta.**
- Intento vencido/cancelado → el próximo cobro crea un intento **nuevo** con clave y referencia nuevas (CP-36).
- Estados del intento: ver skill `maquinas-estados`.

## Confirmación
En una transacción: todos los `PAGO` de la venta (cada uno con `id_externo` `UNIQUE`) + los intentos `Aprobado` + venta `Confirmada` + **un solo** evento `VentaConfirmada` en outbox. Sonido de pago aprobado. Con mixto, ningún tramo confirma por sí solo: la venta queda en `EsperandoPago` hasta cubrir el total (ADR 0035).

## Mixtos y repetición (RF-06, RN-04, ADR 0035)
- Hasta 5 tramos por venta. Un medio digital (`QR`, `TRANSFERENCIA`, `TARJETA`) se repite solo con **otra** `cuenta_cobro_id`. Nunca se repite el mismo `(medio, cuenta)`, ni `EFECTIVO` ni `FIADO`.
- Cada tramo de tarjeta manual suma su recargo al `PAGO` que le corresponde; el `AJUSTE` es la suma exacta.
- Point pasado a Manual: el intento queda en `Timeout` con `pasado_manual`. El cierre cancela y consulta la orden en la primera vuelta del poller. Un `processed` que llegue entra por D6, vínculo o D1 (nunca directo a `Cancelado`).

## Poller por cuenta (ADR 0031)
- Un poller **por cuenta**, solo mientras hay un intento abierto en esa cuenta; se detiene al cerrar el cobro (T-PC2-04).
- HTTP 429 → espera acotada a lo que pida Mercado Pago; nunca más de una consulta concurrente por cuenta (candado por cuenta, compartido con el poller de cobros recibidos).
- Eventos al modal de cobro y al visor por WebSocket.

## Transferencias automáticas (ADR 0002 y 0032; la prueba de concepto de T-PC2-01 salió bien)
- `GET /v1/payments/search` en la cuenta elegida: aprobadas, monto exacto, ventana desde que se creó el ticket (tope `transferencia_ventana.ticket_max_horas`, 12 h, y nunca menos de `antes_min` antes de abrir el cobro) hasta `despues_min` después (ADR 0113). Valen la transferencia al CVU y el envío desde otra cuenta de Mercado Pago (ADR 0115).
- Excluir pagos ya asociados (RN-12, CP-21). 1 coincidencia → ofrecer confirmar; 2+ → elegir a mano (CP-06).
- Sin internet o sin respuesta, se sigue en modo Manual.

## Cobros recibidos sin venta (RF-80, RN-23, ADR 0033)
- Poller periódico por cuenta con `ver_cobros` activo, sobre `GET /v1/payments/search` cada 30–60 s (`config/cobros_recibidos.json`).
- Comparte la espera ante 429 y el candado por cuenta con el poller de caja.
- La factura automática no sale al llegar el cobro: la pide el Cierre Z para los que no tienen dudas, y el worker vuelve a controlar dudas y devoluciones antes de emitir (ADR 0114).

## Aprobación manual con integración (T-PC2-07, ADR 0035)
Sin respuesta de MP → "Pasar a Manual" o "Confirmar a mano" (auditado). Si después aparece el pago real, se **vincula** su ID al `PAGO` manual; no se crea otro (RN-12).
- Transferencia: vínculo 1:1 en los dos sentidos (`EmparejarTransferenciaManual`), con ventana anclada al inicio del cobro y `ARevisar` como competidor. Un solo candidato → `pago.id_externo` + `cobro_recibido.pago_id` y el cobro queda `ARevisar`, visible (si ya estaba `AFacturar`, conserva ese estado, que es final). Dos o más → nada se vincula y los `Recibido` quedan `ARevisar`. Si alguno de los candidatos ya se facturó, tiene factura pedida o quedó frenado por un ticket en espera, la factura del pago espera en `transferencia_a_elegir` hasta que el Dueño elija con PIN (ADR 0084, 0113, 0114).
- Cobros recibidos con `ver_cobros` apagado no existen en la tabla, así que el vínculo depende de ese poller (ADR 0033).
- Cada vínculo corre en un `SAVEPOINT` propio: si falla, la venta igual queda cobrada.

## Pruebas
Servidor falso de MP (httptest) que simula: `processed`, vencimiento, respuesta perdida, 429, idempotencia (misma clave → misma orden), referencia repetida → error. Nunca tokens reales (`APP_USR-…`, `TEST-…`) en el repositorio: guardarraíles lo bloquea. La única prueba con cuenta real es `[Persona]` en T-PC2-01, fuera de `make test`.
