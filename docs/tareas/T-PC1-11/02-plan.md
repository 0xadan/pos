# Plan — T-PC1-11 Caja II: modos de teclado y lector

> Producido por `arquitecto` (solo lectura) y `qa-pruebas`; guardado por el orquestador.

Estado: **aprobado por el Dueño (2026-12-03), con la protección para códigos con letras**

## Resumen
La caja muestra siempre el modo (ESCANEO / BÚSQUEDA / MODAL). Las teclas salen de `config/atajos.json` y `H` abre la ayuda; las que no existen aparecen deshabilitadas ("Próximamente" o "Desde PC-x"). El lector se distingue por velocidad: en Escaneo o Búsqueda va al ticket, en "Crear producto ahora" llena Código y en los demás modales se ignora con sonido y aviso. `A`/`M`/`B` abren una Búsqueda vacía (resultados en T-PC1-13).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `config/atajos.json` | nuevo | Mapa por defecto: acción → tecla (sección 5 + `Alt+1…5`). |
| `backend/internal/shared/atajos/catalogo.go` | nuevo | Catálogo fijo de acciones (id, modo, descripción, etapa, tecla por defecto), teclas fijas, eliminadas, reservadas y bloqueadas. |
| `backend/internal/shared/atajos/atajos.go` | nuevo | `Cargar(ruta)` estricta con validación; `PorDefecto()`. |
| `backend/internal/shared/atajos/http.go` | nuevo | `Rutas(mapa, umbralMs, logger)` → `GET /api/caja/teclado`. |
| `backend/cmd/server/main.go` | modif. | Carga `atajos.json` (falta → por defecto + log; inválido → no arranca); `lector_umbral_ms` entre 1 y 500; monta la ruta. |
| `frontend/src/lib/teclado.ts` | nuevo | Cliente del endpoint, con validación de forma. |
| `frontend/src/stores/teclado.svelte.ts` | nuevo | Carga del mapa y del umbral. |
| `frontend/src/teclado/mapa.ts` | nuevo | `idDeEvento(ev)` y `accionPara(id, modo)`. |
| `frontend/src/teclado/acciones.ts` | nuevo | Acciones implementadas en esta versión. |
| `frontend/src/teclado/modos.ts` | nuevo | `modoDe(ctx)` y `destinoLectura(estado)`. |
| `frontend/src/teclado/lector.ts` | nuevo | `DetectorLector` puro (tiempos inyectados). |
| `frontend/src/teclado/lectorDom.ts` | nuevo | `keydown` en captura; snapshot/restauración del campo; corta el `Enter` de la ráfaga. |
| `frontend/src/teclado/caja.ts` | modif. | Resuelve desde el mapa y el modo; acciones `abrir_busqueda`, `cerrar_busqueda`, `abrir_ayuda`, `no_disponible`. |
| `frontend/src/lib/colaSerial.ts` | nuevo | Cola ordenada de lecturas (tope 20). |
| `frontend/src/views/CajaPC.svelte` | modif. | Modo, mapa, lector, cola, Búsqueda, ayuda, indicador, pie "H Ayuda", `origen 'lector'`. |
| `frontend/src/components/IndicadorModo.svelte` | nuevo | Indicador en el encabezado. |
| `frontend/src/components/PanelBusqueda.svelte` | nuevo | Búsqueda vacía: título, campo y "Los resultados llegan en una próxima versión." |
| `frontend/src/components/ModalAyuda.svelte` | nuevo | Ayuda `H` generada desde el mapa. |
| `frontend/src/components/AvisoLector.svelte` | nuevo | Aviso por encima de los modales, se cierra solo a los 3 s. |
| `frontend/src/components/ModalProductoRapido.svelte` | modif. | Campo Código como destino de lecturas. |
| `frontend/e2e/ayudas.ts` | modif. | `escanearConLector` (5 ms) y `teclearHumano` (120 ms). |
| `frontend/e2e/caja-modos.spec.ts` | nuevo | CP-25, CP-37, CP-38 y regresión CP-01/02 con lector. |
| `frontend/e2e/caja-apertura.spec.ts`, `caja-ticket.spec.ts` | modif. | `type` + `Enter` de un tirón pasa a `teclearHumano` o `fill`. |
| `docs/decisiones/0013-atajos-modos-lector.md` + `README.md` | nuevo/modif. | ADR. |
| `CHANGELOG.md`, `docs/PLAN_IMPLEMENTACION.md` | modif. | Cambio visible y tilde. |

