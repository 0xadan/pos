# Análisis — T-PC2-04 Poller central y eventos por WebSocket

## Tarea (del plan)
> Un poller por cuenta, solo con un intento abierto; espera ante HTTP 429; avisos al modal y al visor.
> *Acepta:* con dos cobros abiertos en la misma cuenta hay un solo poller; al cerrar el cobro el poller se detiene.

Marcas: ninguna. Depende de T-PC2-03 (cerrada).

## Qué existe hoy (T-PC2-03, ADR 0030)
- **Seguidor global** (no por cuenta): `cmd/server/main.go` `seguirCobrosQR` (ticker `tickCobrosQR = 2 s`) llama a `pos/servicio.SeguirCobrosQR`, que lista TODOS los intentos abiertos y llama a `avanzar` uno por uno, bajo un solo `muQR` (M3 diferido). El ticker corre siempre, aun sin intentos abiertos (la consulta a SQLite es local; a MP solo sale con intento abierto).
- Cada intento hace su propia llamada `GET /v1/orders/{id}` por vuelta: con 2 intentos de la misma cuenta hay 2 consultas por vuelta (la caja QR admite un solo abierto por cuenta/caja, así que hoy es raro, pero el índice «un abierto por cuenta» solo cubre QR: F-D1).
- **429**: el adaptador (`pagos/adaptadores/mercadopago/ordenes.go`) lo mapea a `ErrMPSinConexion`, igual que red/5xx/timeout. No hay espera ni `Retry-After`: sigue a 2 s y cuenta como fallo (3 fallos seguidos => aviso de Manual, `fallosSinConexion`; el contador vive en memoria, `marcaQR`).
- **WS**: `shared/tiemporeal` (`Difusor.Publicar(tipo, datos)` a todas las conexiones; `/ws` con cookie de dispositivo). Mensajes ya publicados por `pos/servicio/cobro_qr.go`: `cobro_qr` (vista del intento), `cobro_qr_pagado` (D6), `cobro_qr_sin_venta` (D1). Frontend: `stores/conexion.svelte.ts` -> `stores/cobroQR.svelte.ts` -> `lib/cobroQR.ts` (`alMensajeQR`) -> `components/EsperaQR.svelte` (el modal). La pantalla además relee con `CobroQRActual` si no escuchó.
- **Visor (`/visor-cliente`, RF-52, HU-13, CP-16)**: segunda pantalla de solo lectura para el cliente (ítems, total y «Escaneá el QR de la caja»). **No existe**: ni vista (`views/` no tiene `VisorCliente`), ni ruta, ni dispositivo tipo `VISOR` (7.2 `tipo CAJA | VISOR | PWA`), ni uso de `visor_cliente_enabled` (existe solo como flag en `config/features.json`, `false`). El doc maestro lo asigna a **PC-5** (RF-52 Could, HU-13 `@PC-5`). La propuesta 0019 (aplicada) ya dice que el visor no dibuja QR.
- El `Difusor` no filtra por tipo de dispositivo: un visor futuro recibiría todo; con el seguidor actual los avisos ya salen por broadcast.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| S3 (sec. 3, línea 113) | Polling centralizado en el backend, un poller por cuenta, solo mientras hay un cobro abierto; sin abrir puertos | total: reemplaza el seguidor global |
| Riesgos (línea 1666) | MP rate limit HTTP 429 -> un poller por cuenta, solo con cobro abierto | total: más espera ante 429 |
| RF-08 | Detección por polling; QR estático, orden por intento | solo la mecánica de consulta (la orden ya está hecha) |
| RN-03 / CU-01 paso 4 | Poller consulta `GET /v1/orders/{id}` cada 2 s hasta `processed` | cambia el quién (poller por cuenta); sigue cada 2 s |
| CU-01 Alt. C | Vence/cancela: cancelar, consultar siempre, esperar si hay pago en curso | se mantiene; solo cambia quién consulta |
| RNF-13, RNF-08 | Idempotencia; consultar antes de reintentar; manejadores idempotentes | se respeta (misma clave y cuerpo al repetir POST) |
| RF-31 | Sonido de pago aprobado | ya hecho (T-PC2-03); no se toca |
| RF-77 / CU-01 Alt. D | Manual como respaldo | la espera ante 429 no debe trabar la salida a Manual |
| RNF-04 | Backend solo en 127.0.0.1; token solo en `Authorization` | sin cambios |
| Pendientes de T-PC2-03 | M3 (lock por intento), R2-1 (`Timeout` sin orden pasado `vence_en`), F-D1 (índice «un abierto por cuenta» para todos los medios) | candidatos a esta tarea (ver preguntas) |

