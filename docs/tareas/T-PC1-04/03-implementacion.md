# Implementación — T-PC1-04

## Parte (a): cifrado y arranque

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-11-30 | qa-pruebas | Pruebas a1 a a35 y vectores golden, con esqueletos solo de firmas. Validadas contra un prototipo descartable (verde con `-race`, 3 repeticiones); el prototipo no queda en el árbol. |
| 2026-11-30 | dev-backend | Ronda 1 de revisión (a): hallazgos 1 a 5 corregidos, con prueba primero. `make test` y `make lint` en verde. |
| 2026-11-30 | dev-backend | Implementación de la parte (a). `make test` y `make lint` en verde; a1–a35 (35 funciones) en verde, también con `-race -count=3`. Guardarraíles: 0 errores, 1 aviso (falso positivo, ver abajo). |

### Dependencia
`golang.org/x/crypto v0.59.0` (aprobada) como directa en `backend/go.mod`. Por MVS sube `golang.org/x/sys` de v0.49.0 a v0.50.0 (indirecta, ya prevista en el plan). `go mod tidy` no cambia nada más. `x/term` no entra (parte b).

### Archivos de prueba
| Archivo | Pruebas |
| :--- | :--- |
| `backend/internal/shared/cifrado/clave_test.go` | a1 a a8 |
| `backend/internal/shared/cifrado/permisos_test.go` | a9, a10 |
| `backend/internal/shared/cifrado/aesgcm_test.go` | a11 a a20 |
| `backend/internal/shared/cifrado/reinicio_test.go` | a21 (**Acepta 1**) |
| `backend/internal/shared/cifrado/argon2_test.go` | a22 a a25 (con el vector de referencia de P5) |
| `backend/internal/shared/cifrado/ayudas_test.go`, `export_test.go` | ayudas y costura `FijarUIDProceso` (P1) |
| `backend/internal/shared/cifrado/testdata/vectores.json` | clave de prueba 00..1f, subclaves HKDF, tres textos `v1:`, Argon2id liviano y por defecto, vector de referencia de phc-winner-argon2 |
| `backend/internal/shared/registro/registro_test.go` | a26 (agregada) |
| `backend/internal/shared/servidor/origen_test.go` | a27, a28 |
| `backend/internal/shared/db/dueno_test.go` | a29 (prueba interna, `package db`) |
| `backend/cmd/server/main_test.go` | a30 a a35 y ajuste de las `TestRun*` existentes |

Los golden se calcularon una sola vez con la biblioteca estándar (`crypto/hkdf`, `cipher.NewGCMWithRandomNonce`) y `x/crypto/argon2` siguiendo "Formatos" del plan, no con la implementación. El vector de referencia de Argon2id (`password`/`somesalt`, m=65536, t=2, p=1) coincide con el hash y el PHC de `src/test.c` de phc-winner-argon2. Como `DerivarClaveFrase` exige una sal de 16 bytes o más y la sal de la referencia tiene 8, a23 lo cubre en dos pasos: la referencia contra `argon2.IDKey` de la versión fijada y `DerivarClaveFrase == argon2.IDKey` sin transformaciones.

### Esqueletos (solo firmas, sin lógica)
- `internal/shared/cifrado/{doc,clave,permisos,aesgcm,argon2}.go`: tipos, sentinelas y funciones del plan. Las funciones devuelven `sin implementar` o ceros. `ParametrosPIN` y `ParametrosFrase` valen cero. `ClaveDatos` todavía no tiene los métodos de redacción. Incluye la costura `var uidProceso = os.Geteuid`.
- `internal/shared/servidor/origen.go`: `ProtegerOrigen` devuelve el manejador sin filtrar.
- `internal/shared/db/base.go`: solo la costura `uidDe` (sin usar todavía en `prepararArchivo`).
- `cmd/server/main.go` y `registro.go` no se tocaron.

### Firmas y costuras fijadas por las pruebas
```go
// servidor: el plan no decía cómo recibe el logger para el Debug del rechazo.
func ProtegerOrigen(addr string, h http.Handler, logger *slog.Logger) http.Handler
// cifrado (sin exportar; P1): uid del proceso, usado por CargarClave,
// VerificarCarpetaPrivada y VerificarArchivoPrivado.
var uidProceso = os.Geteuid
// db (sin exportar; P1): dueño de cada archivo. Es por archivo y no
// uidProceso, así a29 puede hacer ajeno solo el -wal o solo el -shm.
var uidDe = func(info fs.FileInfo) int
```
`ClaveDatos` se redacta también **por valor** (`*c`, dentro de un struct): sus métodos van con receptor de valor.

