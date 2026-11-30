# Plan — T-PC1-04 Secretos, usuario Dueño y PIN

Estado: **aprobado** (2026-11-30)

## Resumen (lo que ve el Dueño)
La primera vez que arranca, el POS genera solo su clave de datos y crea al usuario "Dueño" sin PIN. El PIN se carga una vez desde la terminal con `pos-server dueno-pin`: se escribe dos veces y no se ve en pantalla. Desde ahí, las tareas siguientes pueden pedir "PIN del Dueño" para las acciones sensibles. Un PIN equivocado se rechaza y queda anotado en la auditoría.
Si alguien borra la clave de datos en una PC que ya tiene datos, el POS no arranca y avisa que hay que restaurar un backup.
Se prueba con `make test`. A mano: `make dev`, después `make dev-pin`, y se reinicia sin que pida nada.

## Partición recomendada (dos partes, como T-PC1-03)
- **Parte (a), cifrado y arranque:** clave de datos, AES-256-GCM, subclaves HKDF, derivación desde la frase, verificación de permisos, primer arranque o arranque sin clave, Host/Origin. Cierra el *Acepta 1* y una parte del 3. Entra `golang.org/x/crypto`.
- **Parte (b), Dueño y PIN:** paquete `usuarios` (Dueño, hash del PIN, `RequierePIN`, auditoría), subcomando `dueno-pin` y prueba global de logs. Cierra el *Acepta 2* y el 3. Entra `golang.org/x/term`.
Cada parte cabe en una sesión. La (b) depende de la (a) por la subclave del PIN.

## Archivos
| Archivo | Nuevo/Modif. | Parte | Para qué |
| :--- | :--- | :--- | :--- |
| `backend/internal/shared/cifrado/doc.go` | nuevo | a | Paquete de cripto local (10.1 "Cifrado"). |
| `backend/internal/shared/cifrado/clave.go` | nuevo | a | `ClaveDatos`: generar (O_EXCL, 0600, fsync), cargar (O_NOFOLLOW + fstat), validar permisos, dueño y tamaño. Subclaves con HKDF. |
| `backend/internal/shared/cifrado/permisos.go` | nuevo | a | `VerificarCarpetaPrivada` y `VerificarArchivoPrivado` (uid del proceso, bits de grupo/otros), reutilizadas por `main` y `db`. |
| `backend/internal/shared/cifrado/aesgcm.go` | nuevo | a | `Cifrador`: Cifrar/Descifrar con AES-256-GCM, formato `v1:` y AAD por propósito. |
| `backend/internal/shared/cifrado/argon2.go` | nuevo | a | `ParametrosArgon2`, `ParametrosPIN`, `ParametrosFrase` y `DerivarClaveFrase` (función pura para T-PC1-25). |
| `backend/internal/shared/cifrado/*_test.go` | nuevo | a | Las define qa-pruebas. |
| `backend/internal/shared/servidor/origen.go` | nuevo | a | Middleware `ProtegerOrigen` (Host/Origin, deuda del ADR 0003). |
| `backend/internal/shared/servidor/servidor.go` | modif. | a | `NuevoMux` envuelto por `ProtegerOrigen` con la dirección real del listener. |
| `backend/internal/shared/db/base.go` | modif. | a | Suma la verificación del **dueño** (uid) de `pos.db`, `-wal` y `-shm` a la de permisos que ya existe (pendiente del ADR 0005). |
| `backend/cmd/server/inicio.go` | nuevo | a | `inicializar(ctx, cfg, logger)`: permisos de las carpetas, abrir la base, clave (genera, carga o se niega) y, en (b), `AsegurarDueno`. Lo comparten `run` y `dueno-pin`. |
| `backend/cmd/server/main.go` | modif. | a/b | Usa `inicializar`. Elige el subcomando por `os.Args`. Arma auditoría, usuarios y el aviso de "falta PIN". |
| `backend/cmd/server/main_test.go` | modif. | a | Prepara `secretos/` con 0700 en `t.TempDir()`. |
| `backend/internal/shared/usuarios/doc.go` | nuevo | b | Paquete "Usuarios/PIN" (10.1). |
| `backend/internal/shared/usuarios/pin.go` | nuevo | b | `ValidarFormatoPIN` y `Hasheador` (Argon2id + pepper, formato PHC, comparación en tiempo constante, un solo cálculo a la vez). |
| `backend/internal/shared/usuarios/servicio.go` | nuevo | b | `AsegurarDueno`, `FijarPINDueno`, `RequierePIN` y el catálogo de acciones de auditoría. |
| `backend/internal/shared/usuarios/*_test.go` | nuevo | b | Las define qa-pruebas. |
| `backend/cmd/server/duenopin.go` | nuevo | b | Subcomando `dueno-pin`: lee el PIN dos veces sin eco y restaura la terminal ante Ctrl+C. |
| `backend/cmd/server/lectorpin.go` | nuevo | b | `LectorPIN` (interfaz): el real usa `x/term`; el falso, para pruebas, devuelve una secuencia. |
| `backend/cmd/server/logs_test.go` | nuevo | b | *Acepta 3*: recorre todo el flujo y captura `slog` en texto y en JSON, más `detalle_json`. |
| `backend/go.mod`, `backend/go.sum` | modif. | a/b | `golang.org/x/crypto` v0.59.0 (a) y `golang.org/x/term` v0.48.0 (b). |
| `Makefile` | modif. | a/b | `dev` crea `.dev-data/secretos` con `mkdir -m 0700` (a). Objetivo nuevo `dev-pin` (b). |
| `docs/decisiones/0006-secretos-pin-primer-arranque.md` | nuevo | a (se completa en b) | ADR. |
| `CLAUDE.md` (+ adaptadores regenerados) | modif. | a/b | Versiones de x/crypto y x/term en Stack, referencia al ADR 0006. |
| `docs/decisiones/0003-…md`, `0005-…md` | modif. | a | Una línea "Actualización (T-PC1-04)" que marca cerradas las deudas de Host/Origin y de dueño/permisos. No se reescribe la decisión. |
| `CHANGELOG.md` | modif. | a/b | Cambios visibles: primer arranque, `dueno-pin` y mensajes nuevos. |

## Diseño

### Módulos
Todo va en `shared` (10.1: "Cifrado", "Usuarios/PIN"). Los módulos de dominio no se tocan.

### Puertos y adaptadores
- **Cifrado: sin puerto ni adaptador falso** (desvío de la tabla de la skill hexagonal, se anota en el ADR). No es un sistema externo: es local, puro y sin red. Un falso escondería errores de AAD. Las pruebas de los consumidores (T-PC1-07…) usan la implementación real con `cifrado.ClaveAleatoria()`. Cada consumidor define en su dominio el puerto que necesita (por ejemplo `GuardarClaveLLM`), y su adaptador SQLite usa `*cifrado.Cifrador`.
- **Lectura del PIN por terminal:** interfaz `LectorPIN` en `cmd/server`. El real usa `x/term`. El falso devuelve PINs programados o un error (EOF, interrupción).
- `reloj.Reloj` (existente) para las fechas de `usuario` y de la auditoría.

