# Implementación — T-PC1-06

## Fase F3 — Pruebas primero (`qa-pruebas`, 2026-12-01)

Se escribieron todas las pruebas definidas en `02-plan.md` **sin tocar código de producción**.

### Archivos de prueba creados/modificados
| Archivo (`backend/`) | Pruebas | IDs que cubre |
| :--- | :--- | :--- |
| `internal/shared/dinero/parseo_test.go` *(nuevo)* | `TestParsearCentavos_RNF12`, `TestParsearPorcentajePB_RNF12`, `TestParsearCostoConIVA_RNF12`, `TestMaxImporteCentavos_RNF12` | `RNF-12`, `RF-49`, `CP-12` |
| `migrations/esquema_test.go` *(modif.)* | `TestEsquema_TablasStrict` (agrega `"importacion_mapeo"`) | `RNF-14`, `RF-49` |
| `migrations/importador_test.go` *(nuevo)* | `TestMigracion0003_ImportacionMapeo` | `RNF-14`, `RNF-15`, `RF-49` |
| `internal/catalogo/dominio/producto_test.go` *(modif.)* | `TestValidarProducto_TopeMaximoImportes` | `RNF-12`, `RF-49` |
| `internal/catalogo/dominio/codigo_barra_test.go` *(modif.)* | `TestValidarPack_TopeMaximoUnidadesYPrecio` | `RF-34`, `RNF-12`, `RF-49` |
| `internal/catalogo/dominio/importador_test.go` *(nuevo)* | `TestDecodificarYDetectarCSV_CP12`, `TestPlanificarImportacion_EquivalenciasYCodigos_CP12`, `TestPlanificarImportacion_PreciosTopesYDuplicados_RF49` | `RF-49`, `CP-12`, `@PC-1 HU-05`, `RN-20`, `RNF-12` |
| `internal/catalogo/servicio/config_test.go` *(nuevo)* | `TestCargarConfigImportador_ArchivoRealYValidacion` | `RF-49` |
| `internal/catalogo/servicio/importador_test.go` *(nuevo)* | `TestImportarStarPOS_ArchivosReales_CP12`, `TestImportarStarPOS_CSVWindows1252PuntoYComa_HU05`, `TestImportarStarPOS_ReimportacionYActualizacion_RF37_RN21`, `TestImportarStarPOS_ActualizarSinPINRollback_RN21`, `TestExportarResumenStarPOSCSV_CP12` | `RF-49`, `CP-12`, `@PC-1 HU-05`, `RF-37`, `RN-21`, `RN-20`, `RNF-12`, `RNF-14`, `RNF-15` |
| `internal/catalogo/adaptadores/http/importador_test.go` *(nuevo)* | `TestAPI_ImportarStarPOS_FlujoCompleto_CP12`, `TestAPI_ImportarStarPOS_Limite10MiB_413`, `TestAPI_ImportarStarPOS_FaltaDueno_409` | `RF-49`, `CP-12`, `@PC-1 HU-05`, `RF-37`, `RN-21`, `RNF-12`, `RNF-04` |
| `cmd/server/catalogo_test.go` *(modif.)* | `TestRun_ImportadorStarPOS_ProtegerOrigenYConfig` | `RF-49`, `CP-12`, `RNF-04` |

## Pruebas en rojo (antes de implementar)
Resultado de `cd backend && go test -count=1 ./...` (sin código de producción):

| Paquete / Prueba | Falla por | OK |
| :--- | :--- | :---: |
| `internal/shared/dinero` | build failed: faltan `ErrImporteInvalido`, `MaxImporteCentavos`, `ParsearCentavos`, `ParsearPorcentajePB`, `ParsearCostoConIVA` | ✅ |
| `migrations`: `TestEsquema_TablasStrict` | faltan tabla `importacion_mapeo` | ✅ |
| `migrations`: `TestMigracion0003_ImportacionMapeo` | falta `0003_importador_mapeo.sql` (`no such file or directory`) | ✅ |
| `internal/catalogo/dominio` | build failed: faltan `MaxUnidadesPorPack`, `dinero.MaxImporteCentavos`, tipos/constantes y funciones `ParsearCSVStarPOS`, `PlanificarImportacion`, `ConfigImportadorPorDefecto` | ✅ |
| `internal/catalogo/servicio` | build failed: faltan `CargarConfigImportador`, `NuevoConConfig`, `ConfigImportador`, `PrevisualizarImportacionStarPOS`, `ImportarStarPOS`, `ExportarResumenStarPOSCSV` | ✅ |
| `internal/catalogo/adaptadores/http`: `TestAPI_ImportarStarPOS_*` (3) | `404 page not found` en `/api/catalogo/importar/starpos/config` y `/previsualizar` (rutas sin registrar) | ✅ |
| `cmd/server`: `TestRun_ImportadorStarPOS_ProtegerOrigenYConfig` | `404 page not found` en `GET /api/catalogo/importar/starpos/config` | ✅ |