### Contratos que las pruebas precisan (dentro de lo que dice el plan)
- `CargarClave` sobre un enlace (válido o colgante) da error, pero **no** `ErrClaveInexistente`. Si no, `inicializar` generaría otra clave. Sobre una FIFO no se cuelga (plazo de 5 s).
- `GenerarClave` con un enlace colgante en el lugar de la clave falla y no crea el destino.
- `VerificarCarpetaPrivada` sobre una ruta inexistente envuelve `fs.ErrNotExist`, para que `inicializar` pueda decir "Falta la carpeta de secretos".
- `Descifrar` valida el propósito antes que el formato: con un propósito inválido da `ErrProposito`. Si el base64 es válido pero los bytes no alcanzan para nonce + tag, da `ErrSecretoDanado` (no `ErrFormatoCifrado`).
- `run`: sin `secretos/` o con la carpeta de datos escribible por otros, no crea `pos.db`. Esas verificaciones van antes de `db.Abrir`, como dice el paso 1 del plan. Ante una clave inválida (0644, 31 bytes, enlace), no la toca.
- a29 espera `db.ErrPermisos`. Hoy su texto dice "permisos más abiertos que 0600": conviene que dev-backend lo generalice (por ejemplo, "permisos o dueño inseguros").

### Casos que agregué además de las filas del plan (todos dentro del contrato del plan)
- a1 con umask 0o022 y 0o000. a2 con un archivo previo cualquiera y con un enlace colgante.
- a5: clave 0400 válida y enlace colgante.
- a9: `secretos` en 0710 y datos en 0700. a10: 0400 y 0602.
- a25: `Pasadas` o `Hilos` en 0 dan error y no pánico (`argon2.IDKey` entra en pánico con esos valores). **Es lo único que agrega una validación que no está escrita en el plan.** Si el arquitecto no la quiere, se sacan esos dos casos.
- a34 también con 0757.

### Ajuste de pruebas existentes (`cmd/server/main_test.go`)
- `envBase`, `TestRunArrancaYApaga` y `TestRunNoCreaCarpetas` preparan `secretos/` con 0700 (helper `prepararSecretos`).
- `TestRunNoCreaCarpetas`: además de `pos.db`, `-wal` y `-shm`, acepta como nuevo `secretos/clave-datos`. **Amplía lo permitido.** El primer arranque ahora crea ese archivo, así que sin este cambio la prueba fallaría con la implementación correcta.

### Rojo obtenido (con los esqueletos)
`go vet`, staticcheck y gofmt pasan. Guardarraíles: 0 errores y 0 avisos. `go test ./...`: config, dinero, flags, outbox, auditoría, reloj y migrations siguen en verde. Las `TestRun*` existentes también pasan.

| Prueba | Falla por |
| :--- | :--- |
| a1–a3, a5 (casos válidos y de error tipado), a6, a7, a8, a20 | `CargarClave`/`GenerarClave`: `sin implementar` |
| a9, a10 (casos ok y `ErrPermisos`) | `VerificarCarpetaPrivada`/`VerificarArchivoPrivado`: `sin implementar` |
| a11–a17, a19, a21 | `Cifrar`/`Descifrar`: `sin implementar` (no da los sentinelas esperados) |
| a22 | `ParametrosPIN = {0 0 0}`; quiero 19456/2/1 (y lo mismo con la frase) |
| a23 (golden y "Argon2id sin transformaciones"), a24, a25 (casos válidos) | `DerivarClaveFrase: sin implementar` |
| a26 | `EsSensible("pepper") = false` (y `"Pepper"`): falta sumar `pepper` a `segmentosSensibles` |
| a27, a28 | rechazos con código 200 en lugar de 403, el interno corre y no hay JSON de error |
| a29 | `Abrir con pos.db de otro dueño = <nil>; quiero ErrPermisos` (los cuatro casos) |
| a30, a31 | `no está la clave de datos` |
| a32 | no puede borrar la clave porque el primer arranque no la creó |
| a33, a34 | `run arrancó … con configuración inválida` |
| a35 | `GET /salud con Host localhost:p = 200; quiero 403` (y lo mismo con Origin ajeno) |