## Diseño
- **Módulos:** `shared/atajos` (configuración transversal, como `shared/flags`). Sin puertos nuevos, sin migración, sin estados nuevos, sin outbox, sin dependencias nuevas.
- **API:** `GET /api/caja/teclado`, solo lectura, detrás de `ProtegerOrigen` y `sesion.Exigir`:
  `{lector_umbral_ms, atajos:[{accion,tecla,modo,descripcion,etapa}], fijas:[], eliminadas:[], reservadas:[], bloqueadas:[]}`. `modo`: `escaneo`, `busqueda`, `cobro`, `global`.
- **`config/atajos.json`:** `{"version":1,"teclas":{"buscar_articulo":"A", …,"volver":"Alt+V","panel_generico_1":"Alt+1"}}`. Si una tecla funciona o no depende del código, no del JSON.
- **Validación (inválido → no arranca, nombrando la acción):** sin campos desconocidos/faltantes/nulos; `version` 1; acciones exactamente las del catálogo; teclas `A`–`Z`, `F1`–`F11`, `Alt+A`–`Alt+Z`, `Alt+1`–`Alt+9`, `Espacio`, `Supr`, `↑`, `↓`; fijas no reasignables (dígitos, `*`, `,`, `.`, `Enter`, `Esc`); sin bloqueadas, eliminadas ni reservadas; sin duplicados en un modo (`global` choca con todos); en `busqueda`/`global` no vale una letra sola.
- **Modos:** `escaneo` | `busqueda` | `modal`; prioridad modal > búsqueda > escaneo. `TipoModal`: `campo_codigo` ("Crear producto ahora"), `ignorar` (fondo fijo, genérico, ayuda), `cobro`, `pesable`.
- **Destino de la lectura:**
  | Situación | Destino | Aviso |
  | :--- | :--- | :--- |
  | Escaneo/Búsqueda con turno | ticket | — |
  | Sin turno | ignorar | "Abrí la caja con F antes de escanear." |
  | Modal `campo_codigo` | campo Código | — |
  | Modal `cobro` | ignorar | "Terminá el cobro antes de escanear" |
  | Otro modal | ignorar | "Cerrá esta ventana antes de escanear." |
- **Teclas:** en Escaneo, implementada → se ejecuta; no implementada → "Todavía no está disponible."; `A`/`M`/`B` solo con turno; `H` → ayuda. En Búsqueda las letras escriben, `Esc`/`Alt+V` vuelven, `Enter` a mano no hace nada. Modal: como hoy; la ayuda cierra también con `H`. Mayúscula = minúscula.
- **Detector:** carácter sin modificadores a menos del umbral del anterior se suma; si no, arranca ráfaga (`inicio`). `Enter` a menos del umbral con ≥ 4 caracteres → lectura. `Shift` no corta; `repeat` y otras teclas sí. Usa `event.timeStamp`; no demora teclas.
- **DOM:** con `inicio` guarda elemento, valor y selección; con lectura hace `preventDefault` + `stopImmediatePropagation`, restaura, dispara `input` y llama `alLeer`.
- **CajaPC:** destino ticket → conserva un `N*` pendiente, reemplaza lo tecleado y encola `escanear(entrada,'lector')`; en Búsqueda la deja abierta. `campo_codigo` → solo cambia Código, foco igual, no confirma. `ignorar` → `audio.error()` + aviso. Si el mapa no cargó: error con reintento y sin comandos de letra.

## Plan de pruebas
Convención: lector = 5 ms entre teclas + `Enter`; humano = 120 ms. En Vitest los tiempos se inyectan (sin `sleep` ni reloj real). Vitest corre en `node` (sin jsdom): `lectorDom.ts` se cubre con Playwright.

