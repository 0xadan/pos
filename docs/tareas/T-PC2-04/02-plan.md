# Plan — T-PC2-04 Poller central y eventos por WebSocket

Estado: **borrador**

## Resumen (lo que ve el Dueño)
El seguimiento de los cobros QR pasa a ser un poller por cuenta de Mercado Pago: existe solo mientras esa cuenta tiene un cobro abierto y hace una sola consulta por vuelta (cada 2 s). Si Mercado Pago responde «demasiados pedidos» (429), el poller espera lo que pida (o 4, 8, 16, 30 s) y el modal muestra «Mercado Pago pide esperar»; eso no cuenta como «sin conexión». Si la espera dura 60 s seguidos, se habilita «Pasar a Manual». Además, un intento `Timeout` sin orden se cierra solo al pasar su vencimiento, y la caja recibe un mensaje WS apto para el visor de PC-5 (sin pantalla nueva). Se prueba con el adaptador falso y `httptest` (429 con y sin `Retry-After`), con reloj falso.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/internal/pagos/dominio/errores.go` | M | `ErrMPLimite` (`mp_limite`, «Mercado Pago pide esperar un momento.») y tipo `LimiteMP{Espera}` con `Unwrap() = ErrMPLimite` |
| `backend/internal/pagos/dominio/ordenes.go` | M | Doc del puerto: 429 ya no es «sin conexión», devuelve `*LimiteMP` |
| `backend/internal/pagos/adaptadores/mercadopago/ordenes.go` | M | 429 → `LimiteMP`; lee `Retry-After` (segundos o fecha HTTP; ilegible = 0). Solo órdenes; `CuentasMP` (conectar) no cambia |
| `backend/internal/pagos/adaptadores/falso/ordenes.go` | M | Prefijo `TEST-qr-limite-` (429 sin encabezado) y `TEST-qr-limite5-` (429 con 5 s); contador de llamadas por token para pruebas |
| `backend/internal/pos/adaptadores/pagos/adaptador.go` | M | `traducirError` conserva la espera: `*LimiteMP` → `*servicio.EsperaMP{Espera}` (código `mp_limite`) |
| `backend/internal/pos/adaptadores/pagos/qr.go` | M | `LeerIntento(ctx, q, id)` (releer tras tomar el lock) |
| `backend/internal/pos/servicio/cobro_qr.go` | M | Puerto `PagosQR` + `LeerIntento`; `CobroQR` + `limitado`, `reintento_en`; `IniciarCobroQR` toma el lock del intento antes del commit (M3); `operar` usa lock por intento; mensaje WS `cobro_visor` |
| `backend/internal/pos/servicio/poller_qr.go` | N | `pollerQR`: mapa cuenta → estado, `Vuelta(ctx)`, `Correr(ctx, ticks)`, `Activos()` |
| `backend/internal/pos/servicio/limite_mp.go` | N | Espera por cuenta ante 429: cálculo de la próxima consulta, racha y umbral de Manual; funciones puras (prueba de tabla) |
| `backend/internal/pos/servicio/seguidor_qr.go` | M | `SeguirCobrosQR` = una `Vuelta` (las pruebas de T-PC2-03 siguen igual); `avanzar` trata `mp_limite` sin sumar fallos ni envíos; R2-1 en `enviarOrden` |
| `backend/internal/pos/servicio/servicio.go` | M | Sale `muQR`; entran `locks` por intento y `poller`; reloj ya inyectado |
| `backend/cmd/server/main.go` | M | `seguirCobrosQR` alimenta `poller.Correr` con un ticker de 2 s; mismo arranque aunque `mp_integracion_enabled` esté apagado |
| `frontend/src/lib/cobroQR.ts` | M | Lee `limitado` y `reintento_en`; texto «Mercado Pago pide esperar. Volvemos a consultar en N s.»; Manual solo con `sinConexion` (sin cambio) |
| `frontend/src/components/EsperaQR.svelte` | M | Muestra el aviso de espera (estilo aviso, no error) y la cuenta regresiva; sin teclas nuevas |
| `frontend/src/stores/cobroQR.svelte.ts` | M | Ignora `cobro_visor` (es para el visor de PC-5) |
| `docs/decisiones/0031-poller-por-cuenta-429.md` | N | ADR: reemplaza el punto 6 de 0030 y ajusta el 12 |
| `CLAUDE.md` (+ `scripts/agentes/generar.py`) | M | Regla **Red** y Stack: poller por cuenta, espera ante 429 (ADR 0031) |
| `CHANGELOG.md` | M | Aviso «Mercado Pago pide esperar» y cierre solo del cobro sin orden vencido |

Sin migración: todo el estado nuevo (espera, racha, turno) vive en memoria, como los contadores de 0030. Sin dependencias nuevas.

## Diseño
- **Módulos**: el poller vive en `pos/servicio` porque conduce `avanzar/aplicar/cobrado` (ya ahí); habla con Mercado Pago solo por el puerto `PagosQR`. `pagos` solo cambia el adaptador y el error tipado.
- **Poller por cuenta** (`pollerQR`):
  - Estado: `map[cuentaID]*cuenta{proxima time.Time, espera time.Duration, limiteDesde time.Time, ultimo map[intentoID]time.Time, ocupada bool}`, con su mutex.
  - `Vuelta(ctx)`: lee de SQLite los intentos abiertos (local, sin red) y los agrupa por `cuenta_cobro_id`. Cuenta nueva con intentos → **nace** su entrada; cuenta sin intentos → **se borra** (se detiene). `Activos()` devuelve las cuentas vivas (para la prueba del *Acepta*).
  - Por cada cuenta con `proxima <= reloj.Ahora()` y no `ocupada`: una goroutine que hace **una operación por vuelta** sobre el intento consultado hace más tiempo (los empates, por ID). La vuelta espera a todas las goroutines. Con dos intentos de la misma cuenta: un solo poller, se alternan (cada uno cada 4 s).
  - Una operación de `avanzar` puede ser POST (reenvío), GET, o cancel+GET al cerrar: cuenta como una sola vuelta.
  - `Correr(ctx, ticks <-chan time.Time)`: el mismo patrón que `outbox.Correr`. En producción, ticker de 2 s; en pruebas, se llama a `Vuelta` con `reloj.Falso` avanzado a mano. Sin `time.Sleep` ni timers propios: la espera es «no consultar antes de `proxima`».
  - Sin intentos abiertos: cero llamadas a Mercado Pago (solo la lectura de SQLite cada 2 s).
- **Lock por intento (M3)**: `locks` = `map[intentoID]*sync.Mutex`. `IniciarCobroQR` toma el lock **dentro de la transacción, tras `CrearIntento` y antes del commit**, y lo suelta después del primer POST; así el poller nunca ve ese intento sin lock. El poller usa `TryLock`: si está tomado (Iniciar, Verificar, Cancelar, Manual), saltea ese intento en esa vuelta y, al tomarlo, **relee el intento** (`LeerIntento`) antes de actuar. `operar` toma el lock del intento de la caja (bloqueante). Los locks de intentos finales se borran en la vuelta que borra la cuenta.
- **429** (`limite_mp.go`, por cuenta, porque el límite es por token):
  - Primer 429 de la racha: `limiteDesde = ahora`. Espera = `Retry-After` si viene (mínimo 2 s, tope 120 s contra valores absurdos); si no, 4, 8, 16, 30, 30… s. `proxima = ahora + espera`.
  - No suma `fallos` ni `envios` (no lleva a `Timeout` ni a Manual por 3 fallos). En el POST de creación tampoco cuenta como rechazo (H3 sigue igual: un 429 no prueba que no haya orden).
  - Primera respuesta válida de esa cuenta: espera vuelve a 2 s y se borra la racha.
  - **Manual pasado un tiempo**: si la racha dura **60 s** (`limiteHastaManual`), `SinConexion = true` y el mensaje pasa a «Mercado Pago sigue pidiendo esperar. Si el cliente ya pagó con el QR, cobrá QR a mano en esta cuenta; si no, que no escanee el QR de la caja.» `PasarCobroQRAManual` ya exige `SinConexion`: no cambia. 60 s: 3 fallos de red tardan entre 6 y 21 s; el 429 suele ser pasajero y el límite de Mercado Pago es por minuto, así que un minuto entero sin poder consultar ya no es pasajero.
  - Acciones del cajero en una cuenta en espera (`Verificar`, `Cancelar`): no salen a la red antes de `proxima`; responden `mp_limite` «Mercado Pago pide esperar. Probá en N s.». El cancel queda a cargo del poller si el intento vence (CU-01 Alt. C: siempre cancel + GET antes de cerrar).
- **R2-1**: en `enviarOrden`, un intento `Timeout` sin `mp_order_id` cuya respuesta sea token rechazado, sin conexión o 429, y con `ahora > vence_en + margenVencida (30 s)`, se cierra con `sinConfirmar` (Cancelado + `COBRO_QR_SIN_CONFIRMAR` + aviso «revisá en Mercado Pago»), igual que hoy con `mp_orden_rechazada`. Pasado ese margen, la orden ya venció en Mercado Pago: no puede entrar un pago nuevo. Libera el índice «un abierto por cuenta».
- **Estados (7.4)**: sin estados ni transiciones nuevas. R2-1 usa `Timeout → Cancelado` (ya existe).
- **Outbox**: sin cambios (la confirmación sigue en `cobrado/confirmarQR`, una transacción).
- **API**: sin endpoints nuevos. `GET` del cobro actual y las acciones devuelven `CobroQR` con dos campos más.
- **WebSocket** (broadcast como hoy):
  - `cobro_qr` (cambia): + `limitado` (bool) y `reintento_en` (UTC o `null`). Se publica al entrar en espera, al cruzar los 60 s y al salir de la espera; no en cada vuelta.
  - `cobro_visor` (nuevo, para el visor de PC-5): `{venta_id, monto_centavos, estado, vence_en}`. Sin cuenta, sin mensajes internos y sin datos del cliente. Se publica junto con cada `cobro_qr`. La caja lo ignora.
  - `cobro_qr_pagado` y `cobro_qr_sin_venta`: sin cambios.
- **Frontend**: sin teclas nuevas (la ayuda `H` no cambia). El aviso de espera es texto visible en `EsperaQR` (ADR 0028); los botones son los de siempre.

## Plan de pruebas
Rojo esperado en F3: funciones/campos que no existen (`pollerQR`, `LimiteMP`, `limitado`) o aserción. Reloj `reloj.Falso`, sin `time.Sleep`. Nunca MP real (`httptest` o adaptador falso).

**Tanda 1 — dominio y adaptadores (Go)**
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestEsperaLimite_Tabla` (sin Retry-After: 4/8/16/30/30 s; con Retry-After 5 s; 0 s -> 2 s; 9999 s -> 120 s; primera respuesta válida vuelve a 2 s) | tabla | 429 (Riesgos l.1666), plan «429» | `backend/internal/pos/servicio/limite_mp_test.go` |
| `TestLimiteHastaManual_Tabla` (racha 59 s no habilita; 60 s sí; sale de la racha y se borra) | tabla | RF-77, CU-01 Alt. D | `backend/internal/pos/servicio/limite_mp_test.go` |
| `TestOrdenes_429SinRetryAfter_DevuelveLimiteMP` (httptest; `errors.Is(ErrMPLimite)`, no `ErrMPSinConexion`) | httptest | RF-08, 429 | `backend/internal/pagos/adaptadores/mercadopago/ordenes_test.go` |
| `TestOrdenes_429ConRetryAfter_SegundosYFechaHTTP` (`5` -> 5 s; fecha HTTP; ilegible -> 0) | httptest | RF-08, 429 | idem |
| `TestOrdenes_5xxYTimeout_SiguenSiendoSinConexion` (regresión) | httptest | RNF-13 | idem |
| `TestFalsoOrdenes_PrefijosLimite` (`TEST-qr-limite-` y `limite5-`; contador de llamadas por token) | unidad | soporte de pruebas | `backend/internal/pagos/adaptadores/falso/ordenes_test.go` |
| `TestTraducirError_LimiteConservaEspera` (`*LimiteMP` -> `*EsperaMP`, código `mp_limite`) | unidad | 429 | `backend/internal/pos/adaptadores/pagos/adaptador_test.go` |

