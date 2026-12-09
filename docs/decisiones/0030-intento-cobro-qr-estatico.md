# 0030 — Intentos de cobro con QR estático de Mercado Pago: puerto `OrdenesMP`, seguimiento, salida a Manual y pago tardío

- Estado: aceptada (2026-12-09). Reemplaza el punto 7 de ADR 0029 (salida de red). El punto 6 (seguidor) queda reemplazado y el 12 (salida de red) ajustado por ADR 0031 (2026-12-09).
- Tarea: T-PC2-03
- Requisitos: RF-08, RF-07 (parte PC-2), RN-03, RN-12, RN-15, RN-21, RF-77, RF-31, RNF-04, RNF-08, RNF-12, RNF-13, CU-01 (pasos 1 a 5 y Alt. C), CP-05, CP-36, CP-39, HU-16

## Contexto
T-PC2-02 dejó la cuenta conectada a Mercado Pago (ADR 0029), pero no cobraba. Esta tarea hace que `3` cree un intento de cobro, muestre la espera y confirme la venta cuando Mercado Pago informa el pago.

El local usa el QR impreso de la caja. El monto no sale del QR: se carga en la orden (`config.qr.mode: static`, RF-08 tras la propuesta 0018, ya aplicada). Hay que fijar: qué puerto habla con Mercado Pago, qué cuerpo se envía, con qué clave y referencia, cómo se sigue un cobro abierto sin poller, qué pasa si Mercado Pago no contesta, cómo se confirma sin duplicar y qué hacer con un pago que llega después.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Forma del QR | Estático impreso en la caja; el monto va en la orden | Dinámico (`qr_data`) mostrado en pantalla o en `/visor-cliente` | El local ya tiene el QR impreso; no hace falta dibujar ni mostrar otro. Sin librería de QR |
| Detección del pago | Consulta simple cada 2 s por cada intento abierto, en el backend | Poller centralizado o webhook ahora | El poller con control de tasa (429) es T-PC2-04; hasta entonces basta la consulta por intento |
| Mercado Pago rechaza o no contesta al crear | Verificar con la misma clave; si no hay orden, `Timeout` | `Creado → Cancelado` | 7.4 no tiene esa salida. Propuesta 0018 (D2): `Creado → Rechazado` y `Creado → Timeout` |
| Clave de cancelación | UUIDv5 derivada de la clave del intento más «cancel» | Columna nueva con otra clave | No hace falta columna: la misma clave da siempre la misma |
| Sin internet al cobrar | Salida a Manual con aviso | Solo «Reintentar consulta» | Evita trabar la venta; adelanta parte de T-PC2-07 |

