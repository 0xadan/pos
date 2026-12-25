# 0031 — Poller por cuenta de Mercado Pago, espera ante 429, salida a Manual a los 60 s y eventos WS para el visor

- Estado: aceptada (2026-12-09). Reemplaza el punto 6 de ADR 0030 (seguidor global por intento) y ajusta el punto 12 (salida de red).
- Tarea: T-PC2-04
- Requisitos: RF-08, RF-07 (parte PC-2), RF-77, RF-52 (solo el mensaje, PC-5), RN-03, RN-12, RNF-04, RNF-08, RNF-13, CU-01 (Alt. C y D), CP-05, CP-36, S3 y Riesgos del documento maestro (sección 3 y riesgo de límite de 429)

## Contexto
ADR 0030 dejó un seguidor global: cada 2 s consultaba a Mercado Pago cada intento abierto, con un solo bloque `muQR` (M3 pendiente). Un 429 («demasiados pedidos») se trataba como «sin conexión»: tres seguidos habilitaban Manual. El límite de Mercado Pago es por token, así que frenar todo por un 429 de una cuenta sería injusto con las demás, y tratarlo como caída de red mandaba al cajero a Manual por un problema pasajero.

El documento maestro (S3) pide un poller centralizado por cuenta, que exista solo mientras la cuenta tiene un cobro abierto. La fase PC-5 necesita un visor de cliente que hoy no existe: hace falta un contrato de mensajes, sin pantalla.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Quién consulta | Un poller por cuenta, con estado en memoria; nace con el primer intento abierto y se borra al resolverse el último | Seguidor global por intento (ADR 0030) | Cumple S3 y aísla el 429 por token. Sin intentos, cero llamadas a Mercado Pago |
| Espera ante 429 | Por cuenta: `Retry-After` acotado a 2–120 s en el servicio; sin encabezado, 4, 8, 16, 30 s | Pausa global, o pausa fija de 10 s | Frenar todo es injusto con otras cuentas; una pausa fija ignora el pedido de Mercado Pago |
| 429 y fallos | No suma fallos ni envíos: no lleva a `Timeout` ni a Manual por tres fallos | Contar como «sin conexión» (hoy) | Un 429 no dice que no haya internet ni que no haya orden |
| Salida a Manual con 429 sostenido | Habilita «Pasar a Manual» a los 60 s seguidos de espera | Igual que una caída de red (tres fallos seguidos) | Tres fallos de red tardan 6 a 21 s; un minuto sin poder consultar ya no es pasajero. Con el límite por minuto, un minuto entero no lo es |
| Visor (PC-5) | Mensaje WS `cobro_visor` con cuatro campos, sin pantalla | Adelantar la pantalla del visor o el dispositivo `VISOR` | RF-52 es Could y PC-5 lo asigna a esa etapa. El mensaje es el contrato que el visor va a consumir |
| Estado de la espera | En memoria, como los contadores de 0030 | Columna o migración nueva | Al reiniciar, la espera vuelve a 2 s. Aceptable, y evita una migración |

## Decisión
1. **Poller por cuenta** (`pollerQR`, en `pos/servicio`): mapa cuenta de cobro → estado. Una cuenta nace en la vuelta que ve su primer intento abierto y se borra en la vuelta siguiente a resolverse el último. Sin intentos abiertos no hay llamadas a Mercado Pago; la vuelta solo lee SQLite (local).
2. **Una operación por cuenta y vuelta**, con una goroutine por cuenta. Si una cuenta tiene dos intentos abiertos, el poller es el mismo y alterna entre ellos. El ritmo de 2 s lo pone el ticker de `cmd/server` (`tickCobrosQR`). El poller arranca aunque `mp_integracion_enabled` esté apagado (ADR 0030, para retomar lo abierto).
3. **Espera ante 429, por cuenta**:
   - El adaptador de Mercado Pago (`pagos/adaptadores/mercadopago/ordenes.go`) devuelve `LimiteMP{Espera}`, no `ErrMPSinConexion`. Lee `Retry-After` en segundos o como fecha HTTP. Ilegible, negativo o pasado = 0 (sin encabezado). Tope de 24 h solo contra desbordes.
   - El servicio (`limite_mp.go`) acota la espera a **2–120 s** si hay encabezado. Sin encabezado: **4, 8, 16 y 30 s**, y 30 s después.
   - Un 429 no suma `fallos` ni `envios`. En el POST de creación tampoco cuenta como rechazo: H3 (ADR 0030) sigue, y el reenvío lleva la misma clave y el mismo cuerpo.
   - La primera respuesta válida de la cuenta vuelve la espera a 2 s y cierra la racha.
   - Mientras la cuenta espera, «Verificar» y «Cancelar» no salen a la red: responden «Probá en N s». Si el intento vence en la espera, la consulta final y el cancel se hacen cuando la cuenta se atiende (CU-01 Alt. C).