**Tanda 2 — poller e integración (Go, SQLite en `t.TempDir()`, adaptador falso)**
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestPoller_DosCobrosMismaCuenta_UnSoloPoller` (`Activos()` = 1; una consulta a MP por vuelta, alternando intentos) | integración | **Acepta 1**, S3, RN-03 | `backend/internal/pos/servicio/poller_qr_test.go` |
| `TestPoller_AlCerrarUltimoCobro_SeDetiene` (tras resolver el último: `Activos()` = 0 y cero llamadas en las vueltas siguientes) | integración | **Acepta 2**, S3 | idem |
| `TestPoller_SinIntentos_CeroLlamadasAMP` | integración | CLAUDE «Red», S3 | idem |
| `TestPoller_DosCuentas_UnPollerCadaUna` | integración | S3 | idem |
| `TestPoller_Vuelta_NoConsultaAntesDeProxima` (reloj avanzado a mano, 2 s de base) | integración | RN-03 | idem |
| `TestPoller_429SinRetryAfter_EsperaCreciente_NoCuentaFallo` (no suma `fallos` ni `envios`; no pasa a `Timeout`) | integración | 429, plan «429» | `backend/internal/pos/servicio/limite_mp_integracion_test.go` |
| `TestPoller_429ConRetryAfter_RespetaEspera_YVuelveA2sAlExito` | integración | 429 | idem |
| `TestPoller_429_EsPorCuenta_NoFrenaOtraCuenta` | integración | decisión 5 | idem |
| `TestPoller_429_60s_HabilitaManual_ConMensajeNuevo` (`SinConexion`, `PasarCobroQRAManual` ok; antes de 60 s rechaza) | integración | RF-77, CU-01 Alt. D | idem |
| `TestPoller_429_VerificarYCancelar_NoSalenAntesDeProxima` (`mp_limite` «Probá en N s») | integración | RNF-13 | idem |
| `TestPoller_429_IntentoVence_CancelaYConsultaAntesDeCerrar` | integración | CU-01 Alt. C, pregunta 6 | idem |
| `TestPoller_429_EnPOSTCreacion_NoEsRechazoNiReenvioCiego` (misma clave y cuerpo al repetir) | integración | RNF-13, H3, CLAUDE idempotencia | idem |
| `TestPoller_Processed_ConfirmaVentaUnaVez_CP05` (regresión) | integración | CP-05, RN-03 | `backend/internal/pos/servicio/cobro_qr_test.go` (existente, debe seguir verde) |
| `TestPoller_Intento2_ReferenciaYClaveNuevas_CP36` (regresión) | integración | CP-36 | idem |
| `TestIniciarCobroQR_LockPorIntento_PollerNoLoVeSinLock_M3` (poller concurrente durante Iniciar: sin consulta ni doble POST) | integración | M3 | `backend/internal/pos/servicio/cobro_qr_lock_test.go` |
| `TestIniciarCobroQR_TxDeshecha_SueltaElLock_M3` | integración | M3 (riesgo del plan) | idem |
| `TestPoller_TryLockOcupado_SalteaYRelee` (Verificar en curso; el poller relee con `LeerIntento` y no pisa estado) | integración | M3 | idem |
| `TestSeguidor_TimeoutSinOrden_PasadoVenceMasMargen_Cierra_R21` (sin conexión, token rechazado y 429; Cancelado + `COBRO_QR_SIN_CONFIRMAR`) | integración | R2-1, CU-01 Alt. C | `backend/internal/pos/servicio/seguidor_qr_test.go` |
| `TestSeguidor_TimeoutSinOrden_ANTESDelMargen_NoCierra_R21` (límite: vence_en+30 s exacto no cierra, +1 s sí) | tabla | R2-1 | idem |
| `TestSeguidor_Reinicio_RetomaAbiertos_ConIntegracionApagada` | proceso | pregunta 10, ADR 0030 | `backend/cmd/server/main_qr_test.go` |
| Repetir 2 veces `CP33 rollback` y `outbox reinicio` | regresión | riesgo del plan | existentes de T-PC2-03 |

**Tanda 3 — mensajes WS (Go)**
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestWS_CobroQR_PublicaLimitadoYReintentoEn_AlEntrarYSalirDeEspera` (no se publica en cada vuelta) | integración con `Difusor` falso | 429, pregunta 2 | `backend/internal/pos/servicio/cobro_qr_ws_test.go` |
| `TestWS_CobroQR_CruceDe60s_PublicaSinConexion` | integración | RF-77 | idem |
| `TestWS_CobroVisor_SoloCamposPermitidos` (solo `venta_id`, `monto_centavos`, `estado`, `vence_en`; sin cuenta, sin mensajes ni cliente; se publica junto a cada `cobro_qr`) | integración | RF-52 (gancho), pregunta 1 | idem |
| `TestWS_CobroQRPagadoYSinVenta_SinCambios` (regresión) | integración | D6, D1 | idem |
| `TestWS_Cobro_JSONGolden` (forma JSON de `cobro_qr` y `cobro_visor`) | golden | contrato frontend | `backend/internal/pos/servicio/testdata/ws/cobro_qr.json` |

