# Implementación — T-PC1-08

## Parte (a): sesión, WebSocket, frontend embebido y cliente

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-12-01 | qa-pruebas | Pruebas de la parte (a), **sin código de producción** (ni esqueletos, ni `go.mod`). Las validé contra un prototipo descartable armado fuera del árbol, en el scratchpad: el backend completo con `go test -race ./...` y `go test -tags e2e -run E2ESemilla ./cmd/server` en verde, y Vitest 5.1.2 + `tsc --strict` en verde para los 3 archivos `.test.ts`. Las specs de Playwright solo se verificaron con `tsc` contra `@playwright/test` 1.65.2: no se ejecutaron (no hay esqueleto ni Chromium). `go vet` y staticcheck (también con `-tags e2e`) no marcan nada en las pruebas. Guardarraíles: 0 errores; queda 1 aviso, que es un falso positivo (`http_test.go:224` comprueba que el token **no** esté en el log). El prototipo no queda en el repo. |
| 2026-12-01 | dev-backend | Backend de la parte (a) implementado: `shared/sesion` (token, contexto, servicio, `Exigir` y rutas), `shared/tiemporeal` (difusor y `/ws` con `coder/websocket` v1.8.15), `shared/web` (interfaz embebida, CSP, caché, 503), filtro de secretos con `sesion`, catálogo e IA con el dispositivo de la sesión, `main.go` armado (`ProtegerOrigen(Exigir(mux))`, `RegisterOnShutdown(difusor.Cerrar)`) y `e2e-semilla` bajo `-tags e2e`. Rojo → verde: `go vet`, staticcheck (con y sin `-tags e2e`), `go test -race ./...` y `go test -race -tags e2e ./cmd/server` en verde (460 pruebas de primer nivel con `-tags e2e`). No toqué ninguna prueba. |
| 2026-12-01 | dev-frontend | Frontend de la parte (a): `frontend/` con pnpm 12.25.1 y Node 26.14.0 (por `devEngines`), Svelte 5 con runas, `lib/api.ts`, `lib/ws.ts`, `lib/reconexion.ts`, stores de sesión y conexión, pantallas Emparejar e Inicio con indicador de conexión, `vite.config.ts` con proxy que reescribe `Origin` (verificado contra el backend: `/api` 200 y `/ws` llega a `Exigir` con 401, no 403), `playwright.config.ts` + `e2e/servidor.sh` (binario `-tags e2e`, datos en `mktemp -d`, `127.0.0.1:7171`, `e2e-semilla`, borra la carpeta al salir) y `Makefile` (`frontend-deps`, `dev`, `dev-backend`, `test`, `test-e2e`, `lint`, `build-frontend`, `build`). Rojo → verde: Vitest 33/33, Playwright 4/4, `make test`, `make lint` (con eslint y svelte-check `--fail-on-warnings`), `make test-e2e` y `make build` en verde. No toqué ninguna prueba. |

### Pruebas en rojo (antes de implementar)
| Archivo | Pruebas | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `backend/internal/shared/sesion/token_test.go` | `TestNuevoToken_FormatoYUnicidad`, `TestHashToken_VectorFijo` | no compila: el paquete `sesion` no tiene código | ✅ |
| `…/sesion/contexto_test.go` | `TestDispositivoDe_ConYSinValor` | ídem | ✅ |
| `…/sesion/servicio_test.go` (+ `ayudas_test.go`) | `TestEmparejar_PINCorrecto_GuardaHashYAudita`, `_Reemparejar_InvalidaTokenViejo`, `_Rechazos` (9 casos), `_Atomico`, `TestVerificar_Casos`, `TestMarcarUso` | ídem | ✅ |
| `…/sesion/http_test.go` | `TestExigir_RutasPublicasYProtegidas`, `TestGetSesion_EstadosYRenueva`, `TestPostEmparejar_Cookie`, `TestPostEmparejar_Errores` (11 casos + error interno) | ídem | ✅ |
| `backend/internal/shared/tiemporeal/difusor_test.go` | `TestDifusor_PublicarLlegaATodas`, `_ColaLlenaCierraSoloEsa`, `_CerrarDispositivo`, `_CerrarAlApagar` | no compila: falta el paquete y no está `github.com/coder/websocket` en `go.mod` | ✅ |
| `…/tiemporeal/ws_test.go` | `TestWS_Hola`, `_OrigenAjeno`, `_MensajeGrandeCierra`, `_PingSinRespuestaCierra`, `_PingConRespuestaSigue`, `_SobreviveReadTimeout`, `_ReemparejarCortaConexion`, `_CerrarDifusorCortaClientes` | ídem | ✅ |
| `backend/internal/shared/web/web_test.go` | `TestWeb_SinInterfaz503`, `TestWeb_IndexYAssets`, `TestWeb_RutasRaras` | no compila: el paquete `web` no tiene código | ✅ |
| `backend/internal/shared/registro/registro_test.go` (filas nuevas) | `TestFiltroSecretos`: `sesion`, `token_sesion`, `pos_sesion`, `Sesion`, `sesionToken`, `cookie`, `Set-Cookie`…; `_SinFalsosPositivos`: `dispositivo`, `emparejado`, `operacion`, `ajuste`, `tipo`, `nombre`; nueva `TestEsSensible_SesionT08` | **aserción**: `sesion`, `pos_sesion` y `Sesion` salen sin redactar (6 subpruebas, 3 claves en 2 formatos); `EsSensible("sesion") = false`; `RedactarJSON` no oculta `pos_sesion`. El resto ya pasa (`token`, `cookie` y `set-cookie` ya eran sensibles). | ✅ |
| `backend/internal/catalogo/servicio/productos_test.go` | nueva `TestActor_DispositivoDeLaSesion` | no compila: `sesion` no existe | ✅ |
| `backend/internal/catalogo/servicio/*_test.go`, `…/adaptadores/http/{ayudas,importador}_test.go` (ajuste) | Todas: las llamadas al servicio pasan `conCaja(t)` y el mux de prueba va envuelto en `conCaja(h)` (dispositivo en el contexto) | ídem | ✅ |
| `backend/internal/compras_ia/servicio/sesion_test.go` | nueva `TestCategorizacion_DispositivoDeLaSesion` | ídem | ✅ |
| `backend/internal/compras_ia/servicio/{clave,categorizacion}_test.go`, `…/adaptadores/http/{clave,categorizacion}_test.go` (ajuste) | Ya no usan `Deps.DispositivoID`; usan `conCaja` | ídem | ✅ |
| `backend/cmd/server/sesion_test.go` | `TestRun_RutasExigenSesion`, `TestRun_EmparejarYUsar`, `TestRun_SesionSobreviveReinicio`, `TestRun_WSApagadoOrdenado` | **setup failed**: `no required module provides package github.com/coder/websocket` (sin la dependencia, no compila todo el paquete) | ✅ |
| `backend/cmd/server/logs_test.go` (agregado) | `TestRun_TokenNuncaEnLogs` (texto y JSON) | ídem | ✅ |
| `backend/cmd/server/{catalogo,ia,categorizacion}_test.go` (ajuste) | `clienteAPI` lleva la cookie `pos_sesion` (`sembrarSesion`) | ídem. Con la dependencia ya agregada pero sin `Exigir`, siguen pasando. | ✅ |
| `backend/cmd/server/semilla_test.go` | `TestE2ESemilla_NoExisteSinTag` | **Ya pasa**: es un guardarraíl. Compila el binario sin tags y verifica que no contenga `e2e-semilla` ni `POS_E2E_PIN` y que el subcomando sea desconocido. Hoy no compila por el `setup failed` del paquete. | — |
| `backend/cmd/server/semilla_e2e_test.go` (`//go:build e2e`) | `TestE2ESemilla_SoloEnTemporal` (11 rutas), `_ValidaPeroFueraDelTemporal` (TMPDIR cambiado, `..` que vuelve a la misma carpeta, enlace simbólico hacia afuera), `_FijaPINEnTemporal` | no compila con `-tags e2e`: `runE2ESemilla` no existe | ✅ |
| `frontend/src/lib/reconexion.test.ts` | 8 pruebas | no se ejecuta: no existe `frontend/` (ni `package.json`) ni `reconexion.ts` | ✅ |
| `frontend/src/lib/api.test.ts` | 15 pruebas (con `it.each`) | ídem (`api.ts`) | ✅ |
| `frontend/src/lib/ws.test.ts` | 10 pruebas | ídem (`ws.ts`) | ✅ |
| `frontend/e2e/{emparejar,conexion,offline}.spec.ts` + `ayudas.ts` | 4 pruebas | no se ejecutan: faltan el esqueleto, `playwright.config.ts`, `servidor.sh` y `e2e-semilla` | ✅ |