Pasan ya con los esqueletos porque prueban ausencias o rechazos: a4, a18, los casos de error genérico de a5 (enlaces), a9 (enlace y archivo), a10 (carpeta y FIFO), a25 (casos de error), el control de a29, los casos "pasa" de a27 y el subtest "vector de referencia" de a23, que prueba la biblioteca fijada.

### Implementación (dev-backend)

#### Archivos tocados
| Archivo | Qué |
| :--- | :--- |
| `backend/internal/shared/cifrado/clave.go` | `ClaveDatos` (redacción por valor: `String`, `GoString`, `Format`, `LogValue`, `MarshalJSON`), `GenerarClave`, `CargarClave`, `ClaveAleatoria`, `Subclave` (HKDF-SHA256 de `crypto/hkdf`). |
| `backend/internal/shared/cifrado/permisos.go` | `VerificarCarpetaPrivada` (Lstat) y `VerificarArchivoPrivado` (fstat), con la costura `uidProceso`. |
| `backend/internal/shared/cifrado/aesgcm.go` | `Cifrador` con `cipher.NewGCMWithRandomNonce`, formato `v1:`, AAD por propósito, tope 1 MiB. |
| `backend/internal/shared/cifrado/argon2.go` | Parámetros por defecto y `DerivarClaveFrase` (Argon2id puro). |
| `backend/internal/shared/cifrado/doc.go` | Saca la marca de esqueleto; anota que no es un puerto. |
| `backend/internal/shared/registro/registro.go` | Suma `pepper` a `segmentosSensibles` (a26). |
| `backend/internal/shared/servidor/origen.go` | `ProtegerOrigen(addr, h, logger)`: Host exacto, Origin exacto si viene (un solo valor), 403 JSON, Debug con método, ruta, Host y Origin recortados a 100 caracteres; sin otros encabezados. |
| `backend/internal/shared/db/base.go` | `prepararArchivo` usa `uidDe` y exige el uid del proceso en `pos.db`, `-wal` y `-shm`. Texto de `ErrPermisos` generalizado: "la base de datos tiene permisos o dueño inseguros". |
| `backend/cmd/server/inicio.go` (nuevo) | `inicializar(ctx, cfg, logger) (*db.Base, *cifrado.ClaveDatos, error)`, `hayDueno`, `errInicio` (mensaje para el Dueño + causa técnica) y `registrarNoArranca`. |
| `backend/cmd/server/main.go` | Usa `inicializar` (reemplaza el `os.Stat` de la carpeta de datos y el `db.Abrir` directo) y envuelve el mux con `ProtegerOrigen(ln.Addr().String(), …)`. `archivoBase` pasó a `inicio.go`. |
| `Makefile` | `dev` crea `.dev-data` y `.dev-data/secretos` con `mkdir -p -m 0700`. |

#### Desvíos del plan
1. **`GenerarClave` publica con `link(2)` en lugar de abrir el destino con `O_CREATE|O_EXCL|O_NOFOLLOW`.** Escribe los 32 bytes en un temporal de la misma carpeta (`os.CreateTemp`, 0600, fsync), lo enlaza a `clave-datos` (falla con `EEXIST` si el nombre existe, sea archivo o enlace, colgante o no) y borra el temporal; después hace fsync de la carpeta. Motivo: con `O_EXCL` directo, el proceso que pierde la carrera (paso 3 de `inicializar`, "vuelve a `CargarClave`") podía leer una clave a medio escribir y fallar con `ErrClaveInvalida`. Con `link` la clave aparece completa o no aparece. Contrato igual: nunca pisa nada, `fs.ErrExist` al perder, no crea la carpeta. Si se corta la luz entre crear el temporal y borrarlo, puede quedar un `.clave-datos-*.tmp` en `secretos/` (inofensivo, 0600).
2. **`servidor.go` no se tocó.** El envoltorio con `ProtegerOrigen` se hace en `main.go`, que es donde se conoce la dirección real del listener. `NuevoMux` sigue igual.
3. **`hayDueno` cuenta cualquier fila `rol = 'DUENO'`, también con `deleted_at`.** Es la consulta mínima pedida (sin adelantar `usuarios`). Criterio conservador: si alguna vez hubo un Dueño, la base ya se inicializó y puede tener datos cifrados con la clave perdida, así que no se genera otra. En la parte (b), `AsegurarDueno`/`HayDueno` siguen el plan (`deleted_at IS NULL`); conviene que `inicializar` mantenga este criterio para la clave o que el arquitecto decida.
4. **Validación extra en `DerivarClaveFrase`:** `Pasadas` o `Hilos` en 0 dan error (aceptado por el orquestador; `argon2.IDKey` entra en pánico).
5. **Firma `ProtegerOrigen(addr, h, logger)`** y costura `uidDe` en `db` (aceptadas por el orquestador).
6. **Orden en `run`:** los feature flags se siguen cargando antes de `inicializar` (como antes de la tarea, antes de abrir la base). `inicializar` no los lee porque `dueno-pin` (b) no los necesita.