**Tanda 4 — frontend**
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `alMensajeQR: lee limitado y reintento_en` / `texto «Mercado Pago pide esperar. Volvemos a consultar en N s.»` / `limitado sin sinConexion no habilita Manual` / `a los 60 s mensaje nuevo y Manual habilitado` | Vitest | 429, RF-77 | `frontend/src/lib/cobroQR.test.ts` (existe `cobroQR.test.ts`) |
| `store cobroQR: ignora cobro_visor` | Vitest | pregunta 1 | `frontend/src/stores/cobroQR.test.ts` |
| `cuenta regresiva: reintento_en pasado -> 0, sin números negativos` | Vitest | UI | `frontend/src/lib/cobroQR.test.ts` |
| `EsperaQR: muestra aviso de espera (no de error) y cuenta regresiva; Manual oculto hasta sinConexion` | Playwright (WS simulado) | 429, ADR 0028 | `frontend/e2e/cobro-qr.spec.ts` |
| `EsperaQR: al salir de la espera el aviso desaparece y vuelve a «esperando pago»` | Playwright | 429 | idem |
| `EsperaQR: a los 60 s aparece «Pasar a Manual» con control gráfico` | Playwright | RF-77, ADR 0028 | idem |
| Regresión CP-05 / CP-36 del flujo QR | Playwright | CP-05, CP-36 | idem (existente) |

