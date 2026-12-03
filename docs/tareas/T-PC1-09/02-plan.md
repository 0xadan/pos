# Plan — T-PC1-09 Turno de caja: apertura

Estado: **aprobado** por el Dueño el 2026-12-02 (confirmaciones 3 a 6 según la recomendación).

## Resumen (lo que ve el Dueño)
Sin turno, la caja dice «Sin turno abierto» y ofrece **F** (tecla o botón «Abrir turno (F)»). F abre un recuadro para el fondo fijo con vista previa del importe; `Enter` confirma, `Esc` cancela. Con turno abierto muestra fondo, hora de apertura y quién abrió. La apertura queda auditada y en el mismo momento se calcula **Más usados**, fijo hasta la próxima apertura. La venta llega en T-PC1-10 y el panel visual en T-PC1-12; hasta entonces la lista sale con genéricos 01–06 y pesables por PLU.

## Confirmaciones para el Dueño (Parada 1)
| # | Tema | Recomendación (base del plan) | Alternativa y qué cambia |
| :--- | :--- | :--- | :--- |
| 3 | PIN en la apertura (RN-21 no la lista) | Sin PIN y auditada | Con PIN: el `POST` suma `pin`, `usuarios.RequierePIN`, campo PIN en el modal, errores `pin_incorrecto`/`pin_bloqueado` y sus pruebas |
| 4 | Fondo fijo | `$0` a `$100.000.000`, campo vacío al abrir, `,` o `.` decimal | Exigir `> $0` (CHECK y dominio) o precargar `0` |
| 5 | Pantalla sin turno | Aviso + botón/atajo F; el modal no se abre solo | Modal al cargar: cambia `CajaPC.svelte` y `abrirEmparejada` |
| 6 | Ventana de Más usados | Móvil `[apertura − dias×24 h, apertura)`; ventas `Confirmada`/`DevueltaParcial`, ítems `PRODUCTO`/`GENERICO`/`PESABLE` no devueltos por completo; desempate venta más reciente, luego `producto_id`; relleno por `codigo_generico`, luego `plu` | Días calendario desde 00:00 Buenos Aires (`time/tzdata`) |

También requieren OK: la propuesta 0003 y dos notas en la entrada de T-PC1-10 del plan.