4. **Salida a Manual a los 60 s**: una racha de 429 que dura 60 s habilita `SinConexion` y el aviso «Mercado Pago sigue pidiendo esperar. Si el cliente ya pagó con el QR, cobrá QR a mano en esta cuenta; si no, que no escanee el QR de la caja». `PasarCobroQRAManual` sigue exigiendo `SinConexion` (RF-77, sin cambio). El aviso sale a los 60 s exactos aunque la espera sea de 28 o 30 s.
5. **M3, lock por intento**: `locks` vive en `pollerQR`. `IniciarCobroQR` toma el lock del intento dentro de la transacción, después de crearlo y antes del commit, y lo suelta al terminar o si la transacción se deshace. Las operaciones de la caja (`operar`) esperan el lock. El poller usa `TryLock`: si está tomado, saltea el intento en esa vuelta; si lo toma, relee el intento antes de actuar. Los locks de intentos que ya no están abiertos se borran en dos vueltas seguidas (no pisan un `Iniciar` en curso).
6. **R2-1, Timeout sin orden**: un intento `Timeout` sin `mp_order_id` cuya respuesta sea token rechazado, sin conexión o 429, y con `ahora > vence_en + 30 s`, se cierra como `Cancelado` con `COBRO_QR_SIN_CONFIRMAR` y el aviso «revisá en Mercado Pago» (queda hasta «Entendido», como en 0030). Pasado ese margen, la orden ya venció y no puede entrar un pago nuevo. Usa la transición `Timeout → Cancelado` que ya existe (7.4), así que no hay estados nuevos. Libera el índice «un abierto por cuenta».
7. **Mensajes WS** (broadcast, como hoy):
   - `cobro_qr` suma `limitado` (bool) y `reintento_en` (UTC o `null`). Se publica al entrar y salir de la espera, y al cruzar los 60 s. No se publica en cada vuelta.
   - `cobro_visor` (nuevo): `{venta_id, monto_centavos, estado, vence_en}`. Se publica una vez por cada `cobro_qr`. Sin cuenta, sin mensajes internos y sin datos del cliente. La caja lo ignora. El visor de PC-5 lo va a consumir; en esta tarea no hay pantalla, dispositivo `VISOR` ni flag `visor_cliente_enabled`.
   - **Ajuste (2026-12-25, D24 aprobado por el Dueño)**: `cobro_visor` y el `cobro_qr` de `ticket_visor` suman `medio` (`QR`, `TRANSFERENCIA`, `POINT`) y `destino`: el alias (o, sin alias, el CVU) de la cuenta, solo mientras se espera una transferencia y con el visor prendido; nunca el nombre de la cuenta ni del cliente. El visor muestra «Transferí $X a <alias>», «Pasá la tarjeta» o, solo con QR, «Escaneá el QR de la caja». Con la cancelación de Point pedida o un pago a revisar, el visor recibe `Cancelado`. Un cobro pasado a mano ya no se manda al visor (puede haber otro cliente), y un aviso con una copia vieja de un cobro cerrado tampoco: ya no es «uno por cada `cobro_qr`».
   - `cobro_qr_pagado` y `cobro_qr_sin_venta` no cambian.
8. **Punto 12 de ADR 0030 (salida de red), ajustado**: el backend llama a `api.mercadopago.com` para crear, consultar y cancelar órdenes QR (sin cambio), con una consulta por cuenta cada 2 s mientras esa cuenta tiene un intento abierto. Ante un 429, la consulta se atrasa según la espera. Sin intento abierto, no hay consulta en segundo plano. El token va solo en `Authorization: Bearer`.

## Supuestos sin probar contra la API real
- El 429 real de Mercado Pago, con y sin `Retry-After`, no se pudo medir: las pruebas usan `httptest` y el adaptador falso (`TEST-qr-limite-` y `TEST-qr-limite5-`). Ninguna prueba llamó a Mercado Pago real.
- Un `Retry-After` en fecha HTTP depende del reloj de la PC. Por eso se acota a 2–120 s en el servicio.

## Consecuencias
- **I2 (aceptada, a revisar)**: la vuelta espera a todas las cuentas. Una cuenta lenta frena a las demás en esa vuelta. Está acotada por el timeout de Mercado Pago (5 s, ADR 0030) y porque hoy hay un solo intento abierto por cuenta (índice de 0015). Si entra un segundo intento por cuenta, o si Point (T-PC2-06) suma operaciones lentas, hay que revisarlo. Se revisa con T-PC2-06.
- **Un `Creado` con 429 sostenido sale por Manual a los 60 s**: el intento pasa a `Timeout` y la venta vuelve a `EnCurso`, como cualquier salida a Manual. El aviso de Manual pide cobrar a mano solo si el cliente ya pagó. Es coherente con RF-77.
- **Visor sin pantalla**: `cobro_visor` es el contrato para PC-5 (RF-52, Could). Si cambia su forma, cambia el visor.
- **Estado en memoria**: racha, espera, contadores y locks no sobreviven a un reinicio. Al volver, la cuenta arranca a 2 s y puede recibir un 429 más.
- **Sin migración ni dependencias nuevas.** Sin teclas nuevas (`config/atajos.json` y la ayuda `H` no cambian).
- **Documento maestro sin cambios**: S3 y el riesgo de 429 ya piden esto.
- **Cambios en `CLAUDE.md`**: Stack (seguimiento por cuenta, con espera ante 429) y regla **Red** (sale solo con intento abierto por cuenta y respeta la espera). Después se corre `python3 scripts/agentes/generar.py`, que actualiza `AGENTS.md`.
- **Encabezado de ADR 0030**: anota que los puntos 6 y 12 quedan reemplazados o ajustados por este ADR.
- **Pendientes**: T-PC2-05 usa el mismo `pollerQR` por cuenta para transferencias. T-PC2-06 revisa F-D1 (índice «un abierto por cuenta» para todos los medios) e I2. PC-5 implementa el visor sobre `cobro_visor`.

## Cómo se revierte
- Para la caja: apagar `mp_integracion_enabled` (el cobro vuelve a Manual).
- Para el programa: `POS_MP=falso` deja el adaptador falso (sin red).
- Para el código: volver al seguidor global de 0030 (una consulta por intento, sin espera). El adaptador vuelve a mapear el 429 a `ErrMPSinConexion`. No hay migración que deshacer.
- Para un intento abierto: **Cancelar cobro** (`Esc`) o dejarlo vencer, como en 0030.
