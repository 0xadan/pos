# Implementación — T-PC1-03

## Parte (a): base

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-11-29 | qa-pruebas | Pruebas de reloj, db, migrations/esquema y cmd/server, con esqueletos solo de firmas. Rojo: reloj y db fallan ("sin implementar"); migrations y cmd/server no compilan por falta del paquete `migrations`. Validadas contra un prototipo descartable. |
| 2026-11-29 | qa-pruebas | `TestRunNoCreaCarpetas` ajustada para aceptar `pos.db`, `-wal`, `-shm`. |

Firmas fijadas por las pruebas (internas): `db.Abrir(ctx, ruta, fs.FS)`, `Base.Escritor/Lector/Cerrar/EnTransaccion`, `db.Migrar`, errores `ErrPermisos`, `ErrMigracionInvalida`, `ErrMigracionAlterada`, `ErrBaseMasNueva`. `schema_migraciones.nombre` es el nombre del archivo; `Cerrar` no deja `-wal`; `activo` con CHECK (0,1).

Aviso: sumar modernc puede subir `golang.org/x/tools` (dependencia de staticcheck).

### dev-backend, parte (a) — 2026-11-29

Hecho: `reloj` (Sistema, Falso con mutex), `db` (Abrir/Cerrar, PRAGMAs verificados en el escritor y en las 4 lectoras, ruta escapada como URI `file:` con `%XX`, 0600 con `O_EXCL`, `EnTransaccion`, `Fecha`/`LeerFecha`, `Migrar`), `migrations/embed.go` y `0001_inicial.sql` completa, apertura de la base en `cmd/server` antes de escuchar y cierre después del servidor, `CGO_ENABLED=0 go build ./...` en `make lint`. Sin outbox, auditoría ni worker (parte b).

Dependencias: `modernc.org/sqlite v1.63.0` (directa) y `modernc.org/libc v1.80.1` (indirecta, la que pide sqlite v1.63.0). Las exige libc v1.80.1 (MVS): `golang.org/x/tools` v0.51.0 → v0.52.0, `golang.org/x/mod` v0.41.0 → v0.42.0, `golang.org/x/sync` v0.23.0 → v0.24.0; nuevas `golang.org/x/sys v0.49.0`, `modernc.org/mathutil v1.7.1`, `modernc.org/memory v1.12.1`, `github.com/dustin/go-humanize v1.1.0`, `github.com/google/uuid v1.6.0`, `github.com/mattn/go-isatty v0.0.24`, `github.com/ncruces/go-strftime v1.1.0`, `github.com/remyoudompheng/bigfft` (pseudo-versión). staticcheck sigue en v0.8.2 y `make lint` pasa.

Desvíos y precisiones:
- `Migrar` no recibe `Reloj` (firma fijada por las pruebas): `aplicada_en` usa `reloj.Sistema{}`. La fila "Caja PC" usa `strftime('%Y-%m-%dT%H:%M:%fZ','now')` (UTC, mismo formato).
- `prepararArchivo` también exige 0600 en `-wal` y `-shm` si ya existen (el plan pedía solo `pos.db`), y rechaza que la base no sea un archivo común (enlace simbólico).
- `log_auditoria.entidad` y `detalle_json` quedaron `NOT NULL` (`detalle_json` con `DEFAULT '{}'`); `intentos` e `intentos_fallidos` con `CHECK (>= 0)`.
- `schema_migraciones` también es STRICT.
- Si `schema_migraciones` tiene huecos de versión se trata como `ErrMigracionAlterada`.
- Las ids son `INTEGER PRIMARY KEY` sin `AUTOINCREMENT`: en las tablas de registro no hay borrado, así que no se reusan.

Pruebas: `make test` y `go test -race` en verde (reloj 4, db 27 + 31 subpruebas, migrations 9 + 41, cmd/server 7 + 9). `make lint` en verde. A mano: arranque crea `pos.db` `-rw-------` y `sqlite3 pos.db "DELETE FROM log_auditoria"` responde "log_auditoria es de solo agregado". No se tocó ninguna prueba.