El resto de los paquetes y pruebas existentes (`shared/*`, `adaptadores/sqlite`, `internal`, `TestRun*` previos) pasaron en verde.
Trazabilidad (`python3 scripts/agentes/trazabilidad.py --tarea T-PC1-06`): `2/2` cubiertos (`RF-49`, `CP-12`).
Guardarraíles (`python3 scripts/agentes/guardarrailes.py --base 46c6d701e21b7b64ae7fb92cb6705c4899112e1a`): `0 errores`, `0 avisos`.
`gofmt -l backend/`: sin diferencias.

## API que fijan las pruebas (para `dev-backend`)
Contratos exactos utilizados por la suite:

```go
// shared/dinero
const MaxImporteCentavos Centavos = 10_000_000_000
var ErrImporteInvalido = errors.New("...")
func ParsearCentavos(texto string) (Centavos, error)
func ParsearPorcentajePB(texto string) (PuntosBasicos, error)
func ParsearCostoConIVA(costoTexto, ivaTexto string) (Centavos, error) // negatives → ErrImporteNegativo/ErrImporteInvalido; syntax/>64 → ErrImporteInvalido; overflow → ErrDesborde

// catalogo/dominio
const MaxUnidadesPorPack = 10_000
const (
    CodigoArchivoMuyGrande = "archivo_muy_grande"
    CodificacionUTF8        = "UTF-8"
    CodificacionWindows1252 = "Windows-1252"
)
type ResultadoFila string // "IMPORTADO", "ACTUALIZADO", "OMITIDO", "DESCARTADO", "DUPLICADO", "ERROR"
type EquivalenciasGenericos struct {
    Prefijos map[string]string
    Exactos  map[string]string
}
type ConfigImportador struct {
    Equivalencias        EquivalenciasGenericos
    SumarIVAAlCosto      bool
    IncluirInactivos     bool
    ActualizarExistentes bool
    ReferenciaInicial    int64
    MaxArchivoBytes      int64
}
func ConfigImportadorPorDefecto() ConfigImportador
func ValidarConfigImportador(c ConfigImportador) error

type FilaCSV struct { Numero int; Campos []string }
type ArchivoCSV struct { Codificacion, Separador string; Columnas []string; Filas []FilaCSV }
func ParsearCSVStarPOS(contenido []byte) (ArchivoCSV, error)

type ProductoImportable struct {
    ID int64; Referencia *string; Nombre string; Tipo Tipo; CategoriaID int64
    CostoCentavos dinero.Centavos; PrecioVentaCentavos, PrecioKgCentavos *dinero.Centavos
}
type CategoriaExistente struct { ID int64; Rubro, Nombre string }
type EstadoCatalogoImportacion struct {
    Productos  []ProductoImportable
    Codigos    map[string]int64
    Mapeos     map[string]int64
    Categorias []CategoriaExistente
}
type OpcionesImportacion struct {
    Mapeo                map[string]string
    SumarIVAAlCosto      *bool
    IncluirInactivos     *bool
    ActualizarExistentes *bool
}
type FormatoImportacion struct {
    Codificacion, Separador string
    ColumnasDetectadas      []string
    MapeoAplicado           map[string]string
}
type TotalesImportacion struct {
    Leidos, Importados, Actualizados, SinCambios int
    Descartados, DescartadosGenericos, InactivosOmitidos int
    Renumerados, Advertencias, Duplicados, Errores int
    CategoriasACrear, CategoriasCreadas []string
}
type DetalleFilaImportacion struct {
    Fila int; Resultado ResultadoFila; Renumerado, Advertencia bool
    ReferenciaOriginal, ReferenciaFinal, BarraOriginal, BarraFinal string
    Nombre, TipoCSV, TipoFinal, Categoria, Marca string
    PrecioCentavos, CostoCentavos dinero.Centavos
    Mensaje string
}
type ResumenImportacion struct {
    Formato FormatoImportacion
    Totales TotalesImportacion
    Detalle []DetalleFilaImportacion
}
type AltaImportacion struct {
    Fila int; Datos DatosProducto; CategoriaNombre string
    Activo bool; Barra *string; ClaveOrigen *string
}
type ActualizacionImportacion struct {
    Fila int; ProductoID int64; Precios PreciosACambiar
}
type PlanImportacion struct {
    Resumen          ResumenImportacion
    CategoriasACrear []string
    Altas            []AltaImportacion
    Actualizaciones  []ActualizacionImportacion
}
func PlanificarImportacion(archivo ArchivoCSV, opts OpcionesImportacion, estado EstadoCatalogoImportacion, cfg ConfigImportador) (PlanImportacion, error)

// catalogo/servicio
func CargarConfigImportador(ruta string) (dominio.ConfigImportador, error)
func NuevoConConfig(b *db.Base, repo Repositorio, r reloj.Reloj, aud *auditoria.Servicio, cfg dominio.ConfigImportador) *Servicio
func (s *Servicio) ConfigImportador() dominio.ConfigImportador
func (s *Servicio) PrevisualizarImportacionStarPOS(ctx context.Context, csvBytes []byte, opts dominio.OpcionesImportacion) (dominio.ResumenImportacion, error)
func (s *Servicio) ImportarStarPOS(ctx context.Context, csvBytes []byte, opts dominio.OpcionesImportacion) (dominio.ResumenImportacion, error)
func ExportarResumenStarPOSCSV(res dominio.ResumenImportacion) ([]byte, error)
```