Nota: no hay Gherkin `@PC-2` ni CP nuevos en el documento; el *Acepta* se cubre con las dos primeras pruebas de la tanda 2. Vectores compartidos Go-frontend: no aplican (sin cálculo de dinero nuevo).

## Verificación
- `make test`, `make lint`, `make test-e2e` (toca el modal de cobro).
- Repetir dos veces los tests intermitentes de T-PC2-03 (CP33 rollback, outbox reinicio).

## Decisiones
- ADR 0031 «Poller por cuenta y espera ante 429»: reemplaza el punto 6 de 0030 y ajusta el 12 (sale a la red solo con un intento abierto en esa cuenta; espera ante 429). Fija: una operación por cuenta y vuelta, 2 s de base, espera 4/8/16/30 s o `Retry-After` (2–120 s), Manual a los 60 s de espera, estado en memoria, R2-1, mensaje `cobro_visor`.
- Propuestas al documento maestro: ninguna (S3 y Riesgos ya piden esto).
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-pagos, revisor-datos (transacciones y lock en `IniciarCobroQR`), revisor-dinero (`internal/pos`, `internal/pagos`), revisor-seguridad (`cmd/server`, regla Red de CLAUDE.md), revisor-caja (modal `EsperaQR`, mensajes), verificador.

## Fuera de alcance
- F-D1 (índice «un abierto por cuenta» para todos los medios) → T-PC2-06.
- Pantalla `/visor-cliente`, dispositivo `VISOR`, flag `visor_cliente_enabled` → PC-5.
- Transferencias por `/v1/payments/search` → T-PC2-05 (usará este poller: queda `pollerQR` por cuenta como gancho).
- Cobros recibidos (T-PC2-09), Point (T-PC2-06), webhook.
- 429 en conectar/verificar la cuenta (`CuentasMP`): sigue como «sin conexión».

## Riesgos
- Lock tomado dentro de la transacción de Iniciar: si la tx se deshace, hay que soltarlo (defer). Una prueba lo cubre.
- `TryLock` puede saltear siempre un intento si el cajero opera sin parar: aceptable (el cajero ya está consultando).
- Estado de espera en memoria: al reiniciar se vuelve a 2 s y puede recibir un 429 más. Aceptable, igual que los contadores de 0030.
- R2-1 cierra sin saber si hubo pago: queda auditado y con aviso hasta «Entendido» (mismo trato que 0030).
- `Retry-After` con fecha HTTP depende del reloj de la PC: se acota a 2–120 s.
- Descartado: una goroutine con timer propio por cuenta (más difícil de probar con reloj falso, y más arranques y paradas que coordinar).
- Descartado: espera global ante 429 (frenaría cuentas con otro token).
