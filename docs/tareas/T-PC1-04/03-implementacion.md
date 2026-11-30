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