#### Notas
- `CargarClave` abre con `O_NOFOLLOW|O_NONBLOCK|O_CLOEXEC`: un enlace da `ErrClaveInvalida` (no `ErrClaveInexistente`), una FIFO no cuelga y termina en `ErrClaveInvalida` por no ser archivo común. Orden de chequeos: tipo → dueño y permisos → tamaño.
- `Descifrar` valida el propósito antes que el formato; base64 estricto (`RawURLEncoding.Strict()`); menos de 28 bytes → `ErrSecretoDanado`. Los errores son sentinelas sin datos; los de `CargarClave`/`GenerarClave` llevan solo la ruta.
- Mensajes de arranque al Dueño (campo `motivo` del log Error "no arranca"; el detalle técnico va en `error`): "Falta la carpeta de datos.", "La carpeta de datos tiene permisos inseguros.", "No se puede usar la carpeta de datos." (enlace o no es carpeta), "Falta la carpeta de secretos.", "No se puede usar la carpeta de secretos." (enlace o no es carpeta), "La carpeta de secretos tiene permisos inseguros.", "No se pudo abrir la base de datos.", "Falta la clave de datos. Restaurá un backup con tu frase.", "La clave de datos tiene permisos inseguros.", "La clave de datos no es válida.", "No se pudo crear la clave de datos." Se armaron con un tipo de error propio para no chocar con ST1005 (mayúscula y punto).
- Guardarraíles: aviso en `cmd/server/inicio.go` por `logger.Info("primer arranque: clave de datos generada", "carpeta", …)`. Falso positivo: registra solo la ruta de la carpeta, nunca la clave.
- No se agregó nada de la parte (b): ni `usuarios`, ni `dueno-pin`, ni `x/term`, ni el aviso de "falta PIN".
- Docs (ADR 0006, actualización de ADR 0003/0005, CHANGELOG, CLAUDE.md) quedan para después, como pidió el orquestador.
- a29 (`TestBase_DuenoAjeno`) quedó en `backend/internal/shared/db/dueno_test.go` (prueba interna, `package db`, para reemplazar `uidDe`), no en `base_test.go` como decía el plan.

### Ronda 1 de revisión (parte a)
| # | Hallazgo | Prueba (rojo → verde) | Corrección |
| :--- | :--- | :--- | :--- |
| 1 | (datos) Generar o negarse cuenta todos los DUENO, también los dados de baja | a32 pasa a tabla: "Dueño activo" y "Dueño dado de baja" (`insertarDueno(t, dir, deBaja)`). Ya pasaba: queda como resguardo del contrato. | Contrato explícito en el comentario de `hayDueno` (`cmd/server/inicio.go`): no filtrar `deleted_at` ni reemplazarlo por `usuarios.HayDueno` si filtra. Se mantiene el desvío 3. |
| 2 | (datos) `-wal`/`-shm` sin `pos.db` | `TestBase_WALySHMSinBase` en `db/dueno_test.go`: `-wal` 0644, `-shm` 0640, `-wal` y `-shm` ajenos → `ErrPermisos` y no crea `pos.db`. Rojo: `Abrir = <nil>`. | `prepararArchivo` revisa `-wal` y `-shm` (si existen) **antes** de crear `pos.db`; después revisa `pos.db` si ya existía. Helper `revisarArchivo`. |
| 3 | (seguridad) Topes de Argon2id | a25 suma "en el tope" (ok) y "sobre el tope" (error) para m=262144, t=10, p=4. Rojo: 3 casos sin error. | `DerivarClaveFrase` rechaza m > 262144 KiB, t > 10, p > 4 (los mismos topes del PHC del plan). |
| 4 | (alcance) Permisos de `.dev-data` existentes | — (Makefile) | `dev`: `mkdir -p -m 0700 .dev-data/secretos` y `chmod 0700 .dev-data .dev-data/secretos`. |
| 5 | (alcance) Bitácora | — | Mensajes de carpeta completos en "Notas" y ubicación de a29. |