## Parte (b): cola y auditoría

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-11-29 | qa-pruebas | Pruebas de outbox (cola, reinicio, worker), auditoría, redacción en `registro` y arranque/apagado en `cmd/server`, con esqueletos solo de firmas. Validadas contra un prototipo descartable fuera del repo (verde con `-race`, 40 repeticiones de worker y reinicio) y con 27 mutaciones, todas detectadas. Tres se escapaban al principio (`Despertar` que no hace nada, `Correr` que no mira el contexto en la espera, recorte que parte una ñ) y una colgaba (auditoría fuera de la tx); se ajustaron esas pruebas. El prototipo no queda en el árbol. |

### Pruebas
- `outbox/outbox_test.go` (RNF-08, CU-02, RNF-04, RNF-15): atomicidad dato+evento (commit y rollback); fila inicial; rechazo de claves sensibles (arriba, camelCase, anidadas, en listas, JSON crudo); éxito; cola vacía; FIFO y solo vencidos con borde exacto al ms; solo tipos registrados; `Manejar` fuera de tx (un lector ve `EN_PROCESO` y el escritor está libre); `Espera` 2…512 s y 600 s; espera creciente medida con el reloj; tope 10 por defecto, por tipo, 1 y sin tope (30 fallas); `SeguirEn` (aplica, reprograma, no cuenta para el tope); error sin `Aplicar`; falla de `Aplicar` y de `Preparar` (rollback y espera); `ultimo_error` redactado, ≤ 1000 bytes y sin cortar caracteres; estado cambiado a mitad; `Reintentar`; huérfanos; aviso Warn; el código no usa `INSERT OR REPLACE/IGNORE` ni `DELETE`.
- `outbox/reinicio_test.go` (**criterio Acepta**): 2 cortes (cierre de base, contexto cancelado) × 2 efectos (local en `Aplicar`, externo idempotente con consulta previa). Reabre la base, `RecuperarHuerfanos`, entrega de nuevo: entregas ≥ 2, efecto 1 vez, `PROCESADO`.
- `outbox/worker_test.go`: `Despertar` (determinista: un reloj "barrera" frena la pasada al leer la hora y el evento se publica 1 ms después, así que solo `Despertar` lo hace ver), `Despertar` no bloquea, tick inyectado, reintento al vencer, termina al cancelar (enseguida, a mitad de pasada y con el contexto ya cancelado).
- `auditoria/auditoria_test.go` (RN-21, RF-46): en la tx de quien llama (commit y rollback, con plazo para que no se cuelgue); `RegistrarSolo`; acción fuera de catálogo (vacío, no listada, vacía, otra mayúscula); detalle redactado; nulos (`{}` por defecto); FK y detalle inválidos; sin métodos de modificar/borrar y sin SQL de reemplazo o borrado.
- `registro/registro_test.go` (amplía): `EsSensible`, `RedactarJSON` (anidado, listas, objeto bajo clave sensible, entero grande intacto, JSON inválido), `RedactarTexto` (`clave=valor`, `clave: valor`, JSON, query, `Bearer`, sin falsos positivos).
- `cmd/server/main_test.go` (amplía): `TestRunRecuperaHuerfanos` (fila `EN_PROCESO` vuelve a `PENDIENTE` y aviso Warn con el tipo) y `TestRunApagadoOrdenado`.

