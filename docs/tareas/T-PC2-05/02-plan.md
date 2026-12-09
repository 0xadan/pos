# Plan — T-PC2-05 Transferencias automáticas

Estado: **aprobado (2026-12-09)**

## Resumen (lo que ve el Dueño)
Con `mp_integracion_enabled` prendido y una cuenta `MP` con token, `Espacio` + `2` abre "Esperando la transferencia": alias/CVU, monto y fin de la ventana. Cada 2 s el backend busca en Mercado Pago transferencias al CVU por el monto exacto, desde 3 min antes de abrir el cobro hasta 5 min después, sin las ya usadas (CP-21). Cada coincidencia aparece como tarjeta (monto, hora al segundo, últimos 6 del código COELSA, n.º de operación) con **Confirmar**: nunca se cierra sola, ni con una ni con varias (CP-06). Pasada la ventana el cobro sigue abierto con **Revisar ahora**, **Cancelar** y **Pasar a Manual**. Sin internet o con Mercado Pago caído se cobra como siempre en Manual (RF-77). Se prueba con `POS_MP=falso` y `httptest`, nunca contra Mercado Pago real.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/internal/pagos/dominio/pagos.go` | N | Puerto `PagosMP.BuscarPagos(ctx, token, FiltroPagos)`, `PagoMP` (id `int64`, status, detalle, tipos, `Monto` centavos, `Creado` UTC, `E2EID`, `CollectorID`). Lo reusa T-PC2-09 |
| `backend/internal/pagos/dominio/transferencias.go` | N | Funciones puras: `EsTransferenciaCVU` (filtros defensivos de ADR 0002), `Candidatas(pagos, monto, desde, hasta)` en orden desc, `IDExternoMP(id)` → `mp:<id>`, `FinE2E(e2e, 6)` |
| `backend/internal/pagos/dominio/intento.go` | M | `IntentoCobro.Medio` (`QR` / `TRANSFERENCIA`) |
| `backend/internal/pagos/adaptadores/mercadopago/pagos.go` | N | Adaptador real: `GET /v1/payments/search` (parámetros de ADR 0002), `UseNumber`, `dinero.ParsearCentavos`, RFC3339 → UTC, mismos errores tipados que órdenes |
| `backend/internal/pagos/adaptadores/falso/pagos.go` | N | Adaptador falso por prefijo de token (abajo) con reloj falso y pagos que se pueden inyectar en las pruebas |
| `backend/internal/pagos/adaptadores/sqlite/intentos.go` | M | Guarda y lee `medio` (hoy dice `'QR'` fijo) |
| `backend/internal/pagos/servicio/intentos.go` | M | `CrearIntento(..., medio)`. Separar `tokenDe`: transferencia pide token y `mp_user_id`, no caja |
| `backend/internal/pagos/servicio/transferencias.go` | N | `ConPagosMP`, `CuentaTransferencia` (tipo `MP`, activa, con token y `admite_transferencia`), `BuscarTransferencias(intento, desde, hasta)` fuera de transacción |
| `backend/internal/pos/servicio/cobro_transferencia.go` | N | `IniciarCobroTransferencia`, `ConfirmarTransferencia`, `avanzarTransferencia` (busca, saca las usadas, guarda las candidatas si cambiaron y publica), cancelar y pasar a Manual |
| `backend/internal/pos/servicio/cobro_qr.go` | M | `IntentoQR.Medio`. `CobroQR`: `medio`, `candidatas`, `ventana_hasta`. `ConfigQR.Ventana`. Puerto `PagosQR`: `CuentaTransferencia` y `BuscarTransferencias`. Verificar, Cancelar y Manual eligen camino según el medio |
| `backend/internal/pos/servicio/poller_qr.go` | M | `operarIntentoPoller` elige camino según el medio. Una transferencia pasada la ventana + 30 s no sale a la red (la cuenta sigue viva sin llamadas) |
| `backend/internal/pos/servicio/seguidor_qr.go` | M | `confirmarQR` → `confirmarIntegrado(medio)`: misma transacción, sin cajón |
| `backend/internal/pos/adaptadores/pagos/qr.go` | M | Mapea los métodos nuevos y `Medio` |
| `backend/internal/pos/adaptadores/http/cobro_qr.go`, `rutas.go` | M | Rutas nuevas (ver API) |
| `backend/cmd/server/main.go` | M | `PagosMP` real o falso según `POS_MP`. `ConfigQR.Ventana` desde `transferencia_ventana` (0–60 min, si no 3/5) |
| `frontend/src/lib/cobroQR.ts` | M | `medio`, `candidatas`, `usaTransferenciaIntegrada`, `botonesDe` según el medio, cliente `iniciarTransferencia`/`confirmarTransferencia` |
| `frontend/src/components/EsperaTransferencia.svelte` | N | Vista: alias/CVU, monto, fin de ventana, tarjetas con **Confirmar**, botones. `↑`/`↓` + `Enter` como acelerador |
| `frontend/src/components/ModalCobro.svelte` | M | Paso transferencia: integrada → `onPedirTransferencia`. Prop `manualTransferencia` (como `manualQR`) |
| `frontend/src/views/CajaPC.svelte` | M | Muestra `EsperaTransferencia` si `medio === 'TRANSFERENCIA'`, acciones, sonido al aparecer candidatas, Pasar a Manual |
| `docs/decisiones/0032-transferencias-automaticas.md` | N | ADR (ver Decisiones) |
| `CLAUDE.md`, `AGENTS.md` (generado), `CHANGELOG.md` | M | Stack MP y regla **Red** (`payments/search`); entrada visible |

## Diseño
- **Módulos**: `pagos` (puerto, adaptadores, filtros puros), `pos` (cobro, poller, confirmación). El dominio no importa adaptadores.
- **Puerto `PagosMP`** (real / falso):
  - Real: token solo en `Authorization`, sin redirecciones, timeout 5 s (reusa `Cliente`). Parámetros: `range=date_created`, `begin_date`/`end_date` en `2006-01-02T15:04:05.000-07:00` (hora de Buenos Aires), `status=approved`, `sort=date_created`, `criteria=desc`, `limit=30`, `offset=0`. Respuestas: 429 → `LimiteMP` con `Retry-After`. 401/403 → `ErrMPTokenRechazado`. Red, 5xx, timeout, JSON inválido u otro 4xx (p. ej. el código 2001 de MP, o fecha rechazada) → `ErrMPSinConexion`, con un log de solo estado y código, sin cuerpo ni token. Un `id` no entero o un monto ilegible descarta ese pago, no la respuesta. Con `paging.total > 30` deja un aviso en el log (supuesto: sin paginar).
  - Falso, por prefijo de token: `TEST-` simula una transferencia del monto pedido a los 10 s. `TEST-transf-doble-` simula dos (CP-06). `TEST-transf-nada-` no simula ninguna. `TEST-qr-caido-` y `TEST-qr-limite*` como hoy. `FiltroPagos.MontoSimulado` solo lo usa el falso: el real no lo envía.
- **Filtros (dominio, prueba de tabla)**: `approved` + `accredited`, `bank_transfer`, `cvu` (`EqualFold`), `account_fund`, monto en centavos igual al del intento, `Creado` dentro de [`desde`, `hasta`]. Si viene `collector_id`, tiene que ser igual a `mp_user_id` (descarta salidas; va en el ADR). MP→MP queda fuera (Dueño). No se muestra `payer`. `bank_info.payer` no se muestra: nunca llegó con datos en la PoC (RN-03: "solo si MP lo informa").
- **Ventana (RN-03)**: fija por intento: `desde = created_at − antes_min`, `hasta = created_at + despues_min`, y `vence_en = hasta` (columna existente). El poller busca hasta `hasta + 30 s` (demora de indexado) y después no sale a la red. **Revisar ahora** repite una búsqueda con la misma ventana. Para cubrir un pago más tardío: Cancelar y volver a `2`, que abre una ventana nueva y cubre los 3 min anteriores.
- **Datos**: **sin migración**. `intento_cobro.medio` ya admite `TRANSFERENCIA` (0015), `pago.medio` ya admite `TRANSFERENCIA` y `pago_id_externo` es `UNIQUE` (0007). Índice "un intento abierto por cuenta" (0015): QR y transferencia de la misma cuenta no conviven; se acepta (una venta por vez). `idempotency_key` (UUID) y `external_reference` (`venta-{id}-{n}`) se generan igual: son internos, no se envían y la referencia no choca con la numeración del QR. `mp_order_id` queda NULL. Las candidatas se guardan en `respuesta_json` (`candidatas: [{id, monto_centavos, creado, e2e_fin}]`), sin datos personales: sobreviven a recargas y reinicios y permiten confirmar sin red.
- **Estados (7.4)**, sin estados nuevos:
  - Intento: `[*] → Creado → EsperandoPago` en la misma transacción de apertura (ver cobro), `EsperandoPago → Aprobado` ("transferencia elegida") y `EsperandoPago → Cancelado` (Cancelar o Pasar a Manual, sin llamar a la API).
  - Venta: `EnCurso → EsperandoPago → Confirmada | EnCurso`.
  - No se usan `Vencido`, `Rechazado` ni `Timeout`: tras la ventana el intento sigue esperando (Dueño).
- **Confirmar**: con el lock del intento (M3), relee el intento. Exige `TRANSFERENCIA` + `EsperandoPago` y que el id esté entre las candidatas guardadas. En **una** transacción: `PagoExternoUsado` → venta `Confirmada`, `PAGO` `TRANSFERENCIA` con `id_externo = mp:<id>`, `intento_cobro_id` y `aprobado_manual = 0`, intento `Aprobado` y `VentaConfirmada` en el outbox. Si el pago ya se usó, o choca con el `UNIQUE`: "Esa transferencia ya se usó en otra venta. Elegí otra." y se quita de las candidatas. Repetir el confirmar sobre un intento `Aprobado` devuelve la vista sin efectos. No abre el cajón.
- **Outbox**: solo `VentaConfirmada` (existente, manejadores ya idempotentes). Sin eventos nuevos.
- **429 y red**: el mismo poller por cuenta (ADR 0031): `anotarMP` y la espera por cuenta. Revisar ahora en espera → "Probá en N s". Tres búsquedas sin respuesta → `sin_conexion`. Pasar a Manual se habilita siempre en transferencia (no hay orden que resolver).
- **API** (`*_centavos`):
  - `POST /api/caja/ticket/cobro-transferencia` `{cuenta_cobro_id, monto_centavos, imprimir?}`: solo por el total; repetido con el mismo cobro abierto, no crea otro.
  - `POST /api/caja/ticket/cobro-transferencia/confirmar` `{pago_id}`.
  - Las rutas existentes `GET /cobro-qr` y `POST .../verificar|cancelar|manual` pasan a servir a los dos medios.
- **WS**: `cobro_qr` suma `medio` (`QR`/`TRANSFERENCIA`), `candidatas` y `ventana_hasta`. `cobro_visor` sin cambios (sin candidatas). No hay tipos nuevos: el store `cobroQR` no cambia.
- **Frontend**: `2` con `usaTransferenciaIntegrada` (flag + cuenta `MP` con token y `admite_transferencia`, sin exigir caja) → abre la espera. Si no, el paso Manual de hoy.
  - El lector se ignora con sonido de error (modo Modal, RN-15).
  - Sin teclas globales nuevas: `config/atajos.json` y la ayuda `H` no cambian.
  - Pasar a Manual reabre `ModalCobro` en Transferencia con esa cuenta, con el mismo PIN o reglas que hoy.

## Plan de pruebas
Tanda 1 = dominio (tabla); 2 = integración/API/adaptadores (SQLite en `t.TempDir()`, `httptest`, reloj falso, `POS_MP=falso`); 3 = pantalla. Sin `time.Sleep`. Montos y horas del documento (ej. $13.000). Cada prueba cita sus IDs.

**Tanda 1 — dominio** (`backend/internal/pagos/dominio/transferencias_test.go`)
| Prueba | Cubre | Qué verifica |
| :--- | :--- | :--- |
| `TestEsTransferenciaCVU_Filtros_ADR0002` | ADR 0002, RN-03 | Tabla: pasa solo `approved`+`accredited`+`bank_transfer`+`cvu` (mayúsc./minúsc.)+`account_fund`; descarta `pending`, `rejected`, `money_transfer` (MP→MP), otro tipo/medio; `collector_id` distinto de `mp_user_id` descarta, vacío no |
| `TestCandidatas_VentanaYMonto_RN03` | RN-03 | Bordes: exactamente 3 min antes y 5 después entran; 1 s fuera, no; monto distinto en 1 centavo, no; orden desc por hora |
| `TestCandidatas_UsadasExcluidas_CP21` | CP-21, RN-12 | Un pago en el conjunto de usados no se ofrece; el resto sí |
| `TestIDExternoMP_RN12` | RN-12 | `mp:<id>` con int64 grande (> 2^31) |
| `TestFinE2E_UltimosSeis` | ADR 0002 | 6 últimos; más corto que 6, entero; vacío, vacío |
| `TestPagoMP_MontoDecimal_RN` | Dinero | Tabla vía `dinero.ParsearCentavos`: `13000`, `13000.5`, `13000.50`, `0.01`; ilegible → error |

**Tanda 2 — integración/API/adaptadores**
| Prueba | Cubre | Tipo | Archivo |
| :--- | :--- | :--- | :--- |
| `TestBuscarPagos_Parametros_ADR0002` | ADR 0002 | `httptest`: método, `range`, `status`, `sort`, `criteria`, `limit=30`, fechas con `-03:00`; token solo en `Authorization` (no en URL ni log) | `pagos/adaptadores/mercadopago/pagos_test.go` |
| `TestBuscarPagos_Parseo` | ADR 0002 | `UseNumber` con monto decimal, RFC3339→UTC; pago con `id` no entero o monto ilegible se descarta, el resto llega; `payer` nunca expuesto | ídem |
| `TestBuscarPagos_Errores_429_400` | ADR 0031 | 429 → `LimiteMP` con `Retry-After`; 401/403 → `ErrMPTokenRechazado`; 5xx, timeout, JSON inválido, 400 (código 2001) → `ErrMPSinConexion`; log sin cuerpo ni token | ídem |
| `TestFalsoPagos_Prefijos` | ADR 0029 | `TEST-` una a los 10 s del reloj falso; `transf-doble-` dos; `transf-nada-` ninguna; `qr-caido-`, `qr-limite*` | `pagos/adaptadores/falso/pagos_test.go` |
| `TestCobroTransferencia_UnaCoincidencia_CP06` | CP-06, CU-01 B | Una candidata: se publica y **no** se cierra sola; venta sigue `EsperandoPago` | `pos/servicio/cobro_transferencia_test.go` |
| `TestCobroTransferencia_DosIguales_ExigeElegir_CP06` | CP-06 | Dos pagos de $13.000: dos candidatas; sin confirmar el intento sigue esperando; confirmar el elegido cierra solo con ese y el otro queda sin usar | ídem |
| `TestCobroTransferencia_PagoUsado_NoSeOfrece_CP21` | CP-21, RN-12 | Venta 1 confirma con `mp:77`; venta 2 por el mismo monto no lo ofrece | ídem |
| `TestConfirmarTransferencia_CarreraUNIQUE_CP21` | CP-21, RN-12 | Dos confirmaciones del mismo pago: gana una; la otra "ya se usó, elegí otra" y se quita de candidatas; un solo `PAGO` con `id_externo = mp:<id>` | ídem |
| `TestConfirmarTransferencia_UnaTransaccion_Outbox` | CLAUDE.md (idempotencia), RN-12 | Una transacción: venta `Confirmada`, `PAGO` `TRANSFERENCIA` (`aprobado_manual=0`, `intento_cobro_id`), intento `Aprobado`, un `VentaConfirmada` en outbox; falla forzada a mitad deja todo sin cambios; repetir sobre `Aprobado` sin efectos nuevos; no abre cajón | ídem |
| `TestConfirmarTransferencia_Rechazos` | RN-03 | Id fuera de las candidatas, intento `Cancelado` o medio `QR`: error, nada cambia | ídem |
| `TestVentana_Fija_RN03` | RN-03 | Con reloj falso: `desde = created_at−3 min`, `hasta = +5`; `vence_en = hasta`; `transferencia_ventana` configurable (0–60), inválido → 3/5; pago a −3:01 o +5:01 no entra | ídem |
| `TestPoller_PasadaLaVentana_SigueEsperando` | Dueño, ADR 0031 | Pasada la ventana el intento sigue `EsperandoPago` (sin `Vencido`/`Timeout`); hasta `hasta+30 s` busca; después, cero llamadas al adaptador; Revisar ahora repite con la misma ventana y encuentra un pago tardío dentro de ella | `pos/servicio/poller_qr_test.go` |
| `TestPoller_429_400_NoConfirma` | ADR 0031 | 429: espera lo pedido, no consulta antes, nada confirmado; 400/5xx: tras 3 búsquedas `sin_conexion`; ninguna venta ni pago creados; Revisar ahora en espera → "Probá en N s" | ídem |
| `TestCandidatas_Persistidas_Reinicio_RF77` | RF-77, offline | Candidatas en `respuesta_json` (sin `payer`); reabrir servicio/recargar con el adaptador caído: `GET /cobro-qr` las devuelve y Confirmar anda sin red | `pos/servicio/cobro_transferencia_test.go` |
| `TestCobroTransferencia_PasarAManual_Cancela` | RF-77, 7.4 | Cancelar y Pasar a Manual: intento `Cancelado` sin llamar a la API; venta vuelve a `EnCurso`; habilitado siempre | ídem |
| `TestCobroTransferencia_IntentoAbiertoUnico` | 0015 | Repetir el POST con el cobro abierto no crea otro; cuenta con QR abierto: "Hay un cobro sin resolver en esa cuenta" | ídem |
| `TestRutasTransferencia_HTTP` | API | `POST /cobro-transferencia` y `/confirmar`; validaciones (`*_centavos`, solo por el total, cuenta sin token o bandera apagada); `GET/verificar/cancelar/manual` sirven a ambos medios; WS `cobro_qr` con `medio`, `candidatas`, `ventana_hasta` | `pos/adaptadores/http/cobro_transferencia_test.go` |
| `TestIntentoSQLite_MedioTransferencia` | Datos | Guarda y lee `medio` (ya no `'QR'` fijo); sin migración nueva | `pagos/adaptadores/sqlite/intentos_test.go` |
| `TestRegresion_TransferenciaManual_PC1` | HU-16 `@PC-1`, RF-77 | Con bandera apagada o cuenta no `MP`, el cobro `2` Manual no cambia: sin llamadas a MP | `pos/servicio/cobro_test.go` (suite existente se mantiene) |

**Tanda 3 — pantalla**
| Prueba | Cubre | Tipo | Archivo |
| :--- | :--- | :--- | :--- |
| `usaTransferenciaIntegrada`, `botonesDe` por medio, parseo de `candidatas` | RF-08, RF-77 | Vitest | `frontend/src/lib/cobroQR.test.ts` (existente `cobroQR.test.ts`) |
| Tarjeta: monto, hora al segundo (Buenos Aires), 6 del COELSA, n.º de operación; `payer` ausente | ADR 0002, RN-03 | Vitest (componente) | `frontend/src/components/EsperaTransferencia.test.ts` |
| Lector ignorado con sonido de error en la espera (RN-15) | RN-15 | Vitest | ídem |
| e2e `TEST-`: `2` → a los 10 s una tarjeta → Confirmar cierra sin cajón | CP-06, RF-08 | Playwright | `frontend/e2e/transferencia-automatica.spec.ts` |
| e2e `TEST-transf-doble-`: dos tarjetas, no cierra sola, elegir con mouse y con `↑`/`↓`+`Enter` | CP-06 | Playwright | ídem |
| e2e `TEST-transf-nada-`: pasada la ventana sigue abierto con Revisar ahora, Cancelar y Pasar a Manual; Pasar a Manual reabre Transferencia Manual | RN-03, RF-77 | Playwright | ídem |
| e2e recarga (F5) con candidatas: reaparecen y se confirma | RF-77 | Playwright | ídem |
| Regresión HU-16 `@PC-1`: sin bandera, `2` abre el paso Manual y confirma a mano sin cajón | HU-16 `@PC-1` | Playwright (existentes) | `caja-cobro.spec.ts`, `cobro-qr.spec.ts` sin cambios |

Vectores compartidos Go↔frontend: no hace falta (el frontend no calcula montos ni ventanas; solo formatea la hora).

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e` (toca la caja).
- Criterio manual para el Dueño: `make dev` con cuenta falsa `TEST-` → `2` → a los 10 s aparece una tarjeta y se confirma con un toque. `TEST-transf-doble-` → dos tarjetas, no cierra sola.
- [Persona]: ninguna obligatoria. Opcional: 1 transferencia real con el backend sin `POS_MP` (como en T-PC2-02).