`go test ./...` en el árbol real: fallan `cmd/server` y `shared/tiemporeal` (setup failed: falta la dependencia), `shared/sesion` y `shared/web` (sin código), `catalogo/servicio`, `catalogo/adaptadores/http`, `compras_ia/servicio` y `compras_ia/adaptadores/http` (no compilan: `sesion`), y `shared/registro` (por aserción). El resto sigue en verde. Ninguna falla es ajena a la tarea.

Cantidad: 40 funciones de prueba nuevas en Go (más los ajustes en 19 archivos que ya existían) y 33 pruebas Vitest más 4 de Playwright en TypeScript.

### Firmas que fijan las pruebas (el plan no las define)
```go
// shared/sesion
type Dispositivo struct{ ID int64; Nombre, Tipo string }          // comparable
func NuevoToken() registro.Secreto                                 // 43 caracteres base64url, 32 bytes de crypto/rand
func HashToken(t registro.Secreto) string                          // SHA-256 en hex minúscula
func ConDispositivo(ctx context.Context, d Dispositivo) context.Context
func DispositivoDe(ctx context.Context) (Dispositivo, bool)        // clave de contexto propia (no string)
type Usuarios interface {                                          // lo cumple *usuarios.Servicio
    Dueno(ctx) (usuarios.Usuario, error)
    RequierePIN(ctx, usuarios.Solicitud) (usuarios.Autorizacion, error)
}
func NuevoServicio(b *db.Base, r reloj.Reloj, u Usuarios, a *auditoria.Servicio) *Servicio
type Emparejamiento struct{ Token registro.Secreto; Dispositivo Dispositivo; Reemparejado bool }
func (*Servicio) Emparejar(ctx, pin registro.Secreto) (Emparejamiento, error)
//   errores (errors.Is): usuarios.ErrPINIncorrecto | ErrFormatoPIN | ErrSinDueno | ErrPINSinConfigurar | ErrDispositivoNoDisponible
func (*Servicio) Verificar(ctx, token registro.Secreto) (Dispositivo, error) // ErrSinSesion; no escribe
func (*Servicio) MarcarUso(ctx, dispositivoID int64) error
var ErrSinSesion, ErrDispositivoNoDisponible error
const NombreCookie = "pos_sesion"
type Desconectador interface{ CerrarDispositivo(id int64) }        // lo cumple *tiemporeal.Difusor
type Verificador interface{ Verificar(ctx, registro.Secreto) (Dispositivo, error) }
func Rutas(s *Servicio, d Desconectador, logger *slog.Logger) servidor.Registrador // GET /api/sesion, POST /api/sesion/emparejar
func Exigir(v Verificador, h http.Handler, logger *slog.Logger) http.Handler
//   POST /api/sesion/emparejar exitoso: 2xx, Set-Cookie, sin token en el cuerpo; CerrarDispositivo(id) tras confirmar.
//   Error de emparejar: sin Set-Cookie y sin llamar a CerrarDispositivo.

// shared/tiemporeal
const TamanoCola = 16
const LimiteLectura = 1024
var ErrCerrado error
func NuevoDifusor() *Difusor
func (*Difusor) Registrar(dispositivoID int64, cerrar func()) (mensajes <-chan []byte, baja func(), err error)
//   cerrar: lo llama el difusor UNA vez al descartar (cola llena, CerrarDispositivo, Cerrar); baja: idempotente, no llama a cerrar.
func (*Difusor) Publicar(tipo string, datos any) error           // {"tipo":…,"datos":…}; no bloquea; error si datos no serializa
func (*Difusor) CerrarDispositivo(id int64)
func (*Difusor) Cerrar()                                         // idempotente; después Registrar → ErrCerrado
func (*Difusor) Cantidad() int
type Opciones struct{ IntervaloPing, EsperaPing time.Duration }  // cero → 25 s y 10 s
type Marcador interface{ MarcarUso(ctx context.Context, dispositivoID int64) error }
func Rutas(d *Difusor, m Marcador, version string, op Opciones, logger *slog.Logger) servidor.Registrador
//   GET /ws: dispositivo de sesion.DispositivoDe; MarcarUso ANTES de mandar hola; hola = {"tipo":"hola","version","dispositivo":{"id","nombre"}}

// shared/web
func Interfaz() fs.FS                                            // //go:embed all:interfaz, con interfaz/ como raíz
func Rutas(archivos fs.FS, addr string) servidor.Registrador     // addr real → connect-src 'self' ws://<addr>

// cmd/server (solo con -tags e2e)
func runE2ESemilla(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) error
//   PIN desde POS_E2E_PIN; POS_DIR_DATOS absoluta, sin "..", y que, resuelta con EvalSymlinks, quede bajo os.TempDir() (no igual a él).
```
```ts
// frontend/src/lib/reconexion.ts
export const ESPERA_BASE_MS = 500, ESPERA_TOPE_MS = 30_000, VARIACION = 0.2
export function crearEspera(op?: { base?: number; tope?: number; aleatorio?: () => number }): { siguiente(): number; reiniciar(): void }
//   espera = round(min(base·2^n, tope) · (0,8 + 0,2·aleatorio()))  → nunca pasa el tope
// frontend/src/lib/api.ts
export class ErrorApi extends Error { codigo: string; estado: number }
export const MENSAJE_SIN_CONEXION = 'Sin conexión con el sistema.', MENSAJE_GENERICO = 'Algo falló. Probá de nuevo.'
export function crearApi(op: { fetch: typeof fetch; alSinSesion?: () => void }): { pedir<T>(metodo, ruta, cuerpo?): Promise<T> }
// frontend/src/lib/ws.ts
export type EstadoConexion = 'conectando' | 'conectado' | 'sin_conexion' | 'no_emparejado'
export function crearConexion(op: { url; crearSocket; pedirSesion; espera; alEstado; alMensaje? }): { iniciar(); detener(); estado() }
```
Textos que asumen las specs de Playwright: etiqueta `PIN`, botón `Emparejar`, "La caja llega en la próxima versión", "Conectado", "Sin conexión con el sistema. Reintentando…", y los mensajes del backend "PIN incorrecto." y "El PIN tiene que tener de 4 a 8 números.".