No se corrigen (van al ADR): temporales `.clave-datos-*.tmp` que pueden quedar tras un corte, y `pos.db` creada antes de validar la clave.

## Parte (b): Dueño y PIN

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-11-30 | qa-pruebas | Pruebas b1 a b37 (39 funciones) y vectores golden del PHC, sin código de producción. Validadas contra un prototipo descartable fuera del árbol (verde con `-race -count=3`; staticcheck sin avisos en los `_test.go`); el prototipo no queda en el repositorio. Mutaciones comprobadas: sin semáforo, b9 falla; con el PIN impreso en la salida de `dueno-pin`, b37 falla. |
| 2026-11-30 | dev-backend | Implementación de la parte (b). b1–b37 (39 funciones) en verde; `make test`, `make lint` y `go test -race -count=1 ./...` en verde. Guardarraíles: 0 errores, 3 avisos (falsos positivos, ver abajo). |

### Archivos de prueba
| Archivo | Pruebas |
| :--- | :--- |
| `backend/internal/shared/usuarios/pin_test.go` | b1 a b9 |
| `backend/internal/shared/usuarios/servicio_test.go` | b10 a b27 (b21 son dos funciones: `TestRequierePIN_SinPINConfigurado` y `TestRequierePIN_SinDueno`) |
| `backend/internal/shared/usuarios/export_test.go` | costuras de P2 (`package usuarios`) |
| `backend/internal/shared/usuarios/testdata/vectores.json` | clave de prueba 00..1f (la misma de `cifrado`), pepper, PIN `7391`, sal fija y dos PHC (liviano 64/1/1 y por defecto 19456/2/1) |
| `backend/cmd/server/duenopin_test.go` | b28 a b35, lector falso y ayudas compartidas |
| `backend/cmd/server/main_test.go` | b36 (`TestRun_AvisaFaltaPIN`, `TestRun_SinAvisoConPIN`) y ajuste de `insertarDueno` (ver abajo) |
| `backend/cmd/server/logs_test.go` | b37 (**Acepta 3**), formatos texto y JSON |

Los PHC golden se calcularon una sola vez con la biblioteca estándar (`crypto/hkdf`, `crypto/hmac`) y `x/crypto/argon2` siguiendo "Formatos" del plan, no con la implementación. El pepper coincide con la subclave `pin/pepper/v1` de `cifrado/testdata/vectores.json`.

### Símbolos que las pruebas esperan (los crea dev-backend)
`shared/usuarios`: todo lo de "API de los paquetes" del plan, con estas precisiones:
```go
// Hasheador: dos campos sin exportar (costuras de P2, usadas desde export_test.go).
type Hasheador struct {
    // …pepper, params, semáforo…
    aleatorio io.Reader // sal; por defecto crypto/rand.Reader. Hashear lee 16 bytes (io.ReadFull).
    calcular  func(clave, sal []byte, pasadas, memoriaKiB uint32, hilos uint8, largo uint32) []byte // por defecto argon2.IDKey
}
// calcular se llama con el semáforo tomado (contrato 7), una vez por Hashear o Verificar.
```
`cmd/server`:
```go
type LectorPIN interface {
    LeerPIN(ctx context.Context, mensaje string) (registro.Secreto, error) // muestra mensaje y lee sin eco
}
func runDuenoPIN(ctx context.Context, getenv func(string) string, lector LectorPIN, stdout, stderr io.Writer) error
func nuevoLectorTerminal(entrada *os.File, salida io.Writer) LectorPIN // el real, con x/term
var errSinTerminal error // LeerPIN sobre algo que no es terminal; su texto habla de "terminal"
```
Y en `run`: `AsegurarDueno` (vía `inicializar`) y el Warn con el texto exacto "Falta configurar el PIN del Dueño: corré pos-server dueno-pin".