### Rojo obtenido (con los esqueletos)
`go vet`, staticcheck y gofmt pasan; guardarraíles sin hallazgos. `go test ./...`:
- outbox, auditoria, registro: fallan por `sin implementar`, `Espera(n) = 0s`, `EsSensible = false`, `RedactarTexto` sin redactar.
- cmd/server: `el evento huérfano quedó EN_PROCESO`, `no hay aviso Warn`, `orden de apagado: worker del outbox=-1` (main todavía no arma el outbox; no se tocó `main.go`).
- Pasan ya con los esqueletos, porque prueban ausencias: `TestWorker_DespertarNoBloquea`, `TestCodigo_SoloAgregado`, `TestServicio_SoloAgregado`, `TestRegistrar_Invalidos` y los casos neutros de `RedactarTexto`.
- El resto del árbol sigue en verde.

### Firmas fijadas por las pruebas
```go
// outbox
const MaxIntentosPorDefecto = 10; const SinTope = -1 // negativo
const EsperaBase = 2*time.Second; const EsperaMaxima = 10*time.Minute; const LargoMaximoError = 1000
var ErrPayloadSensible, ErrNoEstaEnError, ErrEstadoCambiado error
type Evento struct{ ID int64; Tipo string; Payload json.RawMessage; Intento int } // Intento desde 1
type Resultado struct{ Aplicar func(ctx context.Context, tx db.Ejecutor) error; SeguirEn time.Duration }
type Manejador interface{ Manejar(ctx context.Context, ev Evento) (Resultado, error) }
type Preparador interface{ Preparar(ctx context.Context, tx db.Ejecutor, ev Evento) error }
type Politica struct{ MaxIntentos int }
func Nuevo(base *db.Base, r reloj.Reloj, log *slog.Logger) *Outbox
func (o *Outbox) Registrar(tipo string, m Manejador, p Politica)
func (o *Outbox) Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
func (o *Outbox) ProcesarUno(ctx context.Context) (bool, error)
func (o *Outbox) RecuperarHuerfanos(ctx context.Context) (int, error)
func (o *Outbox) Reintentar(ctx context.Context, id int64) error
func (o *Outbox) Correr(ctx context.Context, tick <-chan time.Time) error // nil al cancelar
func (o *Outbox) Despertar()                                             // no bloquea
func Espera(intento int) time.Duration
// auditoria
var ErrAccionDesconocida error
type Entrada struct{ UsuarioID int64; AutorizadoPor *int64; DispositivoID int64; Accion, Entidad string; EntidadID *int64; Detalle any }
func NuevoServicio(r reloj.Reloj, base *db.Base, acciones ...string) *Servicio
func (s *Servicio) Registrar(ctx context.Context, tx db.Ejecutor, e Entrada) (int64, error)
func (s *Servicio) RegistrarSolo(ctx context.Context, e Entrada) (int64, error)
// registro
func EsSensible(clave string) bool
func RedactarJSON(b []byte) ([]byte, error)
func RedactarTexto(s string) string
```
Comportamiento fijado:
- `ProcesarUno` devuelve `(true, nil)` si fallan `Manejar`, `Aplicar` o `Preparar` (la falla queda en la fila). Solo devuelve error por la base o por `ErrEstadoCambiado`.
- `Reintentar` sobre un id inexistente da error (sin sentinela fijada).
- `RedactarJSON` reemplaza el valor entero (objeto, lista o número) bajo una clave sensible por `"[REDACTADO]"` y no pierde precisión en enteros grandes.
- La auditoría con `Detalle` nil guarda `{}`. Las acciones se comparan exactas.
- En `cmd/server`:
  - al detenerse, el worker escribe un mensaje que contiene "outbox", entre "apagando" y "apagado";
  - "apagado" es el último mensaje y el apagado no deja líneas ERROR;
  - el aviso de pendientes sin manejador es Warn y nombra el tipo.