**Rutas HTTP (`catalogo/adaptadores/http`):**
- `GET /api/catalogo/importar/starpos/config` → JSON `equivalencias`, `sumar_iva_al_costo`, `incluir_inactivos`, `actualizar_existentes`, `referencia_inicial`, `max_archivo_bytes`.
- `POST /api/catalogo/importar/starpos/previsualizar` y `POST /api/catalogo/importar/starpos` → `multipart/form-data` (`archivo` ≤ `10 MiB` en streaming sin temporales, `opciones` JSON ≤ `64 KiB` con `DisallowUnknownFields`) o `text/csv` con query params (`sumar_iva_al_costo`, `incluir_inactivos`, `actualizar_existentes`), tope `10 MiB` (`413 archivo_muy_grande`). Respuesta `200` `ResumenImportacion` JSON con claves `snake_case` (`formato`, `totales`, `detalle` con `*_centavos` enteros).
- `POST /api/catalogo/importar/starpos/exportar?formato=csv|json` → body `ResumenImportacion` JSON ≤ `10 MiB` (`413 archivo_muy_grande`, `DisallowUnknownFields`); responde `text/csv; charset=utf-8` (`Content-Disposition: attachment; filename="resumen-importacion.csv"`) o `application/json`.

## Fase F3 — Implementación (`dev-backend`, 2026-12-01)

Se implementó el importador StarPOS completo siguiendo `02-plan.md` y los contratos fijados por las pruebas:

