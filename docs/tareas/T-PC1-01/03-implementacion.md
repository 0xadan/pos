# Implementación — T-PC1-01

## Stubs de qa-pruebas (solo firmas, sin lógica)
`backend/go.mod` (`module pos/backend`, `go 1.27.4`, todavía sin `tool` staticcheck) y:

| Paquete | Firma | Stub devuelve |
| :--- | :--- | :--- |
| `config` | `const DirDatosProduccion = "/var/lib/pos"`; `type Config struct{DirDatos, DirConfig, DirSecretos, Direccion, LogFormato string; LogNivel slog.Level}`; `Cargar(getenv func(string) string) (Config, error)` | `Config{}, nil` |
| `registro` | `type Secreto string` (sin métodos); `Nuevo(w io.Writer, formato string, nivel slog.Level) (*slog.Logger, error)` | logger descartado, `nil` |
| `servidor` | `NuevoMux(version string) *http.ServeMux`; `Escuchar(direccion string) (net.Listener, error)`; `Nuevo(h http.Handler, logger *slog.Logger) *http.Server` | mux vacío; `nil, nil`; server sin timeouts |
| `flags` | `type Features` (28 campos de 10.5, `int`/`int64`/`bool`/`string`/listas, sin `float`) + `BalanzaEAN`, `TransferenciaVentana`, `MasUsados`; `Cargar(ruta string) (Features, error)` | `Features{}, nil` |
| `cmd/server` | `run(ctx context.Context, getenv func(string) string, stderr io.Writer, listo func(addr string)) error`; `main` lo llama con `os.Getenv`/`os.Stderr` | `nil` |

Los stubs devuelven valores cero y error `nil` a propósito: así las pruebas de "rechaza" también quedan en rojo (no pasan de casualidad).

## Pruebas en rojo (antes de implementar)
`go vet ./...` limpio; `gofmt` limpio; `guardarrailes --base 99d9e80`: 0 errores, 0 avisos. `go test ./...`: 22 pruebas en rojo, 1 en verde (184 subpruebas en rojo).

| Prueba | Archivo | Cubre | Falla por | OK |
| :--- | :--- | :--- | :--- | :---: |
| `TestCargarDefaults` | `internal/shared/config/config_test.go` | 10.1 | `Cargar` devuelve `Config{}` (aserción de valores) | ✅ |
| `TestCargarVariableVaciaEsNoDefinida` | ídem | 10.1 | `Direccion` vacía (aserción) | ✅ |
| `TestCargarAnulaciones` | ídem | 10.1 | rutas, dirección, formato y nivel en cero (aserción) | ✅ |
| `TestValoresInvalidos` | ídem | 10.1 | rutas relativas, formato y nivel desconocidos sin error | ✅ |
| `TestDireccionSoloLoopback` | ídem | RNF-04 | 12 direcciones no loopback aceptadas; aceptadas devuelven `""` | ✅ |
| `TestFiltroSecretos` | `internal/shared/registro/registro_test.go` | RNF-04 | salida vacía: falta mensaje, valor neutro y `REDACTADO` | ✅ |
| `TestFiltroSecretos_SinFalsosPositivos` | ídem | RNF-04 | falta el valor visible | ✅ |
| `TestFiltroSecretos_GruposWithLogValuer` | ídem | RNF-04 | falta el valor neutro y `REDACTADO` | ✅ |
| `TestFiltroSecretos_MensajeIntacto` | ídem | RNF-04 | falta el mensaje | ✅ |
| `TestSecreto_Formatos` | ídem | RNF-04 | `Secreto` sin `LogValuer`/`Stringer`/`GoStringer`/`Marshaler`; `%v %+v %#v` y JSON revelan el valor | ✅ |
| `TestHoraUTC` | ídem | RNF-15 | no hay campo `time` en la salida | ✅ |
| `TestNuevo_FormatoYNivel` | ídem | 10.1, RNF-04 | salida vacía; formato `xml` sin error | ✅ |
| `TestSalud` | `internal/shared/servidor/servidor_test.go` | Acepta | GET/HEAD 404 en vez de 200; POST/PUT/DELETE 404 en vez de 405 | ✅ |
| `TestEscucharSoloLoopback` | ídem | RNF-04 | listener `nil` sin error; direcciones no loopback sin error | ✅ |
| `TestNuevoServidor` | ídem | RNF-04 | timeouts en 0 y `ErrorLog` nil | ✅ |
| `TestFeatures_StructCoincideCon105` | `internal/shared/flags/flags_test.go` | RNF-10, 10.5 | **pasa**: verifica el tipo `Features` del stub (28 claves, tags, sin `float`) | — |
| `TestFeaturesRepo` | ídem | RNF-10, 10.5 | copia de 10.5 → `Features{}` (aserción campo por campo); falta `config/features.json` | ✅ |
| `TestFeaturesInvalido` | ídem | RNF-10, 10.5 | 26 archivos inválidos sin error | ✅ |
| `TestModulosRNF07` | `internal/modulos_test.go` | RNF-07 | faltan 9 módulos; `shared/doc.go` no existe | ✅ |
| `TestRunArrancaYApaga` | `cmd/server/main_test.go` | Acepta, RNF-04 | falta `config/features.json` del repo (después: `run` termina sin llamar a `listo`) | ✅ |
| `TestRunConfigInvalida` | ídem | RNF-04, 10.1 | falta `config/features.json` del repo (después: `run` devuelve `nil`) | ✅ |
| `TestRunSinFeatures` | ídem | RNF-10 | `run devolvió nil; quiero error` | ✅ |
| `TestRunNoCreaCarpetas` | ídem | 10.1 | falta `config/features.json`; datos inexistente: `run` devuelve `nil` | ✅ |