### Huecos y desvíos del plan (para el orquestador)
- `Publicar` es método de `*Outbox` y no función suelta: necesita el reloj para `created_at` y `proximo_intento`. Lleva los mismos parámetros del plan y devuelve el id.
- Corte por contexto cancelado: el plan no dice si la falla se registra igual (con `WithoutCancel`). La prueba acepta `EN_PROCESO` o `PENDIENTE` después del corte.
- Apagado: el orden "servidor → worker" no se puede ver en el registro, porque el servidor no escribe nada al cerrar. La prueba verifica "apagando" < outbox < "apagado" y que la base quede cerrada.
- `TestWorker_Despertar` da por hecho que la primera lectura del reloj en cada pasada es la de la toma. Si la implementación lee la hora antes para otra cosa, la prueba sigue pasando, pero deja de detectar con certeza un `Despertar` que no hace nada.
- `TestServicio_SoloAgregado` prohíbe en `Servicio` los métodos que empiezan con Modificar, Actualizar, Editar, Cambiar, Borrar, Eliminar, Quitar, Anular, Reemplazar, Update, Delete, Remove, Replace o Set.
- Pendiente de dev-backend/doc, según el plan: corregir en la skill `outbox-idempotente` el "un poco de azar" y la fórmula `base × 2^intentos`.

### dev-backend, parte (b) — 2026-11-30

Hecho:
- `registro/redactar.go`: `EsSensible` (mismo criterio que el filtro de slog), `RedactarJSON` (números como `json.Number`, rechaza JSON con contenido sobrante), `RedactarTexto` (regex `clave[:=]valor`, con clave entre comillas o no, valor entre comillas o suelto, prefijo `Bearer`/`Basic` conservado; además `Bearer xxx` sin clave). El esqueleto de `registro.go` se quitó y la implementación quedó en un archivo aparte.
- `auditoria`: catálogo exacto, `Detalle` nil → `{}`, detalle con `json.Marshal` + `RedactarJSON`, `fecha_hora` y `created_at` del reloj. `RegistrarSolo` usa `EnTransaccion`.
- `outbox`: `Publicar`, `ProcesarUno` (Tx1 toma + `Preparar`, `Manejar` fuera de tx, Tx2 cierre con `Aplicar`, Tx aparte para la falla), `RecuperarHuerfanos`, `Reintentar`, `Espera`, `Correr`/`Despertar` (canal con búfer 1). Selección `ORDER BY id` (FIFO) entre los vencidos de tipos registrados.
- `cmd/server`: `RecuperarHuerfanos` antes de escuchar, worker con `time.Ticker` de 1 s y contexto propio; apagado servidor → worker ("worker del outbox detenido") → base. Si algo falla antes, los `defer` paran el worker antes de cerrar la base. Todavía no se registra ningún manejador.
- Skill `outbox-idempotente` corregida (ciclo real del worker, `min(2 s × 2^(n-1), 10 min)` sin azar, tope, `SeguirEn`, redacción) y adaptadores regenerados.

Desvíos y precisiones:
- Nueva función exportada `registro.TieneClaveSensible(b)`, que usa `Publicar` para rechazar payloads (comparte el recorrido con `RedactarJSON`).
- `Manejar` con pánico se convierte en una falla del evento (con espera), para que un manejador roto no tire abajo el worker.
- Corte por contexto cancelado: no se usa `WithoutCancel`; si el contexto se cancela durante `Manejar`, el cierre falla y el evento queda `EN_PROCESO` hasta `RecuperarHuerfanos` (el intento ya se contó en la toma).
- `SeguirEn` limpia `ultimo_error` (el evento avanzó). Éxito y `Reintentar` lo conservan.
- Una falla que lleva a `ERROR` se registra en nivel Error; una falla con reintento, en Warn. En `Correr`, un error de base corta la pasada (se reintenta en el próximo tick) y no se registra si el contexto ya estaba cancelado (el apagado no deja líneas ERROR).
- `Correr` hace una pasada al arrancar (procesa lo pendiente sin esperar el primer tick).
- `Reintentar` llama a `Despertar` después del commit.
- `RedactarTexto` no redacta "basic xxx" suelto (sin clave delante), porque es una palabra común; sí "Bearer xxx".

