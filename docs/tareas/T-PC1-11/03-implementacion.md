# Implementación — T-PC1-11

## Pruebas en rojo (antes de implementar)

| Prueba | Archivo | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `TestCatalogo_Seccion5`, `_TeclasNombradas`, `_ListasEspeciales`, `_SinDuplicados`, `_Copia` | `backend/internal/shared/atajos/catalogo_test.go` | Compilación: `no non-test Go files` en `shared/atajos` | ✅ |
| `TestAtajosRepo_CoincideConPorDefecto`, `TestPorDefecto_Catalogo`, `TestCargar_ArchivoFaltante`, `TestCargar_Invalido` (50 casos), `TestCargar_ReasignaComando` (11 casos) | `backend/internal/shared/atajos/atajos_test.go` | Compilación (ídem) | ✅ |
| `TestRutaTeclado_Forma`, `_MapaYUmbralVigentes`, `_ExigeSesion`, `_Origen`, `_SoloLectura` | `backend/internal/shared/atajos/http_test.go` | Compilación (ídem) | ✅ |
| `TestRun_SinAtajosUsaPorDefecto`, `TestRun_AtajosDeLaConfigVigente` | `backend/cmd/server/teclado_test.go` | Aserción: `GET /api/caja/teclado = 404` (sin cookie ya da 401) | ✅ |
| `TestRun_AtajosInvalidoNoArranca` (4), `TestRun_UmbralFueraDeRango` (0 y 501) | `backend/cmd/server/teclado_test.go` | Aserción: `run arrancó … con configuración inválida` | ✅ |
| `lector: *` (detector, cortes, protección para letras) | `frontend/src/teclado/lector.test.ts` | Import: `Cannot find module './lector'` | ✅ |
| `modos: modoDe`, `destinoLectura`, avisos, `entradaParaLectura` | `frontend/src/teclado/modos.test.ts` | Import: `Cannot find module './modos'` | ✅ |
| `mapa: idDeEvento`, `accionPara`, reasignación, `filasAyuda` | `frontend/src/teclado/mapa.test.ts` | Import: `Cannot find module './mapa'` | ✅ |
| `teclado caja: *` (regresión T-PC1-09/10 + CP-25, A/M/B, no disponibles, ayuda H, mapa, sin mapa, ráfaga) | `frontend/src/teclado/caja.test.ts` | Import: `Cannot find module './acciones'` (y `./mapa`) | ✅ |
| `colaSerial (hueco 11)` | `frontend/src/lib/colaSerial.test.ts` | Import: `Cannot find module './colaSerial'` | ✅ |
| `teclado (cliente): *` | `frontend/src/lib/teclado.test.ts` | Import: `Cannot find module './teclado'` | ✅ |
| `teclado store: *` | `frontend/src/stores/teclado.svelte.test.ts` | Import: `Cannot find module '../teclado/mapa'` / `'./teclado.svelte'` | ✅ |
| `teclasVerificar: coincide con config/atajos.json…` (3; 2 ya pasan) | `frontend/src/teclado/teclasVerificar.test.ts` | `ENOENT … config/atajos.json` | ✅ |
| `modos: *` (10 pruebas) | `frontend/e2e/caja-modos.spec.ts` | Falta `data-testid="indicador-modo"` (1, 4, 5, 6), falta `panel-busqueda` (2, 3), CP-01 manda `origen: 'teclado'` en vez de `'lector'` (7), falta `aviso-lector` (8), falta el diálogo "Ayuda de teclas" (9), la lectura con letras no llega como lectura (10) | ✅ |

Regresiones adaptadas, en verde con el código actual: `caja-apertura.spec.ts` 10/10, `caja-ticket.spec.ts` 4/4.

## Bitácora

| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | F3 (`qa-pruebas`): pruebas en rojo (Go, Vitest y Playwright) y regresiones adaptadas, sin tocar código de producción. Vector compartido nuevo: `testdata/teclado/catalogo.json` (44 acciones, fijas, eliminadas, reservadas). | `go test ./internal/shared/atajos/`: build failed (falta el paquete).<br>`go test ./cmd/server/ -run 'TestRun_SinAtajos\|TestRun_AtajosDe\|TestRun_AtajosInvalido\|TestRun_Umbral'`: 4 fallan por aserción (404 / arranca con config inválida).<br>`pnpm exec vitest run`: 8 archivos fallan (7 por módulo faltante + 1 aserción por `config/atajos.json`); 606 pruebas existentes pasan.<br>Playwright: `caja-apertura` 10/10 y `caja-ticket` 4/4 verdes; `caja-modos` 10/10 rojas (corrida sin modo serial para ver cada motivo; la spec queda en serial).<br>`eslint src e2e`: 0. `gofmt -l`: vacío.<br>`trazabilidad.py --tarea T-PC1-11 --estricto`: `Cubiertos: 5/5`.<br>`guardarrailes.py --base 0c38327…`: `0 errores · 0 avisos`. |
| 1b | Control de las pruebas: implementaciones de referencia descartables (Go y TS) para comprobar que las pruebas son coherentes entre sí; se borraron y `caja.ts` se restauró con `git checkout`. | Con la referencia: Go 100 % verde salvo `TestAtajosRepo_*` (falta `config/atajos.json`); con un `atajos.json` temporal generado del vector, verde. Vitest: 839/840 (la que falta es `config/atajos.json`). `svelte-check`: solo el error esperado en `CajaPC.svelte` (falta `mapa` en el contexto). |
| 2 | F3 backend (`dev-backend`): `shared/atajos` (`catalogo.go`, `atajos.go`, `http.go`), `config/atajos.json` generado del vector (orden del catálogo), cableado en `cmd/server/main.go` (umbral 1…500 con `atajos.ValidarUmbral` antes de la carga; `cargarAtajos`: falta → `PorDefecto()` + `Info` "no hay atajos.json…"; inválido → `Error` "no arranca: atajos.json inválido" con la acción; ruta montada con las demás bajo `ProtegerOrigen` + `sesion.Exigir`). Scripts: `make dev`/`dev-backend`, `frontend/e2e/servidor.sh` apuntan `POS_DIR_CONFIG` a `config/` del repo y `scripts/interfaz/paquete.sh` hace `cp -r config`: toman `atajos.json` sin cambios. | `go test ./...`: 0 fallas; `shared/atajos` 75 PASS (con subpruebas); `cmd/server` teclado 12 PASS. `go vet ./...` y `staticcheck ./...`: limpios. `gofmt -l`: vacío. Vitest `teclasVerificar.test.ts`: 183/183 (lee `config/atajos.json`). |
| 3 | F3 frontend (`dev-frontend`): `lib/teclado.ts` (cliente + validación de forma), `stores/teclado.svelte.ts`, `teclado/mapa.ts` (+ `teclaDe`), `teclado/acciones.ts`, `teclado/modos.ts`, `teclado/lector.ts` (+ `UMBRAL_POR_DEFECTO_MS`), `teclado/lectorDom.ts` (captura en `window`; snapshot en `inicio`, marca de ráfaga con `WeakSet`, corta el `Enter` de la lectura y restaura el campo con `input`), `lib/colaSerial.ts`, `teclado/caja.ts` (resuelve desde mapa + modo; protección para letras con `enRafaga`), componentes `IndicadorModo`, `PanelBusqueda`, `ModalAyuda`, `AvisoLector`; `CajaPC.svelte` cableado (modo, mapa con error y reintento, ayuda, Búsqueda, lector → ticket por cola con `origen: 'lector'` / Código del alta / ignorar con `audio.error()` + aviso 3 s, «Todavía no está disponible.»); comentario en `ModalProductoRapido.svelte`. | `pnpm exec vitest run`: 21 archivos, 840/840.<br>`make test`: verde (Go + Vitest + medir-ram).<br>`make lint`: verde (go vet, staticcheck, eslint, svelte-check 0/0).<br>`make test-e2e`: 34/34, tres corridas completas seguidas sin fallas (`caja-modos` 10/10, `caja-ticket` 4/4, `caja-apertura` 10/10). |
| 4 | F4→F3 (`dev-frontend`), revisión ronda 1, hallazgos 1, 2, 3, 6, 8, 9, 10 y 11. Rojo primero: Vitest (`modos.test.ts` multiplicador pendiente, `mapa.test.ts` `filasFijas`, `ticket.svelte.test.ts` `tomarMultiplicador`: 5 fallas) y Playwright (`caja-modos.spec.ts`, 7 pruebas nuevas + pie y ayuda ampliados: 9 fallas, cada una por su hallazgo; #10 reprodujo la categoría cambiada a «Panadería» con `P1234`). Cambios: `lectorDom.ts` (sin `reiniciar`; contexto al empezar la ráfaga; snapshots de cada campo tocado; `<select>` con `change`), `CajaPC.svelte` (destino por modo de arranque; multiplicador tomado al leer; aviso en alta confirmándose; foco a Buscar o Código según el modo; «H Ayuda» en el pie `data-testid="pie-caja"`), `ModalAyuda.svelte` (foco en `ayuda-cuerpo` con `tabindex=-1`, lo devuelve al cerrar; teclas fijas, reservadas y bloqueadas), `PanelBusqueda.svelte` (`enfocar()`), `mapa.ts` (`filasFijas`), `modos.ts` (`entradaParaLectura(…, multiplicador)`), `ticket.svelte.ts` (`tomarMultiplicador`). | `make test`: verde (Vitest 848/848).<br>`make lint`: verde.<br>`make test-e2e`: 41/41, tres corridas seguidas. |

## Contratos que esperan las pruebas

### Vector compartido
`testdata/teclado/catalogo.json`: `{"acciones":[{accion,tecla,modo,descripcion,etapa}…], "fijas", "eliminadas", "reservadas"}`. Lo leen Go (catálogo, `Cargar`, HTTP, `cmd/server`) y Vitest (fixture del mapa). Orden = orden del catálogo y de la respuesta HTTP. Ids de acción:

- **escaneo**: `cobrar` Espacio, `buscar_articulo` A, `buscar_nombre` M, `buscar_referencia` B, `asignar_cliente` W, `alternar_factura` C (PC-3), `abrir_cajon` G, `ver_espera` Q, `enviar_espera` F3, `recargo` E, `descuento` D, `retiro` R, `pago_proveedores` Y, `fondo_fijo` F, `declaracion_caja` F2, `cierre_x` X, `cierre_z` Z, `reimprimir_cierres` F6, `cancelar_ticket` F11, `cobro_cuenta_corriente` Alt+W, `etiquetas` Alt+E, `consultar_ventas` Alt+T, `reportes` Alt+Z, `ingreso_valores` Alt+I, `reimprimir_ultimo` P, `consultar_precio` V, `cambiar_usuario` U (PC-4), `ayuda` H, `borrar_item` Supr, `linea_anterior` ↑, `linea_siguiente` ↓, `panel_pestana_1…5` Alt+1…Alt+5.
- **busqueda**: `stock_articulo` Alt+S (PC-6).
- **global**: `volver` Alt+V.
- **cobro**: `billete_1000` F5, `billete_2000` F6, `billete_10000` F7, `billete_20000` F8, `justo` J, `confirmar_imprimir` P.

`config/atajos.json` (lo crea dev-backend): `{"version":1,"teclas":{<accion>:<tecla>…}}` con exactamente las teclas del vector.

### Backend (`dev-backend`) — `backend/internal/shared/atajos`
```go
type Modo string // ModoEscaneo "escaneo", ModoBusqueda "busqueda", ModoCobro "cobro", ModoGlobal "global"
type Accion struct { ID string; Modo Modo; Descripcion string; Etapa string; Tecla string } // Tecla = por defecto
func Catalogo() []Accion            // copia, orden del vector
func Fijas() []string               // 0–9 * , . Enter Esc
func Eliminadas() []string          // N L F9 F4 F12 I
func Reservadas() []string          // K
func Bloqueadas() []string          // incluye F12 y Ctrl+R; ninguna tecla por defecto del catálogo
type Atajo struct { Accion, Tecla string; Modo Modo; Descripcion, Etapa string }
type Mapa struct{ /* sin exportados */ }
func PorDefecto() Mapa
func Cargar(ruta string) (Mapa, error) // archivo faltante: errors.Is(err, fs.ErrNotExist); error de una acción nombra la acción
func (m Mapa) Atajos() []Atajo         // orden del catálogo
func (m Mapa) Tecla(accion string) string // "" si no existe
func Rutas(m Mapa, umbralMs int, logger *slog.Logger) servidor.Registrador // GET /api/caja/teclado
```
- Gramática de teclas: `A`–`Z`, `F1`–`F11`, `Alt+A`–`Alt+Z`, `Alt+1`–`Alt+9`, `Espacio`, `Supr`, `↑`, `↓` (minúsculas, `Alt+0`, `Ctrl+…`, `Shift+…`, `F12`/`F13` inválidas). Validación completa en `TestCargar_Invalido`.
- Respuesta: `{"lector_umbral_ms","atajos":[{accion,tecla,modo,descripcion,etapa}],"fijas","eliminadas","reservadas","bloqueadas"}` (sin otras claves); 401 sin sesión, 403 Host/Origin ajenos, 405 otros métodos.
- `cmd/server`: lee `<POS_DIR_CONFIG>/atajos.json`; si falta, `PorDefecto()` y una línea de registro que contenga `atajos` (nivel info o mayor); inválido → no arranca y el registro contiene `atajos` y el id de la acción. `lector_umbral_ms` fuera de 1…500 → no arranca con `lector_umbral_ms` en el registro.
- Pruebas de proceso en `backend/cmd/server/teclado_test.go` (el plan las ubicaba en `main_test.go`).

### Frontend (`dev-frontend`)
- `src/lib/teclado.ts`: `type ModoAtajo = 'escaneo'|'busqueda'|'cobro'|'global'`; `interface Atajo {accion,tecla,modo,descripcion,etapa}`; `interface ConfigTeclado {lectorUmbralMs, atajos, fijas, eliminadas, reservadas, bloqueadas}`; `interface ClienteTeclado { obtener(): Promise<ConfigTeclado> }`; `crearClienteTeclado(api)`. Forma inválida (umbral fuera de 1…500 o no entero, atajos vacío, modo desconocido, textos vacíos, acción repetida, listas que no son de textos) → `ErrorApi('error_interno', MENSAJE_GENERICO)`.
- `src/stores/teclado.svelte.ts`: `type CargaTeclado = 'cargando'|'listo'|'error'`; `MENSAJE_SIN_MAPA = 'No se pudieron cargar las teclas de la caja.'`; `crearEstadoTeclado(cliente)` con `estado {carga, config, mapa, error}` y `cargar()` que no tira; `export const teclado`.
- `src/teclado/mapa.ts`: `idDeEvento(ev)`; `interface MapaTeclas`; `crearMapa(atajos)`; `accionPara(mapa, id|null, 'escaneo'|'busqueda'|'cobro')` (incluye `global`); `ETAPA_ACTUAL = 'PC-1'`; `interface FilaAyuda {accion,tecla,descripcion,modo,disponible,nota}`; `filasAyuda(atajos, implementadas, etapaActual?)` con nota `null` / `'Desde PC-x'` / `'Próximamente'`.
- `src/teclado/acciones.ts`: `ACCIONES_IMPLEMENTADAS: ReadonlySet<string>` = `fondo_fijo, buscar_articulo, buscar_nombre, buscar_referencia, ayuda, volver, borrar_item, linea_anterior, linea_siguiente` (exacto).
- `src/teclado/modos.ts`: `ModoTeclado`, `TipoModal = 'campo_codigo'|'ignorar'|'cobro'|'pesable'`, `EstadoModos {modal, busqueda}`, `modoDe`, `DestinoLectura`, `destinoLectura({modal, busqueda, turno})` (modal manda sobre el turno), `AVISO_SIN_TURNO`, `AVISO_COBRO` (sin punto final, como el Gherkin), `AVISO_MODAL`, `entradaParaLectura(tecleado, lectura)` (conserva `^\d+\*`).
- `src/teclado/lector.ts`: `LARGO_MINIMO_LECTURA = 4`, `TeclaLector` (con `timeStamp`), `ResultadoLector` (`inicio` | `rafaga` | `lectura{codigo}` | `nada`), `class DetectorLector({umbralMs, minimo?})` con `procesar` y `reiniciar`. La tecla `Shift` sola devuelve `nada` sin cortar.
- `src/lib/colaSerial.ts`: `TOPE_COLA = 20`, `crearColaSerial(procesar, {tope?})` con `encolar(v): boolean`, `pendientes` (en proceso + esperando) y `esperar()`.
- `src/teclado/caja.ts`: `AccionCaja` suma `'abrir_busqueda' | 'cerrar_busqueda' | 'abrir_ayuda' | 'no_disponible'`; `ContextoCaja` suma `mapa: MapaTeclas | null` (obligatorio), `busqueda?`, `ayudaAbierta?`, `enRafaga?`. Reglas clave: `no_disponible` solo con turno abierto; A/M/B solo con turno abierto; H abre la ayuda con cualquier turno; en la ayuda, la tecla de `ayuda`, Esc y Alt+V → `cancelar`; en Búsqueda, Esc y la tecla de `volver` → `cerrar_busqueda`, letras/Enter/Supr/flechas → `ninguna`, Alt+S → `no_disponible`; `enRafaga` anula cualquier carácter; sin mapa, solo las teclas fijas (Enter, Esc, modales).
- Pantalla (`e2e/caja-modos.spec.ts`): `data-testid="indicador-modo"` con `ESCANEO`/`BÚSQUEDA`/`MODAL` (también sin turno); pie con `H Ayuda`; `data-testid="panel-busqueda"` con heading `Buscar artículo` / `Buscar por nombre` / `Buscar por código de referencia`, campo con etiqueta `Buscar` (con foco) y `Los resultados llegan en una próxima versión.`; diálogo `Ayuda de teclas` con filas `data-testid="ayuda-fila"` + `data-accion` (44) y `data-testid="ayuda-eliminadas"`; `data-testid="aviso-lector"` que se va solo (≤ 6 s en la prueba); texto `Todavía no está disponible.`; la lectura sale con `origen: 'lector'`; el sonido de error se cuenta por osciladores `sawtooth` (`audio.error()` actual).
- Ayudas e2e nuevas (`e2e/ayudas.ts`): `escanearConLector(page, codigo)` (devuelve `performance.now()` antes del Enter), `teclearHumano(loc, texto)`, `contarTonosError`/`tonosError`, y `asegurarTurnoAbierto`, `limpiarTicketSiExiste`, `asegurarCocaCola`, `EAN_COCA` (movidas desde `caja-ticket.spec.ts`).

## Desvíos del plan

| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| `caja.test.ts` «otras teclas no cierran el aviso»: `v` pasa de `ninguna` a `no_disponible` (se mantiene que no cierra el aviso) | Con turno abierto, `V` (consultar precio, T-PC1-13) es una tecla del mapa sin implementar: el plan (hueco 7) pide el aviso «Todavía no está disponible.». Es el único resultado viejo que cambia. | No | Pendiente (orquestador) |
| Pruebas de proceso en `cmd/server/teclado_test.go` en vez de `main_test.go` | Archivo propio, mismo paquete y ayudas | No | Pendiente (orquestador) |
| Ayudas de datos de caja movidas de `caja-ticket.spec.ts` a `e2e/ayudas.ts` | Las comparten `caja-ticket` y `caja-modos`; sin cambios de aserciones | No | Pendiente (orquestador) |
| `Bloqueadas()` = `F12`, `Alt`, `Ctrl+R/W/Q/P/F/+/-/Tab/0…9/L/T/N/U`, `Ctrl+Shift+Supr`, `Shift+F10` (la misma lista que `frontend/src/teclado/teclasVerificar.ts`); **sin `F5`** aunque la sección 5 dice "se bloquean F5, Ctrl+R, F12" | `F5` es el billete de $1.000 del cobro (RF-67) y la prueba exige que ninguna tecla por defecto sea bloqueada; la interfaz igual la captura (no recarga). | No | Pendiente (orquestador) |
| Agregado fuera del contrato: `atajos.ValidarUmbral`, `UmbralMinMs`/`UmbralMaxMs` | Deja el rango de 10.5 en el paquete en vez de un literal en `main.go` | No | Pendiente (orquestador) |
| (Reemplaza el desvío «un comando que cambia de modo corta la ráfaga», revisión ronda 1, hallazgo 1) La ráfaga **no** se corta al cambiar de modo y la lectura llega entera. El destino se fija con el modo en que **arrancó** la ráfaga (`instalarLector({contexto})` lo toma en la primera tecla, antes de que actúe) y el detector guarda cada campo que la ráfaga toca aunque el foco cambie en el medio (la primera letra abrió la Búsqueda o cerró la ayuda) y los restaura todos. Resultado: `A123456` en Escaneo abre la Búsqueda (límite conocido), el buscador queda vacío y la lectura entera va al ticket, que la rechaza con «Ingresá un código válido.» (sin pedido al backend); `H123456` con la ayuda abierta la cierra y la lectura, que arrancó en un modal, se ignora con sonido y «Cerrá esta ventana antes de escanear.»; Código queda vacío. Nunca entra un código truncado. | Es lo más simple que cumple RN-15: no hace falta demorar letras ni deshacer comandos; la lectura va adonde iba según el modo en que empezó. | Sí (avisos existentes; ninguno nuevo) | Pendiente (orquestador) |
| (Reemplaza el desvío de la `H` en ráfaga) Dos teclas de letra a menos de `lector_umbral_ms` son una ráfaga: la segunda nunca es comando, tampoco la `H` que cerraría la ayuda. El E2E `modos: H abre la ayuda…` deja una pausa de persona (120 ms) entre dos `H`. | Consecuencia directa de la protección para letras al no cortar la ráfaga; una persona no teclea dos letras a menos de 50 ms. | No | Pendiente (orquestador) |
| Con el mapa sin cargar, el detector usa `lector_umbral_ms` = 50 (`UMBRAL_POR_DEFECTO_MS`, valor de 10.5) | Las lecturas siguen andando (offline primero) aunque falle `GET /api/caja/teclado`; los comandos de letra no (como pide el plan). | No | Pendiente (orquestador) |
| Texto «Esperá un momento y volvé a escanear.» reutilizado para una lectura que llega mientras se confirma «Crear producto ahora» (hallazgo 11), con sonido de error | Ya existía para la cola llena; describe lo mismo (la caja está ocupada, reintentá). | Sí | Pendiente (orquestador) |
| «Todavía no está disponible.» usa el aviso de caja existente (el de «La caja ya está abierta.», renombrado `avisoCaja`), que se cierra con Esc | Reutiliza el componente y la regla de Esc ya probados; no se sumó un tercer tipo de aviso. | Sí (texto en el aviso ámbar) | Pendiente (orquestador) |
| Si un envío (Enter a mano, Supr) está en vuelo, la cola de lecturas espera (sondeo cada 10 ms) antes de mandar la lectura | `ticket.escanear` descarta lo que llega con `enviando`; así ninguna lectura se pierde (hueco 11). Con 20 pendientes: sonido de error y «Esperá un momento y volvé a escanear.» (texto no fijado en el plan). | Sí (solo con 20 lecturas en cola) | Pendiente (orquestador) |
| Pendiente fuera de mi parte: ADR 0013, `CHANGELOG.md` y tilde en `docs/PLAN_IMPLEMENTACION.md` | Listados en el plan; no los toqué (los cierra el orquestador o quien corresponda). | — | — |