### Notas para dev-backend / dev-frontend
1. **Dependencia:** hay que agregar `github.com/coder/websocket v1.8.15` a `go.mod` (`go get`). Sin eso no compilan `cmd/server` ni `tiemporeal`.
2. **`CloseRead` y mensaje grande:** con el prototipo hecho con `c.CloseRead(ctx)`, `TestWS_MensajeGrandeCierra` detectó que el manejador quedaba colgado: el cliente recibe el cierre, pero el servidor nunca da de baja la conexión, porque el mensaje que nadie lee retiene el lector y el saludo de cierre no termina. Lo resolvió leer con un bucle propio (`c.Read` con `SetReadLimit(1024)`, que cierra con 1009) y cancelar el contexto al salir. La prueba acepta 1008 o 1009.
3. **ReadTimeout:** en el prototipo, `http.NewResponseController(w).SetReadDeadline(time.Time{})` después de `Accept` alcanzó para pasar `TestWS_SobreviveReadTimeout`.
4. **Pruebas existentes de proceso:** `clienteAPI` ahora manda la cookie; `sembrarSesion(t, dir)` escribe el hash del token directamente en `dispositivo`, sin pasar por emparejar (solo para pruebas que no tratan la sesión).
5. **`llm-clave` y `dueno-pin`:** `TestLLMClave_*` ya cubren que sigan auditando con «Caja PC». Sin `sesion.ConDispositivo` en `llmclave.go`, fallan por "sin dispositivo".
6. **Playwright:** las specs comparten un solo backend y reemparejar invalida la cookie de los otros contextos, así que `playwright.config.ts` necesita `workers: 1` (sin `fullyParallel`). `offline.spec.ts` exige consola sin errores, y un `/favicon.ico` que dé 404 cuenta como error: conviene `<link rel="icon" href="data:,">` o un ícono en `assets/`.
7. **`make test-e2e`:** tiene que correr además `go test -tags e2e ./cmd/server -run E2ESemilla` (nota 5 del plan).