## Decisión
1. **Puerto `OrdenesMP`** en `pagos/dominio/ordenes.go`, con `CrearOrdenQR`, `ConsultarOrden` y `CancelarOrden`. Errores tipados: sin conexión (red, 5xx, 429, timeout), token rechazado, orden rechazada, clave usada, orden bloqueada, ya cancelada. Adaptadores: `pagos/adaptadores/mercadopago/ordenes.go` (real, `net/http`, 5 s, sin redirecciones) y `pagos/adaptadores/falso/ordenes.go` (por prefijo de token y reloj falso). Con `POS_MP=falso`, nunca sale red.
2. **Cuerpo determinista**, rearmado desde el intento. Misma clave, mismo cuerpo. Campos que se envían: `type` (qr), `external_reference = venta-{id}-{n}`, `total_amount` (centavos a texto `1234.50`, sin `float`), `expiration_time = PT{vence_en − created_at}S`, `config.qr` (`external_pos_id` de la caja y `mode: static`) y `transactions.payments` con el monto. No se envían datos del cliente, ítems ni nombres. El token va solo en `Authorization: Bearer`, nunca en logs ni en errores.
3. **Clave**: `X-Idempotency-Key` = UUID del intento. Cancelar usa la clave UUIDv5 de esa clave más «cancel» (sin columna). Nunca se usa el id de venta como clave.
4. **Creación**: tx1 (venta `EsperandoPago` + intento `Creado`) → POST fuera de la transacción → tx2 (estado del intento). Sin respuesta, el seguidor repite el mismo POST (misma clave y cuerpo) hasta 3 veces y luego deja `Timeout`. Un rechazo de Mercado Pago deja `Rechazado` solo si el envío de Iniciar recibe el rechazo y ningún envío anterior quedó sin respuesta; si alguno quedó sin respuesta, el intento queda `Timeout` (H3). Un 409 no reconocido se trata como sin respuesta.
5. **Estados** (7.4 más D2 y D4): `Creado → EsperandoPago | Rechazado | Timeout`; `EsperandoPago → Aprobado | Vencido | Cancelado | Rechazado | Timeout`; `Timeout → Aprobado | Cancelado`. Estado de Mercado Pago: `processed` → Aprobado; `expired` → Vencido; `canceled` → Cancelado; `refunded` → Rechazado con «El pago fue devuelto» (D4). `created` o un estado desconocido = pendiente.
6. **Seguimiento**: un seguidor en el backend consulta cada 2 s cada intento abierto (`tickCobrosQR` en `cmd/server`). Arranca con el servidor aunque `mp_integracion_enabled` esté apagado, para retomar los intentos abiertos. Al reiniciar: `Creado` repite el POST; `EsperandoPago` consulta; `Timeout` se resuelve. T-PC2-04 centraliza esta consulta y el control de tasa.
7. **Cancelar y vencer**: el cajero cancela con `Esc` (Cancelar cobro). Se envía el POST cancel con su clave y siempre se hace un GET después. Si el GET dice `processed`, el pago confirma la venta. Si la orden está bloqueada (el cliente está pagando), se muestra «El cliente está pagando, esperá». Si ya estaba cancelada, 409 `order_already_canceled`. Cancelar no se audita (plan, pregunta 12). Un intento vencido no confirma nada y deja «Generar otro QR», que crea intento, referencia y clave nuevas.
8. **Confirmación** (una transacción, idempotente): venta `Confirmada`, PAGO con medio QR e `id_externo = mp:PAY…` (UNIQUE, RN-12), intento `Aprobado` y evento `VentaConfirmada` en el outbox. Si el monto no coincide, no confirma: queda `Timeout` con motivo y auditoría `PAGO_QR_NO_COINCIDE`. Un `mp:PAY…` ya usado en otra venta se rechaza sin confirmar nada. Confirmar **no abre el cajón**.
9. **Salida a Manual**: tras 3 consultas fallidas o un `Timeout` sin internet, el intento queda `Timeout` y la venta vuelve a `EnCurso`. Mientras el intento esté abierto no se abre otro QR en esa caja. Aviso: «Mercado Pago no responde. Si el cliente ya pagó con el QR, cobrá QR a mano en esta cuenta; si no, que no escanee el QR de la caja». Al volver internet: cancelar, consultar y resolver.
10. **Pago tardío** (D6 y D1):
    - D6: si entra el pago con la venta ya pasada a Manual o sin cobrar, el aviso «El cliente ya pagó $X con QR, no le cobres de otra forma» aparece al toque y se quita con el cobro Aprobado o Cancelado de esa venta o al releer el GET.
    - D1: un QR manual de la misma venta, con la misma cuenta y el mismo monto, vincula el `mp:PAY…`. Si no coincide: aviso «Entró un pago QR de $X sin venta: devolvelo desde MP», auditoría `PAGO_QR_SIN_VENTA`, y el aviso queda hasta «Entendido».
    - La auditoría de pagos sin coincidencia es `PAGO_QR_NO_COINCIDE` y la de «no pudimos confirmar» es `COBRO_QR_SIN_CONFIRMAR`.