### Escenarios de la etapa en curso (`@PC-2`)
- El doc maestro **no tiene ningún Gherkin `@PC-2`** (solo `@PC-5` HU-13 para el visor). El criterio es el *Acepta* del plan y CP-05/CP-36 (ya cumplidos por T-PC2-03; deben seguir verdes).

### Casos de prueba del criterio *Acepta*
- Nuevo (sin CP en el doc): dos intentos abiertos de la misma cuenta -> un solo poller; al resolverse el último, el poller se detiene (sin consultas a MP).
- Nuevo: respuesta 429 -> el poller espera (respeta `Retry-After` si viene) y no cuenta como «sin conexión» a la ligera.
- Regresión: CP-05 (processed -> venta confirmada, intento `Aprobado`, sonido) y CP-36 (intento 2 con referencia y clave nuevas).

### Reglas de CLAUDE.md que aplican
- Idempotencia (nunca reintentar un cobro a ciegas; consultar antes de reintentar; cancelar con clave derivada).
- Un pago externo, una venta (`UNIQUE` del `mp:PAY...`); confirmación en una transacción y evento en el outbox.
- Pruebas: solo adaptador falso / `httptest`, reloj falso; nunca MP real.
- Offline primero: sin internet no se traba la venta (Manual). Red: solo `api.mercadopago.com` con intento abierto; sin intento, ninguna consulta (esto hay que poder demostrarlo).
- Hexagonal: puerto `OrdenesMP`; el poller no entra al dominio de otros módulos (hoy `pos` lo conduce vía `PagosQR`).
- Interfaz (ADR 0028): los avisos al modal ya son visibles; toda acción nueva con control gráfico. Sin teclas nuevas (ayuda `H` no cambia).
- Auditoría RN-21: no se agregan acciones sensibles. `CHANGELOG` si hay cambio visible; ADR nuevo (reemplaza el punto 6 de 0030) y actualizar la regla «Red» de CLAUDE.md si cambia lo que sale a la red.

## Fuera de alcance (y quién lo hace)
- Detección de transferencias por `/v1/payments/search` (ventana RN-03, RN-12) -> T-PC2-05 (usa este poller; solo dejar el gancho).
- Pantalla/API de Cobros recibidos y su consulta periódica (RF-80, RN-23) -> T-PC2-09 (sin cobro abierto, distinto disparo).
- Point (RF-53, CP-22) -> T-PC2-06; Aprobar manualmente y mixtos -> T-PC2-07; 50 cobros -> T-PC2-08.
- Visor `/visor-cliente`, dispositivo VISOR, flag `visor_cliente_enabled` (RF-52, HU-13, CP-16) -> PC-5. Acá solo queda un mensaje WS que el visor pueda consumir.
- Webhook (explícitamente «en el futuro»).