## Decisiones técnicas (temas 7 a 12 del análisis)
- **7.** `venta`/`item_venta` **no** se crean acá (son de T-PC1-10; con FKs no se corrigen después, ADR 0005). `contabilidad` define el puerto `VentasRecientes`; adaptador SQLite `SinVentas{}` hasta T-PC1-10. Control `TestVentasRecientes_PendienteT_PC1_10`: falla si existe `item_venta` y sigue cableado `SinVentas`. Elegibles (opción C) y relleno sí se calculan contra `producto` y `codigo_barra`.
- **8.** Snapshot en tabla `caja_turno_mas_usado` (solo agregado, escrita en la transacción de apertura). Guarda solo el producto. No está en 7.2 → ADR 0011.
- **9.** Un solo turno abierto: índice único parcial + transacción `IMMEDIATE`. `esperado_efectivo_centavos`, `contado_…`, `diferencia_…` y `cierre` quedan `NULL` con turno `ABIERTO` (desvío del análisis: RN-22 lo calcula T-PC1-18 al cerrar).
- **10.** Actor: dispositivo de `sesion.DispositivoDe(ctx)` (si falta, 500); usuario = Dueño activo con PIN (si no, 409 `falta_dueno`).
- **11.** `Inicio.svelte` → `views/CajaPC.svelte` (`git mv`). `abrirEmparejada` espera el `heading "Caja"`. Solo `caja-apertura.spec.ts` abre turno, en modo serial.
- **12.** `TestContabilidad_DominioSinInfraestructura` y `contabilidad.Acciones()` en `cmd/server/inicio.go`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0005_caja_turno.sql` | nuevo | `caja_turno`, `caja_turno_mas_usado`, índice y triggers |
| `backend/migrations/caja_test.go` | nuevo | Pruebas de esquema |
| `backend/migrations/esquema_test.go` | modif. | Tablas nuevas (STRICT, columnas) |
| `backend/internal/contabilidad/dominio/{turno,mas_usados,errores}.go` (+ tests) | nuevo | Entidad, validación de fondo, cálculo puro, errores |
| `backend/internal/contabilidad/servicio/{servicio,turno}.go` (+ tests) | nuevo | Puertos, `AbrirTurno`, `TurnoAbierto`, `MasUsados`, `ExigirTurnoAbierto` |
| `backend/internal/contabilidad/adaptadores/sqlite/{repositorio,ventas}.go` | nuevo | Turno, snapshot, candidatos, Dueño; `SinVentas` |
| `backend/internal/contabilidad/adaptadores/falso/ventas.go` | nuevo | `VentasRecientes` falso programable |
| `backend/internal/contabilidad/adaptadores/http/{rutas,turno}.go` (+ test) | nuevo | `/api/caja/turno*` |
| `backend/internal/modulos_test.go` | modif. | Contrato hexagonal |
| `backend/cmd/server/{inicio,main}.go` | modif. | Auditoría, armado, rutas |
| `backend/cmd/server/caja_test.go` | nuevo | Rutas montadas, sesión, config `mas_usados` inválida |
| `testdata/dinero/parseo.json` | nuevo | Vectores texto → centavos compartidos Go/TS |
| `backend/internal/shared/dinero/parseo_test.go` | modif. | Lee los vectores |
| `frontend/src/lib/dinero.ts` (+ test) | nuevo | `formatearPantalla`, `parsearCentavos` con enteros |
| `frontend/src/lib/turno.ts` (+ test) | nuevo | Cliente de la API |
| `frontend/src/stores/turno.svelte.ts` | nuevo | Estado del turno; recarga al reconectar |
| `frontend/src/teclado/caja.ts` (+ test) | nuevo | `accionCaja`: F sin Ctrl/Alt/Meta ni repeat; Enter, Esc y Alt+V en modal |
| `frontend/src/views/CajaPC.svelte` | `git mv` de `Inicio.svelte` | Vista de caja |
| `frontend/src/components/ModalFondoFijo.svelte` | nuevo | Modal de fondo fijo |
| `frontend/src/App.svelte`, `frontend/e2e/ayudas.ts` | modif. | Usar `CajaPC`; nuevo punto de referencia |
| `frontend/e2e/caja-apertura.spec.ts` | nuevo | Flujo de apertura |
| `docs/decisiones/0011-turno-caja-mas-usados.md` + README | nuevo/modif. | ADR |
| `docs/propuestas/0003-apertura-y-mas-usados.md` + README | nuevo/modif. | Propuesta |
| `CHANGELOG.md` | modif. | Entrada |

## Diseño
- **Módulos:** `contabilidad` (hexagonal). No importa `catalogo`: lee `producto` y `codigo_barra` con su adaptador, solo lectura.
- **Puertos** (en `servicio`, reciben `db.Ejecutor`, ADR 0007): `Repositorio` (real SQLite); `VentasRecientes.Listar(ctx, q, desde, hasta) ([]dominio.VentaProducto, error)`, que devuelve filas `{VentaID, ProductoID, Fecha}` sin agrupar (el conteo de tickets distintos y el desempate son del dominio) (`SinVentas` / falso). Sin sistemas externos.
- **Migración `0005`** (STRICT, fechas con `CHECK GLOB`):
  - `caja_turno`: `id`, `usuario_id`, `dispositivo_id` (FKs), `estado` (`ABIERTO`/`CERRADO`), `fondo_fijo_centavos` (0 a 10000000000), `esperado_efectivo_centavos`, `contado_efectivo_centavos`, `diferencia_centavos`, `apertura`, `cierre`, `created_at` (extra, igual a `apertura`). `ABIERTO` ⇒ las cuatro de cierre nulas; `CERRADO` ⇒ `cierre` no nulo; `contado` y `diferencia` nulas o no nulas juntas. Índice `caja_turno_un_abierto (estado) WHERE estado='ABIERTO'`. Triggers: sin delete, sin reemplazo, columnas de apertura inmutables, `CERRADO` final.
  - `caja_turno_mas_usado`: `turno_id`, `posicion >= 1`, `producto_id`, `created_at`; PK `(turno_id, posicion)`, `UNIQUE (turno_id, producto_id)`; sin delete/update/reemplazo.
- **Cálculo (puro):** candidatos = activos `PRECIO_LIBRE`, `PESABLE` y `NORMAL` sin filas en `codigo_barra`. Orden: tickets distintos desc, última venta desc, `producto_id` asc. Hasta `cantidad`; completa genéricos por `codigo_generico` y pesables por `plu`, sin repetir. `cantidad` y `dias` de `features.MasUsados`, validados `> 0` al armar el servicio.
- **Apertura (una transacción `IMMEDIATE`):** actor → validar fondo → sin turno abierto → insertar turno → candidatos y ventas → snapshot → `LOG_AUDITORIA` `TURNO_ABIERTO` (`{"fondo_fijo_centavos": n, "mas_usados": k}`).
- **Estados 7.4 / outbox:** sin cambios. La apertura no imprime (11.1).
- **API** (`ProtegerOrigen` + `sesion.Exigir`; fechas UTC `2006-01-02T15:04:05.000Z`):
  - `GET /api/caja/turno` → `{"turno": null}` o `{"turno": {"id":1,"estado":"ABIERTO","fondo_fijo_centavos":2000000,"apertura":"…","usuario":{"id":1,"nombre":"Dueño"},"dispositivo":{"id":1,"nombre":"Caja PC"}}}`
  - `POST /api/caja/turno/apertura` `{"fondo_fijo_centavos":2000000}` (`servidor.LeerJSON`; el campo es obligatorio: `{}` o `null` dan 400, nunca abre con $0) → `201 {"turno":…}`; `400 datos_invalidos` «El fondo fijo tiene que ser un importe entre $0 y $100.000.000.»; `409 turno_abierto` «La caja ya está abierta.»; `409 falta_dueno` «Primero configurá el PIN del Dueño.»; `401 sin_sesion`.
  - `GET /api/caja/turno/mas-usados` → `{"turno_id":1,"productos":[{"posicion":1,"producto_id":7,"nombre":"Fiambres","tipo":"PRECIO_LIBRE","codigo_generico":"01","plu":null,"activo":true}]}`; `409 sin_turno` «Abrí la caja con F antes de vender.»
  - Para T-PC1-10: `ExigirTurnoAbierto(ctx, q) (int64, error)` con `ErrSinTurno`.
- **Frontend:** modal con campo vacío y vista previa; `F` abre (también con Shift o CapsLock; con Ctrl/Alt/Meta no); `Esc` o `Alt+V` cancelan (sección 5); texto ilegible → «Ingresá un importe válido»; confirmación deshabilitada mientras espera; ante `409 turno_abierto` recarga el turno. `parsearCentavos` rechaza signos, separadores de miles y más de 2 decimales (más estricto que Go, que redondea): así «20.000» se rechaza en vez de abrir con $20. Los vectores compartidos cubren lo común; los rechazos extra se prueban solo en Vitest.

## Plan de pruebas
No hay `CP-XX` ni escenarios `@PC-1` propios de la apertura (análisis): las pruebas citan `RF-20`, `RF-63`, `RN-21`, el criterio *Acepta* (`A1` sin turno ofrece F y no se vende; `A2` apertura auditada; `A3` Más usados solo al abrir) y la confirmación del Dueño que aplican (`C3`–`C6`, opción C de elegibles, ranking por tickets distintos). Reloj siempre `reloj.Falso` (apertura de referencia `2026-12-01 21:30` Buenos Aires = `2026-12-02T00:30:00.000Z`, cruza el día en UTC); bases en `t.TempDir()`; sin `time.Sleep`. Montos del documento: fondo `$20.000` = `2000000`.

### Esquema — `backend/migrations/caja_test.go` (integración SQLite) y `esquema_test.go`
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestEsquema_TablasStrict` / `TestEsquema_Columnas` (sumar `caja_turno`, `caja_turno_mas_usado`) | integración | 7.2 `CAJA_TURNO`, RNF-12, ADR 0011 | `backend/migrations/esquema_test.go` |
| `TestEmbebidas_Integridad` (sin cambios: 0001–0004 intactas) | integración | CLAUDE.md migraciones | `backend/migrations/esquema_test.go` |
| `TestCaja0005_FondoFijoLimites`: 0 y 10000000000 entran; −1 y 10000000001 fallan por CHECK | tabla | RF-20, C4, RNF-12 | `backend/migrations/caja_test.go` |
| `TestCaja0005_EstadoYColumnasDeCierre`: `ABIERTO` con alguna de las 4 de cierre no nula falla; `CERRADO` sin `cierre` falla; `contado` sin `diferencia` (y al revés) falla; estado fuera de `ABIERTO`/`CERRADO` falla | tabla | RF-20, decisión 9 | `backend/migrations/caja_test.go` |
| `TestCaja0005_UnSoloTurnoAbierto`: segundo `INSERT` `ABIERTO` falla por `caja_turno_un_abierto`; con el primero `CERRADO` sí entra | integración | RF-20, decisión 9 | `backend/migrations/caja_test.go` |
| `TestCaja0005_SoloAgregado`: `DELETE`, `INSERT OR REPLACE`, `REPLACE` y `UPSERT` sobre `caja_turno` fallan; `UPDATE` de `usuario_id`, `dispositivo_id`, `fondo_fijo_centavos`, `apertura`, `created_at` falla; `CERRADO → ABIERTO` falla; `ABIERTO → CERRADO` con `cierre` pasa | tabla | CLAUDE.md solo agregado, RN-21 | `backend/migrations/caja_test.go` |
| `TestCaja0005_MasUsadoSoloAgregado`: `DELETE`/`UPDATE`/`REPLACE` fallan; `posicion` 0 falla; PK `(turno_id, posicion)` y `UNIQUE (turno_id, producto_id)` repetidos fallan; FK a turno y producto inexistentes fallan | tabla | RF-63, ADR 0011 | `backend/migrations/caja_test.go` |
| `TestCaja0005_FKUsuarioYDispositivo` | integración | 7.2 | `backend/migrations/caja_test.go` |
| `TestCaja0005_FormatoDeFecha`: `apertura`, `cierre`, `created_at` fuera de `2006-01-02T15:04:05.000Z` fallan (`+00:00`, sin ms, con `T` local) | tabla | RNF-15 | `backend/migrations/caja_test.go` |
| `TestEsquema_ReemplazoBloqueadoSinRecursiveTriggers` (sumar las dos tablas nuevas) | integración | solo agregado | `backend/migrations/reemplazo_test.go` |