### API de los paquetes (firmas)

`shared/cifrado`:
```go
const TamClave = 32
var (
    ErrClaveInexistente = errors.New("falta la clave de datos")
    ErrClaveInvalida    = errors.New("la clave de datos no es válida")        // tamaño distinto de 32, no es archivo común
    ErrPermisos         = errors.New("permisos o dueño inseguros")
    ErrSecretoDanado    = errors.New("secreto dañado")                        // autenticación GCM fallida
    ErrFormatoCifrado   = errors.New("formato de secreto desconocido")
    ErrProposito        = errors.New("propósito vacío o inválido")
)
type ClaveDatos struct{ /* [32]byte sin exportar */ }          // String/GoString/Format/LogValue/MarshalJSON → "[REDACTADO]"
func GenerarClave(dirSecretos string) (*ClaveDatos, error)       // O_CREATE|O_EXCL|O_NOFOLLOW, 0600, fsync del archivo y de la carpeta
func CargarClave(dirSecretos string) (*ClaveDatos, error)        // O_NOFOLLOW + fstat: archivo común, perm&0o077==0, uid==Geteuid, 32 bytes
func ClaveAleatoria() *ClaveDatos                                // solo memoria (pruebas y consumidores)
func (c *ClaveDatos) Subclave(uso string) [32]byte               // HKDF-SHA256 (crypto/hkdf), info = "pos/" + uso; sin exportar si alcanza
func VerificarCarpetaPrivada(ruta string, sinBits fs.FileMode) error // Lstat: carpeta, no enlace, uid==Geteuid, mode&sinBits==0
func VerificarArchivoPrivado(f *os.File) error

type Cifrador struct{ /* cipher.AEAD */ }
func NuevoCifrador(c *ClaveDatos) (*Cifrador, error)             // subclave "secretos/aes-256-gcm/v1"
func (x *Cifrador) Cifrar(plano []byte, proposito string) (string, error)
func (x *Cifrador) Descifrar(cifrado, proposito string) ([]byte, error)

type ParametrosArgon2 struct{ MemoriaKiB, Pasadas uint32; Hilos uint8 }
var ParametrosPIN   = ParametrosArgon2{MemoriaKiB: 19456, Pasadas: 2, Hilos: 1}
var ParametrosFrase = ParametrosArgon2{MemoriaKiB: 65536, Pasadas: 3, Hilos: 1}
func DerivarClaveFrase(frase registro.Secreto, sal []byte, p ParametrosArgon2) ([32]byte, error) // sal ≥ 16 bytes, frase no vacía
```

`shared/usuarios`:
```go
const (
    AccionPINRechazado        = "PIN_RECHAZADO"
    AccionPINDuenoConfigurado = "PIN_DUENO_CONFIGURADO" // ver Parada 1, punto 6
)
func Acciones() []string // catálogo de este paquete para auditoria.NuevoServicio
var (
    ErrFormatoPIN      = errors.New("El PIN tiene que tener de 4 a 8 números.")
    ErrPINIncorrecto   = errors.New("PIN incorrecto.")
    ErrPINSinConfigurar= errors.New("Falta configurar el PIN del Dueño.")
    ErrPINYaConfigurado= errors.New("El PIN ya está configurado.")
    ErrSinDueno        = errors.New("no hay usuario Dueño")
    ErrHashInvalido    = errors.New("pin_hash con formato inválido")
)
type Usuario struct{ ID int64; Nombre, Rol string; TienePIN, Activo bool } // sin el hash
func ValidarFormatoPIN(pin registro.Secreto) error                // ^[0-9]{4,8}$ ASCII

type Hasheador struct{ /* pepper [32]byte, params, sem */ }
func NuevoHasheador(c *cifrado.ClaveDatos, p cifrado.ParametrosArgon2) *Hasheador // pepper = Subclave("pin/pepper/v1")
func (h *Hasheador) Hashear(pin registro.Secreto) (string, error)
func (h *Hasheador) Verificar(pin registro.Secreto, phc string) (bool, error)

type Servicio struct{ /* base, reloj, hasheador, auditoría */ }
func NuevoServicio(b *db.Base, r reloj.Reloj, h *Hasheador, a *auditoria.Servicio) *Servicio
func (s *Servicio) HayDueno(ctx context.Context) (bool, error)
func (s *Servicio) AsegurarDueno(ctx context.Context) (Usuario, bool /*creado*/, error)
func (s *Servicio) Dueno(ctx context.Context) (Usuario, error)
func (s *Servicio) FijarPINDueno(ctx context.Context, pin registro.Secreto, dispositivoID int64) error // solo si pin_hash IS NULL

type Solicitud struct {
    Accion        string           // acción de RN-21 que se quiere autorizar (no vacía)
    OperadorID    int64            // en PC-1 = Dueño
    DispositivoID int64
    PIN           registro.Secreto
}
type Autorizacion struct{ AutorizadoPor int64 }
func (s *Servicio) RequierePIN(ctx context.Context, sol Solicitud) (Autorizacion, error)
```

Contrato de `RequierePIN`:
1. Se llama **antes** de abrir la transacción de la acción. Hay una sola conexión de escritura, así que llamarlo dentro de una transacción la bloquea. Se documenta y lo cubre una prueba con timeout.
2. Sin Dueño → `ErrSinDueno`. Dueño sin PIN → `ErrPINSinConfigurar`, sin auditoría (no hubo intento).
3. Formato inválido → `ErrFormatoPIN`. Se audita como rechazo (`motivo: "formato"`), sin calcular Argon2.
4. PIN incorrecto → `ErrPINIncorrecto` y una fila de auditoría con `RegistrarSolo`, que queda aunque la acción no siga. La fila lleva `usuario_id`=Operador, `autorizado_por`=NULL, `dispositivo_id`=el de la solicitud, `accion`=`PIN_RECHAZADO`, `entidad`=`usuario`, `entidad_id`=Dueño y `detalle_json`=`{"accion_solicitada":"…","motivo":"incorrecto"|"formato"}`. Nunca lleva el PIN ni el hash.
5. PIN correcto → `Autorizacion{AutorizadoPor: dueño.ID}`, sin fila propia: la acción que lo pidió escribe su fila con `autorizado_por` (hueco 6a).
6. No toca `intentos_fallidos` ni `bloqueado_hasta` (hueco 7a, PC-4).
7. Calcula un solo Argon2 a la vez (semáforo de 1). Eso acota la memoria (RNF-02) y frena los intentos en paralelo.