### Contratos que las pruebas precisan (dentro del plan)
- **Mensajes de `dueno-pin`:** el lector recibe exactamente "PIN del Dueño (4 a 8 números):" y "Repetilo:". "Listo: el PIN quedó guardado.", "El PIN ya está configurado. Para cambiarlo, usá Configuración." y, ante formato inválido, el texto de `ErrFormatoPIN` aparecen en stdout o stderr (las pruebas miran los dos juntos).
- **Reintentos (b29):** las secuencias del lector sirven tanto si un PIN de formato inválido pide "Repetilo" como si vuelve a empezar. Tope: 6 lecturas. Después de 3 fallos, error y nada escrito.
- **Error del lector (b31):** cualquier error del lector (EOF o interrupción) corta sin reintentar y `runDuenoPIN` lo devuelve envuelto (`errors.Is`).
- **Ya configurado (b30):** `runDuenoPIN` devuelve un error con `errors.Is(err, usuarios.ErrPINYaConfigurado)` y no llama al lector. Sin clave y con Dueño (b33), tampoco lo llama.
- **b24 (P3):** con el PIN incorrecto dentro de una transacción, `errors.Is(err, context.DeadlineExceeded)` y vuelve antes de plazo + 5 s. Con el correcto, dentro de la transacción autoriza: la lectura del Dueño va por el pool de lectura.
- **b25 (P4):** acción vacía da un error que no es `ErrPINIncorrecto` ni `ErrFormatoPIN`, no autoriza y no audita, con cualquier PIN. No se fija un sentinela.
- **b26 (P4):** hash dañado → `ErrHashInvalido`, sin autorizar ni auditar. No se prueba el log Error: `Servicio` no recibe logger en la firma del plan.
- **b7:** además de los casos del plan, `t=0` y `p=0` (con `argon2.IDKey` entran en pánico), `m` negativa, que desborda `uint32` o no numérica, `p` faltante, parámetro de más, hash de 33 bytes y base64 URL. Todos `ErrHashInvalido` sin calcular Argon2.
- **b15:** la fila `PIN_DUENO_CONFIGURADO` lleva `usuario_id` = Dueño, `entidad` = `usuario` y `entidad_id` = Dueño. El plan fija `entidad` solo para `PIN_RECHAZADO`; se usa el mismo criterio. Subcaso "misma transacción": con la auditoría fallando (catálogo vacío), el `pin_hash` no queda.
- **b12:** la concurrencia se prueba con dos `db.Base` sobre el mismo archivo (como dos procesos), además de varias goroutines.
- **b37:** el PIN se busca como número suelto (sin dígitos pegados), para no confundirlo con un puerto, una hora o una carpeta temporal. La frase también se busca por su prefijo ASCII (`frase-centinela-`), por si la `ñ` sale escapada. Las líneas que registran valores secretos a propósito llevan la marca `guardarrailes:permitir`.

### Desvíos del plan
1. **Ajuste de `insertarDueno` (a32, `main_test.go`).** Con la parte (b), `run` crea el Dueño. El helper anterior insertaba otro y leía "el" Dueño con `QueryRow`, así que el caso "Dueño dado de baja" fallaría con la implementación correcta. Ahora reutiliza el Dueño si ya hay uno, le pone `deleted_at` en el caso de baja y verifica que no quede ninguno activo. **No debilita la prueba:** sigue cubriendo los dos casos de a32.
2. **ST1005:** los textos de los sentinelas del plan (`ErrFormatoPIN`, `ErrPINIncorrecto`, …) empiezan con mayúscula y terminan en punto, así que staticcheck los marca. Las pruebas usan `errors.Is` y solo buscan el texto en la salida de `dueno-pin`. dev-backend puede resolverlo como en la parte (a), con un tipo de error propio.

### Rojo obtenido (árbol real, sin código de producción)
`go test ./...`: todos los paquetes en verde salvo:
- `internal/shared/usuarios` [build failed]: `export_test.go: undefined: Hasheador` (falta todo el paquete).
- `cmd/server` [build failed]: `internal/shared/usuarios: no non-test Go files` (y faltan `LectorPIN`, `runDuenoPIN`, `nuevoLectorTerminal`, `errSinTerminal`).

No hay otro motivo de rojo. Contra el prototipo, las 39 funciones pasan, y las pruebas existentes de `cmd/server` (incluida a32 con el helper ajustado) siguen en verde.

### Implementación (dev-backend)