### Dominio — `backend/internal/contabilidad/dominio` (tabla, puras)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestValidarFondoFijo_RF20`: 0, 1, 2000000, 10000000000 ok; −1, 10000000001, `math.MinInt64`, `math.MaxInt64` → `ErrFondoInvalido` | tabla | RF-20, C4, RNF-12 | `.../dominio/turno_test.go` |
| `TestMasUsados_RankingPorTicketsDistintos_RF63`: producto con 3 líneas en 1 venta queda debajo de uno con 2 ventas (`COUNT(DISTINCT venta_id)`, no líneas ni gramos) | tabla | RF-63, decisión ranking | `.../dominio/mas_usados_test.go` |
| `TestMasUsados_Desempate_RF63`: mismos tickets → venta más reciente primero; misma fecha → `producto_id` asc; orden estable con la entrada barajada | tabla | RF-63, C6 | `.../dominio/mas_usados_test.go` |
| `TestMasUsados_Elegibles_OpcionC`: entran con ventas `PRECIO_LIBRE`, `PESABLE` y `NORMAL` sin `codigo_barra`; no entran `NORMAL` con código, inactivos, ni ids que no están en candidatos; los no elegibles no ocupan lugar | tabla | RF-63, decisión opción C | `.../dominio/mas_usados_test.go` |
| `TestMasUsados_Cortes_RF63`: 0 vendidos → genéricos 01–06 + pesables por PLU; 15 vendidos + 1 relleno; 16 exactos sin relleno; 17 → corta en 16; `cantidad` 3 corta el relleno a 3; candidatos < cantidad → devuelve los que hay (p. ej. 9) | tabla | RF-63, 10.5 `mas_usados` | `.../dominio/mas_usados_test.go` |
| `TestMasUsados_Relleno_RF28_RF59`: genéricos por `codigo_generico` (01 < 02 < 07) antes que pesables; pesables por `plu` numérico (100 < 250 < 399) con ids cargados al revés; sin repetir un genérico/pesable ya rankeado; `NORMAL` sin código sin ventas no rellena; inactivos no rellenan | tabla | RF-63, RF-28, RF-59 | `.../dominio/mas_usados_test.go` |
| `TestMasUsados_PosicionesConsecutivas`: posiciones 1..n sin huecos | tabla | RF-63, ADR 0011 | `.../dominio/mas_usados_test.go` |
| `TestErrores_Mensajes`: textos exactos de `ErrFondoInvalido`, `ErrTurnoAbierto`, `ErrSinTurno`, `ErrFaltaDueno` | tabla | sección 11, CLAUDE.md mensajes | `.../dominio/errores_test.go` |

