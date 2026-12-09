# Implementación — T-PC2-04

## Tandas 1 y 2 — pruebas rojas (qa-pruebas)
Producción sin tocar. Sin `time.Sleep`; ganchos y `completa()` (corte a 5 s reales solo para detectar cuelgues).

| Archivo (backend/) | Pruebas | Rojo por |
| :--- | :--- | :--- |
| `internal/pagos/adaptadores/mercadopago/ordenes_test.go` | `429SinRetryAfter`, `429ConRetryAfter` (seg, fecha HTTP, ilegible, negativo), `5xxYTimeout` (regresión); fila 429 de `ErroresTipados` pasa a `ErrMPLimite` | no compila: `dominio.ErrMPLimite`/`LimiteMP` |
| `internal/pagos/adaptadores/falso/ordenes_test.go` | `PrefijosLimite` | no compila: `LimiteMP`, `Llamadas` |
| `internal/pos/adaptadores/pagos/adaptador_test.go` | `TraducirError_LimiteConservaEspera` | no compila: `LimiteMP`, `EsperaMP` |
| `internal/pos/servicio/limite_mp_test.go` (interno) | `EsperaLimite_Tabla`, `LimiteHastaManual_Tabla` | no compila: `rachaLimiteMP`, `limiteHastaManual` |
| `.../poller_qr_test.go` | `DosCobrosMismaCuenta`, `AlCerrarUltimoCobro`, `SinIntentos`, `DosCuentas`, `NoConsultaAntesDeProxima` | no compila: `PollersQRActivos`, `LeerIntento`, `Limitado`, `ReintentoEn` |
| `.../limite_mp_integracion_test.go` | 7 de 429 (creciente, Retry-After, por cuenta, 60 s, Verificar/Cancelar, vence, POST) | idem; con stubs: aserciones (el 429 hoy sale como error) |
| `.../cobro_qr_lock_test.go` | `LockPorIntento_M3`, `TxDeshecha_SueltaElLock_M3`, `TryLockOcupado_SalteaYRelee` | idem; con stubs: cuelgue del poller en `muQR` |
| `.../seguidor_qr_test.go` | `TimeoutSinOrden_PasadoVenceMasMargen` (3 errores), `ANTESDelMargen` (5 bordes) | aserción: sigue `EsperandoPago/Timeout` |
| `.../cobro_qr_test.go` (agregadas) | `Processed_ConfirmaVentaUnaVez_CP05`, `Intento2_ReferenciaYClaveNuevas_CP36` | regresión: ya pasan con el código actual |
| `cmd/server/main_qr_test.go` | `Reinicio_RetomaAbiertos_ConIntegracionApagada` (proceso, falso pierde órdenes -> `Vencido`) | regresión: pasa hoy |

Verificado en copia de `backend/` en el scratchpad con stubs vacíos (no está en el repo): todo compila y las pruebas nuevas fallan por aserción o cuelgue, no por error de armado.

