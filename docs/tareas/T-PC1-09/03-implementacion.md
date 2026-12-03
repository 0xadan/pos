# Implementación — T-PC1-09

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-12-02 | qa-pruebas | Pruebas del «Plan de pruebas» de `02-plan.md`, **sin código de producción** (ni esqueletos ni stubs en el repo). Las validé contra un prototipo descartable armado fuera del árbol, en el scratchpad: migración `0005`, dominio, servicio, adaptadores `sqlite`/`falso`/`http`, cableado en `cmd/server` y `dinero.ts`/`turno.ts`/`turno.svelte.ts`/`caja.ts`. Con ese prototipo quedó todo en verde: `go test` de `migrations`, `internal/contabilidad/...` (servicio también con `-race`) y de las pruebas nuevas de `cmd/server`, Vitest de los 4 archivos nuevos (115 pruebas), `svelte-check --fail-on-warnings` y eslint. Así, en el árbol real las pruebas fallan **solo** porque falta el código. El prototipo no queda en el repo. |
| 2026-12-02 | dev-backend | Backend implementado: migración `0005_caja_turno.sql`, `contabilidad/{dominio,servicio,adaptadores/{sqlite,falso,http}}` y cableado en `cmd/server` (`inicio.go`, `main.go`). Sin tocar pruebas, `frontend/` ni el documento maestro. `go test ./...` en verde; `-race` en `contabilidad/...`, `cmd/server` y `migrations` en verde; `go vet`, `staticcheck` (también `-tags e2e`), `gofmt` y build sin CGO limpios. |
| 2026-12-02 | dev-frontend | Frontend implementado: `lib/dinero.ts`, `lib/turno.ts`, `stores/turno.svelte.ts`, `teclado/caja.ts`, `views/CajaPC.svelte` (`git mv` de `Inicio.svelte`), `components/ModalFondoFijo.svelte` y `App.svelte`. Sin tocar pruebas, `backend/` ni el documento maestro; sin dependencias nuevas. `make test`, `make lint` y `make test-e2e` en verde (e2e corrido 3 veces seguidas: 17/17 cada vez). |