### Servicio — `backend/internal/contabilidad/servicio` (integración: SQLite temporal + `VentasRecientes` falso + `reloj.Falso`)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestAbrirTurno_CreaAbiertoYAudita_A2`: turno `ABIERTO`, fondo 2000000, `apertura` = `created_at` = reloj en UTC, columnas de cierre `NULL`; una fila `LOG_AUDITORIA` `TURNO_ABIERTO` con usuario Dueño, dispositivo, sin autorizante y detalle exacto `{"fondo_fijo_centavos":2000000,"mas_usados":6}`, misma fecha | integración | RF-20, RN-21, RF-46, A2, C3, decisión 9 | `.../servicio/turno_test.go` |
| `TestAbrirTurno_FondoCero_C4` y `..._FondoTope` (10000000000) | integración | RF-20, C4 | `.../servicio/turno_test.go` |
| `TestAbrirTurno_FondoInvalidoNoEscribe`: −1 y 10000000001 → `ErrFondoInvalido`; 0 filas en turno, snapshot y auditoría; `VentasRecientes` no se llamó | tabla | RF-20, RNF-12 | `.../servicio/turno_test.go` |
| `TestAbrirTurno_YaAbierto`: segundo intento → `ErrTurnoAbierto`; sigue 1 turno, 1 auditoría, snapshot sin cambios | integración | RF-20, decisión 9 | `.../servicio/turno_test.go` |
| `TestAbrirTurno_Concurrente`: 8 goroutines sobre la misma base (escritura + pool de lectura) → exactamente 1 ok y 7 `ErrTurnoAbierto` (ninguna `SQLITE_BUSY`/error genérico); 1 turno, 1 auditoría, snapshot de ese turno; corre con `-race` | integración | RF-20, decisión 9, riesgo concurrencia | `.../servicio/turno_test.go` |
| `TestAbrirTurno_RollbackSiFallanVentas`: el falso devuelve error → sin turno, sin snapshot, sin auditoría | integración | A2 (misma transacción), ADR 0005 | `.../servicio/turno_test.go` |
| `TestAbrirTurno_RollbackSiFallaAuditoria`: auditoría armada sin `TURNO_ABIERTO` en el catálogo → error y sin turno ni snapshot | integración | A2, RN-21 | `.../servicio/turno_test.go` |
| `TestAbrirTurno_SinDuenoConPIN`: Dueño sin `pin_hash` o inactivo → `ErrFaltaDueno`, nada escrito | tabla | decisión 10 | `.../servicio/turno_test.go` |
| `TestAbrirTurno_SinDispositivoEnContexto` → error interno, nada escrito | integración | decisión 10, RNF-04 | `.../servicio/turno_test.go` |
| `TestAbrirTurno_VentanaMovil_C6`: el falso recibe `desde = apertura − 7×24 h` y `hasta = apertura` exactos (UTC), y con `dias` 3 recibe `−72 h`; con el falso filtrando por `[desde, hasta)`: venta en `desde` entra, en `desde − 1 ms` no, en `hasta` no | tabla | RF-63, C6, 10.5 | `.../servicio/turno_test.go` |
| `TestMasUsados_SoloAlAbrir_A3`: después de abrir, el falso cambia sus ventas y un producto se desactiva → `MasUsados` devuelve la misma lista (con `activo:false`); el falso se llamó 1 vez aunque se consulte 3 veces | integración | RF-63, A3 | `.../servicio/turno_test.go` |
| `TestMasUsados_RecalculaEnLaSiguienteApertura_A3`: turno 1 → `CERRADO` por SQL, nuevas ventas en el falso, turno 2 con lista distinta; la del turno 1 queda intacta en la tabla | integración | RF-63, A3, solo agregado | `.../servicio/turno_test.go` |
| `TestMasUsados_ElegiblesDesdeLaBase_OpcionC`: catálogo real (`0002` + `NORMAL` con y sin `codigo_barra`, pesables PLU 300/120, genérico 07 activo y 03 inactivo) → candidatos y relleno correctos | integración | RF-63, RF-59, opción C | `.../servicio/turno_test.go` |
| `TestMasUsados_SinTurno` → `ErrSinTurno` | integración | RF-63, A1 | `.../servicio/turno_test.go` |
| `TestTurnoAbierto_SinTurnoYConTurno`: `nil` sin turno; datos con usuario y dispositivo; `nil` tras pasar a `CERRADO` | integración | RF-20 | `.../servicio/turno_test.go` |
| `TestExigirTurnoAbierto_A1`: sin turno → `ErrSinTurno`; abierto → su id; `CERRADO` → `ErrSinTurno` (contrato para T-PC1-10) | tabla | RF-20, A1 | `.../servicio/turno_test.go` |
| `TestNuevo_MasUsadosInvalido`: `cantidad` o `dias` ≤ 0 → error al armar | tabla | 10.5, RNF-10 | `.../servicio/servicio_test.go` |
| `TestAcciones_IncluyeTurnoAbierto` | tabla | RN-21 | `.../servicio/servicio_test.go` |