### Desvíos y ambigüedades del plan
| Tema | Qué hice | ¿Visible para el Dueño? |
| :--- | :--- | :--- |
| `TestWS_ReemparejarCortaConexion` | El plan la pone en `sesion/http_test.go`. La puse en `tiemporeal/ws_test.go` para no sumar `websocket` a las pruebas de `sesion`. En `sesion/http_test.go` queda cubierto con un `Desconectador` falso (`TestPostEmparejar_Cookie`). | no |
| Código de cierre de `TestWS_MensajeGrandeCierra` | El plan dice 1009. Con `CloseRead`, la librería cierra con 1008, así que acepto los dos (ver nota 2). | no |
| `TestCategorizacion_DispositivoDeLaSesion` | En `compras_ia`, la sugerencia no audita: lo que lleva dispositivo es la clave. La prueba usa `GuardarClave` y `BorrarClave` y conserva el nombre del plan. | no |
| `TestActor_DispositivoDeLaSesion` | La agregué en `productos_test.go`, con el helper `conCaja` en `ayudas_test.go`. "Error interno" quedó como cualquier error que no sea `*dominio.Error`. | no |
| Marca de redacción | El plan dice `[oculto]`, pero el filtro usa `registro.Redactado` = `[REDACTADO]`. Usé lo existente. | no |
| PIN de `e2e-semilla` | El plan no dice de dónde sale. Elegí la variable `POS_E2E_PIN`: no aparece en `ps`, como sí aparecería un argumento. | no |
| `e2e-semilla` con enlace simbólico | Agregué un caso que exige resolver los enlaces simbólicos (`EvalSymlinks`): un enlace dentro del temporal que apunta afuera se rechaza. Es más estricto que el plan. | no |
| `/api/sesion/emparejar` | Es pública solo como `POST` exacto. `GET` y `POST …/emparejar/` exigen sesión. | no |
| Playwright extra | Sumé `emparejar: otra pantalla que se empareja deja a la anterior sin sesión` (RN-21, de punta a punta). Si resulta inestable, se puede sacar. | no |
| Respuesta de `POST /api/sesion/emparejar` | El plan no fija ni estado ni cuerpo. Las pruebas aceptan cualquier 2xx y solo exigen que el token no aparezca en el cuerpo. | no |

### Desvíos de dev-backend (parte a)
| Tema | Qué hice | ¿Visible para el Dueño? |
| :--- | :--- | :--- |
| Lectura del `/ws` | Bucle propio con `c.Read` y `SetReadLimit(1024)` en vez de `CloseRead` (nota 2 de qa-pruebas): un mensaje grande cierra con 1009. Los mensajes chicos del cliente se descartan. | no |
| Origin en `/ws` | Además de `ProtegerOrigen` y del chequeo de `Accept` (que compara solo el host, no el esquema), el manejador exige `Origin` exacto `http://<Host>` si viene. Defensa extra; no cambia el contrato. | no |
| `Exigir` y rutas raras | Una ruta exige sesión si, tal cual o limpia con `path.Clean`, cae bajo `/api` o `/ws`. Las dos excepciones públicas se comparan exactas (método y ruta sin limpiar). | no |
| `ErrDispositivoNoDisponible` por HTTP | El plan no le da código: sale como `500 error_interno` (con log), como el resto de lo inesperado. Con «Caja PC» sembrada en 0001 no debería pasar. | no |
| Respuesta de `POST /api/sesion/emparejar` | `200 {"emparejado":true,"dispositivo":{"id","nombre","tipo"}}` (igual que `GET /api/sesion`), sin token. | no |
| `MarcarUso` | Actualiza solo `ultimo_uso` (no `updated_at`): no es un cambio de datos del maestro. | no |
| Catálogo e IA sin dispositivo | Error nuevo `ErrSinDispositivo` en cada servicio (no es `*dominio.Error`, sale 500). En la IA se controla antes de pedir el PIN. | no |
| Subcomando `e2e-semilla` | Se despacha por `subcomandoExtra`, definido en `semilla_e2e.go` (`//go:build e2e`) y en un stub `subcomandos.go` (`//go:build !e2e`), sin `init()`. El texto de uso no lo menciona. Además de `POS_DIR_DATOS`, exige que la carpeta de secretos también esté en el temporal. | no |
| Placeholder de la interfaz | Solo `web/interfaz/.gitkeep` (sin `index.html`): así `GET /` da el 503 del plan hasta que `make build` copie el build. `.gitignore` ignora el resto de la carpeta. | no |
| `Makefile` | No lo toqué (lo arma dev-frontend con Vitest/Playwright). Falta sumar a `test-e2e` `go test -tags e2e ./cmd/server -run E2ESemilla` (nota 7). | no |
| `duenopin.go` | `FijarPINDueno` ya recibe el dispositivo explícito: no hizo falta `ConDispositivo`. Solo `llm-clave` lo pone en el contexto. Helper nuevo `cajaPC` (id, nombre, tipo). | no |

### Versiones fijadas del frontend (exactas, `save-exact`, `pnpm-lock.yaml`)
Node 26.14.0 (`.node-version`, `engines` `>=26.14 <27`, `devEngines.runtime` con `onFail: download`), pnpm 12.25.1 (`packageManager`), svelte 5.59.2, vite 8.4.0, @sveltejs/vite-plugin-svelte 7.3.2, tailwindcss y @tailwindcss/vite 4.3.5, vitest 5.1.2, @playwright/test 1.65.2 (Chromium headless shell 159.0.8154.6), typescript 6.0.3, svelte-check 4.7.9, eslint 10.16.0, @eslint/js 10.0.1, typescript-eslint 8.74.0, eslint-plugin-svelte 3.24.1, svelte-eslint-parser 1.13.0, globals 17.15.0, @types/node 26.6.11. Peers verificados con `npm view … peerDependencies engines` (coinciden con la tabla del plan).