## Firmas y comportamiento que esperan las pruebas
- `pagos/dominio`: `ErrMPLimite = &Error{"mp_limite", "Mercado Pago pide esperar un momento."}`; `type LimiteMP struct{ Espera time.Duration }` (puntero; `Error()`, `Unwrap() = ErrMPLimite`). Mercado Pago real: 429 -> `*LimiteMP` (Retry-After en segundos o fecha HTTP; ilegible, negativo o pasado = 0; sin recorte, lo recorta el poller). 5xx/timeout siguen `ErrMPSinConexion`.
- `falso.OrdenesMP`: `Llamadas(token registro.Secreto) int` (cuenta también las limitadas); `TEST-qr-limite-` -> `LimiteMP{0}`, `TEST-qr-limite5-` -> `LimiteMP{5s}`, en crear, consultar y cancelar.
- `pos/servicio`: `type EsperaMP struct{ Espera time.Duration }`; `errors.AsType[*dominio.Error]` sobre él da código `mp_limite` (para `codigoDe`); `traducirError` convierte `*LimiteMP` en `*EsperaMP`.
- `PagosQR.LeerIntento(ctx, q db.Ejecutor, id int64) (IntentoQR, bool, error)` (mismo patrón que `UltimoIntento`).
- `CobroQR{ Limitado bool "limitado"; ReintentoEn *time.Time "reintento_en" }` (nil fuera de la espera).
- `(*Servicio).PollersQRActivos() []int64`: cuentas con poller vivo (nace en la vuelta que ve un intento abierto; se borra en la vuelta siguiente a resolver el último). `SeguirCobrosQR` = una vuelta; con `mp_limite` no devuelve error.
- `limite_mp.go` (pruebas internas): `limiteHastaManual = 60s`; `rachaLimiteMP{Desde time.Time; Seguidos int}` con `Registrar(ahora, retryAfter) time.Duration` (4, 8, 16, 30, 30 s; con encabezado: min 2 s, max 120 s), `Activa()`, `HabilitaManual(ahora)` (`ahora-Desde >= 60 s`, `Desde` = primer 429), `Cerrar()`.
- Espera por cuenta: se arma con cualquier 429 de esa cuenta, también el del POST de `IniciarCobroQR` (devuelve `CobroQR` con `Limitado`, sin error y sin rechazar; sigue `Creado`; reintenta el mismo pedido sin sumar envíos). `Verificar`/`Cancelar` antes de la próxima consulta: `mp_limite`, mensaje con «Probá en N s» (N hacia arriba), sin llamar a MP. A los 60 s `SinConexion=true` y `Mensaje` con «sigue pidiendo esperar» y «cobrá QR a mano».
- `proxima <= ahora` consulta (instante exacto sí). Con intento vencido (+30 s) y cuenta recuperada: `consultar, cancelar, consultar` en una sola vuelta. Un cierre por R2-1 aplica aunque esa misma respuesta sea 429.
- M3: `IniciarCobroQR` con el poller concurrente (gancho en `CrearOrdenQR`): el poller no consulta ni re-envía ni se cuelga; si la tx se deshace el lock se suelta (el ID de intento se reutiliza); el poller relee con `LeerIntento` tras `TryLock`.

## Para el orquestador (contradicciones del plan)
1. **Dos intentos de la misma cuenta es imposible hoy**: `intento_abierto_cuenta` (migración 0015) es único. `TestPoller_DosCobrosMismaCuenta_UnSoloPoller` usa un `PagosQR` falso que suma un segundo intento a `IntentosAbiertos`; `DosCuentas` usa un celular con la cuenta B. No se cambió el índice (T-PC2-06).
2. **Ritmo de 2 s**: el plan dice que `SeguirCobrosQR` sin cambios deja verdes las pruebas de T-PC2-03, que llaman `seguir()` varias veces sin avanzar el reloj. Por eso las pruebas asumen que el ritmo de 2 s lo pone el ticker y `proxima` solo existe por 429. Las pruebas nuevas avanzan 2 s entre vueltas, así que valen con ambos diseños.
3. `Retry-After: 0` no se distingue de ilegible (ambos 0 = sin encabezado, creciente). La fila «0 s -> 2 s» del plan se probó como 1 s -> 2 s.
4. La fila 429 de `TestOrdenes_ErroresTipadosSinFiltrarElToken_RNF04` (T-PC2-03) esperaba `ErrMPSinConexion`; la cambié a `ErrMPLimite` porque el plan lo redefine.
5. La fecha HTTP de `Retry-After` se prueba contra `time.Now()` real con margen de 1 h (el adaptador no tiene `Reloj`).
6. Pendiente de la tanda 2: repetir 2 veces `CP33 rollback` y `outbox reinicio` (corrida de regresión de dev-backend).

## Tandas 1 y 2 — implementación (dev-backend)
Sin migración ni dependencias nuevas. Pruebas de qa-pruebas sin modificar.