11. **Columnas fuera de 7.2** (migración `0015_intento_cobro.sql`, solo agrega): `imprimir` (D3: se elige al generar y se reenvía en «Generar otro QR») y `visto_en` (se anota solo cuando el cajero toca «Entendido» en un intento final). Triggers: sin DELETE, campos inmutables salvo estado, respuesta y `mp_order_id` (una vez), finales fijos, transiciones 7.4, `UNIQUE(venta_id, numero)`, un intento abierto por venta y por cuenta.
12. **Qué sale a la red**: el backend llama a `api.mercadopago.com` para crear, consultar y cancelar órdenes QR, además de lo que ya fijaba ADR 0029 (conectar, verificar, listar y elegir caja). Mientras hay un intento abierto, consulta cada 2 s. Sin intento abierto, no hay consulta en segundo plano. Esto reemplaza el punto 7 de ADR 0029 («No hay consulta en segundo plano»).
13. **Caja con cobro abierto**: con un intento abierto no se cambia la caja de la cuenta ni se quita Mercado Pago (D5). La venta `EsperandoPago` no se agrega, no se quita, no se abre otro ticket y no cierra Z. El lector se ignora con sonido de error (RN-15).

## Supuestos sin probar contra la API real
Todo lo siguiente sale de la referencia de Orders y de los fixtures de `httptest`. Ninguna prueba automática llamó a Mercado Pago de verdad.
- `POST /v1/orders` con `type: qr`, `config.qr.mode: static` y `external_pos_id` de la caja crea la orden sin `qr_data`, y la caja trae la imagen para imprimir.
- El ID de pago que aparece en la orden es `PAY…`. Si no coincide con el número de `/v1/payments`, el `mp:PAY…` de la base no sirve para buscar el pago en otra API.
- Una segunda orden en la misma caja mientras hay una abierta no está documentada: por eso se permite un solo intento QR abierto por caja.
- `expiration_time` mínimo 30 s (`mp_qr_vencimiento`). La prueba de vencimiento real es [Persona].
- Restaurar un backup anterior puede repetir `venta-{id}-{n}` (el número de intento vuelve atrás). Mercado Pago exige la referencia única por orden: la orden repetida se rechaza y el intento queda `Rechazado` con el motivo. No está probado con la API real.

## Consecuencias
- Maestro: RF-08, CU-01, 7.3 y 7.4 ya están cambiados por la propuesta 0018 (aplicada). Pendientes, sin editar el maestro: `docs/propuestas/0019-visor-qr-caja.md` (CP-16, RF-52, tabla de pantallas) y `docs/propuestas/0020-intento-cobro-columnas-7-2.md` (`imprimir`, `visto_en`, `id_externo`).
- `CLAUDE.md`: Stack (Mercado Pago con la API de Orders y QR estático) y regla **Red** (sale a `api.mercadopago.com` para órdenes QR y seguimiento, con el token solo en el encabezado). Después se corre `python3 scripts/agentes/generar.py`.
- Atajos: sin teclas nuevas. `3` ya era el medio QR (T-PC1-23) y no está en `config/atajos.json`; la ayuda `H` no cambia.
- Diferido a T-PC2-04: lock por intento en el seguidor (M3), `Timeout` sin orden con token rechazado o sin conexión pasado `vence_en` (R2-1), índice «un abierto por cuenta» para todos los medios (F-D1), y el control de tasa (429) con la consulta centralizada.
- Los avisos y contadores (Manual tras 3 fallos) viven en memoria: al reiniciar, vuelven a contar.

## Cómo se revierte
- Para la caja: apagar `mp_integracion_enabled` (Configuración → Opciones). El cobro vuelve a Manual.
- Para el programa: `POS_MP=falso` deja el adaptador falso.
- Para un intento abierto: **Cancelar cobro** (`Esc`) o dejarlo vencer. Se cancela en Mercado Pago con la clave derivada.
- Para el esquema: `0015` solo hacia adelante (RF-74). Quitar triggers o columnas va en una migración nueva, no editando la `0015`.