**Go** (`backend/internal/shared/atajos/`, `backend/cmd/server/`)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestAtajosRepo_CoincideConPorDefecto` | integración | RF-27, sección 5 | `atajos/atajos_test.go` (lee `config/atajos.json` del repo) |
| `TestCatalogo_Seccion5` (teclas, eliminadas, bloqueadas, `Alt+1…5`) | tabla | RF-27, RF-63, RNF-16 | `atajos/catalogo_test.go` |
| `TestCargar_Invalido` (desconocido, faltante, nulo, `version`≠1, acción extra/faltante, tecla fuera de gramática, fija reasignada, bloqueada/eliminada/reservada, duplicado por modo, `global` choca, letra sola en `busqueda`) | tabla | RF-27, hueco 4/5 | `atajos/atajos_test.go` |
| `TestCargar_ReasignaComando` (`R`→`Alt+R` válido) | tabla | RF-27 | `atajos/atajos_test.go` |
| `TestRutaTeclado_Forma` / `_ExigeSesion` / `_Origen` | integración | RF-27, 10.5 | `atajos/http_test.go` |
| `TestRun_SinAtajosUsaPorDefecto`, `TestRun_AtajosInvalidoNoArranca`, `TestRun_UmbralFueraDeRango` (0, 501) | integración | RF-27, 10.5 | `cmd/server/main_test.go` |

**Vitest** (`frontend/src/`)
| Prueba | Cubre | Archivo |
| :--- | :--- | :--- |
| Ráfaga ≥ 4 a < 50 ms + `Enter` = lectura; 3 caracteres, `Enter` tardío, humano, `repeat`, Ctrl/Alt cortan; `Shift` no corta; umbral exacto (50 ms no suma) | RN-15, hueco 9 | `teclado/lector.test.ts` |
| `modoDe`: prioridad modal > búsqueda > escaneo | RF-27, RN-15 | `teclado/modos.test.ts` |
| `destinoLectura` (tabla completa del diseño, incluye `cobro` → "Terminá el cobro antes de escanear" y sin turno) | RN-15, CP-37, CP-38, hueco 8/14 | `teclado/modos.test.ts` |
| `idDeEvento` (mayúscula = minúscula, Bloq Mayús, `Alt+1`), `accionPara` por modo | RF-27, hueco 17 | `teclado/mapa.test.ts` |
| CP-25: en `busqueda`, "Rexona" letra por letra no da ninguna acción; `Esc`/`Alt+V` vuelven; `Enter` no hace nada | CP-25, HU-01 | `teclado/caja.test.ts` |
| Escaneo: tecla no implementada → `no_disponible`; `A`/`M`/`B` sin turno no abren; `H` → ayuda; en ayuda `H`/`Esc`/`Alt+V` cierran | RF-27, hueco 6/7/15 | `teclado/caja.test.ts` |
| Regresión T-PC1-09/10 (bloques existentes) resolviendo desde el mapa por defecto | RF-27 | `teclado/caja.test.ts` (adaptar) |
| Reemplazo de lo tecleado conservando `N*` (`3*` + ráfaga → mult. 3) | RN-15, hueco 10, CP-01 | `teclado/modos.test.ts` |
| Cola: orden, sin pérdidas con envío en curso, tope 20 | hueco 11 | `lib/colaSerial.test.ts` |
| Cliente: forma válida/inválida del endpoint, error con reintento | RF-27 | `lib/teclado.test.ts`, `stores/teclado.svelte.test.ts` |
| Ayuda: todas las acciones del mapa, etapa ajena → "Desde PC-x", PC-1 → "Próximamente" | RF-27, hueco 6 | `teclado/mapa.test.ts` |
| `teclasVerificar` ↔ `config/atajos.json` (vector compartido con Go) | RF-27 | `teclado/teclasVerificar.test.ts` (ampliar) |

**Playwright** (`frontend/e2e/caja-modos.spec.ts`)
| Prueba | Cubre |
| :--- | :--- |
| `modos: indicador ESCANEO → M → BÚSQUEDA → Esc → ESCANEO` | RF-27, sección 11 |
| `modos: CP-25 M + "Rexona" humano no dispara comandos; ticket igual` | CP-25, HU-01 @PC-1 |
| `modos: lector con Búsqueda abierta suma al ticket y la Búsqueda sigue` | RN-15 |
| `modos: CP-37 lector en genérico 02 → error, aviso, importe vacío, total igual` | CP-37, HU-01 @PC-1 (parcial) |
| `modos: CP-37 lector en fondo fijo → ignorado, campo intacto, no confirma` | CP-37, RN-15 |
| `modos: CP-38 inexistente → Crear producto ahora → lector llena Código, Nombre intacto, foco igual, no confirma, ticket igual` | CP-38, CP-02, HU-01 @PC-1 |
| `modos: CP-01 con lector real (3* humano + ráfaga) → x4 y Pan; < 300 ms desde el Enter` | CP-01, HU-01 @PC-1 |
| `modos: lector sin turno → "Abrí la caja con F antes de escanear."` | hueco 14 |
| `modos: H abre la ayuda generada del mapa; tecla no disponible avisa` | RF-27 |

**Regresiones a adaptar** (no cambian aserciones, solo la forma de teclear)
- `e2e/ayudas.ts`: `escanearConLector(page, codigo)` y `teclearHumano(loc, texto)`.
- `e2e/caja-ticket.spec.ts`: los `pressSequentially(EAN…)` + `Enter` pasan a `escanearConLector`; `02`, `101`, `1500` y `3*` a `teclearHumano` (o `fill`) para no caer en lectura.
- `e2e/caja-apertura.spec.ts`: `keyboard.type('20.000'/'20000'/'15000'/'1000')` + `Enter` → `teclearHumano` (≥ 4 caracteres + `Enter` rápido se ignoraría como lectura).
- `teclado/caja.test.ts`: el contexto incorpora mapa y modo; mismos casos y mismos resultados.

Archivos de prueba nuevos (además de la tabla de Archivos): los que lista el plan de pruebas. Umbral: una diferencia de exactamente 50 ms **no** suma a la ráfaga ("a menos de", RN-15).

## Verificación
- `make test`, `make lint`, `make test-e2e`.
- Manual (Dueño): indicador ESCANEO; `M` → BÚSQUEDA y "Rexona" no dispara nada; lector con Búsqueda abierta suma al ticket; lector en el importe del genérico → error y total igual; código inexistente → "Crear producto ahora" → reescanear llena Código; `H` muestra el mapa. Opcional: lector real en Mint con Tauri. Sin pasos [Persona].

## Decisiones
- ADR 0013: mapa de atajos, modos y detección del lector (catálogo en backend, formato y validación, falta → por defecto / inválido → no arranca, rango del umbral, teclas fijas, algoritmo, riesgo Code 128, convención Playwright).
- **Incluida (aprobada en Parada 1) — protección para códigos con letras:** en Escaneo, una letra sin modificadores que llega a menos del umbral (`lector_umbral_ms`) del carácter imprimible anterior **no se ejecuta como comando** (el detector la marca como parte de una ráfaga). No demora ninguna tecla. La primera letra de una lectura que empiece con letra sí se ejecuta (límite conocido; va al ADR 0013). Pruebas: Vitest en `lector.test.ts`/`caja.test.ts` (letra dentro de ráfaga no da acción; letra a ≥ umbral sí) y Playwright en `caja-modos.spec.ts` (lectura con letras tras un dígito no dispara `H`/`M`/`F` y se agrega/avisa como lectura).
- Propuestas al documento maestro: ninguna. `CLAUDE.md`: sin cambios.

## Revisores previstos
revisor-alcance, revisor-caja, revisor-seguridad, verificador.

## Fuera de alcance
Resultados `A`/`M`/`B` y `V` (T-PC1-13); panel lateral, `Alt+1…5`, pesable (T-PC1-12); `Q`/`F3` (14); `W`/`Alt+W` (15); cobro, E2E de CP-37 con cobro real y rechazo en backend (16); `P` (17); `R`,`Y`,`Alt+I`,`F2`,`X`,`Z`,`F6` (18); `E`,`D`,`G`,`F11` (19); edición de producto (20); compras (21); edición del mapa (24); `C`, `U`, `Alt+S`, `K`; lectores con sufijo distinto de `Enter`.

## Riesgos
Restauración del snapshot con bindings de Svelte; regresión de T-PC1-09/10; E2E que escriben de un tirón pasan a ser lecturas; pruebas sensibles al tiempo; precisión de `timeStamp` en WebKitGTK sin medir; Code 128 con letras (riesgo aceptado).