| Archivo (backend/) | Cambio |
| :--- | :--- |
| `internal/pagos/dominio/errores.go`, `ordenes.go` | `ErrMPLimite`, `*LimiteMP{Espera}` (`Unwrap` = `ErrMPLimite`); doc del puerto |
| `internal/pagos/adaptadores/mercadopago/ordenes.go` | 429 -> `*LimiteMP` (Retry-After en segundos o fecha HTTP; ilegible, negativo o pasado = 0; tope interno 24 h solo contra desbordes) |
| `internal/pagos/adaptadores/falso/ordenes.go` | prefijos `TEST-qr-limite-` / `TEST-qr-limite5-`, `Llamadas(token)` |
| `internal/pagos/servicio/intentos.go` | `IntentoPorID(ctx, q, id)` (soporte de `LeerIntento`) |
| `internal/pos/adaptadores/pagos/{adaptador,qr}.go` | `traducirError` -> `*servicio.EsperaMP`; `LeerIntento` |
| `internal/pos/servicio/limite_mp.go` (N) | `rachaLimiteMP`, `limiteHastaManual`, `EsperaMP`, mensaje «Probá en N s» |
| `internal/pos/servicio/poller_qr.go` (N) | estado por cuenta, `PollersQRActivos`, `SeguirCobrosQR` = una vuelta (una operación por cuenta, goroutine por cuenta), `CorrerPollerQR`, wrappers `crearOrden/consultarOrden/cancelarOrden` que anotan el 429 o la respuesta válida, lock por intento con `TryLock` y relectura |
| `internal/pos/servicio/cobro_qr.go` | `PagosQR.LeerIntento`; `CobroQR.Limitado/ReintentoEn`; sale `muQR`: `IniciarCobroQR` toma el lock del intento dentro de la tx y lo suelta al terminar (o si se deshace); `operar` usa el lock del intento; `Verificar`/`Cancelar` exigen no estar en espera |
| `internal/pos/servicio/seguidor_qr.go` | `mp_limite` no suma fallos ni envíos; R2-1 en `enviarOrden`; cancelar no consulta a ciegas si el cancel dio 429 |
| `internal/pos/servicio/servicio.go` | sale `muQR`, entra `poller` |
| `cmd/server/main.go` | `seguirCobrosQR` corre `CorrerPollerQR` con ticker de 2 s (arranca igual con la integración apagada) |

### Resultado
`go test ./...` verde, `go vet` y `staticcheck` limpios; `-race` verde en `internal/pos`, `internal/pagos` y `cmd`; `CP33 rollback` y `outbox reinicio` repetidos 2 veces, verdes.

### Desvíos / decisiones
1. Los locks por intento viven dentro de `pollerQR` (no en `Servicio.locks`): mismo comportamiento, un solo lugar. Se borran en la vuelta siguiente a resolverse el intento (solo los que estaban abiertos en la vuelta anterior, para no soltar el de un `Iniciar` en curso).
2. El ritmo de 2 s lo pone el ticker; `proxima` solo se fija ante un 429 y se limpia con la primera respuesta válida (así valen las pruebas de T-PC2-03 y las nuevas; ver contradicción 2 de la tanda de pruebas).
3. Adelantado de la tanda 3 (WS), porque era barato y necesario para `limitado`: se publica `cobro_qr` al entrar en espera, al salir y al cruzar los 60 s. Falta `cobro_visor` y las pruebas WS (tanda 3).
4. `operar` relee el intento actual tras tomar el lock (el poller pudo resolverlo mientras el cajero esperaba).
5. Si el cancel da 429 en `cancelarYConsultar`, no se consulta en la misma operación (se respeta la espera) y se devuelve `mp_limite`.
6. El cruce de los 60 s se avisa en la vuelta en que la cuenta se atiende; con espera de 30 s puede demorar hasta esa vuelta. La vista (`vistaQR`) calcula `SinConexion` con el reloj, así que la API ya lo refleja al instante.

## Tandas 3 y 4 — pruebas (qa-pruebas)
Producción sin tocar. Sin `time.Sleep`; reloj falso en Go; Playwright con `POS_MP=falso` (`TEST-qr-limite5-*`).