## Dependencias
- Usa de T-PC2-03: `OrdenesMP` (consultar/cancelar), `IntentoCobro` y sus triggers (`0015`), `avanzar/aplicar/cobrado`, mensajes WS `cobro_qr*`, `EsperaQR`.
- Deja preparado para: T-PC2-05 (mismo poller por cuenta para transferencias), T-PC2-06 (Point), T-PC2-09, visor de PC-5.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | «Avisos al visor»: el visor es de PC-5 y no existe. ¿Qué se entrega? | a) Solo mensajes WS por cuenta/venta, aptos para el visor, sin pantalla. b) Adelantar un visor mínimo. c) Sacar «visor» del alcance | a (b sería ampliar alcance y toca RF-52 Could / flag) | sí |
| 2 | ¿Qué mensaje WS nuevo hace falta, si el modal ya recibe `cobro_qr*`? ¿Un evento de «consultando»/«espera por límite»? | a) Nada nuevo: solo se mantienen los 3 actuales. b) Agregar `cobro_qr` con campo `esperando_mp`/reintento en N s. c) Mensaje aparte `cobro_mp_espera` | b: el cajero ve «Mercado Pago pide esperar» sin pasar a Manual por error | no |
| 3 | Espera ante 429: ¿cuánto? Hoy sin `Retry-After` no hay valor. | a) Respetar `Retry-After` (tope) y, si no viene, espera creciente (4, 8, 16 s... tope 30 s) y volver a 2 s al primer éxito. b) Pausa fija de 10 s | a | no |
| 4 | ¿Un 429 cuenta como fallo de «sin conexión» (3 fallos -> habilita Manual)? | a) No cuenta: muestra «Mercado Pago pide esperar» y el cajero decide con `Esc`/Manual. b) Cuenta como hoy | a, pero Manual debe poder ofrecerse si dura más de X (¿cuánto?) | sí (define la regla de salida a Manual) |
| 5 | ¿La espera por 429 es por cuenta (todas las consultas de esa cuenta frenan) o por token/orden? | a) Por cuenta (el límite de MP es por token). b) Global | a | no |
| 6 | Los intentos con 429 vencen mientras el poller espera: al volver, ¿cancelar/consultar igual (CU-01 Alt. C)? | a) Sí, consulta final siempre antes de cerrar. b) Cerrar por reloj | a (RN-03: consultar antes de cerrar) | no |
| 7 | ¿Entran en esta tarea M3, R2-1, F-D1 (diferidos de T-PC2-03)? | a) M3 sí (es consecuencia de reestructurar el seguidor); R2-1 sí; F-D1 solo si Point no entra aún (migración nueva). b) Los tres | a: F-D1 va con T-PC2-06 | no |
| 8 | ¿El poller por cuenta es por `cuenta_cobro_id`, y qué pasa con intentos que el índice permite en la misma cuenta (QR + otro medio futuro)? | a) Un poller por cuenta que recorre sus intentos abiertos. b) Uno por caja MP | a (el Acepta dice «dos cobros abiertos en la misma cuenta») | no |
| 9 | «Se detiene al cerrar el cobro»: ¿detener la goroutine (se crea al abrir) o ticker que sale al no haber intentos? | a) Goroutine por cuenta que nace con el primer intento y muere con el último. b) Un ticker central que solo consulta cuentas con intentos | b es más simple y cumple «un poller por cuenta» si se modela como mapa cuenta->estado; el diseño es del arquitecto | no |
| 10 | Arranque con `mp_integracion_enabled` apagado: ADR 0030 mantiene el seguimiento para retomar abiertos. ¿Se conserva? | a) Sí. b) No | a | no |
| 11 | El `Difusor` envía a todos los dispositivos. ¿Basta (caja única en PC) o hay que enviar por dispositivo/venta? | a) Broadcast como hoy. b) Filtrar por dispositivo dueño de la venta | a hasta PC-5/AND (el visor se enchufa luego) | no |

## Riesgos
- Reestructurar `avanzar/aplicar/cobrado` toca la confirmación de ventas: riesgo de doble confirmación o de reenviar un POST a ciegas; mantener las pruebas de T-PC2-03 y repetir los dos tests intermitentes (CP33 rollback, outbox reinicio).
- Contadores `marcaQR` en memoria: al reiniciar se pierden; si el estado de espera por 429 también es solo en memoria, aceptable pero documentarlo en ADR.
- Medir 429 real no es posible en pruebas (nunca MP real): solo `httptest`/falso con `Retry-After` simulado.