## Decisiones
- ADR necesario: **0032** — puerto `PagosMP` y filtros (más `collector_id`), intento `TRANSFERENCIA` sin orden, ventana fija + 30 s + Revisar ahora, candidatas en `respuesta_json`, confirmación con un toque, contrato WS (`medio`, `candidatas`), salida de red (`payments/search` solo con intento abierto), `limit=30` sin paginar, MP→MP fuera (a T-PC2-09), Pasar a Manual = `Cancelado`. Anotar en el encabezado de 0002 que el pendiente MP→MP pasa a T-PC2-09.
- Propuestas al documento maestro: ninguna.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-pagos, revisor-datos, revisor-dinero, revisor-seguridad, revisor-caja.

## Fuera de alcance
- MP→MP (`money_transfer`), cobros sin venta, "A revisar" y aviso de pago tardío → T-PC2-09.
- Aprobar a mano con vínculo posterior de `mp:<id>` y mixtos digitales → T-PC2-07. Point → T-PC2-06. Facturación → PC-3.
- Centavos aleatorios (RN-03 opcional), paginación, nombre del pagador, editar `transferencia_ventana` desde Configuración.

## Riesgos
- `payments/search` es legacy: si cambia, se apaga `mp_integracion_enabled` (vuelve a Manual).
- Formato del id: QR guarda `mp:PAY…` y transferencia `mp:<int>`. T-PC2-07/09 tienen que compatibilizarlos.
- Un pago cobrado a mano (sin id externo) se puede ofrecer en otra venta del mismo monto dentro de su ventana; lo cierra el vínculo de T-PC2-07.
- Un QR en `Timeout` bloquea la transferencia integrada en la misma cuenta (índice de 0015). El mensaje pasa a "Hay un cobro sin resolver en esa cuenta" y queda la salida Manual.
- Reloj de la PC desfasado mueve la ventana (NTP, T-PC1-26).
- I2 (ADR 0031): una búsqueda lenta frena la vuelta de otras cuentas (≤ 5 s).
- Tamaño: cabe justo en una sesión. Si no, se parte en 05a (backend + API) y 05b (frontend + e2e).
- Descartado: GET `/v1/payments/{id}` al confirmar (necesita red y no agrega campos, ADR 0002); confirmar sola con 1 coincidencia (decidido por el Dueño); ventana deslizante (contradice RN-03).