| Archivo | Pruebas | Estado hoy |
| :--- | :--- | :--- |
| `backend/internal/pos/servicio/cobro_qr_ws_test.go` | `TestWS_CobroQR_PublicaLimitadoYReintentoEn_AlEntrarYSalirDeEspera` | verde (dev-backend ya publica entrada/salida) |
| idem | `TestWS_CobroQR_CruceDe60s_PublicaSinConexion` (con Retry-After 5 s; sin Retry-After 4/8/16/30) | con 5 s verde; **sin Retry-After rojo**: no hay aviso a los 60 s (ver 1) |
| idem | `TestWS_CobroVisor_SoloCamposPermitidos`, `TestWS_CobroQRPagadoYSinVenta_SinCambios` | rojo: 0 avisos `cobro_visor` |
| idem + `testdata/ws/cobro_qr.json` | `TestWS_Cobro_JSONGolden` (cobro_qr limitado + cobro_visor, venta 1, cuenta 1, reloj `fechaRef`) | rojo: falta `cobro_visor` (la parte `cobro_qr` ya coincide) |
| `frontend/src/lib/cobroQR.test.ts` | bloque «espera por límite de Mercado Pago» (8 casos) | rojo: `limitado`/`reintentoEn` no existen, `mensajeEspera` no recibe `ahoraMs` |
| idem | `COBRO`/`JSON_COBRO` ahora con `limitado:false, reintento_en:null`: `iniciar` y `ver` quedan rojos hasta que `cobroDeJSON` mapee los campos | rojo (esperado) |
| `frontend/src/stores/cobroQR.test.ts` (N) | ignora `cobro_visor`; `cobro_qr` limitado entra/sale | visor verde (regresión); limitado rojo |
| `frontend/e2e/cobro-qr.spec.ts` | `cobroQR_429_aviso` (rojo: `qr-mensaje` vacío), `cobroQR_429_salida` (rojo en el primer paso, idem), `cobroQR_429_60s` (verde hoy: la UI ya muestra Manual con `sin_conexion`; caracteriza RF-77), línea nueva en CP05 | CP05 y CP36 verdes |

## API / DOM que esperan
- Go: `cobro_visor` = exactamente `{venta_id, monto_centavos, estado, vence_en}`, uno por cada `cobro_qr` (mismos valores, también en `Aprobado`), publicado desde `publicarQR`. `cobro_qr` sin cambios más que `limitado`/`reintento_en`. No se publica en cada 429 repetido ni en cada vuelta.
- TS (`lib/cobroQR.ts`): `CobroQR.limitado: boolean`, `CobroQR.reintentoEn: string | null` (JSON `limitado`, `reintento_en`; ausentes = `false`/`null`). `mensajeEspera(c, ahoraMs = Date.now())`: con `limitado && !sinConexion` devuelve «Mercado Pago pide esperar. Volvemos a consultar en N s.» (N = `segundosRestantes(reintentoEn, ahoraMs)`, hacia arriba, mínimo 0); con `sinConexion` manda `c.mensaje`; sin espera, como hoy. `botonesDe` no cambia (Manual solo con `sinConexion`).
- `EsperaQR.svelte`: pasa `ahora` (ya hay un tick de 500 ms) a `mensajeEspera`; el aviso va en `qr-mensaje` (`role="status"`, estilo aviso), nunca en `role="alert"`; al salir de la espera `qr-mensaje` queda vacío. Store: `cobro_visor` no cambia estado ni versión (hoy ya cumple: `startsWith('cobro_qr')`).
- e2e: `liberarLimite` vuelve a conectar la cuenta con `TEST-qr-vence-liberar` para poder cancelar (con `TEST-qr-limite5-` el cancel también da 429 y dejaría el intento abierto para las pruebas siguientes).

## Para el orquestador
1. **Posible falla real**: el cruce de los 60 s sin `Retry-After` (esperas 4/8/16/30 s: se atiende a los 0, 4, 12, 28, 58, 88 s) no se publica hasta la vuelta de los 88 s (desvío 6 de dev-backend); la caja nunca recibe `sin_conexion` por WS a los 60 s y el botón Manual aparece hasta 28 s tarde. La prueba lo exige a los 60 s según el plan; si se acepta la demora, hay que cambiar el plan y la prueba, no debilitarla en silencio.
2. Con la espera cumplida (`N = 0`) y otro 429 no hay aviso WS nuevo: la cuenta regresiva queda en «0 s» hasta que salga de la espera (la prueba e2e lo asume).
3. Golden con ids 1/1 y `fechaRef`: depende de la base nueva por prueba (así es hoy).