#### Dependencia
`golang.org/x/term v0.48.0` (aprobada). `go get` + `go mod tidy`: pasa a directa en `backend/go.mod` y suma sus dos líneas en `go.sum`. No cambia ninguna otra versión (x/sys sigue en v0.50.0).

#### Archivos tocados
| Archivo | Qué |
| :--- | :--- |
| `backend/internal/shared/usuarios/doc.go` (nuevo) | Paquete "Usuarios/PIN" (10.1). |
| `backend/internal/shared/usuarios/pin.go` (nuevo) | `ValidarFormatoPIN` (dígitos ASCII, 4 a 8), sentinelas, `Hasheador` (pepper `pin/pepper/v1`, HMAC-SHA256 + Argon2id, PHC con base64 estándar sin relleno y estricto, límites m/t/p/sal/hash, `subtle.ConstantTimeCompare`, semáforo de 1 alrededor de `calcular`) y las costuras `aleatorio`/`calcular` de P2. |
| `backend/internal/shared/usuarios/servicio.go` (nuevo) | `Acciones`, `Usuario`, `Servicio` (`HayDueno`, `Dueno`, `AsegurarDueno`, `FijarPINDueno`, `RequierePIN`), `Solicitud`, `Autorizacion`. |
| `backend/cmd/server/lectorpin.go` (nuevo) | `LectorPIN`, `errSinTerminal`, `nuevoLectorTerminal` (x/term: `IsTerminal`, `GetState`, `ReadPassword`, `Restore` al cancelarse el ctx). |
| `backend/cmd/server/duenopin.go` (nuevo) | `runDuenoPIN`: `inicializar`, "ya configurado", hasta 3 intentos, `FijarPINDueno` con «Caja PC». |
| `backend/cmd/server/inicio.go` | `inicializar` devuelve `*arranque` y hace `AsegurarDueno` (paso 4). Arma la auditoría con `usuarios.Acciones()` y el `Hasheador` con `ParametrosPIN`. |
| `backend/cmd/server/main.go` | Despacho por `os.Args` (`dueno-pin`), Warn "Falta configurar el PIN del Dueño: corré pos-server dueno-pin" si el Dueño no tiene PIN. |
| `Makefile` | Objetivo `dev-pin` (mismo entorno que `dev`, corre `go run ./cmd/server dueno-pin`). |
| `backend/go.mod`, `backend/go.sum` | x/term v0.48.0. |

#### Desvíos del plan
1. **Firma de `inicializar`:** devuelve `(*arranque, error)` con base, clave, auditoría, servicio de usuarios y el Dueño, en lugar de `(base, clave, error)`. Así `run` y `dueno-pin` comparten el mismo armado. Si `AsegurarDueno` falla (por ejemplo, dos Dueños activos), no arranca con "No se pudo preparar el usuario Dueño.".
2. **`main` rechaza argumentos desconocidos** ("Uso: pos-server [dueno-pin]", código 1). Antes se ignoraban; así un error de tipeo (`dueno_pin`) no levanta el servidor.
3. **`dueno-pin` con formato inválido no pide "Repetilo"**: avisa con el texto de `ErrFormatoPIN` y cuenta como intento. Las pruebas admiten las dos variantes.
4. **Textos extra de `dueno-pin`** (no fijados por el plan): "Los dos PIN no coinciden.", "Demasiados intentos: el PIN no quedó guardado.", "Se canceló: el PIN no quedó guardado.", "Corré dueno-pin desde una terminal: el PIN no se puede pasar por un pipe." y "No se pudo guardar el PIN.". Los mensajes de lectura van a stderr (junto con los avisos); "Listo…" va a stdout. Si `inicializar` falla, además del log imprime el mensaje corto en stderr.
5. **`FijarPINDueno` calcula Argon2 fuera de la transacción** (no retiene la conexión de escritura) y adentro vuelve a leer el Dueño y hace `UPDATE … WHERE pin_hash IS NULL`; si no afecta una fila, `ErrPINYaConfigurado`.
6. **`Hashear` también valida el formato del PIN** (`ErrFormatoPIN`) y que los parámetros del hasheador estén en los límites del PHC.
7. **`leerPHC` exige números canónicos** en m/t/p (sin ceros adelante ni signos), además de los límites del plan.
8. **ST1005:** los sentinelas con texto para el usuario (`ErrFormatoPIN`, `ErrPINIncorrecto`, `ErrPINSinConfigurar`, `ErrPINYaConfigurado`) usan un tipo propio comparable (`errUsuario`), como en la parte (a). `ErrSinDueno` y `ErrHashInvalido` son `errors.New`.
9. **Log Info nuevo** al crear el Dueño: "primer arranque: usuario Dueño creado" con `usuario_id`.
10. **Si la auditoría del rechazo falla**, `RequierePIN` devuelve `errors.Join(ErrPINIncorrecto|ErrFormatoPIN, err)`; con eso b24 ve `context.DeadlineExceeded`.