### HTTP — `backend/internal/contabilidad/adaptadores/http` (integración, `httptest`)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestGetTurno_Nulo` → `200 {"turno":null}` | integración | RF-20, A1 | `.../http/turno_test.go` |
| `TestPostApertura_201`: cuerpo exacto (`id`, `estado`, `fondo_fijo_centavos`, `apertura` `…000Z`, `usuario`, `dispositivo` “Caja PC”); `GET` posterior devuelve lo mismo | integración | RF-20, A2, RNF-15 | `.../http/turno_test.go` |
| `TestPostApertura_DatosInvalidos`: −1, 10000000001, `2000000.5`, `"2000000"`, `null`, `{}` (sin campo), campo desconocido, cuerpo vacío, JSON roto, cuerpo sobre el límite → `400 datos_invalidos` con el mensaje exacto y sin turno creado | tabla | RF-20, C4, RNF-12 | `.../http/turno_test.go` |
| `TestPostApertura_YaAbierta` → `409 turno_abierto` «La caja ya está abierta.» | integración | RF-20 | `.../http/turno_test.go` |
| `TestPostApertura_FaltaDueno` → `409 falta_dueno` | integración | decisión 10 | `.../http/turno_test.go` |
| `TestGetMasUsados_SinTurno` → `409 sin_turno` «Abrí la caja con F antes de vender.» | integración | RF-63, A1 | `.../http/turno_test.go` |
| `TestGetMasUsados_Forma`: `turno_id`, posiciones 1..n en orden, `tipo`, `codigo_generico`/`plu` con `null` donde corresponde, `activo` | integración | RF-63, T-PC1-12 contrato | `.../http/turno_test.go` |
| `TestRutasCaja_SinSesion` (las 3 → 401 `sin_sesion`) y `TestRutasCaja_OrigenAjeno` (403) | tabla | RNF-04, ADR 0010 | `.../http/turno_test.go` |
| `TestRutasCaja_MetodoIncorrecto` (`GET /apertura`, `POST /turno`) → 405 | tabla | API | `.../http/turno_test.go` |