### Desvíos de dev-frontend (parte a)
| Tema | Qué hice | ¿Visible para el Dueño? |
| :--- | :--- | :--- |
| Node | La PC de desarrollo tiene `/usr/bin/node` 22 primero en el `PATH`. En vez de depender del `PATH`, `package.json` declara `devEngines.runtime` (Node 26.14.0, `onFail: download`): `pnpm run`/`pnpm exec` usan esa versión. `.npmrc` con `engine-strict=true` y `save-exact=true`. | no |
| `pnpm-workspace.yaml` | pnpm 12 tiene una edad mínima de publicación por defecto; al instalar agregó `minimumReleaseAgeExclude` para `@playwright/test`, `playwright`, `playwright-core` 1.65.2 y `globals` 17.15.0 (publicados hace poco). Queda versionado: sin eso `--frozen-lockfile` frena. | no |
| Copia al binario | `frontend/scripts/copiar-interfaz.sh` (borra todo menos `.gitkeep` y copia `dist/`). Lo usan `make build-frontend` y `e2e/servidor.sh`. | no |
| `make dev` | El backend de antes pasa a `make dev-backend`; `make dev` corre `dev-backend` en segundo plano y Vite adelante, con `trap 'kill 0'`. | sí (comando) |
| `make lint` | Suma `go vet` y `staticcheck` con `-tags e2e ./cmd/server` (el archivo de semilla no se analizaba). svelte-check con `--fail-on-warnings`. | no |
| `test`/`lint`/`test-e2e` sin `node_modules` | Fallan con "Faltan las dependencias del frontend: corré make frontend-deps". | no |
| Indicador | Estados: "Conectado", "Conectando…" (solo antes de la primera conexión), "Sin conexión con el sistema. Reintentando…" (también mientras reintenta después de un corte, para que no parpadee). Si la carga inicial de `GET /api/sesion` falla, se muestra el mismo aviso y se reintenta con la espera creciente. | sí |
| Emparejar | Textos: título "Emparejar esta pantalla", "Ingresá el PIN del Dueño para usar esta pantalla como caja.", etiqueta "PIN", botón "Emparejar". No valida el PIN en el cliente: muestra el mensaje del backend y vacía el campo. | sí |
| Favicon | `<link rel="icon" href="data:,">` (CSP `img-src data:`): sin 404 en consola. | no |
| Enrutado por hash | No hace falta en (a): las pantallas de prueba (`#/prueba-ram`, `#/prueba-teclas`) son de la parte (b). | no |
| `WebSocket` del navegador | Se pasa a `SocketMinimo` con un `as unknown as` (solo tipos: sus manejadores reciben eventos más ricos). | no |
| Pendiente para (b) | `CLAUDE.md` ("Hasta T-PC1-08 no existe el frontend", versiones), `CHANGELOG`, README y ADR 0010 quedan para la parte (b), como dice el plan. | — |

## Parte (b): teclas, pantallas de prueba y medición

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-12-01 | qa-pruebas | Pruebas rojas de la parte (b), **sin código de producción**. Validadas contra un prototipo descartable en el scratchpad (copia del repo, fuera del árbol): Vitest 397/397, Playwright 9/9 (las 4 de (a) + 5 nuevas) y `medir-ram_test.sh` 9/9 en verde; `tsc`, eslint y guardarraíles sin nada. Contraprueba: sin `instalarBloqueo()` en `main.ts` del prototipo, fallan las 2 specs de cancelación (F5/Ctrl+R y clic derecho/Ctrl+rueda). El prototipo no queda en el repo. |
| 2026-12-01 | dev-frontend | Parte (b) implementada: `teclado/{teclasVerificar,bloqueo,instalar}.ts`, `lib/ticketSimulado.ts`, `stores/ruta.svelte.ts` (enrutado por hash), `views/PruebaRam.svelte` y `views/PruebaTeclas.svelte`, `instalarBloqueo()` en `main.ts`, enlaces a las pruebas en Inicio; `scripts/interfaz/{medir-ram,kiosco,paquete}.sh`; `frontend/src-tauri/` (Tauri 2.13.0 / tauri-build 2.8.0, `Cargo.lock`, íconos generados) y `@tauri-apps/cli` 2.13.0 + script `tauri`; `Makefile` (`medir-ram_test.sh` en `test`, `build-tauri`, `paquete-medicion`); ADR 0001 (tablas en blanco, 66 teclas en el orden de `TECLAS`, verificado con un script) y 0010; índice de decisiones; `CLAUDE.md` y adaptadores regenerados. Rojo → verde: Vitest 397/397, Playwright 9/9, `medir-ram_test.sh` 9/9, `make test`, `make lint`, `make test-e2e`, `make build`, `make paquete-medicion` y `make agentes-check` en verde. Tauri: `cargo build` y `pnpm tauri build --debug --bundles deb` compilan en esta PC (Arch, Rust 1.99.1, WebKitGTK 2.54.1); no se ejecutó la ventana ni se armó el AppImage. `medir-ram.sh` probado además contra `/proc` real con un `pos-server` (búsqueda automática del backend). No toqué ninguna prueba. |

### Pruebas en rojo (antes de implementar)
| Archivo | Pruebas | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `frontend/src/teclado/teclasVerificar.test.ts` | lista completa contra la sección 5 escrita a mano (`it.each` por tecla), RNF-16 explícitas, extras solo `bloqueada`, eliminadas de StarPOS ausentes, sin repetidos, `identificar` (cada tecla, Bloq Mayús, `*` con Shift, letra vs Alt/Ctrl+letra, ajenas → null), gestos | `Cannot find module './teclasVerificar'` | ✅ |
| `frontend/src/teclado/bloqueo.test.ts` | `decidir`: bloquear F1–F12, Alt solo, Alt+letra/dígito, Ctrl+R/W/Q/P/F/S/O/N/T/L/U/H/J/D/G/+/-/0, Ctrl+Shift+I/J/C, Ctrl+F5, Shift+F10; dejar letras (con y sin Shift, Bloq Mayús), dígitos, `*`, `,`, `.`, Enter, Esc, Backspace, Supr, flechas, Espacio, Ctrl+C/V/X/A; Tab "a confirmar"; coherencia con `TECLAS` | `Cannot find module './bloqueo'` | ✅ |
| `frontend/src/teclado/instalar.test.ts` | captura en los 6 tipos, `wheel` con `passive: false`, `preventDefault` sin `stopPropagation`, Keyboard Lock (existe / rechaza / tira / no existe), desinstalar idempotente + `unlock` | `Cannot find module './instalar'` | ✅ |
| `frontend/src/lib/ticketSimulado.test.ts` | 50 ítems 1…50, destacado 50, textos `$ 1.234,50`, sin números de dinero, fijo, `agregarItem` sin mutar (51, 55) | `Cannot find module './ticketSimulado'` | ✅ |
| `frontend/e2e/teclas.spec.ts` | `teclas: llegan a la página`, `…última tecla…`, `…F5 y Ctrl+R cancelados…`, `…clic derecho y Ctrl+rueda cancelados` | no carga: `Cannot find module …/src/teclado/teclasVerificar` | ✅ |
| `frontend/e2e/prueba-ram.spec.ts` | `prueba-ram: 50 ítems y WS` (+ con NumpadAdd y con Shift+Equal) | no carga: `Cannot find module …/src/lib/ticketSimulado` | ✅ |
| `scripts/interfaz/medir-ram_test.sh` + `testdata/interfaz/proc/{reposo,caja}/` | sin reposo → error; reposo; kiosco y tauri (árbol de 3 con nieto y trampa de prefijo `2000`/`20000`); un solo proceso; opción y PIDs inexistentes; testdata intacto | `FALLA no existe scripts/interfaz/medir-ram.sh` (rc 1) | ✅ |