#### Notas
- `hayDueno` de `inicio.go` (todos los DUENO, también con baja) sigue decidiendo si se genera la clave; `usuarios.HayDueno` filtra `deleted_at`, como dice el plan. No se reemplazó uno por el otro.
- Ctrl+C: `main` ya captura SIGINT/SIGTERM con `signal.NotifyContext`. `LeerPIN` lee en una goroutine y, si el ctx se cancela, hace `term.Restore` y devuelve `ctx.Err()`; la goroutine queda bloqueada en la lectura hasta que el proceso termina (enseguida). Queda para la verificación manual (P6).
- Probado a mano con el binario: `echo 1234 | pos-server dueno-pin` → "Corré dueno-pin desde una terminal…", código 1; `pos-server foo` → uso, código 1. La terminal real (sin eco y Ctrl+C) no se pudo probar acá (sin pty).
- Guardarraíles, 3 avisos "log que menciona un secreto", falsos positivos: `duenopin.go` (dos `logger.Error` con un mensaje que dice "PIN" y solo el error, sin valores) e `inicio.go` (el log de la clave generada de la parte a, solo la carpeta).

#### Dudas para el arquitecto
- ~~Un Dueño con `activo = 0` autoriza con `RequierePIN`.~~ Resuelta en la ronda 1 de revisión (b), hallazgo 1.

### Ronda 1 de revisión (parte b)
| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-11-30 | dev-backend | Hallazgos 1 a 3 corregidos (el 1 con la prueba primero). `make test`, `make lint` y `go test -race -count=1 ./...` en verde: 40 funciones de (b). |

| # | Hallazgo | Prueba (rojo → verde) | Corrección |
| :--- | :--- | :--- | :--- |
| 1 | (seguridad, importante) Un Dueño con `activo = 0` autorizaba | `TestDuenoInactivo_NoAutoriza` en `usuarios/servicio_test.go` (RN-21), con tres subpruebas. `RequierePIN`: con PIN correcto, incorrecto o de formato inválido da `ErrSinDueno`, sin autorizar, sin auditar y sin calcular Argon2. `FijarPINDueno`: `ErrSinDueno` y sin `pin_hash`. `AsegurarDueno`: devuelve el mismo Dueño inactivo y no crea otro. Rojo: autorizaba con el correcto, auditaba los otros dos, calculaba Argon2 dos veces y fijaba el PIN. | `RequierePIN` revisa `Activo` después de leer el Dueño y antes del PIN. `FijarPINDueno` lo revisa antes de hashear y otra vez dentro de la transacción. `AsegurarDueno` no cambia. |
| 2 | (datos, menor) `RowsAffected` mezclado con "ya configurado" | — (no se puede provocar el error de `RowsAffected` con el driver) | Un error de `RowsAffected` se envuelve con `%w` ("guardar el PIN del Dueño"); solo `n != 1` da `ErrPINYaConfigurado`. |
| 3 | (menor) Nombre de `hayDueno` en `cmd/server/inicio.go` | — (renombre) | Ahora se llama `huboDueno`; el comentario explica que cuenta también los dados de baja y que no hay que unificarlo con `usuarios.HayDueno`. |

#### Desvío nuevo
11. **`hayDueno` → `huboDueno`** (`cmd/server/inicio.go`, revisión b, hallazgo 3): es la función que decide si se genera la clave de datos y cuenta todos los DUENO, también con `deleted_at`. El nombre distinto evita confundirla con `usuarios.HayDueno`, que filtra las bajas como dice el plan. El comportamiento no cambia (desvío 3 de la parte a).

#### Nota
- Con el Dueño inactivo y sin PIN, `dueno-pin` pide el PIN y recién al guardarlo falla con "No se pudo guardar el PIN." (`ErrSinDueno`), sin escribir nada. No se agregó un chequeo previo porque no estaba pedido; si se quiere, va junto al de "ya configurado".