### Formatos
- **Archivo `clave-datos`:** 32 bytes crudos de `crypto/rand`, sin cabecera. Cualquier otro tamaño da `ErrClaveInvalida`. `systemd-creds` puede envolverlo tal cual en T-PC1-26.
- **Subclaves (separación de usos):** `HKDF-SHA256(ikm=clave, salt=nil, info="pos/secretos/aes-256-gcm/v1")` para los secretos y `info="pos/pin/pepper/v1"` para el PIN. La clave de datos nunca se usa directa.
- **Texto cifrado (columnas TEXT):** `v1:` + `base64.RawURLEncoding(nonce[12] ‖ cifrado ‖ tag[16])`.
  - Se arma con `cipher.NewGCMWithRandomNonce` (Go ≥1.24): nonce aleatorio nuevo en cada `Cifrar`, sin poder reusarlo por error.
  - AAD = `"pos-secreto/v1\x00" + proposito`. El propósito es ASCII imprimible, de 1 a 128 bytes, por ejemplo `llm.clave_api` o `mp.token:cuenta=3`.
  - Tope del texto plano: 1 MiB.
  - Prefijo distinto o base64 inválido → `ErrFormatoCifrado`. Tag inválido, clave de otra instalación o propósito distinto → `ErrSecretoDanado`.
  - Los errores nunca incluyen datos. El mensaje al usuario es "Secreto dañado".
- **`pin_hash` (PHC):** `$argon2id$v=19$m=19456,t=2,p=1$<sal>$<hash>`, con base64 estándar sin relleno. La sal es de 16 bytes y el hash de 32.
  - Contraseña para Argon2: `HMAC-SHA256(pepper, pin)`.
  - Al verificar se usan los m/t/p **del hash guardado**, así se pueden subir sin migrar. Límites: m ≤ 262144, t ≤ 10, p ≤ 4, sal = 16 y hash = 32. Fuera de eso, `ErrHashInvalido`.
  - El pepper v1 es implícito. Un cambio futuro suma el parámetro `k=2`.
  - La comparación usa `subtle.ConstantTimeCompare`.

### Parámetros de Argon2id
| Uso | m | t | p | Salida | Por qué |
| :--- | :--- | :--- | :--- | :--- | :--- |
| PIN | 19 MiB (19456 KiB) | 2 | 1 | 32 B | Mínimo de OWASP. Con un solo cálculo a la vez entra en RNF-02 (backend ≤ 100 MB de RSS). Se espera que tarde bastante menos de 300 ms. La medición en la PC real queda para cuando se resuelva el pendiente 9. |
| Frase | 64 MiB | 3 | 1 | 32 B | Se usa poco. T-PC1-25 guarda los parámetros junto con cada backup y los puede revisar con su ADR. |

En las pruebas se puede pasar `ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}` para que sean rápidas, salvo una prueba que verifica los valores por defecto.

### Primer arranque y arranque sin clave (hueco 5, decisión del Dueño)
Lo hace `inicializar`, igual para el servidor y para `dueno-pin`:
1. `VerificarCarpetaPrivada(DirDatos, 0o022)`: dueño = el proceso; nadie más puede escribir. `VerificarCarpetaPrivada(DirSecretos, 0o077)`. Si falta `secretos/`, no arranca: "Falta la carpeta de secretos" (ADR 0003: el programa no crea carpetas).
2. `db.Abrir`: además de los permisos que ya verifica, ahora verifica el dueño de `pos.db`, `-wal` y `-shm`.
3. Clave:
   - `CargarClave` responde bien → sigue.
   - `ErrClaveInexistente` y **no hay ningún Dueño** (`HayDueno`) → `GenerarClave`. Si la generación choca con `EEXIST` porque otro proceso ganó, vuelve a `CargarClave`.
   - `ErrClaveInexistente` y **ya hay un Dueño** → no arranca, con el mensaje: "Falta la clave de datos. Restaurá un backup con tu frase."
   - Cualquier otro error (permisos, tamaño, enlace) → no arranca, con un mensaje corto.
4. (b) `AsegurarDueno`: una transacción `IMMEDIATE`. Si no hay ningún `DUENO` con `deleted_at IS NULL`, inserta `nombre='Dueño'`, `rol='DUENO'`, `pin_hash=NULL` (hueco 4a). Si hay más de uno, da error (no debería pasar).
5. (b) Servidor: si el Dueño no tiene PIN, avisa en Warn: "Falta configurar el PIN del Dueño: corré pos-server dueno-pin". **Arranca igual**, y las acciones con PIN se rechazan.

### Subcomando `pos-server dueno-pin` (parte b)
- `main` despacha según `os.Args[1]`. `run` no cambia de firma. Se suma `runDuenoPIN(ctx, getenv, lector LectorPIN, stdout, stderr) error`.
- Corre `inicializar` (sirve para el primer arranque desde el instalador de T-PC1-26, antes de levantar el servicio). Si el Dueño ya tiene PIN, termina con `ErrPINYaConfigurado`: "El PIN ya está configurado. Para cambiarlo, usá Configuración." (el cambio llega en T-PC1-24).
- Si stdin no es una terminal, se niega a seguir: así el PIN no puede llegar por un pipe ni por el entorno.
- Pide "PIN del Dueño (4 a 8 números):" y "Repetilo:". Da hasta 3 intentos ante formato inválido o diferencia. En el éxito, `FijarPINDueno` (UPDATE `pin_hash`, `updated_at`, `WHERE pin_hash IS NULL`) y, en la misma transacción, la auditoría `PIN_DUENO_CONFIGURADO` con dispositivo «Caja PC». Muestra "Listo: el PIN quedó guardado."
- Ctrl+C: guarda `term.GetState` antes de leer y, si llega SIGINT/SIGTERM, hace `term.Restore` y sale con código ≠ 0. Así la terminal no queda sin eco.
- Puede correr con el servidor levantado: el `busy_timeout` de 5 s resuelve el lock de escritura entre procesos.

### Host/Origin (parte a, hueco 8)
`ProtegerOrigen(addr string, h http.Handler) http.Handler`, donde `addr` es la dirección **real** del listener (en las pruebas el puerto es 0).
- `r.Host` tiene que ser exactamente `127.0.0.1:<puerto>`.
- `Origin`, si viene, tiene que ser exactamente `http://127.0.0.1:<puerto>`.
- Si no, responde 403 con `{"error":{"codigo":"origen_no_permitido","mensaje":"Pedido rechazado."}}` y registra un Debug sin encabezados completos.
- Cubre todo el mux, incluido `/salud`. T-PC1-08 suma el origen de Tauri o del kiosco.