### Armado y proceso — `backend/cmd/server` y contrato hexagonal
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestRun_RutasCajaMontadas`: binario armado, emparejar, `POST` apertura 201 y auditoría aceptada (acción registrada en `inicio.go`) | integración | RF-20, RN-21 | `backend/cmd/server/caja_test.go` |
| `TestRun_MasUsadosConfigInvalida`: `features.json` con `cantidad` 0 o `dias` −1 → `Run` no arranca con mensaje claro | tabla | 10.5, RNF-10 | `backend/cmd/server/caja_test.go` |
| `TestRun_TurnoSobreviveReinicio`: abrir, apagar, volver a arrancar con la misma carpeta → `GET` turno igual y Más usados idéntico, sin nueva auditoría ni recálculo | proceso | RF-20, A3, RNF-03 | `backend/cmd/server/caja_test.go` |
| `TestVentasRecientes_PendienteT_PC1_10`: falla si existe la tabla `item_venta` y sigue cableado `SinVentas` | integración (control) | RF-63, decisión 7 | `backend/cmd/server/caja_test.go` |
| `TestContabilidad_DominioSinInfraestructura` y `TestContabilidad_NoImportaCatalogo` | contrato | RNF-07, RNF-08, decisión 12 | `backend/internal/modulos_test.go` |

### Dinero compartido Go ↔ frontend
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `testdata/dinero/parseo.json`: solo casos donde Go y TS coinciden y ≤ 2 decimales: `"0"`→0, `"20000"`→2000000, `"1500,50"`→150050, `"1500.5"`→150050, `"0,5"`→50, `"1,10"`→110, `"1,15"`→115, `"4,35"`→435, `"0,29"`→29 (estos cuatro detectan `parseFloat*100`), `"100000000"`→10000000000, `" 20000 "`, y rechazos comunes (`""`, `"1.250,50"`, `"1e3"`, `"$100"`, `"1 00"`, `".50"`, `"50."`) | vectores | RNF-12, CLAUDE.md centavos | `testdata/dinero/parseo.json` |
| `TestParsearCentavos_VectoresCompartidos` (lee el JSON) | tabla Go | RNF-12 | `backend/internal/shared/dinero/parseo_test.go` |
| `parsearCentavos: vectores compartidos` (lee el mismo JSON) | Vitest | RNF-12 | `frontend/src/lib/dinero.test.ts` |
| `parsearCentavos: rechazos propios del frontend`: `"20.000"` (3 decimales, no abre con $20), `"2.505"`, `"+5"`, `"-5"`, `"-0"`, `"1.000.000"`, `"100000000,01"` (sobre el tope), largo > 64 → error; nunca devuelve `NaN` ni no enteros | Vitest | RF-20, C4, riesgo miles | `frontend/src/lib/dinero.test.ts` |
| `formatearPantalla: vectores de formato.json` (2000000 → `$20.000`, 150050 → `$1.500,50`) | Vitest | RNF-12 | `frontend/src/lib/dinero.test.ts` |

### Frontend — Vitest
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `turno: GET nulo y abierto` (mapeo de la respuesta) | Vitest | RF-20 | `frontend/src/lib/turno.test.ts` |
| `turno: POST manda {"fondo_fijo_centavos":2000000} entero` (cuerpo literal) | Vitest | RF-20, RNF-12 | `frontend/src/lib/turno.test.ts` |
| `turno: 409 turno_abierto, 400 datos_invalidos, 409 falta_dueno, 401` → error con `codigo` y mensaje del backend; un error de red no reintenta el `POST` | Vitest | RF-20 | `frontend/src/lib/turno.test.ts` |
| `turno store: recarga al reconectar` (estado de conexión pasa a conectado → vuelve a pedir `GET`) | Vitest | RF-20, RNF-03 | `frontend/src/stores/turno.svelte.test.ts` (ver hueco h) |
| `accionCaja: F abre sin turno` (`f`, y `F` con CapsLock) | Vitest | RF-20, A1, sección 5, CP-46 | `frontend/src/teclado/caja.test.ts` |
| `accionCaja: F ignorada` con turno abierto, con `repeat`, con Ctrl/Alt/Meta (Ctrl+F no abre), mientras carga el estado del turno | Vitest | RF-20, sección 5 | `frontend/src/teclado/caja.test.ts` |
| `accionCaja: modal` → `Enter` confirma, `Esc` y `Alt+V` cancelan, `f` y otras letras no son comandos (van al campo), `Enter` mientras espera respuesta no confirma dos veces | Vitest | RF-20, RN-15 (modo Modal), C5 | `frontend/src/teclado/caja.test.ts` |

### E2E — Playwright (`make test-e2e`)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `caja: sin turno ofrece F` — «Sin turno abierto», botón «Abrir turno (F)», sin interfaz de venta, `GET /api/caja/turno/mas-usados` → 409 | Playwright (serial, 1.º) | RF-20, A1, C5 | `frontend/e2e/caja-apertura.spec.ts` |
| `caja: Esc cancela` — F abre modal con campo vacío y con foco; Esc cierra; `GET` turno sigue `null`; el modal no se abre solo al recargar | Playwright | RF-20, C4, C5 | `frontend/e2e/caja-apertura.spec.ts` |
| `caja: importe ilegible` — `20.000` → «Ingresá un importe válido», sin `POST` | Playwright | RF-20, RNF-12 | `frontend/e2e/caja-apertura.spec.ts` |
| `caja: abre con $20.000` — `20000` muestra `$20.000`; Enter dos veces seguidas → un solo `POST` (contado con `page.on('request')`); resumen con fondo `$20.000`, operador y «Caja PC»; recargar: sigue abierto; F ya no abre el modal | Playwright | RF-20, A2, decisión 9 | `frontend/e2e/caja-apertura.spec.ts` |
| `caja: otra pestaña recibe 409` — dos páginas del mismo contexto sin turno; la A abre; la B confirma → «La caja ya está abierta.» y pasa al resumen sin reemparejar | Playwright | RF-20, decisión 9 | `frontend/e2e/caja-apertura.spec.ts` |
| `caja: Más usados al abrir` — `GET mas-usados` → genéricos 01–06 en orden (la semilla e2e no tiene pesables ni ventas) | Playwright | RF-63, A3, RF-59 | `frontend/e2e/caja-apertura.spec.ts` |
| `caja: F en prueba-teclas no abre el modal` (atajo limitado a la vista de caja) | Playwright | sección 5, CP-46 | `frontend/e2e/caja-apertura.spec.ts` |
| Specs existentes `emparejar`, `conexion`, `offline`, `prueba-ram`, `teclas` en verde con `abrirEmparejada` esperando el `heading "Caja"` (con y sin turno abierto: `caja-apertura` corre primero por orden alfabético) | Playwright (regresión) | T-PC1-08, decisión 11 | `frontend/e2e/*.spec.ts`, `frontend/e2e/ayudas.ts` |

### Fuera de este plan (se prueban en su tarea)
Filtros por estado de venta (`Confirmada`/`DevueltaParcial`), exclusión de `AJUSTE`/`SENA`/`ENVASE`, ítems devueltos por completo y el `COUNT(DISTINCT venta_id)` en SQL real → adaptador real de `VentasRecientes` en T-PC1-10 (anotar en su entrada). Rechazo de ventas sin turno en endpoints de `pos` → T-PC1-10. Lector en el modal (se ignora con sonido, RN-15) → T-PC1-11. Sin golden ESC/POS: la apertura no imprime.

## Verificación
- `make test`, `make lint`, `make test-e2e` (toca la caja).
- Manual: `make dev` → «Sin turno abierto» → F, `20000` (se ve $20.000) → Enter → resumen → recargar: sigue abierto → `GET /api/caja/turno/mas-usados`: genéricos 01–06 y pesables cargados.
- [Persona]: no corresponde.

## Decisiones
- **ADR 0011:** tabla `caja_turno_mas_usado`, `created_at`, columnas de cierre nulas, puerto `VentasRecientes` y su contrato, rutas, acción `TURNO_ABIERTO`.
- **Propuesta 0003:** fila «Apertura de caja (`F`)» en RN-21; precisar en RF-63 ranking, elegibles y ventana.
- **Notas en el plan, T-PC1-10:** conectar `VentasRecientes` real con sus filtros (ventas `Confirmada`/`DevueltaParcial`, ítems `PRODUCTO`/`GENERICO`/`PESABLE` no devueltos por completo, sin `AJUSTE`/`SENA`/`ENVASE`) y sus pruebas; rechazar ventas sin turno con `ExigirTurnoAbierto`.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-datos, revisor-dinero, revisor-seguridad, revisor-caja.

## Fuera de alcance
- Movimientos, arqueo, Cierre X/Z, `F6`, RN-22, tickets en espera → T-PC1-18.
- Tablas de venta, consulta real de ventas, rechazo en endpoints de venta → T-PC1-10.
- `config/atajos.json`, modos, `H`, lector → T-PC1-11. Panel lateral y pesables → T-PC1-12.
- Aviso por WebSocket, Cajero y `U` → PC-4/AND. Historial StarPOS → T-PC1-27.

## Riesgos
- Separador de miles mal tipeado: mitigado por el rechazo de 3 decimales y la vista previa.
- Olvidar el ranking real en T-PC1-10: control, nota en el plan y ADR.
- Specs e2e dependientes del turno abierto (no hay cierre): una sola spec abre turno.
- Si no entra en una sesión: (a) backend + migración + ADR, (b) frontend + e2e.
