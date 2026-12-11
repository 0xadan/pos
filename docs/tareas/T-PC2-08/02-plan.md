# Plan — T-PC2-08 Medición y criterio de PC-2

Estado: **borrador** (condiciones del Dueño delegado y objeciones del abogado del diablo incorporadas)

Riesgo: **alto** (toca cobros/pagos e intentos; solo pruebas, sin código de producto).

## Resumen (lo que ve el Dueño)
No cambia nada en la caja. Se agrega una prueba automática que hace 50 cobros QR seguidos sin tocar nada
(Mercado Pago falso y reloj simulado), pruebas que **fallan si se quitan las defensas** contra "un pago en dos
ventas", casos de vencimiento/429/reinicio/concurrencia y una prueba corta de pantalla con 5 cobros. Las
mediciones quedan en `05-verificacion.md` con las 3 condiciones de PC-2. La corrida con 50 cobros reales es
[Persona] opcional y queda "sin verificar": tarea **cerrada salvo [Persona]**; PC-2 no se marca sin el Dueño.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/pos/servicio/serie_qr_test.go` | nuevo | Serie base de 50, variante vence/429/reinicio, casos RN-03 y concurrencia; reusa `nuevoEntornoQR` |
| `backend/internal/pos/servicio/serie_qr_dobles_test.go` | nuevo | Decorador de prueba sobre el puerto de órdenes (envuelve `OrdenesMP`): fija `PagoID` repetido, hace fallar `CancelarOrden`, registra el orden de llamadas y el monto enviado. Aditivo: no cambia el fake |
| `backend/internal/pagos/adaptadores/sqlite/pago_unico_test.go` | nuevo | Inserción directa de 2 `pago` con el mismo `id_externo` y mismo `intento_cobro_id` → error de `UNIQUE` |
| `backend/internal/pagos/adaptadores/sqlite/medicion_indices_test.go` | nuevo | EXPLAIN + tiempos de ADR 0035 con 50 y 10.000 filas; `t.Skip` salvo `POS_MEDIR=1` |
| `backend/internal/pagos/adaptadores/falso/ordenes.go` | modif. | **Solo** marca de tiempo (reloj) por consulta por token, para medir el intervalo; nada de comportamiento |
| `frontend/e2e/cobro-qr-serie.spec.ts` | nuevo | 5 cobros QR seguidos por UI con `POS_MP=falso` |
| `docs/tareas/T-PC2-08/05-verificacion.md` | nuevo | Evidencia: 3 condiciones, consultas por cuenta, `SQLITE_BUSY`, EXPLAIN/tiempos, decisión de índices |
| `docs/tareas/T-PC2-08/persona.md` | nuevo | Guía opcional de 50 cobros reales + SQL de verificación |
| `CHANGELOG.md` | modif. | Línea de medición de PC-2 (y de la migración si la hubiera) |
| `docs/PLAN_IMPLEMENTACION.md` | modif. | Checkbox de T-PC2-08 al cerrar (el maestro no se toca) |

## Diseño
- Módulos: `pos` (cobro QR, poller, seguidor) y `pagos` (repositorio, fake). Sin código de producción nuevo.
- Puertos: `OrdenesMP` falso + decorador de prueba (implementa el mismo puerto) + reloj falso. Nada real.
- **Sin umbrales de tiempo real en `make test`:** solo conteos y aserciones con reloj falso (`Avanzar`, sin `time.Sleep`).

**Serie base (sin intervención, 1 cuenta `TEST-`, 50 ventas de montos distintos en centavos):** abrir cobro QR →
`Avanzar(2 s)` hasta `processed` → venta `Confirmada`, sin cancelar ni confirmar a mano. Aserciones (SQL):
- 50 ventas `Confirmada`, 50 intentos `Aprobado`; por venta (`GROUP BY venta_id`) exactamente 1 `pago` y 1 evento de outbox de confirmación.
- Monto: el `total_amount` enviado al fake (capturado por el decorador) = `pago.monto` = total de la venta, uno por uno, y la suma de los 50 coincide en los tres (obj. 7).
- `external_reference` = `venta-{id}-{n}` exacto (regex + id real), claves UUID únicas 50/50 (obj. 8).
- 0 `id_externo` con más de una venta (CP-21); cuenta libre y poller detenido al final.
- Consultas al fake: ninguna a menos de 2 s de reloj de la anterior en la misma cuenta (ADR 0031), conteo por cobro registrado.
- La serie sola es tautológica (el fake deriva el pago de la clave, obj. 1): por eso los casos siguientes.

**Defensas que tienen que fallar si se quitan (obj. 1–3):**
- *Repositorio, sin servicio:* insertar directo un 2.º `pago` con un `id_externo` ya usado (otra venta) → falla `pago_id_externo`; y otro con el mismo `intento_cobro_id` → falla `pago_intento_cobro`. Si se borra el índice, la prueba falla.
- *Servicio:* el decorador hace que la orden de la venta B devuelva `processed` con el **mismo `PagoID`** que ya cerró la venta A. Resultado: `PagoExternoUsado` lo frena antes de insertar; la venta B queda sin confirmar, sin `pago` y sin evento de outbox; la A sigue intacta. Se verifica que el rechazo viene del chequeo (sin error de `UNIQUE` en el camino) y, con el chequeo anulado por el decorador del repo (si es inyectable), que igual frena el índice.

**RN-03 / CP-36 (obj. 4–5, 8):**
- Al vencer: el decorador registra que se llamó `CancelarOrden` y luego `ConsultarOrden` **antes** de cerrar el intento 1 como vencido.
- Carrera: la orden 1 paga justo al vencer, `CancelarOrden` falla, la consulta da `processed` → la venta se confirma con el intento 1 y **no** se crea el intento 2.
- Vencido normal (`TEST-qr-vence-`) → intento 2 con `venta-{id}-2` y clave distinta de la del 1, que cobra.

**Variante y reinicio (obj. 6):** tramo `TEST-qr-limite5-` (429: no consulta antes de lo pedido); reinicio del servicio
con una orden ya `processed` y la venta sin confirmar → al retomar, exactamente 1 `pago` y 1 evento de outbox por venta (`GROUP BY venta_id`). Mismas aserciones de unicidad al final.

**`SQLITE_BUSY` medido de verdad (obj. 9):** la base usa `busy_timeout(5000)`, así que un BUSY solo aparece como error.
Las pruebas llaman a las funciones del servicio y del poller de forma directa (no por el bucle que loguea) y revisan cada
error con `errors.As` a `*sqlite.Error` código 5/6; además, un `slog.Handler` de captura cuenta cualquier error del poller.
Prueba concurrente: 3 cuentas, goroutines que abren cobros y corren vueltas del poller en paralelo (con `-race`) → 0 BUSY/LOCKED, una venta por pago. El número se registra en `05-verificacion.md`.

**Índices (ADR 0035):** `TestMedicionIndices_ADR0035` solo con `POS_MEDIR=1`: 10.000 `intento_cobro` y `cobro_recibido`,
mediana de 20 corridas de `cobrosSinVinculo`, `pagosPendientes` y `PagoExternoUsado`, con EXPLAIN. Si todas < 50 ms →
**no hay migración** (se dice explícito y se cierra la deuda de ADR 0035). Si alguna ≥ 50 ms → migración nueva
`0017_indices_intento_cobro.sql` (índice de expresión sobre `json_extract(respuesta_json,'$.id_externo')`), ADR,
`revisor-datos` y CHANGELOG; se anota que los 50 ms se midieron en la PC de desarrollo, no en el HDD del local. Nunca editar `0015`/`0016`.

- Estados (7.4): ejercita intento `EsperandoPago→Aprobado/Vencido` y venta hasta `Confirmada`. No agrega estados.
- Outbox: solo se verifica 1 evento por venta. API y frontend: sin cambios (solo el e2e).
- e2e: serial, 5 cobros por UI (~10 s reales c/u); al final, por API, 5 ventas con 1 pago y ids distintos.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestSerieQR_50SinIntervencion_PC2` | integración (SQLite temporal, reloj y MP falsos) | RF-08, CP-05 x50, CP-21, RN-03, sección 9 PC-2 | `serie_qr_test.go` |
| `TestSerieQR_MontosYReferencias_RF08` | integración | RF-08, RN-03 (formato, monto, suma) | `serie_qr_test.go` |
| `TestPagoUnico_IndicesUNIQUE_RN12` | integración repo | RN-12, CP-21 | `pago_unico_test.go` |
| `TestSerieQR_MismoPagoDosVentas_CP21` | integración servicio | CP-21, RN-12 | `serie_qr_test.go` |
| `TestSerieQR_VenceCancelaYConsulta_RN03` | integración | RN-03, CP-36 | `serie_qr_test.go` |
| `TestSerieQR_PagaAlVencer_CancelFalla_RN03` | integración | RN-03, CP-36 | `serie_qr_test.go` |
| `TestSerieQR_Intento2RefYClaveNuevas_CP36` | integración | CP-36 | `serie_qr_test.go` |
| `TestSerieQR_429YReinicioProcessed_RNF08` | integración | ADR 0031, RNF-08, CP-21 | `serie_qr_test.go` |
| `TestSerieQR_ConcurrenteSinBusy` | integración, `-race` | RF-08, ADR 0031, CP-21 | `serie_qr_test.go` |
| `TestMedicionIndices_ADR0035` | medición (`POS_MEDIR=1`) | deuda ADR 0035 | `medicion_indices_test.go` |
| `cobro QR: 5 cobros seguidos` | Playwright | CP-05, CP-21 @PC-2 | `cobro-qr-serie.spec.ts` |