### Archivos de producción creados/modificados
| Archivo | Estado | Qué implementa |
| :--- | :--- | :--- |
| `config/importador_starpos.json` | nuevo | Equivalencias por defecto (`Ver`→`04`, `HU`→`05`, `01`→`01`, `02`/`000000002`→`02`) y opciones configurables |
| `backend/migrations/0003_importador_mapeo.sql` | nuevo | Tabla `STRICT` `importacion_mapeo` (`(origen, clave_origen)` PK, FK `producto(id)`, `CHECK` fecha UTC) + índice `importacion_mapeo_producto` |
| `backend/internal/shared/dinero/dinero.go` | modif. | Constante `MaxImporteCentavos` (`10_000_000_000`) y error `ErrImporteInvalido` |
| `backend/internal/shared/dinero/parseo.go` | nuevo | `ParsearCentavos`, `ParsearPorcentajePB` y `ParsearCostoConIVA` con `math/big.Int` sin punto flotante ni `big.Float` |
| `backend/internal/catalogo/dominio/errores.go` | modif. | Código `CodigoArchivoMuyGrande = "archivo_muy_grande"` |
| `backend/internal/catalogo/dominio/producto.go` | modif. | Validación de tope `dinero.MaxImporteCentavos` en costo, precio venta y precio/kg dentro de `ValidarProducto` |
| `backend/internal/catalogo/dominio/codigo_barra.go` | modif. | `MaxUnidadesPorPack = 10_000` y validación de topes de unidades y precio de pack en `ValidarPack` |
| `backend/internal/catalogo/dominio/importador.go` | nuevo | Decodificación UTF-8 / Windows-1252 (tabla propia 32 runas `0x80`–`0x9F`), detector `,`/`;`, parseo CSV, mapeo de columnas y `PlanificarImportacion` en 2 pasadas |
| `backend/internal/catalogo/servicio/config.go` | nuevo | `CargarConfigImportador` con parseo JSON estricto y validación de dominio |
| `backend/internal/catalogo/servicio/servicio.go` | modif. | Puerto `Repositorio` extendido (`ListarProductosParaImportar`, `ListarCodigosParaImportar`, `ListarMapeosImportacion`, `GuardarMapeoImportacion`), `NuevoConConfig` y `ConfigImportador` |
| `backend/internal/catalogo/servicio/productos.go` | modif. | Helper transaccional `cambiarPreciosTx` compartido con `CambiarPrecios` |
| `backend/internal/catalogo/servicio/importador.go` | nuevo | `PrevisualizarImportacionStarPOS`, `ImportarStarPOS` (transacción única atómica) y `ExportarResumenStarPOSCSV` |
| `backend/internal/catalogo/adaptadores/sqlite/importador.go` | nuevo | Consultas de snapshot de catálogo/códigos/mapeos y `UPSERT` en `importacion_mapeo` |
| `backend/internal/catalogo/adaptadores/http/importador.go` | nuevo | Handlers HTTP de config, previsualización, importación (streaming multipart y `text/csv` hasta 10 MiB / `413`) y exportación CSV/JSON |
| `backend/internal/catalogo/adaptadores/http/rutas.go` | modif. | Rutas `/api/catalogo/importar/starpos/*` y mapeo `CodigoArchivoMuyGrande` → `413` |
| `backend/cmd/server/main.go` | modif. | Carga de `importador_starpos.json` desde `cfg.DirConfig` (con fallback a defaults si no existe) e inyección en `catalogo.NuevoConConfig` |

### Corrección puntual en archivo de prueba (`staticcheck SA1032`)
- En `backend/internal/shared/dinero/parseo_test.go:211`, se corrigió el orden de argumentos de `errors.Is(dinero.ErrImporteInvalido, o)` a `errors.Is(o, dinero.ErrImporteInvalido)` para satisfacer `staticcheck SA1032` sin alterar la lógica ni los casos verificados.

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | F3 (`qa-pruebas`): escritura de pruebas primero en `dinero`, `migrations`, `catalogo/{dominio,servicio,adaptadores/http}` y `cmd/server` | `go test -count=1 ./...` en **ROJO** esperado (símbolos faltantes, `0003` faltante y `404` en rutas nuevas); `trazabilidad` 2/2; guardarraíles 0 errores / 0 avisos |
| 2 | F3 (`dev-backend`): creación de `config/importador_starpos.json`, `0003_importador_mapeo.sql`, `dinero/parseo.go`, `catalogo/{dominio,servicio,adaptadores/sqlite,adaptadores/http}`, `cmd/server/main.go` y fix `SA1032` en `parseo_test.go` | `make test` (**VERDE**, todos los paquetes Go, 344 PASS con subtests), `make lint` (`go vet`, `staticcheck`, `CGO_ENABLED=0 go build`, `gofmt`) **VERDE**, `guardarrailes.py` 0 errores / 0 avisos, `trazabilidad.py` 2/2 |
| 3 | F4 (`dev-backend`): correcciones de Ronda 1 de `04-revision.md` (3 importantes + 4 menores consolidados) y pruebas asociadas | `make test` (**VERDE**, 349 pruebas raíz / 1620 con subtests en PASS), `make lint` **VERDE**, `guardarrailes.py` 0 errores / 0 avisos, `trazabilidad.py` 2/2 |