`pnpm exec vitest run` en el árbol real: 4 archivos fallan al importar (los 4 nuevos), los 33 de (a) siguen en verde.

### Contratos que fijan las pruebas (el plan no los define)
```ts
// teclado/teclasVerificar.ts
export type GrupoTecla = 'seccion5' | 'modal' | 'panel' | 'bloqueada'
export interface TeclaVerificar { id: string; tecla: string /* KeyboardEvent.key, letras en minúscula */; alt: boolean; ctrl: boolean; shift: boolean; descripcion: string; grupo: GrupoTecla }
export interface GestoVerificar { id: string; descripcion: string } // pellizcar, deslizar-volver, toque-largo, teclado-en-pantalla, clic-derecho
export const TECLAS: readonly TeclaVerificar[]; export const GESTOS: readonly GestoVerificar[]
export function identificar(ev: { key; altKey; ctrlKey; shiftKey; metaKey }): string | null
// teclado/bloqueo.ts
export function decidir(t: { key; altKey; ctrlKey; shiftKey; metaKey }): 'bloquear' | 'dejar'
// teclado/instalar.ts
export function instalarBloqueo(op?: { destino?: DestinoEventos /* window */; teclado?: TecladoBloqueable | null /* navigator.keyboard */ }): () => void
// lib/ticketSimulado.ts
export const ITEMS_INICIALES = 50
export function ticketInicial(): { items: readonly { n; descripcion; cantidad; importe }[]; total: string; destacado: number }
export function agregarItem(t): /* nuevo ticket, no muta */
```
Pantallas (atributos que leen las specs): `PruebaTeclas` → título "Verificación de teclas", `[data-tecla=<id>]` con `data-estado="pendiente|recibida"`, `[data-gesto=<id>]`, `data-testid="ultima-tecla"` (key, code, modificadores). `PruebaRam` → `[data-item=<n>]`, `data-destacado="true"` en una sola fila, `data-testid="total"`, `data-testid="tiempo-pintado"` con "`<n> ms`", indicador "Conectado"; la tecla `+` (key `+`, numérico o Shift+=) agrega.

`medir-ram.sh`: `PROC_DIR` (por defecto `/proc`), `POS_MEDICION_DIR` (donde `reposo` guarda MemAvailable para las corridas siguientes), `POS_PID_BACKEND` y `POS_PID_INTERFAZ`. Filas: `| reposo | <MemTotal MB> | <MemAvailable MB> |` y `| <opción> | <backend RSS> | <backend PSS> | <interfaz PSS> | <procesos> | <total> | <x,y %> |` (MB = kB/1024; total = RSS backend + PSS interfaz; % contra MemAvailable del reposo, un decimal con coma).

### Notas para dev-frontend (parte b)
1. **`make test`** tiene que correr además `bash scripts/interfaz/medir-ram_test.sh` (el plan dice "lo corre make test"; el `Makefile` es de dev).
2. Las specs de Playwright importan `src/teclado/teclasVerificar.ts` y `src/lib/ticketSimulado.ts`: que no dependan de Svelte ni del DOM.
3. `teclas: llegan a la página` pasa aunque no haya bloqueo: las teclas de Playwright no disparan los atajos del navegador. Lo que prueba el bloqueo son las dos specs de cancelación (con un oyente en burbuja que mira `defaultPrevented`).
4. En `PruebaTeclas`, que ningún botón tenga el foco: si no, `Enter` y `Espacio` lo activan.

### Desvíos y ambigüedades (parte b)
| Tema | Qué hice | ¿Visible para el Dueño? |
| :--- | :--- | :--- |
| Lista de CP-46 | Incluí `0`–`9`, `*`, `,`, `.` y `Enter` (campo de código de la sección 5) además de lo que nombra el plan. En bloqueadas, lo del hueco 4a: `Ctrl+R`, `F12`, `Alt` solo, `Ctrl+W/Q/P/F/+/-` (F5 y F7 ya están como teclas del modal). Se admiten extras solo si son `bloqueada`. | sí (tabla del ADR) |
| `Espacio`, `Ctrl+C/V/X/A`, `Backspace` | "dejar", como asume la nota 4. `Tab`: "dejar", en una prueba aparte marcada "a confirmar". | no |
| Ctrl+= (zoom en teclado de EE. UU.) | No lo exijo: el plan nombra `Ctrl++`. Si el teclado del local es de EE. UU., habría que sumarlo. | no |
| Keyboard Lock `unlock()` | Al desinstalar se llama `unlock()` si existe (el plan solo dice "devuelve una función que desinstala"). | no |
| `wheel` con `passive: false` | Lo exijo: sin eso Chromium ignora el `preventDefault` del zoom con Ctrl+rueda en `window`. | no |
| PIDs en `medir-ram.sh` | El plan no dice cómo encuentra los procesos. La prueba los pasa por `POS_PID_BACKEND` y `POS_PID_INTERFAZ`; la búsqueda automática (si se hace) queda sin prueba. | sí (cómo se corre) |
| Formato de la fila de medición | Lo fijé yo (columnas, MB enteros, "5,9 %"); el ADR 0001 tiene que usar las mismas columnas. | sí (ADR) |
| `#/prueba-teclas` y `#/prueba-ram` con sesión | Las specs emparejan antes; no exigen que sin sesión se vean ni que no se vean. | no |