## Pruebas en rojo (antes de implementar)
| Archivo | Pruebas | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `backend/migrations/caja_test.go` (nuevo) | `TestCaja0005_MigracionesAnterioresIntactas`, `_FondoFijoLimites`, `_EstadoYColumnasDeCierre`, `_UnSoloTurnoAbierto`, `_SoloAgregado`, `_MasUsadoSoloAgregado`, `_FKUsuarioYDispositivo`, `_FormatoDeFecha` | falta `0005_caja_turno.sql` / `no such table: caja_turno` (los casos que esperan rechazo pasan hoy por la misma causa; los que esperan aceptación fallan) | ✅ |
| `backend/migrations/esquema_test.go` (modif.) | `TestEsquema_TablasStrict`, `TestEsquema_Columnas` (suma `caja_turno` y `caja_turno_mas_usado`) | aserción: faltan las dos tablas y sus columnas | ✅ |
| `backend/migrations/reemplazo_test.go` (modif.) | `TestEsquema_ReemplazoBloqueadoSinRecursiveTriggers` (suma las dos tablas) | `no such table: caja_turno` | ✅ |
| `backend/migrations/esquema_test.go` | `TestEmbebidas_Integridad` | **Sigue en verde** (sin cambios); controla 0001–0004 intactas junto con `sha0004` en `caja_test.go` | — |
| `backend/internal/contabilidad/dominio/{turno,mas_usados,errores}_test.go` (+ `ayudas_test.go`) | `TestValidarFondoFijo_RF20`, `TestEstadoTurno_Valores`, `TestMasUsados_RankingPorTicketsDistintos_RF63`, `_Desempate_RF63`, `_Elegibles_OpcionC`, `_Cortes_RF63`, `_Relleno_RF28_RF59`, `_PosicionesConsecutivas`, `TestErrores_Mensajes` | build failed: `no non-test Go files` en `contabilidad/dominio` | ✅ |
| `backend/internal/contabilidad/servicio/{turno,servicio}_test.go` (+ `ayudas_test.go`) | `TestAbrirTurno_CreaAbiertoYAudita_A2`, `_FondoCero_C4`, `_FondoTope`, `_FondoInvalidoNoEscribe`, `_YaAbierto`, `_Concurrente`, `_RollbackSiFallanVentas`, `_RollbackSiFallaAuditoria`, `_SinDuenoConPIN`, `_SinDispositivoEnContexto`, `_VentanaMovil_C6`, `TestMasUsados_SoloAlAbrir_A3`, `_RecalculaEnLaSiguienteApertura_A3`, `_ElegiblesDesdeLaBase_OpcionC`, `_SinTurno`, `TestTurnoAbierto_SinTurnoYConTurno`, `TestExigirTurnoAbierto_A1`, `TestNuevo_MasUsadosInvalido`, `TestAcciones_IncluyeTurnoAbierto` | setup failed: no existen `contabilidad/servicio`, `…/adaptadores/sqlite` ni `…/adaptadores/falso` | ✅ |
| `backend/internal/contabilidad/adaptadores/http/turno_test.go` | `TestGetTurno_Nulo`, `TestPostApertura_201`, `_DatosInvalidos` (15 casos), `_Bordes`, `_YaAbierta`, `_FaltaDueno`, `TestGetMasUsados_SinTurno`, `_Forma`, `TestRutasCaja_SinSesion`, `_OrigenAjeno`, `_MetodoIncorrecto` | setup failed: no existe el paquete (ni `falso`) | ✅ |
| `backend/cmd/server/caja_test.go` (nuevo) | `TestRun_RutasCajaMontadas` | aserción: `GET/POST /api/caja/turno*` → 404 (rutas no montadas) | ✅ |
|  | `TestRun_MasUsadosConfigInvalida` | aserción: con `cantidad 0` o `dias 0` el servidor **arranca**. El caso `dias -1` ya pasa: `flags.Cargar` rechaza negativos y el mensaje dice `mas_usados.dias` | ✅ |
|  | `TestRun_TurnoSobreviveReinicio` | aserción: `POST apertura` → 404 | ✅ |
|  | `TestVentasRecientes_PendienteT_PC1_10` | aserción: «cmd/server no cablea el módulo contabilidad» | ✅ |
| `backend/internal/modulos_test.go` (modif.) | `TestContabilidad_DominioSinInfraestructura`, `TestContabilidad_NoImportaCatalogo` | aserción: «contabilidad/dominio no tiene código Go»; «falta contabilidad/servicio/turno.go» | ✅ |
| `testdata/dinero/parseo.json` (nuevo) + `backend/internal/shared/dinero/parseo_test.go` (modif.) | `TestParsearCentavos_VectoresCompartidos` (27 vectores) | **Ya pasa por diseño**: `dinero.ParsearCentavos` existe desde T-PC1-06 y los vectores son solo los casos en que Go y TS coinciden. Es el contrato que tiene que cumplir el frontend | — |
| `frontend/src/lib/dinero.test.ts` | `parsearCentavos: vectores compartidos`, `…: rechazos propios del frontend`, `formatearPantalla: vectores de formato.json` | `Cannot find module './dinero'` | ✅ |
| `frontend/src/lib/turno.test.ts` | `turno: GET nulo y abierto`, `turno: POST manda {"fondo_fijo_centavos":2000000} entero`, `turno: errores con código y mensaje del backend` (incluye «un error de red no reintenta el POST») | `Cannot find module './turno'` | ✅ |
| `frontend/src/stores/turno.svelte.test.ts` | `turno store: carga`, `turno store: recarga al reconectar`, `turno store: abrir` | `Cannot find module './turno.svelte'` | ✅ |
| `frontend/src/teclado/caja.test.ts` | `accionCaja: F abre sin turno`, `accionCaja: F ignorada`, `accionCaja: modal` | `Cannot find module './caja'` | ✅ |
| `frontend/e2e/caja-apertura.spec.ts` (nuevo) | `caja: sin turno ofrece F`, `caja: F en prueba-teclas no abre el modal`, `caja: Esc cancela`, `caja: importe ilegible`, `caja: abre con $20.000`, `caja: otra pestaña recibe 409`, `caja: Más usados al abrir` | la primera falla en `abrirEmparejada`: no aparece el `heading "Caja"`; las otras 6 no corren (modo serial) | ✅ |
| `frontend/e2e/ayudas.ts`, `emparejar.spec.ts` (modif.) y specs `teclas`, `conexion`, `offline`, `prueba-ram` (sin cambios) | regresión con `abrirEmparejada` → `tituloCaja` | mismo motivo: no existe `CajaPC.svelte` con el título «Caja». Corrí `caja-apertura`, `emparejar` y `teclas`: 7 fallan por eso, 1 pasa (`emparejar: otra pantalla…`, no mira el título) y 6 no corren | ✅ |

Resultado en el árbol real:
- `go test ./...`: fallan `migrations`, `internal` (modulos), `cmd/server` (4 pruebas nuevas) y los 3 paquetes nuevos de `contabilidad` (no compilan). Todo lo demás sigue en verde.
- Vitest: 4 archivos fallan (módulo inexistente); los 8 que ya había siguen en verde (498 pruebas).
- `make lint` también va a fallar hasta que exista el código: `go vet` en paquetes con solo pruebas y `svelte-check` por los imports.