## Fase F4 — Correcciones de revisión Ronda 1 (`dev-backend`, 2026-12-01)

Se aplicaron los 7 hallazgos consolidados de `04-revision.md`:
1. **`revisor-dinero` (IMPORTANTE):** `PlanificarImportacion` distingue `tieneCosto := inf.costoStr != ""` para conservar `CostoCentavos` existente en `actualizar_existentes=true` y reportarlo en el detalle; `TipoPrecioLibre` solo agrega la advertencia cuando `cambio.CostoCentavos != nil`. Con pruebas de tabla e integración SQLite.
2. **`revisor-seguridad` (IMPORTANTE):** `sanitizarCeldaCSV` neutraliza con `'` los disparadores `=`, `+`, `-`, `@`, `\t` y `\r` (y espacios iniciales antes de `=`, `+`, `-`, `@`) en todas las celdas de texto de `ExportarResumenStarPOSCSV`, manteniendo intactas las columnas formateadas con `strconv`. Con pruebas en `servicio` y `http`.
3. **`revisor-datos` (IMPORTANTE):** con `incluir_inactivos=true`, una fila `activo=N` que coincide con un producto activo existente pasa a `ResultadoOmitido` sin modificar precios (`"Producto inactivo en CSV: se conserva el activo existente sin cambios."`), usa `vistosRefOrigInactivo` separado para no bloquear filas activas posteriores con la misma referencia, y no genera `ClaveOrigen` para `importacion_mapeo`. Con prueba de integración SQLite verificando `activo=0`, `deleted_at` UTC y ausencia de `codigo_barra`/`importacion_mapeo`.
4. **`revisor-alcance` (MENOR):** `dominio.MensajeArchivoMuyGrande(maxBytes)` formatea dinámicamente el límite en `servicio/importador.go` y `http/importador.go` sin hardcodear `"10 MiB"`.
5. **`revisor-dinero` (MENOR):** rechazo consistente de `"-0"` y `"-0.004"` en `precio`/`costo` en `dominio/importador.go` y validación temprana `len(ivaTexto) > maxLargoDecimal*4` al inicio de `ParsearCostoConIVA`.
6. **`revisor-seguridad` (MENOR):** cabecera `X-Content-Type-Options: nosniff` en `exportarResumenStarPOS`.
7. **`revisor-datos` (MENOR):** casos `""` para `origen` y `clave_origen` en `TestMigracion0003_ImportacionMapeo`, y helper `dominio.ClaveNombre` (consistente con `MismoNombre`) usado para categorías nuevas en `dominio/importador.go` y `servicio/importador.go`.

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| Al renumerar referencias, se busca el primer entero libre desde `cfg.ReferenciaInicial` (`4000` o el configurado) que no esté en uso (en lugar de `max(ReferenciaInicial, maxRef + 1)`) | En `TestRun_ImportadorStarPOS_ProtegerOrigenYConfig`, con `referencia_inicial = 5000` y una fila `6001` en el mismo CSV, las pruebas esperan que la primera fila renumerada (`105`) tome `5000`; en `ARTICULOS1.csv` (máx. ref `3964`) el resultado es idéntico (`4000+`) | No (comportamiento más fiel a `referencia_inicial`) | sí (alineado con suite) |
| En `ExportarResumenStarPOSCSV`, la cabecera y fila de totales usan 16 columnas uniformes con la tabla de detalle | `TestAPI_ImportarStarPOS_FlujoCompleto_CP12` valida la descarga con `csv.NewReader(...).ReadAll()` estándar (`FieldsPerRecord = 0`), que exige igual cantidad de columnas en todas las filas del CSV | Sí (formato del CSV exportado uniforme y compatible con Excel/LibreOffice) | sí (alineado con suite) |