Pruebas: no se tocó ninguna. `make test`, `make lint`, `go test -race ./...` en verde (outbox 27 + subpruebas = 62, auditoría 7 = 17, registro 10 = 160, cmd/server 9 = 18). `-race -count=30` de worker y reinicio y `-count=10` de cmd/server, en verde. `make agentes-check` y `make guardarrailes BASE=5fe6a04` sin hallazgos.

### dev-backend, parte (b), correcciones de la revisión ronda 1 — 2026-11-30

Pruebas nuevas (primero en rojo; no se cambió ninguna prueba existente): `outbox/revision_test.go`, `auditoria/revision_test.go`, `registro/revision_test.go`.

| # | Hallazgo | Corrección | Prueba |
| :--- | :--- | :--- | :--- |
| 1 | Tx2 o el registro de la falla fallan → EN_PROCESO hasta reiniciar | Si el cierre falla con la base (contexto vivo, no `ErrEstadoCambiado`), cuenta como falla con espera. Si tampoco se puede anotar, la falla ya decidida (estado, próximo, error) queda en memoria (`Outbox.liberar`) y se anota al principio de la próxima `ProcesarUno`. Mientras la base no deje escribir, `ProcesarUno` devuelve el error y no entrega nada. Con contexto cancelado (apagado), sigue quedando EN_PROCESO para `RecuperarHuerfanos`. | `TestRevision_FallaCierreSeRegistra`, `TestRevision_FallaCierreYRegistroSeLiberaDespues` (trigger de prueba que hace fallar los UPDATE) |
| 2 | Pánico en `Preparar`/`Aplicar` | `protegido()` convierte el pánico en error dentro de la tx (rollback) y se registra como falla con espera. | `TestRevision_Panicos` (Manejar, Preparar, Aplicar) |
| 3 | URLs con esquema | `RedactarTexto` redacta la query (claves decodificadas) y la clave de `usuario:clave@`. | `TestRevision_RedactarTextoURL` |
| 4 | `EsSensible` | Se suman `contraseña`, `pass`, `passwd`, `pwd`, `cookie`, `session` y el compuesto `private`+`key`; los segmentos también se cortan por espacios. `private` solo no es sensible. | `TestRevision_EsSensibleAmpliado` |
| 5 | `SeguirEn` | Una sola lectura del reloj en el cierre y un piso de `EsperaBase`. Ninguna prueba existente lo contradice (usan 30 s y 5 s). | `TestRevision_SeguirEnConPiso` |
| 6 | Auditoría | Un detalle que serializa a `null` se guarda como `{}`. `Entidad` vacía o en blanco da error. | `TestRevision_DetalleNullEsObjetoVacio`, `TestRevision_EntidadObligatoria` |
| 7 | Errores en slog | El filtro de slog pasa los valores de tipo `error` por `RedactarTexto`, también dentro de grupos. | `TestRevision_LogRedactaErrores` |
| 8 | Clave idempotente en el payload | Solo skill: el payload lleva `intento_id` y la clave se lee de `INTENTO_COBRO`. Adaptadores regenerados. | — |

Bug encontrado de paso: `RedactarTexto` dejaba pasar `pedido rechazado: token=X`, porque el par no sensible `rechazado: token=X` se consumía entero. Ahora se buscan solo las claves con su separador, sin consumir el valor, y el valor se lee aparte. Sigue siendo lineal. Además, un valor suelto no empieza con `[`, para no redactar dos veces. Caso "par no sensible antes" en `TestRevision_RedactarTextoURL`.

Desvíos: ninguno respecto del plan. `sesion` (en español) no se agregó como sensible; queda para T-PC1-08 si el token de sesión viaja con esa clave.

Pruebas: `make test`, `make lint`, `go test -race ./...` en verde; `-race -count=20` de worker, reinicio y revisión en verde; `make agentes-check` y `make guardarrailes BASE=5fe6a04` sin hallazgos.