Cantidad: 51 funciones de prueba Go nuevas, más 3 que se suman a archivos existentes y ajustes en 2 pruebas de esquema; 4 archivos Vitest (115 pruebas al ejecutarse) y 7 pruebas de Playwright.

## Firmas y API que fijan las pruebas

Los contratos están copiados en la cabecera de cada `ayudas_test.go` / `*.test.ts` / `caja-apertura.spec.ts`. Resumen para los dev:

### Backend
```go
// migración backend/migrations/0005_caja_turno.sql
// caja_turno(id INTEGER PK, usuario_id INTEGER NN FK, dispositivo_id INTEGER NN FK, estado TEXT NN
//   ('ABIERTO'|'CERRADO'), fondo_fijo_centavos INTEGER NN 0..10000000000, esperado_efectivo_centavos,
//   contado_efectivo_centavos, diferencia_centavos INTEGER NULL, apertura TEXT NN, cierre TEXT NULL,
//   created_at TEXT NN) STRICT — fechas con CHECK GLOB del formato único.
//   ABIERTO ⇒ las 4 de cierre NULL; CERRADO ⇒ cierre NOT NULL; contado y diferencia juntas.
//   Índice único parcial caja_turno_un_abierto (estado) WHERE estado = 'ABIERTO'.
//   Triggers: DELETE e INSERT OR REPLACE/REPLACE/UPSERT con mensaje "… solo agregado"; UPDATE de
//   id, usuario_id, dispositivo_id, fondo_fijo_centavos, apertura, created_at rechazado; CERRADO final.
// caja_turno_mas_usado(turno_id INTEGER FK, posicion INTEGER >= 1, producto_id INTEGER NN FK,
//   created_at TEXT NN) STRICT, PK (turno_id, posicion), UNIQUE (turno_id, producto_id);
//   DELETE/UPDATE/REPLACE rechazados con "… solo agregado".

// contabilidad/dominio (sin infraestructura: ni db, ni auditoria, ni servidor, ni sesion, ni os)
type Error struct{ Codigo, Mensaje string }                    // Error() no vacío
var ErrFondoInvalido = &Error{"datos_invalidos", "El fondo fijo tiene que ser un importe entre $0 y $100.000.000."}
var ErrTurnoAbierto  = &Error{"turno_abierto", "La caja ya está abierta."}
var ErrSinTurno      = &Error{"sin_turno", "Abrí la caja con F antes de vender."}
var ErrFaltaDueno    = &Error{"falta_dueno", "Primero configurá el PIN del Dueño."}
const FondoFijoMaximo dinero.Centavos = dinero.MaxImporteCentavos // 10_000_000_000
func ValidarFondoFijo(c dinero.Centavos) error                    // nil o ErrFondoInvalido
type EstadoTurno string                                           // EstadoAbierto "ABIERTO", EstadoCerrado "CERRADO"
type Turno struct {                                               // comparable con ==
	ID int64; Estado EstadoTurno; FondoFijoCentavos dinero.Centavos; Apertura time.Time // UTC
	UsuarioID int64; UsuarioNombre string; DispositivoID int64; DispositivoNombre string
}
type TipoProducto string                                          // TipoNormal, TipoPrecioLibre, TipoPesable
type Candidato struct {
	ProductoID int64; Tipo TipoProducto; CodigoGenerico *string; PLU *int64
	Activo bool; ConCodigoBarra bool                              // el dominio filtra los no elegibles (opción C)
}
type VentaProducto struct{ VentaID, ProductoID int64; Fecha time.Time } // una fila por línea, sin agrupar
type MasUsado struct{ Posicion int; ProductoID int64 }
func CalcularMasUsados(candidatos []Candidato, ventas []VentaProducto, cantidad int) []MasUsado
type ProductoMasUsado struct {
	Posicion int; ProductoID int64; Nombre string; Tipo TipoProducto
	CodigoGenerico *string; PLU *int64; Activo bool               // Activo = el de hoy
}
type MasUsadosTurno struct{ TurnoID int64; Productos []ProductoMasUsado }

// contabilidad/servicio (no importa net/http, modernc, adaptadores ni servidor)
const AccionTurnoAbierto = "TURNO_ABIERTO"
func Acciones() []string
var ErrSinDispositivo error                                       // no es *dominio.Error (→ 500)
type VentasRecientes interface {
	Listar(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaProducto, error)
}
type Repositorio interface{ … }                                   // a criterio de dev-backend
func Nuevo(b *db.Base, repo Repositorio, ventas VentasRecientes, r reloj.Reloj,
	aud *auditoria.Servicio, cfg flags.MasUsados) (*Servicio, error) // cantidad o dias <= 0 → error
func (*Servicio) AbrirTurno(ctx, fondo dinero.Centavos) (dominio.Turno, error)
func (*Servicio) TurnoAbierto(ctx) (*dominio.Turno, error)        // nil, nil sin turno
func (*Servicio) MasUsados(ctx) (dominio.MasUsadosTurno, error)   // ErrSinTurno; lee el snapshot, no recalcula
func (*Servicio) ExigirTurnoAbierto(ctx, q db.Ejecutor) (int64, error) // ErrSinTurno; anda con Lector() y con tx

// contabilidad/adaptadores/sqlite
func NuevoRepositorio(b *db.Base) *Repositorio
type SinVentas struct{}                                           // cumple VentasRecientes; nil, nil

// contabilidad/adaptadores/falso (seguro entre goroutines)
func NuevoVentas(filas ...dominio.VentaProducto) *Ventas
func (*Ventas) Fijar(filas ...dominio.VentaProducto)
func (*Ventas) FallarCon(err error)
type Llamada struct{ Desde, Hasta time.Time }
func (*Ventas) Llamadas() []Llamada
func (*Ventas) Listar(ctx, q, desde, hasta) ([]dominio.VentaProducto, error) // registra la llamada; filtra [desde, hasta)

// contabilidad/adaptadores/http
func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador // nil = slog.Default()
```