### Desvíos de dev-frontend (parte b)
| Tema | Qué hice | ¿Visible para el Dueño? |
| :--- | :--- | :--- |
| Total del ticket simulado | Texto fijo calculado a mano para los 50 ítems (`$ 86.748,50`, 12 productos que se repiten). Al agregar con `+` **no** se recalcula: sumar y formatear sería aritmética de dinero en el cliente, y el formato con vectores compartidos es de T-PC1-10. | sí (pantalla de prueba) |
| Bloqueo de `Ctrl` | Lista blanca en vez de lista negra: con `Ctrl` se bloquea todo salvo `C/V/X/A/Z/Y`, `←/→/Inicio/Fin/Retroceso/Supr` y `Ctrl` solo; así quedan cubiertos también `Ctrl+B/K/E/Tab/RePág…` sin listarlos. `Ctrl+Shift+I/J/C` se bloquean. | no |
| Bloqueo de `Alt` y `Meta` | Cualquier combinación con `Alt` (incluye `Alt+←/→`, volver/avanzar) y con `Meta` se cancela; también `Browser*` y `ContextMenu`. `AltGraph` se deja (en Linux escribe `@`, `#`…). | no |
| `identificar` | `Shift` no cuenta en teclas que escriben un carácter (letras, `*`, `+`); sí en las demás (`Shift+F10` no es `F10`). Con `Meta` → `null`. | no |
| `PruebaTeclas` | Botones y enlaces con `tabindex="-1"` y `blur()` al tocarlos (nota 4 de qa). Botón "Empezar de nuevo" (no se puede recargar: F5 está bloqueada). Contador "Faltan N de 66". | sí |
| Enlaces en Inicio | "Prueba de memoria" y "Prueba de teclas" debajo del texto de Inicio, para que el Dueño llegue sin escribir el hash. | sí |
| Búsqueda automática de PIDs | Backend: proceso `pos-server`. Kiosco: `kiosco.pid` que guarda `kiosco.sh` en `POS_MEDICION_DIR`, si no el Chromium raíz (`chromium`/`chrome` cuyo padre no lo es). Tauri: proceso `pos-caja`. Si hay más de uno o ninguno, error que dice qué variable pasar. Sin prueba automática (ver desvío de qa). | sí (cómo se corre) |
| `medir-ram.sh` extra | Imprime un encabezado antes de cada fila, suma las filas a `POS_MEDICION_DIR/filas.md` (por defecto `~/pos-medicion`) y avisa por stderr si el backend pasa 100 MB o el total pasa el 50 %. Un proceso que termina entre medio se saltea. | sí |
| `kiosco.sh` | Además de las banderas del plan: `--no-default-browser-check` y `--password-store=basic` (que no salte el llavero del escritorio). Perfil en `POS_KIOSCO_PERFIL` (por defecto `~/.local/share/pos/kiosco`, `0700`), ejecutable en `POS_CHROMIUM` o se busca `chromium`, `chromium-browser`, `google-chrome`. URL fija `http://127.0.0.1:7070/`. | no |
| Tauri | `productName`/binario `pos-caja`, `identifier` `ar.pos.caja`, ventana `caja` con `fullscreen`, sin decoraciones, `resizable: false`, `zoomHotkeysEnabled: false`, `csp: null` (la CSP la pone el backend); `devUrl` y `frontendDist` = `http://127.0.0.1:7070`. `capabilities/caja.json` con `permissions: []`. Íconos PNG generados (cuadrado claro sobre azul), sin `.ico`/`.icns`. `src-tauri/.gitignore` ignora `target/` y `gen/schemas/`. Perfil release con LTO y `strip`. El bundle `.deb` baja un plugin de GStreamer de GitHub al empaquetar (comportamiento de tauri-bundler): `make build-tauri` necesita internet. | no |
| `make build-tauri` | Objetivo nuevo (el plan lo nombra en "Makefile" pero no en la tabla de archivos). `paquete-medicion` toma el `.deb`/AppImage de `target/release/bundle/` si existen; si no, avisa y arma el paquete solo para el kiosco. | sí (comando) |
| LEEME del paquete | Incluye crear `datos/secretos` con `0700` (sin eso el backend no arranca) y `dueno-pin` la primera vez. | sí |
| README | No hay `README.md` en la raíz; actualicé el índice `docs/decisiones/README.md` (0001 propuesta, 0010 aceptada). No creé un README raíz. | no |
| `CLAUDE.md` | Versiones del frontend, Tauri y `coder/websocket` v1.8.15; la línea "Hasta T-PC1-08…" pasa a explicar `frontend-deps`, `dev`, `test`, `lint` y `paquete-medicion`; `make lint` nombra `svelte-check`. | no |
| Sin tocar | `docs/analisis-funcional.md` y `CHANGELOG.md` (los hace el documentador). | — |