### Datos
- **Sin migración `0002`.** `usuario` ya tiene todo lo que pide 7.2, y `pin_hash` admite NULL.
- No se agrega un índice "un solo Dueño": el documento no lo dice y sería una regla nueva. `AsegurarDueno` lo garantiza con la transacción `IMMEDIATE` y la única conexión de escritura.
- No hay tabla de secretos (hueco 12a): cada consumidor guarda el texto cifrado en su columna.
- No se escribe en `intentos_fallidos` ni en `bloqueado_hasta`.

### Estados (7.4)
No toca ninguna máquina de estados.

### Outbox
No usa el outbox. La auditoría del rechazo va directo (`RegistrarSolo`), no como evento.

### API (HTTP)
No suma rutas (hueco 14a). La verificación la llama el servicio de cada acción sensible, que trae su ruta. El PIN viaja en el cuerpo JSON de esa ruta, nunca en la query (eso queda como regla para T-PC1-15+). La única ruta tocada es `GET /salud`, que pasa por `ProtegerOrigen`.

### Frontend
No aplica (llega en T-PC1-08).

### Logs
- PIN y frase viajan siempre como `registro.Secreto`. `ClaveDatos` se redacta con cualquier verbo de fmt, con slog y con JSON.
- Los errores son sentinelas sin valores interpolados. A lo sumo llevan la ruta del archivo, que no es secreta.
- Se confirma con una prueba que `EsSensible` cubre `pin_hash`, `frase`, `clave_datos` y `pepper`. Si `pepper` no cae, se suma a `segmentosSensibles`.

## Plan de pruebas

Reglas comunes:
- Todo en `t.TempDir()`, con la carpeta `secretos/` creada en 0700 por la prueba (el programa no crea carpetas). SQLite real en archivo temporal. Fechas con `reloj.Falso`. Sin `time.Sleep`: concurrencia con `sync.WaitGroup`/canales y plazos con `context.WithTimeout`.
- Argon2 liviano (`ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}`) salvo las pruebas que verifican los valores por defecto.
- Valores centinela fijos y reconocibles para buscarlos en logs: PIN `7391`/`73915` (formato válido) y `12a4` (inválido), frase `frase-centinela-ñandú`, texto plano `secreto-centinela-llm`. Nada parecido a credenciales reales (`APP_USR-…`, certificados).
- Vectores golden en `backend/internal/shared/cifrado/testdata/` y `backend/internal/shared/usuarios/testdata/`: clave de prueba fija (no es un secreto real) y la salida esperada. Protegen el formato `v1:`, las subclaves HKDF, el PHC y la derivación contra cambios accidentales que dejarían ilegibles datos ya guardados.
- Cada prueba cita sus IDs en un comentario (`// RNF-04 Acepta 1`).

### Parte (a): cifrado y arranque

| # | Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- | :--- |
| a1 | `TestGenerarClave_Crea0600De32Bytes` | integración (FS) | RNF-04, 13 paso 4 | `backend/internal/shared/cifrado/clave_test.go` |
| a2 | `TestGenerarClave_NoPisaUnaExistente` (segunda llamada → `fs.ErrExist`, bytes intactos) | integración (FS) | RNF-04, hueco 5 | `…/cifrado/clave_test.go` |
| a3 | `TestGenerarClave_Concurrente` (N goroutines: una gana, el resto `fs.ErrExist`, después `CargarClave` da la misma clave) | integración (FS) | RNF-04, paso 3 de `inicializar` | `…/cifrado/clave_test.go` |
| a4 | `TestGenerarClave_SinCarpetaNoLaCrea` | integración (FS) | hueco 11, ADR 0003 | `…/cifrado/clave_test.go` |
| a5 | `TestCargarClave_Casos` (tabla: inexistente → `ErrClaveInexistente`; 0644/0640/0604/0606 → `ErrPermisos`; enlace simbólico a una clave válida → error, no la sigue; carpeta → `ErrClaveInvalida`; 0, 31 y 33 bytes → `ErrClaveInvalida`; FIFO → `ErrClaveInvalida` sin colgarse, con plazo) | tabla + FS | RNF-04, hueco 10, Acepta 1 (bordes) | `…/cifrado/clave_test.go` |
| a6 | `TestCargarClave_DuenoAjeno` (uid distinto → `ErrPermisos`) | tabla | hueco 10 | `…/cifrado/clave_test.go` — **ver problema P1** |
| a7 | `TestClaveDatos_NoSeFiltra` (`%v %+v %#v %s %x %X %q`, `fmt.Sprint`, slog texto y JSON, `json.Marshal` → solo `[REDACTADO]`; ni hex ni base64 de los bytes) | tabla | RNF-04, Acepta 3 | `…/cifrado/clave_test.go` |
| a8 | `TestSubclave_SeparaUsos` (determinista; usos distintos → subclaves distintas; ninguna igual a la clave cruda; vector golden para `secretos/aes-256-gcm/v1` y `pin/pepper/v1`) | tabla + golden | RNF-04 (separación de usos) | `…/cifrado/clave_test.go` |
| a9 | `TestVerificarCarpetaPrivada_Casos` (tabla: `secretos` 0700 ok, 0750/0705 falla con `sinBits=0o077`; datos 0755 ok y 0775/0757/0777 falla con `0o022`; enlace, archivo común e inexistente fallan) | tabla + FS | hueco 10, ADR 0005 | `…/cifrado/permisos_test.go` |
| a10 | `TestVerificarArchivoPrivado_Casos` (0600 ok; 0640/0644 falla; no común falla) | tabla + FS | hueco 10 | `…/cifrado/permisos_test.go` |
| a11 | `TestCifrador_IdaYVuelta` (tabla: vacío, 1 byte, UTF-8 con ñ y acentos, binario con `\x00`, exactamente 1 MiB) | tabla | RNF-04 | `…/cifrado/aesgcm_test.go` |
| a12 | `TestCifrador_FormatoV1` (prefijo `v1:`, `RawURLEncoding` válido, largo decodificado = 12 + n + 16) | tabla | RNF-04, Formatos | `…/cifrado/aesgcm_test.go` |
| a13 | `TestCifrador_NonceNuevoCadaVez` (mismo plano y propósito 100 veces → 100 textos y nonces distintos) | unidad | RNF-04 | `…/cifrado/aesgcm_test.go` |
| a14 | `TestCifrador_TextoAlterado` (tabla: un bit cambiado en nonce, cuerpo y tag; truncado; tag faltante → `ErrSecretoDanado`; sin `v1:`, `v2:`, base64 inválido, vacío → `ErrFormatoCifrado`; nunca pánico) | tabla | Acepta 1 (borde) | `…/cifrado/aesgcm_test.go` |
| a15 | `TestCifrador_ClaveDeOtraInstalacion` → `ErrSecretoDanado` | unidad | Acepta 1 (borde) | `…/cifrado/aesgcm_test.go` |
| a16 | `TestCifrador_PropositoDistinto` (`mp.token:cuenta=3` cifrado, descifrar con `cuenta=4` → `ErrSecretoDanado`) | unidad | hueco 12 (AAD) | `…/cifrado/aesgcm_test.go` |
| a17 | `TestCifrador_PropositoInvalido` (tabla: vacío, 129 bytes, no ASCII, con `\x00`, con `\n` → `ErrProposito`, en Cifrar y Descifrar; 1 y 128 bytes ok) | tabla | Formatos | `…/cifrado/aesgcm_test.go` |
| a18 | `TestCifrador_PlanoMayorA1MiB` (1 MiB + 1 → error, sin cifrar) | unidad | Formatos | `…/cifrado/aesgcm_test.go` |
| a19 | `TestCifrador_ErroresSinDatos` (en cada error, `err.Error()` no contiene el plano, el texto cifrado ni sus fragmentos base64) | tabla | RNF-04, Acepta 3 | `…/cifrado/aesgcm_test.go` |
| a20 | `TestCifrador_GoldenDescifra` (clave y texto `v1:` fijos de `testdata/` se descifran al plano esperado) | golden | RNF-04 (compatibilidad del formato) | `…/cifrado/aesgcm_test.go` |
| a21 | `TestAcepta1_SecretoSobreviveReinicio` (`GenerarClave` → `Cifrar` → guardar en una tabla de prueba de un SQLite temporal → cerrar todo → instancia nueva con `CargarClave` desde el mismo `secretos/` → `Descifrar` igual; la API no recibe frase ni lector) | integración (SQLite + FS) | **Acepta 1**, RNF-04 | `…/cifrado/reinicio_test.go` |
| a22 | `TestParametrosArgon2_PorDefecto` (PIN 19456/2/1, frase 65536/3/1) | unidad | hueco 13, RNF-02 | `…/cifrado/argon2_test.go` |
| a23 | `TestDerivarClaveFrase_Golden` (frase, sal y parámetros livianos fijos → 32 bytes esperados de `testdata/`; uno con los parámetros por defecto) | golden | RNF-04, deja lista CP-44 | `…/cifrado/argon2_test.go` — **ver P5** |
| a24 | `TestDerivarClaveFrase_Varia` (sal distinta o frase distinta → clave distinta; misma entrada → misma clave) | tabla | RNF-04 | `…/cifrado/argon2_test.go` |
| a25 | `TestDerivarClaveFrase_Validaciones` (frase vacía; sal de 0 y 15 bytes → error; 16 ok; el error no contiene la frase) | tabla | RNF-04 | `…/cifrado/argon2_test.go` |
| a26 | `TestEsSensible_ClavesDeEstaTarea` (`pin_hash`, `PinHash`, `frase`, `clave_datos`, `pepper`, `pin_pepper` → true; `accion_solicitada`, `motivo` → false) | tabla | RNF-04, Logs | `backend/internal/shared/registro/registro_test.go` |
| a27 | `TestProtegerOrigen_Casos` (tabla: Host `127.0.0.1:p` ok; `localhost:p`, `127.0.0.1:otro`, `127.0.0.1`, `[::1]:p`, vacío → 403; Origin ausente ok, `http://127.0.0.1:p` ok; `http://localhost:p`, `https://127.0.0.1:p`, `null`, `http://evil.example` → 403 con `{"error":{"codigo":"origen_no_permitido","mensaje":"Pedido rechazado."}}`; el manejador interno no se llama) | tabla (httptest) | ADR 0003 (hueco 8) | `backend/internal/shared/servidor/origen_test.go` |
| a28 | `TestProtegerOrigen_LogSinEncabezados` (pedido rechazado con `Cookie` y `Authorization` centinela: el Debug no los contiene) | unidad | RNF-04, Acepta 3 | `…/servidor/origen_test.go` |
| a29 | `TestBase_DuenoAjeno` (`pos.db`, `-wal`, `-shm` con uid distinto → `ErrPermisos`) | tabla | ADR 0005 (pendiente) | `backend/internal/shared/db/base_test.go` — **ver P1** |
| a30 | `TestRun_PrimerArranqueGeneraClave` (sin clave ni Dueño → `secretos/clave-datos` 0600 de 32 bytes) | integración (proceso en goroutine) | 13 paso 4, RNF-04 | `backend/cmd/server/main_test.go` |
| a31 | `TestRun_ReinicioUsaLaMismaClave` (dos arranques seguidos: mismos bytes, no se regenera) | integración | **Acepta 1** | `backend/cmd/server/main_test.go` |
| a32 | `TestRun_SinClaveConDuenoNoArranca` (Dueño insertado por SQL en la base, clave borrada → error con "Falta la clave de datos. Restaurá un backup con tu frase." y **no** crea archivo) | integración | hueco 5 (decisión del Dueño) | `backend/cmd/server/main_test.go` |
| a33 | `TestRun_NoArrancaPorSecretos` (tabla: sin `secretos/` → "Falta la carpeta de secretos" y no la crea; `secretos/` 0755; clave 0644; clave de 31 bytes; clave enlace) | tabla + integración | huecos 10 y 11 | `backend/cmd/server/main_test.go` |
| a34 | `TestRun_NoArrancaConDatosEscribiblesPorOtros` (carpeta de datos 0777 y 0775) | integración | hueco 10, ADR 0005 | `backend/cmd/server/main_test.go` |
| a35 | `TestRun_SaludRechazaHostAjeno` (servidor real en puerto 0: `/salud` con Host correcto 200, con `Host: localhost:p` 403) | integración | ADR 0003 | `backend/cmd/server/main_test.go` |
| — | Ajuste de las pruebas `TestRun*` existentes: preparan `secretos/` en 0700. No cambia ninguna aserción. | — | — | `backend/cmd/server/main_test.go` |

### Parte (b): Dueño y PIN

| # | Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- | :--- |
| b1 | `TestValidarFormatoPIN_Casos` (ok: `1234`, `12345678`, `0000`; rechazo: `123`, `123456789`, vacío, `12a4`, ` 1234`, `1234\n`, `-123`, `１２３４` de ancho completo, `١٢٣٤` arábigos) | tabla | decisión del Dueño (4 a 8 números) | `backend/internal/shared/usuarios/pin_test.go` |
| b2 | `TestHasheador_FormatoPHC` (coincide con `^\$argon2id\$v=19\$m=19456,t=2,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`, con los parámetros por defecto; no contiene el PIN) | unidad | RNF-04, RF-26 | `…/usuarios/pin_test.go` |
| b3 | `TestHasheador_VerificaCorrectoEIncorrecto` | tabla | RF-26 | `…/usuarios/pin_test.go` |
| b4 | `TestHasheador_SalAleatoria` (mismo PIN, dos hashes distintos, los dos verifican) | unidad | RNF-04 | `…/usuarios/pin_test.go` |
| b5 | `TestHasheador_PepperDeLaClave` (hash hecho con la clave A no verifica con un hasheador de la clave B, aunque el PIN sea el correcto) | unidad | Parada 1 punto 3 | `…/usuarios/pin_test.go` |
| b6 | `TestHasheador_UsaParametrosDelHash` (hash liviano verifica con un hasheador configurado con los parámetros por defecto) | unidad | hueco 13 | `…/usuarios/pin_test.go` |
| b7 | `TestHasheador_HashInvalido` (tabla: `argon2i`, `v=16`, `m=262145`, `t=11`, `p=5`, `m=0`, sal de 15 y 17 bytes, hash de 31 bytes, base64 con relleno o inválida, campos faltantes o de más, vacío → `ErrHashInvalido`; sin pánico y sin calcular Argon2) | tabla | Formatos | `…/usuarios/pin_test.go` |
| b8 | `TestHasheador_Golden` (clave fija + sal fija → PHC exacto de `testdata/`) | golden | Formatos (compatibilidad) | `…/usuarios/pin_test.go` — **ver P2** |
| b9 | `TestHasheador_UnSoloCalculoALaVez` (N verificaciones en paralelo: el máximo de cálculos simultáneos observado es 1; todas responden bien) | concurrencia (`-race`) | contrato 7, RNF-02 | `…/usuarios/pin_test.go` — **ver P2** |
| b10 | `TestAsegurarDueno_PrimerArranque` (crea `nombre='Dueño'`, `rol='DUENO'`, `pin_hash` NULL, activo, fechas = reloj falso en UTC; `creado=true`) | integración (SQLite) | RF-26, hueco 4 | `backend/internal/shared/usuarios/servicio_test.go` |
| b11 | `TestAsegurarDueno_Idempotente` (segunda llamada `creado=false`, una sola fila) | integración | RF-26 | `…/usuarios/servicio_test.go` |
| b12 | `TestAsegurarDueno_Concurrente` (N goroutines → una sola fila de Dueño) | integración + concurrencia | RF-26 (sin índice único, Parada 1 punto 8) | `…/usuarios/servicio_test.go` |
| b13 | `TestAsegurarDueno_DosDuenos` (dos filas `DUENO` activas cargadas por SQL → error; un Dueño con `deleted_at` no cuenta) | integración | Diseño paso 4 | `…/usuarios/servicio_test.go` |
| b14 | `TestUsuario_NoExponeElHash` (`Dueno()` → `TienePIN` correcto; ni `%+v` ni JSON del `Usuario` contienen `$argon2id`) | unidad | RNF-04 | `…/usuarios/servicio_test.go` |
| b15 | `TestFijarPINDueno_GuardaHashYAudita` (`pin_hash` PHC, `updated_at` del reloj; una fila `PIN_DUENO_CONFIGURADO` con dispositivo «Caja PC» y detalle sin PIN ni hash, en la misma transacción) | integración | RF-26, RN-21, Parada 1 punto 6 | `…/usuarios/servicio_test.go` |
| b16 | `TestFijarPINDueno_YaConfigurado` (`ErrPINYaConfigurado`, hash intacto, sin auditoría nueva) | integración | Parada 1 punto 6 | `…/usuarios/servicio_test.go` |
| b17 | `TestFijarPINDueno_FormatoInvalido` (`ErrFormatoPIN`, nada escrito) | integración | decisión del Dueño | `…/usuarios/servicio_test.go` |
| b18 | `TestRequierePIN_Correcto_Acepta2` (`Autorizacion{AutorizadoPor: dueño.ID}`; cero filas nuevas en `log_auditoria`) | integración | **Acepta 2**, RF-26, RN-21, HU-03 (mecanismo) | `…/usuarios/servicio_test.go` |
| b19 | `TestRequierePIN_Incorrecto_Acepta2` (`ErrPINIncorrecto`; **una** fila: `usuario_id`=Dueño, `autorizado_por` NULL, `dispositivo_id` el de la solicitud, `accion`=`PIN_RECHAZADO`, `entidad`=`usuario`, `entidad_id`=Dueño, `detalle_json`=`{"accion_solicitada":"ACCION_PRUEBA","motivo":"incorrecto"}`, fecha del reloj falso; el detalle no contiene el PIN, el `pin_hash` ni la sal) | integración | **Acepta 2**, RN-21, RF-46 | `…/usuarios/servicio_test.go` |
| b20 | `TestRequierePIN_FormatoInvalido` (`ErrFormatoPIN`; una fila con `motivo:"formato"`; no se calcula Argon2) | integración | Acepta 2, contrato 3 | `…/usuarios/servicio_test.go` |
| b21 | `TestRequierePIN_SinPINConfigurado` (`ErrPINSinConfigurar`, cero filas) y `TestRequierePIN_SinDueno` (`ErrSinDueno`, cero filas) | integración | decisión del Dueño (sin PIN se rechaza), contrato 2 | `…/usuarios/servicio_test.go` |
| b22 | `TestRequierePIN_NoTocaIntentosFallidos` (tres rechazos: `intentos_fallidos` y `bloqueado_hasta` sin cambios; tres filas de auditoría) | integración | hueco 7 (bloqueo en PC-4) | `…/usuarios/servicio_test.go` |
| b23 | `TestRequierePIN_RechazoQuedaAunqueLaAccionNoSiga` (después del rechazo la acción de prueba hace rollback de su transacción: la fila `PIN_RECHAZADO` sigue) | integración | RN-21, contrato 4 | `…/usuarios/servicio_test.go` |
| b24 | `TestRequierePIN_DentroDeTransaccionNoCuelga` (llamado con PIN incorrecto dentro de `EnTransaccion` y `ctx` con plazo: vuelve con error antes del plazo + margen) | integración | contrato 1 | `…/usuarios/servicio_test.go` — **ver P3** |
| b25 | `TestRequierePIN_AccionInvalida` (acción vacía → error, sin auditoría) | unidad | contrato (Solicitud) | `…/usuarios/servicio_test.go` — **ver P4** |
| b26 | `TestRequierePIN_HashGuardadoDanado` (`pin_hash` alterado por SQL → `ErrHashInvalido`, no `ErrPINIncorrecto`) | integración | Formatos | `…/usuarios/servicio_test.go` — **ver P4** |
| b27 | `TestAcciones_Catalogo` (incluye `PIN_RECHAZADO` y `PIN_DUENO_CONFIGURADO`; `auditoria.NuevoServicio(…, Acciones()...)` las acepta) | unidad | RF-46 | `…/usuarios/servicio_test.go` |
| b28 | `TestDuenoPIN_PrimeraVez` (lector falso `["7391","7391"]` → PIN fijado, "Listo: el PIN quedó guardado.", auditoría `PIN_DUENO_CONFIGURADO`) | integración (lector falso) | RF-26, hueco 1 (decisión del Dueño) | `backend/cmd/server/duenopin_test.go` |
| b29 | `TestDuenoPIN_Reintentos` (tabla: no coincide y después coincide → ok; formato inválido y después válido → ok; 3 fallos → error, código ≠ 0, `pin_hash` NULL) | tabla + integración | hueco 1 | `…/cmd/server/duenopin_test.go` |
| b30 | `TestDuenoPIN_YaConfigurado` ("El PIN ya está configurado. Para cambiarlo, usá Configuración.", hash intacto) | integración | Parada 1 punto 6 | `…/cmd/server/duenopin_test.go` |
| b31 | `TestDuenoPIN_InterrupcionOEOF` (el lector falso devuelve interrupción o EOF → sale con error, sin escribir nada) | integración | hueco 1 | `…/cmd/server/duenopin_test.go` |
| b32 | `TestDuenoPIN_DesdeCero` (sin clave, sin base y sin Dueño → genera la clave, crea el Dueño y fija el PIN: el camino del instalador de T-PC1-26) | integración | 13 paso 4, RF-26 | `…/cmd/server/duenopin_test.go` |
| b33 | `TestDuenoPIN_SinClaveConDueno` (mismo mensaje y comportamiento que a32) | integración | hueco 5 | `…/cmd/server/duenopin_test.go` |
| b34 | `TestDuenoPIN_ConServidorCorriendo` (`run` levantado en una goroutine y `runDuenoPIN` contra la misma carpeta → ok; `RequierePIN` desde otra instancia del servicio ve el PIN nuevo) | integración | Diseño (busy_timeout) | `…/cmd/server/duenopin_test.go` |
| b35 | `TestLectorPINReal_SinTerminal` (stdin = pipe → se niega con un mensaje claro, sin leer) | unidad | hueco 1 (el PIN no llega por pipe) | `…/cmd/server/duenopin_test.go` — **ver P6** |
| b36 | `TestRun_AvisaFaltaPIN` (Dueño sin PIN → Warn "Falta configurar el PIN del Dueño: corré pos-server dueno-pin" y arranca) y `TestRun_SinAvisoConPIN` | integración | decisión del Dueño | `backend/cmd/server/main_test.go` |
| b37 | `TestAcepta3_NingunSecretoEnLogs` (tabla: formato texto y JSON, nivel Debug. Recorre: generar y cargar la clave; cifrar y descifrar, más un descifrado alterado; arranque sin clave con Dueño; `dueno-pin`; `RequierePIN` bueno, malo y con formato inválido; `DerivarClaveFrase`. Los errores devueltos se registran con el logger, como hará cada llamador. Busca en todo el slog, en stdout/stderr de `dueno-pin` y en `log_auditoria.detalle_json`: la clave en bytes crudos, hex en minúscula y mayúscula, base64 estándar y URL; las dos subclaves; el PIN; la frase; el texto plano; el `pin_hash` entero y su sal y hash por separado) | integración (proceso completo) | **Acepta 3**, RNF-04 | `backend/cmd/server/logs_test.go` |