Comportamiento que fijan las pruebas, además del plan:
- **Orden en `AbrirTurno`:** dispositivo de la sesión → Dueño activo con PIN → fondo → sin turno abierto → insertar → candidatos y ventas → snapshot → auditoría. Con fondo inválido, turno ya abierto o error, `VentasRecientes` no se llama (el concurrente exige 1 sola llamada).
- **Auditoría:** `accion = TURNO_ABIERTO`, `entidad = "caja_turno"`, `entidad_id` = id del turno, usuario Dueño, dispositivo de la sesión, `autorizado_por` NULL, detalle `{"fondo_fijo_centavos": n, "mas_usados": k}`, `fecha_hora` = `created_at` = apertura.
- **Fechas:** `apertura` = `created_at` del turno = `created_at` del snapshot = hora del reloj truncada a ms.
- **`Dueño inactivo`:** `activo = 0` (aunque `deleted_at` sea NULL) también es `falta_dueno`.
- **HTTP:** respuesta del turno `{"turno":{"id","estado","fondo_fijo_centavos","apertura":"…000Z","usuario":{"id","nombre"},"dispositivo":{"id","nombre"}}}`; Más usados `{"turno_id", "productos":[{"posicion","producto_id","nombre","tipo","codigo_generico","plu","activo"}]}` con `null` explícito. Todo cuerpo inválido del POST da `400 datos_invalidos` con el **mismo** mensaje del fondo: JSON roto, vacío, `null`, `{}`, campo nulo, texto, decimal, exponente, campo desconocido, dos valores, arreglo o más de `servidor.MaxCuerpo`.
- **Arranque:** si `mas_usados` no es válido, `run` no arranca y el registro menciona `mas_usados`. `cmd/server` importa `contabilidad` y cablea `SinVentas{}` mientras no exista `item_venta`.

### Frontend
```ts
// lib/dinero.ts
export const MAX_IMPORTE_CENTAVOS = 10_000_000_000
export function formatearPantalla(centavos: number): string      // vectores formato.json (enteros seguros)
export function parsearCentavos(texto: string): number | null     // null = no se entiende o fuera de 0..MAX
//   trim; ',' o '.' con 1–2 decimales; sin signos, miles, exponentes ni más de 64 caracteres;
//   la fuente no puede usar parseFloat, toFixed ni Math.round.

// lib/turno.ts
export interface Turno { id: number; estado: 'ABIERTO' | 'CERRADO'; fondoFijoCentavos: number;
  apertura: string; usuario: { id: number; nombre: string }; dispositivo: { id: number; nombre: string } }
export interface ClienteTurno { obtener(): Promise<Turno | null>; abrir(fondoFijoCentavos: number): Promise<Turno> }
export function crearClienteTurno(api: Api): ClienteTurno
//   GET '/api/caja/turno'; POST '/api/caja/turno/apertura' con body literal '{"fondo_fijo_centavos":N}';
//   abrir() con no entero / negativo / NaN / > MAX rechaza sin llamar a fetch; sin reintentos.

// stores/turno.svelte.ts (importarlo no hace pedidos)
export type CargaTurno = 'cargando' | 'sin_turno' | 'abierto' | 'error'
export function crearEstadoTurno(cliente: ClienteTurno): {
  readonly estado: { carga: CargaTurno; turno: Turno | null; enviando: boolean } // $state
  cargar(): Promise<void>                       // error de red → carga 'error', no tira
  alCambiarConexion(e: EstadoConexion): void    // transición a 'conectado' → cargar(); repetir 'conectado' no
  abrir(fondo: number): Promise<void>           // 409 turno_abierto → cargar() y relanza; otros: relanza;
}                                               // mientras enviando, un 2.º abrir no hace otro POST
// + la instancia de la app con el cliente real.

// teclado/caja.ts
export type AccionCaja = 'abrir_modal' | 'confirmar' | 'cancelar' | 'reintentar' | 'cerrar_aviso' | 'ninguna'  // F4 r1: + reintentar, cerrar_aviso
export interface TeclaCaja extends EventoTecla { repeat: boolean }
export interface ContextoCaja { turno: 'cargando' | 'sin_turno' | 'abierto' | 'error'; modalAbierto: boolean; enviando: boolean; aviso?: boolean }  // F4 r1: + aviso
export function accionCaja(t: TeclaCaja, ctx: ContextoCaja): AccionCaja
```