Notas para dev-backend:
- `cmd/server` copia `config/features.json` del repositorio: crear ese archivo es parte de la tarea (plan).
- La marca de redacción esperada contiene `REDACTADO` (skill `seguridad-secretos`: `"[REDACTADO]"`). La clave se mantiene visible; solo se reemplaza el valor.
- Segmentos sensibles: separados por `_`, sin distinguir mayúsculas; `apikey` y `api_key` completos. Sin falsos positivos por subcadena (`opinion`, `spinner`, `clavel`, `certeza`, `pinta`).
- Grupos: se redacta todo lo que esté bajo un grupo sensible (`WithGroup("token")`, `slog.Group("secreto", …)`), mirando `groups` en `ReplaceAttr`.
- `TestHoraUTC` usa un `Record` con hora fija en UTC−3 y exige RFC 3339 con sufijo `Z` y el mismo instante.
- `run` al cancelar el contexto devuelve `nil`; con configuración o flags inválidos devuelve error sin llamar a `listo`.
- Ningún `_test.go` usa `/var/lib/pos` literal ni la hora real; las esperas usan canales con tope (`time.After`), sin `time.Sleep`.

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | qa-pruebas: `go.mod`, stubs de firmas y 6 archivos de prueba | `go test ./...`: 1 pasa, 22 fallan (por aserción, no por compilación) |
| 2 | dev-backend: `go get -tool honnef.co/go/tools/cmd/staticcheck@latest` | staticcheck 2026.2.2 (v0.8.2) corre con Go 1.27.4; `go.mod` con `tool` y sus indirectas, `go.sum` nuevo |
| 3 | `config`: defaults, anulaciones, rutas absolutas, `ValidarDireccion` (host exacto `127.0.0.1`, puerto 0–65535), formato y nivel | verde |
| 4 | `registro`: JSON/texto, `ReplaceAttr` con hora UTC y redacción por segmento de clave o de grupo; `Secreto` con `LogValue`/`String`/`GoString`/`Format`/`MarshalJSON` | verde |
| 5 | `servidor`: `GET /salud` (HEAD y 405 con `Allow` los da el mux), `Escuchar` en `tcp4` tras validar, `http.Server` con timeouts y `ErrorLog` por slog | verde |
| 6 | `flags`: `DisallowUnknownFields`, nada después del objeto, campos presentes y no nulos (recursivo), enteros no negativos | verde |
| 7 | `cmd/server`: config → logger → carpeta de datos existe → flags → listener → `Serve`; SIGINT/SIGTERM; apagado con tope 10 s; versión por `-ldflags` | verde |
| 8 | 10 `doc.go` (RNF-07), `config/features.json` (bloque de 10.5 extraído tal cual del documento), `Makefile`, `.gitignore`, `testdata/README.md` | verde |
| 9 | Verificación | `make test`: 23 pruebas / 191 subpruebas en verde (también con `-race`); `make lint` limpio (el aviso S1025 que staticcheck daba sobre `registro_test.go` con el stub desaparece al tener `Secreto` su `String`); `make build` → `dist/pos-server` (CGO 0); `make guardarrailes BASE=99d9e80`: 31 archivos, 0/0; `make agentes-check` al día |
| 10 | Manual | `make dev` + `curl -i 127.0.0.1:7070/salud` → 200 `{"estado":"ok","version":"dev"}`; POST → 405 `Allow: GET, HEAD`; `ss` muestra solo `127.0.0.1:7070`; SIGTERM → `apagando`/`apagado`, puerto libre; `POS_DIRECCION=0.0.0.0:7070` → no arranca (rc 1); binario sin variables → no arranca (no existe la carpeta de datos de producción) |

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| `registro.Nuevo` devuelve `(*slog.Logger, error)` | rechazar un formato desconocido sin `panic` | no | aceptado (orquestador, F3) |
| Pruebas extra: `TestCargarVariableVaciaEsNoDefinida`, `TestNuevoServidor` (timeouts y `ErrorLog` del diseño), `TestFeatures_StructCoincideCon105`, `TestNuevo_FormatoYNivel` | cubren puntos del diseño/ajustes de qa que no tenían prueba con nombre propio | no | aceptado (orquestador, 2026-11-29) |
| `TestFeaturesInvalido` también rechaza `null`, `[]`, archivo vacío y datos después del objeto | bordes de "carga estricta"; si el orquestador lo ve como ampliación, se quitan esos 4 casos | no | aceptado (orquestador, 2026-11-29) |
| `config.ValidarDireccion` y `config.DireccionPorDefecto` exportados; `servidor.Escuchar` usa la misma validación | una sola regla de RNF-04 para config y listener | no | aceptado (orquestador, 2026-11-29) |
| `Secreto` implementa además `fmt.Formatter` | ningún verbo (`%x`, `%q`, …) revela el valor; la prueba pide solo `%v %+v %#v %s %q` | no | aceptado (orquestador, 2026-11-29) |
| Constante exportada `registro.Redactado = "[REDACTADO]"` | marca de la skill `seguridad-secretos`, reutilizable | no | aceptado (orquestador, 2026-11-29) |
| Separadores de segmento: `_`, `-` y `.` (el plan dice `_`) | cubre claves como `clave-datos`; no agrega falsos positivos de las pruebas | no | aceptado (orquestador, 2026-11-29) |
| `flags` rechaza también campos con valor `null` | "campo faltante = error": un `null` deja el valor cero igual que si faltara | no | aceptado (orquestador, 2026-11-29) |
| `run` verifica que `POS_DIR_DATOS` exista y sea carpeta (sin crearla) | `TestRunNoCreaCarpetas/datos inexistente`; mensaje claro antes de buscar `features.json` | no | aceptado (orquestador, 2026-11-29) |
| `.gitignore` suma `*.crt` y `*.csr` | certificados de ARCA nunca al repositorio | no | aceptado (orquestador, 2026-11-29) |
| `make dev` muestra versión `dev` (no pasa `-ldflags`) y crea `./.dev-data` vacía | `go run`; la versión real sale de `make build` (`git describe`) | no | aceptado (orquestador, 2026-11-29) |