**Total: 35 filas en (a) y 37 en (b) = 72 filas (74 funciones de prueba, porque b21 y b36 tienen dos cada una).** Además, a5, a9, a14, a27, b1 y b7 son tablas con muchos casos. Las del *Acepta*: **Acepta 1** = a21 + a31 (bordes en a5, a14, a15); **Acepta 2** = b18 + b19 (más b20 a b23); **Acepta 3** = b37 (más a7, a19, a28 en la parte a).

### Problemas para el arquitecto (antes de escribir las pruebas)
- **P1. Dueño ajeno (a6, a29).** Sin root, una prueba no puede crear un archivo con otro uid. Hace falta una costura sin exportar (por ejemplo `var uidProceso = os.Geteuid` en `cifrado` y en `db`) que la prueba reemplace. Sin eso, a6 y a29 quedan sin cubrir o con `t.Skip`, y el pendiente del ADR 0005 se cierra sin prueba.
- **P2. Golden del PHC y semáforo (b8, b9).** La sal sale de `crypto/rand` y el semáforo no se ve desde afuera. Propongo dos costuras sin exportar en `Hasheador`: una fuente de aleatoriedad (`io.Reader`) y un contador o gancho alrededor del cálculo. Sin la primera, b8 se reduce a "verifica un PHC fijo de testdata" (sigue sirviendo). Sin la segunda, b9 no prueba nada útil. b20 ("no calcula Argon2") usa el mismo gancho.
- **P3. Contrato 1 (b24).** Con el PIN **correcto**, `RequierePIN` solo lee (pool de lectura) y no se cuelga dentro de una transacción. Con el **incorrecto**, `RegistrarSolo` espera la única conexión de escritura **hasta que venza el `ctx`**, no el `busy_timeout` (la espera es del pool de `database/sql`, no de SQLite). La prueba afirma "devuelve error cuando vence el plazo". Hay que confirmar que ese es el comportamiento buscado. Si no, hace falta otra protección.
- **P4. Casos sin definir (b25, b26).** El diseño no fija el error de `Solicitud.Accion` vacía ni qué pasa cuando el `pin_hash` guardado está dañado: ¿se audita como rechazo? Propongo: acción vacía → error de programación sin auditoría; hash dañado → `ErrHashInvalido`, sin auditoría y con un log Error sin valores. El arquitecto lo confirma.
- **P5. Vector de Argon2id (a23).** El vector de RFC 9106 usa *secret* y *associated data*, y `argon2.IDKey` de x/crypto no los admite. No sirve tal cual. El golden se genera una vez con la implementación y se fija: protege contra regresiones, pero no demuestra que la implementación sea correcta. Para eso conviene sumar el vector sin *secret*/*ad* de la suite de referencia de `phc-winner-argon2` (en a23), si el arquitecto lo acepta.
- **P6. Chequeo de terminal (b35).** Para poder probar `runDuenoPIN` con el lector falso, el "stdin no es terminal" tiene que vivir dentro del `LectorPIN` real y no en `runDuenoPIN`. La restauración de la terminal ante Ctrl+C (`term.Restore`) no se puede probar sin una pty. Queda como verificación manual (paso 2 del criterio manual), salvo que se acepte una prueba con pty (no hay dependencia para eso y no la propongo).
- **P7. Alcance del *Acepta 3*.** `cifrado` y `usuarios` no reciben logger, así que lo que se ve en slog es lo que registran `main` y los llamadores. b37 registra los errores devueltos con `%v` y con `slog.Any`, igual que lo hará cada consumidor. Si algún paquete suma logs propios, entran solos en la captura.

## Verificación
- Comandos: `make test`, `make lint`. `make test-e2e` no aplica (no hay caja).
- Criterio manual para el Dueño:
  1. Borrar `.dev-data` y correr `make dev`: arranca y crea `.dev-data/secretos/clave-datos` con 0600. El log avisa que falta el PIN.
  2. `make dev-pin`: pide el PIN dos veces sin mostrarlo. Al correrlo de nuevo, dice que ya está configurado.
  3. Reiniciar `make dev`: arranca sin pedir nada.
  4. Borrar `clave-datos` y arrancar: no arranca y muestra "Falta la clave de datos. Restaurá un backup con tu frase."
  5. `chmod 644` sobre la clave: no arranca.
- [Persona]: no aplica.

## Decisiones
- **ADR 0006 "Secretos, PIN y primer arranque":** formato de la clave y del texto cifrado, subclaves HKDF, pepper del PIN, PHC y parámetros, primer arranque y arranque sin clave, `dueno-pin`, Host/Origin, verificación de dueño y permisos, sin puerto ni falso para el cifrado, y riesgos (PIN corto sin bloqueo hasta PC-4).
- Propuestas al documento maestro: ninguna.
- **Dependencias nuevas (requieren aprobación del Dueño):**
  - `golang.org/x/crypto` **v0.59.0** (última estable, 2026-11-11, pide go ≥ 1.26.0, compatible con 1.27.4), por `argon2`. Su go.mod sube `golang.org/x/sys` de v0.49.0 a **v0.50.0** (ya era indirecta).
  - `golang.org/x/term` **v0.48.0** (2026-11-09) para `ReadPassword`, `GetState` y `Restore`. No suma un módulo nuevo al grafo, porque x/crypto v0.59.0 ya lo requiere; pasa a ser directa.
    - *Alternativa sin dependencia directa nueva:* `golang.org/x/sys/unix` (`IoctlGetTermios`/`IoctlSetTermios` con `TCGETS`/`TCSETS`, apagando `ECHO`), unas 30 líneas propias. Se descarta porque es código de terminal propio sin probar contra lo que ya está probado.
    - `stty -echo` con `exec` se descarta: depende de un binario externo y es frágil.
  - Después de `go mod tidy` se anotan en el ADR todas las indirectas que cambien (las que pide x/crypto: `x/net` y `x/text`, si aparecen).
  - Biblioteca estándar, sin aprobación: `crypto/hkdf` y `cipher.NewGCMWithRandomNonce` (Go ≥ 1.24), `crypto/hmac`, `crypto/subtle`.
- `CLAUDE.md` (Stack): se suman x/crypto v0.59.0 y x/term v0.48.0 con referencia al ADR 0006, y se regeneran los adaptadores.

## Qué tiene que aprobar el Dueño en la Parada 1
1. Partir la tarea en (a) cifrado y arranque, y (b) Dueño y PIN.
2. Dependencias: x/crypto v0.59.0, x/term v0.48.0 (o la alternativa con x/sys) y la suba indirecta de x/sys a v0.50.0.
3. **Pepper del PIN** con una subclave de la clave de datos. Si alguien se lleva solo `pos.db`, no puede probar los 10.000 PIN. A cambio, sin la clave de datos el PIN tampoco sirve, que es lo mismo que ya pasa con los secretos.
4. Host/Origin dentro de esta tarea (deuda del ADR 0003).
5. Verificar dueño y permisos de la carpeta de datos, de `secretos/` y de `pos.db` en esta tarea (pendiente del ADR 0005). En `make dev` cambia que `secretos/` se crea con 0700.
6. `dueno-pin` solo fija el PIN si todavía no hay uno. Un PIN olvidado no tiene recuperación hasta T-PC1-24/26. Se audita `PIN_DUENO_CONFIGURADO` (además de `PIN_RECHAZADO`).
7. Parámetros de Argon2id: PIN 19 MiB/t=2/p=1 y frase 64 MiB/t=3/p=1.
8. Sin migración 0002 ni índice de "un solo Dueño".
9. El cifrado sin adaptador falso (desvío de la tabla de la skill hexagonal).
10. Confirmar los huecos 4 y 6 a 15 con el criterio recomendado (ya anotado en ESTADO).

## Revisores previstos
revisor-alcance, revisor-seguridad, revisor-datos (auditoría y cambio en `db/base.go`), verificador.

## Fuera de alcance
- Bloqueo tras 5 fallidos y `intentos_fallidos` (T-PC4-02). Cajeros (PC-4).
- Acciones concretas de RN-21 y sus rutas (T-PC1-15/16/18/19/22/23/24).
- Cambio y recuperación del PIN (T-PC1-24/26).
- Pedir la frase, el formato del backup y envolver la clave (T-PC1-25).
- `systemd-creds`, usuario `pos` y unidad systemd (T-PC1-26).
- Token por dispositivo y sesión (T-PC1-08 / AND). Rotación de la clave de datos.
- Guardar secretos concretos (T-PC1-07, T-PC2, T-PC3-01).

## Riesgos
- **PIN corto sin bloqueo hasta PC-4.** Lo mitigan escuchar solo en loopback, Host/Origin, un Argon2 a la vez y la auditoría de cada rechazo. Va al ADR.
- **`pos.db` con una clave de otra instalación** (por ejemplo, una base copiada a mano): arranca, pero los secretos dan "dañado" y el PIN no valida. Detectarlo al arrancar pediría un valor testigo guardado, que es una columna o tabla fuera de 7.2 → descartado. Se anota.
- **Deadlock** si alguien llama a `RequierePIN` dentro de una transacción. Lo cubren el contrato documentado y una prueba.
- **Memoria de Argon2** frente a RNF-02, con el pendiente 9 sin confirmar. Hay un semáforo, y los parámetros viajan en el hash, así que se pueden ajustar.
- **Go no garantiza borrar las claves de la memoria.** Se acepta: el modelo de amenaza es local.
- **Fugas por texto libre en errores.** Se mitigan con sentinelas sin datos y con la prueba global de logs.
- Alternativas descartadas:
  - ruta HTTP de primer arranque (carrera, hueco 1b);
  - `POS_PIN_INICIAL` (expone el PIN, 1c);
  - tabla `secreto` genérica (fuera de 7.2, 12b);
  - usar la clave de datos directa para AES y para el pepper (sin separación de usos);
  - clave con cabecera de texto (sin beneficio, complica `systemd-creds`).