Pantalla (`views/CajaPC.svelte` y `components/ModalFondoFijo.svelte`, contrato de `caja-apertura.spec.ts`):
- título `heading "Caja"` siempre (lo espera `abrirEmparejada`);
- sin turno: texto «Sin turno abierto» y botón «Abrir turno (F)»;
- modal: `role="dialog"` con nombre «Abrir turno»;
  - campo con etiqueta «Fondo fijo», vacío y con foco al abrir (de texto: las letras entran y dan «Ingresá un importe válido»);
  - vista previa en `data-testid="vista-previa-fondo"`;
  - botón «Confirmar (Enter)» (deshabilitado mientras espera; F4 r1: antes «Confirmar»);
  - botón «Cancelar (Esc)», deshabilitado mientras espera (F4 r1); tocar fuera del campo no le saca el foco (F4 r1);
- si no se pudo leer el turno: «No se pudo saber si la caja está abierta.», botón «Reintentar (Enter)»; Enter o F reintentan (F4 r1);
- con turno: `data-testid="resumen-turno"` con «$20.000», «Dueño» y «Caja PC»;
- ante el 409: «La caja ya está abierta.» visible y se pasa al resumen; el aviso se cierra con Esc o tocándolo (F4 r1).

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | Pruebas Go de esquema (`caja_test.go`, `esquema_test.go`, `reemplazo_test.go`) | rojo por tabla inexistente. Contra una `0005` de prueba (scratchpad), en verde. Corregí 2 casos míos: STRICT acepta `'2000000'` como entero, así que los cambié por texto no numérico |
| 2 | Dominio, servicio, HTTP, `cmd/server` y `modulos_test.go` | rojo: no compila (paquetes sin código) o aserción (rutas 404, sin cableado). En verde contra el prototipo, también `go test -race` del servicio (8 goroutines) |
| 3 | `testdata/dinero/parseo.json` + `TestParsearCentavos_VectoresCompartidos` | verde en Go (por diseño) |
| 4 | Vitest (`dinero`, `turno`, store, `caja`) | rojo: módulo inexistente; 498 pruebas previas en verde. En verde contra el prototipo (115), con `svelte-check` y eslint limpios |
| 5 | Playwright `caja-apertura` + regresión (`ayudas.ts`, `emparejar.spec.ts`) | rojo: falta el `heading "Caja"` (7 fallan, 1 pasa, 6 no corren en la corrida de `caja-apertura` + `emparejar` + `teclas`) |
| 6 | dev-backend: `backend/migrations/0005_caja_turno.sql` | verde `migrations` (11 pruebas de la tarea: 8 `TestCaja0005_*`, `TablasStrict`, `Columnas`, `ReemplazoBloqueado…`); 0001–0004 intactas |
| 7 | dev-backend: `contabilidad/dominio/{errores,turno,mas_usados}.go` | verde (9 pruebas) |
| 8 | dev-backend: `contabilidad/servicio/{servicio,turno}.go`, `adaptadores/sqlite/{repositorio,ventas}.go`, `adaptadores/falso/ventas.go` | verde (19 pruebas; también con `-race`, incluido el concurrente de 8 goroutines) |
| 9 | dev-backend: `contabilidad/adaptadores/http/{rutas,turno}.go` | verde (11 pruebas) |
| 10 | dev-backend: `cmd/server/inicio.go` (acciones de contabilidad en la auditoría) y `main.go` (armado con `SinVentas{}`, rutas, `mas_usados` validado antes de escuchar) | verde las 4 de `caja_test.go` y las 2 de `modulos_test.go`; resto de `cmd/server` sin regresiones (también `-tags e2e`) |
| 11 | dev-backend: verificación final | `go test ./...` 0 fallas; `go test -race` en `contabilidad/...`, `cmd/server`, `migrations`; `go vet ./...` y `-tags e2e`; `staticcheck ./...` y `-tags e2e`; `gofmt -l` vacío; `CGO_ENABLED=0 go build`. Guardarraíles: 0 errores, 1 aviso preexistente (`inicio.go:167`, registra la carpeta de secretos, no un secreto; no es de esta tarea). Total de la tarea en verde: 56 funciones de prueba Go (+ `TestParsearCentavos_VectoresCompartidos`, ya verde). El binario se compiló al scratchpad: `backend/server` no se tocó |
| 12 | dev-frontend: `lib/dinero.ts` (`formatearPantalla`, `parsearCentavos`: regex sobre el texto, entero ≤ 9 dígitos, `pesos*100 + decimales`; sin `parseFloat`/`toFixed`/`Math.round`), `lib/turno.ts` (valida entero 0..MAX antes de pedir; sin reintentos), `stores/turno.svelte.ts` (lecturas numeradas: solo aplica la última; `abrir` devuelve la misma promesa si ya hay una en curso), `teclado/caja.ts` | Vitest 12 archivos, 613 pruebas en verde (las 115 nuevas incluidas) |
| 13 | dev-frontend: `CajaPC.svelte` (un solo `keydown` en `window` con `accionCaja`; `preventDefault` solo si hay acción, así la F no se escribe en el campo recién enfocado), `ModalFondoFijo.svelte` (campo de texto con foco al montar, vista previa con `formatearPantalla`, «Confirmar» deshabilitado con `enviando`; sin `<form>` para que Enter no dispare dos veces), `App.svelte` (`turno.alCambiarConexion(conexion.estado)` en un `$effect`, así recarga al reconectar aunque se esté en una pantalla de prueba; `CajaPC` además lee el turno al montarse) | `svelte-check --fail-on-warnings` y eslint limpios |
| 14 | dev-frontend: verificación final | `make test` (Go + Vitest 613 + `medir-ram`): verde. `make lint` (`go vet`, `staticcheck`, build sin CGO, eslint, svelte-check): verde. `make test-e2e`: 17/17 (7 de `caja-apertura` + 10 de regresión), repetido 3 veces sin fallas |
| 15 | F4 ronda 1 (dev-frontend), pruebas primero. Vitest `teclado/caja.test.ts`: modal esperando (Esc y Alt+V → `ninguna`), error de lectura (Enter, f, F, Shift+F → `reintentar`; con repetición o modificadores no), aviso (Esc → `cerrar_aviso`); el caso viejo «F con turno `error` → `ninguna`» pasó a `reintentar`. Playwright `caja-apertura.spec.ts`: «el campo conserva el foco al tocar» (`hasTouch`: tap en «Confirmar (Enter)» con «20.000», el campo sigue enfocado y «5» entra; también click del mouse, tap en el título y click en el fondo), «mientras espera no se cierra» (POST retenido con `page.route` y respondido 500: Cancelar deshabilitado, Esc y Alt+V no cierran, al fallar el campo vuelve a tener el foco), «Enter o F reintentan la lectura» (GET abortado con `page.route`), y en «otra pestaña recibe 409» el aviso se cierra con Esc y, en una segunda pasada, tocándolo | rojo: Vitest 5 fallas; e2e: botón «Confirmar (Enter)» inexistente; con solo el renombre, foco `inactive`, Cancelar habilitado, sin reintento y aviso fijo |
| 16 | F4 ronda 1: `teclado/caja.ts` (con `enviando` en el modal no hay acción; sin modal Esc con aviso → `cerrar_aviso`; Enter/F sin modificadores ni repetición con turno `error` → `reintentar`), `CajaPC.svelte` (`cerrarModal` no cierra mientras espera; el éxito y el 409 cierran directo; aviso como botón dentro de `role="alert"` con «Cerrar (Esc)»; «Reintentar (Enter)»), `ModalFondoFijo.svelte` («Confirmar (Enter)», «Cancelar (Esc)» con `disabled={enviando}`, `mousedown`/`pointerdown` cancelados en todo lo que no sea el campo, `$effect` que devuelve el foco al montar y cuando cambian `error` o `enviando`; reemplaza al `onMount`) | verde. Comprobé que sin los manejadores de `mousedown`/`pointerdown` la prueba táctil falla (click en Confirmar) |
| 17 | F4 ronda 1: verificación | `make test` (Go + Vitest 628 + `medir-ram`): verde. `make lint`: verde (eslint y svelte-check sin avisos). `make test-e2e`: 20/20 (10 de `caja-apertura` + 10 de regresión), repetido 3 veces sin fallas |
| 18 | F4 ronda 1 (dev-backend), pruebas primero. `caja_test.go`: `UnSoloTurnoAbierto` espera el mensaje `caja_turno: ya hay un turno ABIERTO`, suma `INSERT OR REPLACE`/`REPLACE` con id nuevo y `UPDATE OR REPLACE` del CERRADO; `MasUsadoSoloAgregado` exige `STRICT` y `WITHOUT ROWID` (`pragma_table_list`). `reemplazo_test.go` (conexión sin `recursive_triggers`): un turno CERRADO con Más usados + otro ABIERTO; casos nuevos «ABIERTO con id nuevo», «ABIERTO sin id», «UPDATE OR REPLACE del CERRADO» y «Más usados por rowid»; cada caso con su mensaje esperado. `adaptadores/sqlite/repositorio_test.go`: segundo `InsertarTurno` → `ErrTurnoAbierto`. `shared/db/transaccion_test.go`: `TestEnLectura_InstantaneaUnica` y `_DevuelveElError` | rojo: el `INSERT OR REPLACE` con id nuevo **borraba el turno abierto** (0 filas) y el `REPLACE` por rowid borraba la fila de Más usados; `EnLectura` no compilaba. El `UPDATE OR REPLACE` del CERRADO ya lo frenaba `caja_turno_cerrado_final` (BEFORE UPDATE corre antes del conflicto). Con la migración arreglada, la prueba del adaptador quedó roja (comparaba contra `UNIQUE constraint failed`) |
| 19 | F4 ronda 1: `0005_caja_turno.sql` (todavía sin commit): `caja_turno_sin_reemplazo` también dispara si `NEW.estado = 'ABIERTO'` y ya hay uno ABIERTO; dos `RAISE` en el cuerpo (primero «solo agregado» si el id existe, si no «ya hay un turno ABIERTO»). `caja_turno_mas_usado` pasa a `STRICT, WITHOUT ROWID`. `repositorio.go`: `InsertarTurno` compara contra la constante `msgYaHayAbierto`. `shared/db/transaccion.go`: `Base.EnLectura` (transacción del pool de lectura, siempre rollback). `servicio/turno.go`: `MasUsados` lee turno y lista dentro de `EnLectura` | verde |
| 20 | F4 ronda 1: verificación | `make test` (Go + Vitest 628 + `medir-ram`): verde. `make lint`: verde. `go test -race -count=1` en `contabilidad/...`, `shared/db` y `migrations`: verde. `backend/server` y `testdata/starpos/VENTAS_*.csv` sin tocar |

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| (F4 r1) Textos nuevos: «Confirmar (Enter)», «Reintentar (Enter)» y «Cerrar (Esc)» dentro del aviso «La caja ya está abierta.» | Pedido de la ronda 1 (Confirmar) y coherencia con «Cancelar (Esc)» / «Abrir turno (F)» para que el atajo se vea | sí | pendiente |
| (F4 r1) Mientras espera la apertura, Esc y Alt+V no hacen nada y no llevan `preventDefault` (igual que Enter) | La acción es `ninguna`; en Tauri/Chromium esas teclas no abren nada por defecto | no | pendiente |
| (F4 r1) «caja: el campo conserva el foco al tocar» usa `test.use({ hasTouch: true })` en un `describe` anidado | `tap()` exige contexto táctil; el resto de la spec sigue en Desktop Chrome | no | pendiente |
| Toqué también `frontend/e2e/emparejar.spec.ts`: `TXT_INICIO` → `tituloCaja(page)` | Usaba el texto viejo del Inicio; sin el cambio la regresión de la decisión 11 no puede quedar en verde | no | pendiente (orquestador) |
| Orden de `caja-apertura.spec.ts` distinto al de la tabla: «F en prueba-teclas» va 2.ª (tiene que correr **sin** turno para que la prueba diga algo) | Hay un solo turno y no hay cierre | no | pendiente |
| «otra pestaña recibe 409»: la pestaña B arranca con su `GET /api/caja/turno` simulado en `{"turno":null}` (`page.route`) y lo suelta antes de confirmar. No hay dos páginas sin turno a la vez | Después de «abre con $20.000» no se puede volver a «sin turno». El POST y el 409 son reales | no | pendiente |
| Pruebas extra del store, además de «recarga al reconectar»: 409 → recarga, otros errores no recargan, doble `abrir` → un POST, sin conexión → `error` | Lo pide la sección «Frontend» del plan (409 recarga; la confirmación no se manda dos veces) | no | pendiente |
| Pruebas extra chicas: `TestCaja0005_MigracionesAnterioresIntactas` (sha de 0001–0004 y 0005 registrada), `TestEstadoTurno_Valores`, `TestPostApertura_Bordes` ($0 y el tope por HTTP) | Contratos explícitos baratos | no | pendiente |
| El dominio recibe `Candidato.Activo` y `.ConCodigoBarra` y filtra la opción C él mismo (el plan decía que el adaptador calcula los candidatos) | `TestMasUsados_Elegibles_OpcionC` es de dominio y la tabla pide que los no elegibles «no entren». El adaptador puede igual prefiltrar | no | pendiente |
| La auditoría fija `entidad = "caja_turno"` y `entidad_id` = turno | El plan no lo decía; hace falta para que la fila sea útil | no | pendiente |
| (dev-backend) `Repositorio` de contabilidad: `DuenoConPIN`, `TurnoAbierto`, `InsertarTurno`, `Candidatos`, `InsertarMasUsados`, `MasUsados`. El adaptador prefiltra los candidatos con la opción C en SQL y el dominio vuelve a filtrar | Las firmas quedaban a criterio de dev-backend; prefiltrar evita traer los NORMAL con código (la mayoría del catálogo) | no | pendiente |
| (dev-backend) `caja_turno_mas_usado_sin_reemplazo` frena por `(turno_id, posicion)` **o** `(turno_id, producto_id)`; ~~`caja_turno_sin_reemplazo` solo por `id`~~ (F4 r1: corregido, ver abajo) | Un `REPLACE` sobre el `UNIQUE` del producto también borraría una fila | no | pendiente |
| (F4 r1, dev-backend) `caja_turno_sin_reemplazo` también frena un segundo `ABIERTO` con `RAISE` propio (`caja_turno: ya hay un turno ABIERTO`); el segundo `ABIERTO` ya no falla con `UNIQUE` sino con ese mensaje (`TestCaja0005_UnSoloTurnoAbierto` adaptada). El índice `caja_turno_un_abierto` queda como respaldo | Sin `recursive_triggers`, un `INSERT OR REPLACE` con id nuevo borraba el turno abierto en silencio (lo reprodujo la prueba); el razonamiento anterior dependía de que el escritor tuviera `recursive_triggers(ON)` | no | pendiente |
| (F4 r1, dev-backend) `caja_turno_mas_usado` es `STRICT, WITHOUT ROWID` | Con rowid, un `REPLACE … (rowid, …)` con posición y producto nuevos esquivaba el trigger y borraba la fila | no | pendiente |
| (dev-backend) `InsertarTurno` traduce el rechazo de un segundo ABIERTO a `ErrTurnoAbierto` (F4 r1: comparando contra el mensaje del `RAISE` de 0005, no contra el texto del driver) | Defensa: el servicio ya revisa dentro de la transacción `IMMEDIATE`, pero así un choque nunca sale como 500 | no | pendiente |
| (F4 r1, dev-backend) Nuevo `db.Base.EnLectura(ctx, fn)` en `shared/db` (no estaba en el plan); `MasUsados` del servicio lo usa para leer turno y lista en la misma instantánea | Hallazgo menor de la ronda 1: con dos consultas sueltas al pool, un cierre + apertura en el medio podía mezclar turnos. El cambio es chico y queda disponible para otras lecturas compuestas (T-PC1-18) | no | pendiente |
| (dev-frontend) La recarga al reconectar se engancha en `App.svelte` y no en `CajaPC.svelte`; la caja además pide el turno al montarse (al arrancar salen 2 `GET /api/caja/turno`; el store aplica solo la última lectura) | Si el enganche estuviera en la caja, una reconexión mientras se está en `#/prueba-teclas` se perdería; el `GET` al montar cubre volver a la caja ya conectado | no | pendiente |
| (dev-frontend) Con turno en estado `error` la caja muestra «No se pudo saber si la caja está abierta.» y un botón «Reintentar»; el modal no se cierra solo si el turno cambia mientras está abierto (lo resuelve el 409) | El plan no fijaba la pantalla de error; cerrar el modal por una lectura en vuelo haría fallar el caso de la otra pestaña | sí (texto nuevo) | pendiente |
| (dev-frontend) El resumen muestra la apertura como `dd/mm/aaaa hh:mm` en America/Argentina/Buenos_Aires con `Intl.DateTimeFormat` (sin librería) | CLAUDE.md: fechas en UTC, se muestran en hora de Buenos Aires | sí | pendiente |
| (dev-backend) `fecha_hora` de la auditoría sale de su propia lectura del reloj (`auditoria.Servicio`), no de la variable `apertura` | `auditoria.Registrar` no recibe la hora. Con `reloj.Falso` coinciden (lo prueba `_A2`); con el reloj del sistema pueden diferir en milisegundos | no | pendiente |