## Revisión ronda 1: correcciones de backend (ítems 5 a 9)
| # | Qué hice | Prueba | ¿Visible para el Dueño? |
| :-: | :--- | :--- | :--- |
| 5 | `sesion.Servicio.MarcarUso` filtra `activo = 1 AND deleted_at IS NULL`; con 0 filas devuelve `ErrSinSesion` (no toca `ultimo_uso`). | `TestMarcarUso_SoloDispositivoActivo` (inactivo, dado de baja, inexistente) | no |
| 6 | `leerCajaPC` pasa a ser `sesion.CajaPC(ctx, q db.Ejecutor)` exportada (nombre «Caja PC», tipo `CAJA`, activa, sin baja). `cajaPC` de `cmd/server/duenopin.go` (usada por `dueno-pin`, `llm-clave` y `e2e-semilla`) la llama; se borra la constante `nombreCajaPC` de `cmd/server`. Si la caja está inactiva, los comandos de terminal ahora fallan con `ErrDispositivoNoDisponible` en vez de seguir. | cubierta por las existentes | no |
| 7 | `/ws`: `Registrar` en el difusor → re-verifica la cookie con `Verificar` (mismo dispositivo) → `MarcarUso` → `hola`. Si el token ya no vale (o `MarcarUso` da `ErrSinSesion`) cierra con 1008 y se da de baja (defer). La interfaz `Marcador` pasa a `Sesiones` (`Verificar` + `MarcarUso`); `main.go` sigue pasando `*sesion.Servicio`. Desvío de orden: `MarcarUso` ahora va después de `Registrar` (antes iba antes); sigue antes de `hola`, como fija la prueba. | `TestWS_ReemparejoEnCarreraCierra1008` (envoltorio que reempareja justo antes de la re-verificación, sin `CerrarDispositivo`) | no |
| 8 | CSP: se suman `base-uri 'none'; form-action 'self'`. Prueba (`cspQuiero`) y ADR 0010 (solo la línea de la CSP) actualizados. El plan (`02-plan.md`) queda con la CSP vieja: no lo edito. | `TestWeb_IndexYAssets` | no |
| 9 | `e2e-semilla`: `bajoTemporal(ruta, dirProduccion)` además rechaza rutas iguales o bajo `config.DirDatosProduccion` (cruda y con enlaces resueltos; cubre `TMPDIR` apuntado ahí). Nueva `datosE2E` para `POS_DIR_DATOS`: exige además que el último segmento (crudo y resuelto) empiece con `pos-e2e`. Los secretos siguen con `bajoTemporal`. `frontend/e2e/servidor.sh` pasa de `$tmp/datos` a `$tmp/pos-e2e-datos`. | `TestE2ESemilla_ExigeNombrePosE2E`, `TestE2ESemilla_NoBajoProduccion` (producción inyectada); las existentes usan el nuevo `envE2E` | no |

Verificación: `go vet` y `staticcheck` con y sin `-tags e2e` limpios; `go test -race ./...` y `go test -race -tags e2e ./cmd/server` en verde. Prueba manual: binario `-tags e2e` + `e2e-semilla` con el diseño de `servidor.sh` (`pos-e2e-datos`) fija el PIN; con `.../datos` se niega.

## Revisión ronda 1: correcciones de frontend y ADR (ítems 1 a 4 y 10)
| # | Qué hice | Prueba | ¿Visible para el Dueño? |
| :-: | :--- | :--- | :--- |
| 1 | Nuevo `frontend/src/lib/proxyOrigen.ts` (`origenParaBackend`, `ajustarOrigen`): en `proxyReq` y `proxyReqWs` el proxy de Vite reescribe `Origin` a `http://127.0.0.1:7070` solo si falta o es exactamente `http://127.0.0.1:5173`; cualquier otro (también vacío, `null` o repetido) pasa tal cual y el backend da 403. `vite.config.ts` lo importa con extensión `.ts` (Vite avisaba por el cargador nativo), así que `tsconfig.json` suma `allowImportingTsExtensions` (ya tenía `noEmit`). | `src/lib/proxyOrigen.test.ts` (`http://evil` queda intacto, variantes de 5173, sin Origin) | no |
| 2 | `bloqueo.ts`: con `Ctrl+Shift` se bloquea todo salvo flechas (las cuatro), `Inicio`, `Fin`, `V` y las modificadoras solas. Reemplaza la lista `Ctrl+Shift+I/J/C`. | `bloqueo.test.ts`: suma a bloquear `Ctrl+Shift+Supr/Retroceso`, `Ctrl+Shift`+cada letra salvo V, `Ctrl+Shift+RePág/AvPág/+/Tab`, `Ctrl+Tab`, `Ctrl+0`…`9`, `Ctrl+=`; a dejar `Ctrl+Shift`+flechas/Inicio/Fin/V. Ninguna existente se relajó. Playwright: `Ctrl+Shift+Supr`, `Ctrl+Tab`, `Ctrl+L` llegan cancelados. | no |
| 3 | `teclasVerificar.ts`: grupo `bloqueada` suma, en este orden, `Ctrl+Tab`, `Ctrl+1`…`Ctrl+9`, `Ctrl+0`, `Ctrl+L`, `Ctrl+T`, `Ctrl+N`, `Ctrl+U`, `Ctrl+Shift+Supr`, `Shift+F10` (el ayudante `teclas()` acepta `shift`). Lista: 66 → **83** (la pantalla muestra "Faltan N de 83"). Tabla del ADR 0001 con las mismas filas y orden. | `teclasVerificar.test.ts` (lista a mano, grupo, `identificar`); Playwright "llegan a la página" las recorre todas | sí (tabla del ADR y pantalla) |
| 4 | `PruebaTeclas`: `IndicadorConexion` en el encabezado. `Emparejar`: si el pedido no llega (`ErrorApi` `sin_conexion`) muestra "Sin conexión con el sistema." en forma explícita (antes salía igual por `e.message`, sin prueba). Un 5xx sin cuerpo JSON (proxy de Vite con el backend caído) sigue mostrando "Algo falló. Probá de nuevo.", como fija `api.test.ts`. | Playwright `emparejar: sin conexión con el sistema` (pedido abortado → aviso, sin cookie; al volver, empareja); `teclas.spec.ts` exige "Conectado" en el encabezado | sí |
| 10 | ADR 0001: bloqueo actualizado (`Ctrl+Shift`, `Shift+F10`), apartado "Fuera del alcance" (`Alt+F4`/`Alt+Tab`/`Super` a T-PC1-26; `Tab` abierta; `Ctrl+=` bloqueada pero fuera de la lista; `AltGr`/`altKey` en otros teclados de PC y Android), consecuencia de `--password-store=basic` con el token en disco protegido solo por el perfil `0700` (riesgo aceptado, T-PC1-26). ADR 0010: cookie sin separar por puerto (sin `__Host-` por no tener `Secure`), token en disco (riesgo aceptado) y el proxy de Vite que ya no reescribe cualquier `Origin`. | — | sí (ADR) |

Sin tocar: `docs/analisis-funcional.md`, `CHANGELOG.md`, `02-plan.md`.