Cada prueba cita sus IDs en comentario (`// RF-08`, `// CP-05`, `// CP-21`, `// CP-36`).

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`; `POS_MEDIR=1 go test -run TestMedicionIndices ./backend/internal/pagos/...`.
- Prueba de las defensas: quitar temporalmente el chequeo/índice en una copia local y ver la prueba en rojo (se anota en 05, no se commitea).
- `05-verificacion.md`: 3 condiciones de PC-2 (1: ADR 0002/T-PC2-01; 2: serie base; 3: consulta SQL), consultas por cuenta, `SQLITE_BUSY`, EXPLAIN/tiempos, decisión de índices; corrida real: **sin verificar**; PC-2 no se marca sin el Dueño.
- Criterio manual para el Dueño: ninguno.
- [Persona] opcional: 50 cobros reales ($1–$5, centavo distintivo), QR impreso y token real, `make dev` sin `POS_MP`, según `persona.md`; requiere sucursal/caja v2 de T-PC2-01.

## Decisiones
- ADR: ninguno si no hay migración; si la hay, ADR de índices + `0017`.
- Propuestas al documento maestro: ninguna. Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-pagos, revisor-pruebas (riesgo alto), revisor-datos (SQL de verificación,
índices UNIQUE y la migración si aparece), revisor-caja (solo el e2e). `revisor-rendimiento` en el cierre de etapa PC-2.

## Fuera de alcance
- Funciones nuevas de caja; Point en serie (T-PC2-06); facturación de esos cobros (PC-3); medición en el HDD del local.
- Mejoras que surjan → `docs/ideas.md`.

## Riesgos
- Reloj falso no mide tiempos reales del HDD: limitación registrada.
- Si `PagoExternoUsado` no es inyectable, el caso "chequeo anulado" se cubre solo con la inserción directa al repo.
- Si la carrera "paga al vencer" revela un bug real, se corrige en esta tarea (mínimo) con prueba; si excede, se para y se pregunta.
- Flakiness del e2e (10 s reales x5): serial y timeouts holgados; descartado meter los 50 por UI (~8 min).
- Fake de un comportamiento por token: la variante usa varias cuentas (descartado cambiar el fake).