## dev-backend, F3 tanda 3 (WS)
- `publicarQR` publica además `cobro_visor` (`VisorQR`: `venta_id`, `monto_centavos`, `estado`, `vence_en`), uno por cada `cobro_qr` (`seguidor_qr.go`, constante en `cobro_qr.go`).
- Cruce de los 60 s: `SeguirCobrosQR` llama a `avisarCruceManual` para cada cuenta con cobros abiertos que no se atendió en la vuelta (`poller_qr.go`); las atendidas ya lo hacían. Sale a los 60 s exactos aunque la espera sea de 28 s o 30 s. Se publica una sola vez por racha (`manualAvisado`). Otro 429 con la espera cumplida no publica nada nuevo (sin cambios).
- Pendiente (prueba, no se tocó): `TestWS_CobroVisor_SoloCamposPermitidos` falla solo porque `quieroClaves` está mal ordenado: `claves()` devuelve ordenado `[estado monto_centavos vence_en venta_id]` ("vence_en" < "venta_id") y la prueba espera `... venta_id vence_en`. El mensaje tiene exactamente las 4 claves. Hay que corregir el orden en la prueba (línea 156).

## Tanda 4 — implementación (dev-frontend)
Pruebas de qa-pruebas sin modificar. Sin teclas nuevas (la ayuda `H` no cambia).

| Archivo (frontend/src/) | Cambio |
| :--- | :--- |
| `lib/cobroQR.ts` | `CobroQR.limitado` y `reintentoEn` (`limitado`, `reintento_en`; ausentes = `false`/`null`); `mensajeEspera(c, ahoraMs = Date.now())` devuelve «Mercado Pago pide esperar. Volvemos a consultar en N s.» con `limitado` y sin `sinConexion` (N nunca negativo); con `sinConexion` vale el mensaje del backend. Manual sigue solo con `sinConexion` |
| `components/EsperaQR.svelte` | pasa su reloj de 500 ms a `mensajeEspera`; el aviso va en `qr-mensaje` (`role=status`, estilo aviso, no alerta) |
| `stores/cobroQR.svelte.ts` | sin cambio: ya filtraba por `cobro_qr*`, así que `cobro_visor` se ignora |

Resultado: Vitest (`cobroQR.test.ts`, store) 59 verdes; `svelte-check` y `eslint` limpios; `playwright e2e/cobro-qr.spec.ts` 13/13 con `POS_MP=falso`.
Desvíos: ninguno.

## Correcciones F4 ronda 1 (backend)

- I1: `anotarMP` publica `cobro_qr` cuando el 429 mueve `proxima` (o arma la racha); sin consulta a MP no se publica. La prueba WS de entrada/salida de espera pasó a esperar un aviso extra en el 2.º 429 (`reintento_en` a los 12 s).
- M1: `avisarCruceManual` recibe el `ctx` de la vuelta.
- M2: `sincronizarPoller` borra los locks de intentos sin intento abierto que estén libres en dos vueltas seguidas (no pisa un Iniciar en curso). Sin prueba propia (estado interno; el paquete de pruebas es externo).
- M3: `errors.AsType` en `seguidor_qr.go` (rechazo de Iniciar).
- M4: en `vistaQR`, el aviso de los 60 s se agrega al mensaje existente si no estaba.
- Desvío: cambió una aserción de `cobro_qr_ws_test.go` (por I1). M5 y M6 quedan fuera de este encargo (frontend/e2e).

## F4 ronda 1: frontend (M5, M6)
- M5: `mensajeEspera` en `frontend/src/lib/cobroQR.ts`: con `limitado` y sin `sinConexion`, si `reintentoEn` es null devuelve «Mercado Pago pide esperar. Volvemos a consultar enseguida.»; prueba Vitest en `cobroQR.test.ts`.
- M6 en `frontend/e2e/cobro-qr.spec.ts`: (a) `cobroQR_429_salida` manda después del `cobro_visor` un `cobro_qr` marcador y espera su texto antes de afirmar que nada cambió; (b) la espera agotada se asierta con `toBeLessThanOrEqual(1)`.
- Verde: Vitest 1550, svelte-check 0 errores, eslint limpio, e2e cobro-qr 13/13.
