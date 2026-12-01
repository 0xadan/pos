# Plan — T-PC1-06 Importador StarPOS (CSV)

Estado: **aprobado**

## Resumen (lo que ve el Dueño)
Se incorpora el importador de artículos desde archivos CSV exportados por StarPOS por API HTTP (lista para la futura pantalla y utilizable desde pruebas/CLI). Detecta automáticamente codificación (`UTF-8` o `Windows-1252` con `"Azúcar"` y acentos intactos) y separador (`,` o `;`), descarta inactivos por defecto y códigos equivalentes a genéricos (`Ver*`→`04`, `HU*`→`05`, `01`→`01`, `02`/`000000002`→`02`), renumera referencias reservadas o con letras, descarta barras inválidas, suma el IVA al costo neto por defecto en aritmética entera exacta, previene duplicados e incorpora idempotencia al reimportar (opcionalmente actualizando precios con historial `IMPORTACION`). Además fija los topes máximos pendientes de T-PC1-05 (`$100.000.000` y `10.000` unidades/pack).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `config/importador_starpos.json` | nuevo | Equivalencias de genéricos configurables y opciones por defecto del importador StarPOS. |
| `backend/migrations/0003_importador_mapeo.sql` | nuevo | Tabla auxiliar `importacion_mapeo` (`STRICT`) para identificar en reimportaciones los productos renumerados sin código de barras válido (requiere ADR `0008`). |
| `backend/migrations/esquema_test.go` | modif. | Agregar `"importacion_mapeo"` a `TestEsquema_TablasStrict`. |
| `backend/internal/shared/dinero/dinero.go` | modif. | Constante `MaxImporteCentavos` (`10_000_000_000` = `$100.000.000`) y error `ErrImporteInvalido`. |
| `backend/internal/shared/dinero/parseo.go` | nuevo | `ParsearCentavos`, `ParsearPorcentajePB` y `ParsearCostoConIVA` con aritmética entera exacta (`.`/`,`, sin `float`, redondeo mitad lejos de cero en un solo paso). |
| `backend/internal/catalogo/dominio/errores.go` | modif. | Agregar `CodigoArchivoMuyGrande = "archivo_muy_grande"` para límite HTTP 413. |
| `backend/internal/catalogo/dominio/producto.go` | modif. | Validar tope máximo `dinero.MaxImporteCentavos` en costo, precio venta y precio/kg dentro de `ValidarProducto`. |
| `backend/internal/catalogo/dominio/codigo_barra.go` | modif. | Constante `MaxUnidadesPorPack = 10_000` y validación de topes de unidades y precio de pack en `ValidarPack`. |
| `backend/internal/catalogo/dominio/importador.go` | nuevo | Tipos del importador, tabla configurable de equivalencias, decodificación UTF-8/Windows-1252, detección de `,`/`;`, parseo CSV, mapeo de columnas y planificación pura de filas (reglas de códigos, renumeración, duplicados, idempotencia). |
| `backend/internal/catalogo/servicio/config.go` | nuevo | Carga y validación estricta de `config/importador_starpos.json` (fuera de `dominio` para no importar `encoding/json` en `dominio`, según `modulos_test.go`). |
| `backend/internal/catalogo/servicio/servicio.go` | modif. | Sumar `ConfigImportador` al `Servicio` (`NuevoConConfig`, manteniendo `Nuevo` con defaults) y métodos del puerto `Repositorio` para consulta masiva y `importacion_mapeo`. |
| `backend/internal/catalogo/servicio/productos.go` | modif. | Extraer helper interno `cambiarPreciosTx` (reutilizado por `CambiarPrecios` y el importador dentro de su transacción única). |
| `backend/internal/catalogo/servicio/importador.go` | nuevo | Casos de uso `ConfigImportador`, `PrevisualizarImportacionStarPOS`, `ImportarStarPOS` (transacción única atómica) y `ExportarResumenStarPOSCSV`. |
| `backend/internal/catalogo/adaptadores/sqlite/importador.go` | nuevo | Implementación SQLite de lectura de productos/códigos/mapeos y guardado de `importacion_mapeo`. |
| `backend/internal/catalogo/adaptadores/http/importador.go` | nuevo | Handlers HTTP de config, previsualización, importación (streaming multipart hasta 10 MiB y fallback `text/csv`) y exportación CSV/JSON. |
| `backend/internal/catalogo/adaptadores/http/rutas.go` | modif. | Registrar rutas `/api/catalogo/importar/starpos/*` y mapear `CodigoArchivoMuyGrande` → `413`. |
| `backend/cmd/server/main.go` | modif. | Cargar `importador_starpos.json` desde `cfg.DirConfig` (si existe; si no, defaults) e inyectarlo en `catalogo.Servicio`. |
| `docs/decisiones/0008-importador-starpos.md` | nuevo | ADR que justifica `importacion_mapeo` (`0003`), límites HTTP de subida, archivo de config propio y confirmación de topes de importes/pack. |

## Diseño

### 1. Módulos y dependencias
- Todo el importador vive dentro de `backend/internal/catalogo/` (`RNF-07`, `ADR 0007`), respetando `backend/internal/modulos_test.go`: `catalogo/dominio` no importa `encoding/json`, `database/sql`, `net/http` ni adaptadores; `catalogo/servicio` no importa `net/http` ni adaptadores.
- **Dependencias nuevas:** ninguna. Decodificación Windows-1252 con tabla propia de 32 runas y cálculo decimal exacto con `math/big.Int` de la biblioteca estándar (verificado sin `float` ni `big.Float` por `TestSinFloat_RNF12` y `guardarrailes.py`).

### 2. Puertos y adaptadores
- No hay sistema externo nuevo (importación 100% offline desde archivo CSV).
- Se amplía el puerto `catalogo/servicio.Repositorio` con operaciones sobre `db.Ejecutor`:
  - `ListarProductosParaImportar(ctx, q)` → snapshot de activos (`id`, `referencia`, `nombre`, `tipo`, `categoria_id`, `costo_centavos`, `precio_venta_centavos`, `precio_kg_centavos`).
  - `ListarCodigosParaImportar(ctx, q)` → mapa `codigo → producto_id` de toda la tabla `codigo_barra` (incluye bajas, porque `codigo` es PK global en `0002_catalogo.sql`).
  - `ListarMapeosImportacion(ctx, q, origen)` → mapa `clave_origen → producto_id` (solo productos activos; si el producto fue dado de baja luego, el mapeo queda reemplazable).
  - `GuardarMapeoImportacion(ctx, q, origen, claveOrigen, productoID, ahora)` → `INSERT ... ON CONFLICT(origen, clave_origen) DO UPDATE` para vincular referencias originales renumeradas.
- Adaptador real: `catalogo/adaptadores/sqlite/importador.go`. Pruebas de integración contra SQLite real en `t.TempDir()`.

### 3. Parseo decimal de dinero, IVA y topes (`shared/dinero`)
- **`ParsearCentavos(texto string) (Centavos, error)`:**
  - Recorta espacios; acepta signo opcional `+`/`-` y longitud acotada (máx. 64 caracteres para evitar DoS).
  - Acepta `.` o `,` como único separador decimal (sin separadores de miles, sin exponentes ni letras; rechaza `"1.250,50"` o `"1.2.3"`).
  - Extrae entero `N` (en `math/big.Int`) y cantidad de decimales `k`; calcula `(N × 100) / 10^k` con una sola división (`QuoRem`) y redondeo **mitad lejos de cero** (`2*r >= den`). Verifica que entre en `int64` (`ErrDesborde` si no).
- **`ParsearCostoConIVA(costoTexto, ivaTexto string) (Centavos, error)`:**
  - Necesario porque `ARTICULOS1.csv` exporta costos netos con hasta 10 decimales (ej. `96.694214876`, `82.6446`, `140.4959` con `iva = 21.0`). Redondear primero el costo al centavo y multiplicar después genera diferencias de 1 centavo en 46 filas reales del CSV.
  - Parsea `costoTexto` como `N / 10^k` (`>= 0`) e `ivaTexto` como `M / 10^m` (`>= 0`, `""` → `"0"`), y calcula en **un solo paso entero exacto** con `math/big.Int` (nunca `big.Float`):
    `centavos = (N × (100 × 10^m + M)) / 10^(k + m)` con redondeo mitad lejos de cero (`2*r >= den`).
  - Ejemplos verificados: `82.6446` con `21.0` → `10000` (`$100,00`), `140.4959` con `21.0` → `17000` (`$170,00`), `18.1818` con `21.0` → `2200` (`$22,00`).
- **`ParsearPorcentajePB(texto string) (PuntosBasicos, error)`:** parsea porcentaje decimal a puntos básicos (`"21.0"` → `2100`, `"10,5"` → `1050`) con igual regla entera.
- **Tope máximo (pendiente T-PC1-05 a confirmar en Parada 1):**
  - `dinero.MaxImporteCentavos = 10_000_000_000` (`$100.000.000,00`) y `dominio.MaxUnidadesPorPack = 10_000`.
  - Se valida en `dominio.ValidarProducto` (costo, precio venta, precio/kg) y `dominio.ValidarPack` (unidades y precio de pack). En el importador, una fila cuyo precio o costo supere el tope se reporta como error de fila sin abortar el resto.

### 4. Detección de codificación, separador y parseo CSV (`catalogo/dominio/importador.go`)
- **Validación previa:** rechaza archivo vacío o bytes NUL `0x00` (`"El archivo no parece un CSV de texto."`).
- **Detección de codificación:**
  1. Si empieza con BOM UTF-8 (`0xEF 0xBB 0xBF`): quita BOM; si el resto es `utf8.Valid`, es `UTF-8` (si no, error).
  2. Si es `utf8.Valid` y contiene al menos un byte `>= 0x80`: es `UTF-8`.
  3. Si todos los bytes son `< 0x80` (ASCII puro, como `ARTICULOS.csv`): se clasifica como `UTF-8`.
  4. Si no es `utf8.Valid` (ej. `ARTICULOS1.csv`): es `Windows-1252`. Se decodifica byte a byte con tabla fija de 32 runas para `0x80–0x9F` (y mapeo directo `rune(b)` para `0xA0–0xFF`, `U+FFFD` en los 5 códigos indefinidos `0x81,0x8D,0x8F,0x90,0x9D`), sin dependencias externas.
- **Detección de separador:** recorre las primeras 10 líneas no vacías contando `,` y `;` **fuera de comillas `"..."`** (manejando escape `""`). Gana el separador presente de forma consistente (priorizando cantidad en el encabezado si es unívoco). Si ninguno aparece, error `datos_invalidos`.
- **Lectura CSV:** `encoding/csv.NewReader` con `Comma` detectado, `LazyQuotes = true`, `FieldsPerRecord = -1` (validando la cantidad de columnas por fila después para reportar `"Error fila N: ..."` sin abortar el archivo) y registro del número de línea real del archivo (`FieldPos`).

### 5. Datos y migración
- **¿Hace falta `0003_importador_mapeo.sql`?** **Sí (recomendado, requiere ADR `0008`).**
  - *Motivo:* En `ARTICULOS1.csv` real hay 2 filas activas (`105 Arcor Fideo 500g` y `351 Cuarto Creciente Jugo`) donde tanto `referencia` como `barra` están en `100–399`: `referencia` se renumera a `4000+` y `barra` se descarta, por lo que no queda registro en `codigo_barra`. Sin tabla de mapeo, reimportar `ARTICULOS1.csv` volvería a crear esas 2 filas como duplicados `4292` y `4293` (y un lookup heurístico por nombre fallaría con homónimos).
  - *Esquema (`0003_importador_mapeo.sql`, `STRICT`):*
    `importacion_mapeo(origen TEXT NOT NULL, clave_origen TEXT NOT NULL, producto_id INTEGER NOT NULL REFERENCES producto(id), created_at TEXT NOT NULL CHECK (created_at GLOB ...), PRIMARY KEY (origen, clave_origen)) STRICT` + índice `importacion_mapeo_producto (producto_id)`.
  - `0001_inicial.sql` y `0002_catalogo.sql` permanecen intactas.

### 6. Reglas de negocio, vista previa, importación, idempotencia y resumen
- **Configuración (`config/importador_starpos.json`):**
  - `equivalencias`: `prefijos` (`Ver`→`04`, `HU`→`05`) y `exactos` (`01`→`01`, `02`→`02`, `000000002`→`02`), `sumar_iva_al_costo: true`, `incluir_inactivos: false`, `actualizar_existentes: false`, `referencia_inicial: 4000`, `max_archivo_bytes: 10485760` (10 MiB).
  - `cmd/server` carga el archivo desde `cfg.DirConfig` si existe (validación estricta) y usa los mismos defaults del dominio si no está (para no romper pruebas existentes que copian solo `features.json`).
- **Mapeo de columnas:** propone mapeo automático por encabezado (`referencia`, `nombre`, `barra`, `precio`, `costo`, `iva`, `categoria_nombre`, `marca_nombre`, `tipo`, `activo`), editable en `opciones.mapeo`. Exige columnas `nombre` y `precio`.
- **Procesamiento por fila (en `PlanificarImportacion`, 2 pasadas para reservar referencias válidas del CSV antes de asignar nuevas desde `max(4000, maxRef + 1)`):**
  1. **Inactivos (`activo == "N"`):** si `!incluir_inactivos` → `DESCARTADO` (no ocupa `codigo_barra`). Si `incluir_inactivos == true` → se importa dado de baja (`activo=false`, `deleted_at=ahora`) sin crear `codigo_barra`.
  2. **Equivalencias de genéricos:** si `tipo == "PRECIO-LIBRE"` (o en CSV sin columna `tipo`, prefijo con letras explícito) y `barra` o `referencia` matchea tabla de equivalencias → `DESCARTADO` (`"Descartado: Ver1356 → genérico 04 (Verdulería)"`). Nunca descarta productos `NORMAL` (ej. `"Terma Cuyano 1.35l"` con barra `"c"`).
  3. **Tipo de producto:** `NORMAL` (o vacío) → `NORMAL`; `PRECIO-LIBRE` o `BALANZA-PRECIO` no descartados → `NORMAL` con su precio de lista y **advertencia** en resumen (`"Importado como NORMAL (era <tipo>): revisar si es pesable o precio libre"`).
  4. **Precios y textos:** recorta `nombre` (1–100) y `marca` (≤ 60, vacío=`nil`); parsea `precio` (≥ 0 y ≤ `$100.000.000`, **sin** redondeo `RF-40`) y `costo` (opcional, con IVA sumado si `sumar_iva_al_costo=true`, ≤ `$100.000.000`). Si falla → `ERROR` y saltea la fila.
  5. **Categoría:** vacía → `"General"` (en `"Almacén"`). Si no existe ninguna categoría activa con ese `MismoNombre` → se creará automáticamente bajo el rubro `"Almacén"` con `margen_objetivo_pb = 3000` (solo en `Importar`; en `Previsualizar` se lista en `categorias_a_crear`).
  6. **Duplicados intra-CSV e idempotencia:**
     - Duplicado en el mismo CSV (misma `referencia` válida/original repetida o misma `barra` válida repetida) → `DUPLICADO` sin pisar.
     - Existente en base (lookup por `referencia` válida → si es inválida/vacía, por `importacion_mapeo` y/o `codigo_barra` válida sobre activos):
       - Si la `barra` válida pertenece en `codigo_barra` a *otro* `producto_id` (activo o de baja) → `DUPLICADO` (conflicto, no pisa).
       - Si `actualizar_existentes == false` → `OMITIDO` (`sin_cambios`), no modifica nada.
       - Si `actualizar_existentes == true` → solo actualiza importes si cambiaron (`cambiarPreciosTx` con `OrigenImportacion`), conservando categoría/marca/nombre ya curados en el POS:
         - Para producto `NORMAL` en base: actualiza `PrecioVentaCentavos` y `CostoCentavos`.
         - Para `PESABLE`: `PrecioKgCentavos` y `CostoCentavos`; para `PRECIO_LIBRE`: solo `CostoCentavos` (con advertencia).
         - Si cambió algún importe, escribe `HISTORIAL_PRECIO` (`IMPORTACION`) y `LOG_AUDITORIA` (`PRECIO_CAMBIADO`/`COSTO_CAMBIADO`); si el Dueño no tiene PIN, toda la transacción falla con `409 falta_dueno`.
  7. **Códigos en altas nuevas:**
     - Si `referencia` original es inválida o vacía (`100–399`, `01–09`, letras, vacía) → renumera a primer entero libre `>= 4000` fuera de rangos reservados y de usadas en base/CSV (`renumerado = true`), guardando vínculo en `importacion_mapeo`.
     - Si `barra` es válida → inserta en `codigo_barra` (preservando ceros a la izquierda, `unidades_por_pack = 1`, `precio_pack_centavos = nil`). Si `barra` es inválida o reservada (`"c"`, `"105"`, `"351"`) → se descarta la barra y queda ubicable por `referencia` libre (reportado en detalle y advertencia).
- **Transacción única:** `ImportarStarPOS` envuelve lecturas, creación de categorías, inserción de productos, códigos, mapeos y `cambiarPreciosTx` en una única `s.base.EnTransaccion` (evita abrir una segunda transacción sobre `MaxOpenConns(1)`).
- **Estados (7.4) y Outbox:** no aplican en esta tarea.
- **Modelo de `ResumenImportacion`:**
  - `formato`: `codificacion`, `separador`, `columnas_detectadas`, `mapeo_aplicado`.
  - `totales`: `leidos`, `importados` (en preview: proyectados a crear), `actualizados`, `sin_cambios`, `descartados` (con subtotales `descartados_genericos` e `inactivos_omitidos`), `renumerados`, `advertencias`, `duplicados`, `errores`, `categorias_creadas` (`[]string`). Invariante: `importados + actualizados + sin_cambios + descartados + duplicados + errores == leidos`.
  - `detalle`: arreglo por fila (`fila`, `resultado`, `renumerado`, `advertencia`, `referencia_original`, `referencia_final`, `barra_original`, `barra_final`, `nombre`, `tipo_csv`, `tipo_final`, `categoria`, `marca`, `precio_centavos`, `costo_centavos`, `mensaje`).
  - Exportable a JSON (respuesta directa) o CSV (`ExportarResumenStarPOSCSV` con cabecera de totales y tabla uniforme de detalle vía `/exportar`).

### 7. API HTTP (`catalogo/adaptadores/http/importador.go`)
Todas las rutas se montan en `catalogo/adaptadores/http/rutas.go` bajo `servidor.ProtegerOrigen`, devuelven errores en formato `{"error":{"codigo","mensaje"}}` y usan `*_centavos` enteros en JSON:
- `GET /api/catalogo/importar/starpos/config`: devuelve configuración vigente (equivalencias y flags por defecto).
- `POST /api/catalogo/importar/starpos/previsualizar`: lee `multipart/form-data` (`archivo` CSV en streaming vía `r.MultipartReader()` acotado en memoria sin archivos temporales, + `opciones` JSON opcional ≤ `64 KiB` con `DisallowUnknownFields`) o `text/csv` con query params; límite **10 MiB** (`413 archivo_muy_grande` si supera). Responde `200` con `ResumenImportacion` sin escribir en la base.
- `POST /api/catalogo/importar/starpos`: mismo formato de entrada y límite **10 MiB**; ejecuta `ImportarStarPOS` en una transacción y responde `200` con `ResumenImportacion` (o `400 datos_invalidos` / `413 archivo_muy_grande` / `409 falta_dueno`).
- `POST /api/catalogo/importar/starpos/exportar?formato=csv|json`: recibe `ResumenImportacion` JSON (tope 10 MiB, `DisallowUnknownFields`) y devuelve descarga `text/csv; charset=utf-8` (`Content-Disposition: attachment; filename="resumen-importacion.csv"`) o `application/json`.
- `servidor.MaxCuerpo` (`64 KiB`) de `LeerJSON` **no se modifica**.

### 8. Frontend
- No aplica en esta tarea (`frontend/` inicia en `T-PC1-08`).

## Plan de pruebas

| Archivo de prueba | Nombre del test | Tipo | IDs que cubre | Qué verifica concretamente |
| :--- | :--- | :--- | :--- | :--- |
| `backend/internal/shared/dinero/parseo_test.go` | `TestParsearCentavos_RNF12` | tabla | `RNF-12` | Parsea decimales con `.` o `,` único a `Centavos` `int64` sin `float` (complementado por `TestSinFloat_RNF12` en `sinfloat_test.go`), aplica redondeo mitad lejos de cero (`"2.505"` → `251`, `"-2.505"` → `-251`, `"-2.504"` → `-250`), rechaza separadores de miles (`"1.250,50"`), exponentes/letras, entradas > 64 caracteres y desbordes (`ErrDesborde`). |
| `backend/internal/shared/dinero/parseo_test.go` | `TestParsearPorcentajePB_RNF12` | tabla | `RNF-12` | Convierte tasas decimales con `.` o `,` a `PuntosBasicos` (`"21.0"` → `2100`, `"10,5"` → `1050`, `"0.0"` → `0`) con aritmética entera y redondeo mitad lejos de cero; rechaza formatos ambiguos y desborde. |
| `backend/internal/shared/dinero/parseo_test.go` | `TestParsearCostoConIVA_RNF12` | tabla | `RNF-12`, `RF-49`, `CP-12` | Calcula `(N × (100 × 10^m + M)) / 10^(k+m)` en un único paso entero con `math/big.Int` y redondeo mitad lejos de cero sobre costos de 4–10 decimales de `ARTICULOS1.csv` (`"18.1818"`+`21.0`→`2200`, `"82.6446"`+`21.0`→`10000`, `"140.4959"`+`21.0`→`17000`, `"96.694214876"`+`21.0`→`11700`, `"196.694214876"`+`21.0`→`23800`, `"1.6529"`+`21.0`→`200`), IVA vacío como `0%`, y rechazo de negativos, strings inválidos o > 64 chars. |
| `backend/internal/shared/dinero/parseo_test.go` | `TestMaxImporteCentavos_RNF12` | tabla | `RNF-12`, `RF-49` | Verifica `MaxImporteCentavos == 10_000_000_000` (`$100.000.000,00`) y `ErrImporteInvalido` distinto y no nulo. |
| `backend/migrations/esquema_test.go` | `TestEsquema_TablasStrict` *(modif.)* | migración | `RNF-14`, `RF-49` | Incluye `"importacion_mapeo"` en la verificación de tablas `STRICT` al aplicar `0001`–`0003` en SQLite temporal. |
| `backend/migrations/importador_test.go` | `TestMigracion0003_ImportacionMapeo` | migración | `RNF-14`, `RNF-15`, `RF-49` | Verifica sha256 intacto de `0001_inicial.sql` y `0002_catalogo.sql`, creación `STRICT` de `importacion_mapeo` con PK `(origen, clave_origen)`, FK `producto(id)`, `CHECK` de fecha UTC (`GLOB`), índice `importacion_mapeo_producto`, rechazo de tipos inválidos / FK inexistente / fecha no UTC, y `UPSERT` idempotente. |
| `backend/internal/catalogo/dominio/producto_test.go` | `TestValidarProducto_TopeMaximoImportes` | tabla | `RNF-12`, `RF-49` | Verifica que `ValidarProducto` acepta exactamente `10_000_000_000` (`$100.000.000`) en costo, precio venta y precio/kg, y rechaza `10_000_000_001` (`> $100.000.000`) con `datos_invalidos`. |
| `backend/internal/catalogo/dominio/codigo_barra_test.go` | `TestValidarPack_TopeMaximoUnidadesYPrecio` | tabla | `RF-34`, `RNF-12`, `RF-49` | Verifica que `ValidarPack` acepta `10_000` unidades/pack y `PrecioPackCentavos = 10_000_000_000`, y rechaza `10_001` unidades/pack o `10_000_000_001` centavos con `datos_invalidos`. |
| `backend/internal/catalogo/dominio/importador_test.go` | `TestDecodificarYDetectarCSV_CP12` | tabla | `RF-49`, `CP-12`, `@PC-1 HU-05` | Autodetecta codificación y separador en: `testdata/starpos/ARTICULOS.csv` (ASCII/UTF-8, `;` sin comillas, 31 columnas, 2 filas), `testdata/starpos/ARTICULOS1.csv` (Windows-1252 sin BOM, `,` con comillas, 1.934 filas, preserva `°`, `³`, `Á`, `Ñ`, `á`, `é`, `í`, `ñ`, `ó`, `ú`, `ü`, comas en nombres y apóstrofos), CSV `;` Windows-1252 con `"Azúcar"` y UTF-8 con/sin BOM; rechaza archivo vacío, sin separador o con bytes `0x00`; reporta filas con cantidad de columnas incorrecta sin abortar el resto. |
| `backend/internal/catalogo/dominio/importador_test.go` | `TestPlanificarImportacion_EquivalenciasYCodigos_CP12` | tabla | `RF-49`, `CP-12`, `@PC-1 HU-05`, `RN-20` | Verifica descarte de genéricos `PRECIO-LIBRE` (`Ver1356`→`04`, `HU123467`→`05`, `01`→`01`, `02`/`000000002`→`02`); conservación de `NORMAL` con barra de letras (`"Terma Cuyano 1.35l"` ref `1281` con barra `"c"` → sin `codigo_barra` + advertencia); renumeración `>= 4000` reservando referencias del propio CSV en 2 pasadas (`"105"`, `"351"`, `01`–`09`, `100`–`399`, ref vacía), conservando `"1"`–`"9"` y ceros iniciales en `barra` (`"000000011"`); conversión con advertencia de `PRECIO-LIBRE` no genéricos y `BALANZA-PRECIO` a `NORMAL`; omisión por defecto de inactivos `N` (vs importación como baja con `incluir_inactivos=true`); e invariante de totales del resumen. |
| `backend/internal/catalogo/dominio/importador_test.go` | `TestPlanificarImportacion_PreciosTopesYDuplicados_RF49` | tabla | `RF-49`, `CP-12`, `RNF-12`, `RN-20` | Verifica `sumar_iva_al_costo` (`true` vs `false`) sin redondeo `RF-40` en precios importados, errores por fila sin abortar ante importes `> $100.000.000`, negativos o nombre inválido, detección de duplicados intra-CSV (misma `referencia` o `barra` válida) sin pisar, mapeo explícito por columna y categoría faltante/vacía (`"General"` o alta en `"Almacén"`). |
| `backend/internal/catalogo/servicio/config_test.go` | `TestCargarConfigImportador_ArchivoRealYValidacion` | tabla | `RF-49` | Valida carga estricta de `config/importador_starpos.json` y rechazo de campos desconocidos, destinos genéricos fuera de `01`–`09`, `referencia_inicial` reservada o `max_archivo_bytes <= 0`. |
| `backend/internal/catalogo/servicio/importador_test.go` | `TestImportarStarPOS_ArchivosReales_CP12` | integración SQLite | `RF-49`, `CP-12`, `@PC-1 HU-05`, `RN-20`, `RNF-12`, `RNF-14`, `RNF-15` | Contra SQLite en `t.TempDir()`, reloj falso y 100% offline: verifica que `PrevisualizarImportacionStarPOS` no modifica la base; luego `ImportarStarPOS` sobre `ARTICULOS.csv` y `ARTICULOS1.csv` persiste `"Arcor Azúcar Mascabo 500g"` / `"Ledesma Azúcar 1kg"` con `"Azúcar"` íntegro, descarta los 4 genéricos manteniendo `01`–`06` intactos, omite los 31 inactivos `N`, renumera `105`/`351` y `100`–`399` guardando `importacion_mapeo`, deja `"Terma Cuyano 1.35l"` sin `codigo_barra` (`"c"`), importa `PRECIO-LIBRE`/`BALANZA-PRECIO` no genéricos como `NORMAL` con advertencia, aplica costos exactos con IVA (`18.1818`→`2200`, `96.694214876`→`11700`), crea categorías faltantes bajo `"Almacén"` (margen `3000` pb) y guarda fechas UTC. |
| `backend/internal/catalogo/servicio/importador_test.go` | `TestImportarStarPOS_CSVWindows1252PuntoYComa_HU05` | integración SQLite | `@PC-1 HU-05`, `CP-12`, `RF-49`, `RN-20`, `RNF-12` | Importa un CSV `;` en Windows-1252 con `"Azúcar"` (`0xFA`), `Ver1356`, código con letras no genérico, choque `01`–`09` / `100`–`399` y duplicado: verifica `"Azúcar"` legible, descarte `04`, renumeración, reporte de duplicado sin pisar y consistencia de resumen en SQLite. |
| `backend/internal/catalogo/servicio/importador_test.go` | `TestImportarStarPOS_ReimportacionYActualizacion_RF37_RN21` | integración SQLite | `RF-49`, `CP-12`, `RF-37`, `RN-21`, `RN-20`, `RNF-12` | Reimporta `ARTICULOS1.csv` con `actualizar_existentes=false` verificando idempotencia total (`importados=0`, `duplicados=0`, renumerados `105`/`351` reconocidos por `importacion_mapeo` y choque de `barra` de otro producto reportado como `DUPLICADO` sin pisar); luego reimporta con `actualizar_existentes=true` y cambios de precios/costos verificando actualización selectiva (incluyendo `PESABLE` y `PRECIO_LIBRE` curados), conservación de categoría/marca/nombre, `HISTORIAL_PRECIO` con `origen='IMPORTACION'` (`RF-37`) y `LOG_AUDITORIA` (`PRECIO_CAMBIADO`/`COSTO_CAMBIADO`, `RN-21`) en la misma transacción. |
| `backend/internal/catalogo/servicio/importador_test.go` | `TestImportarStarPOS_ActualizarSinPINRollback_RN21` | integración SQLite | `RN-21`, `RF-37`, `RF-49` | Ejecuta `ImportarStarPOS` con `actualizar_existentes=true` y cambios de importe sobre una base con Dueño sin PIN (`duenoSinPIN`): verifica `ErrFaltaDueno` y rollback atómico completo (sin altas, categorías, mapeos ni historial parcial). |
| `backend/internal/catalogo/servicio/importador_test.go` | `TestExportarResumenStarPOSCSV_CP12` | tabla | `RF-49`, `CP-12` | Verifica la salida CSV UTF-8 de totales y detalle de `ExportarResumenStarPOSCSV` con escape correcto de comas, comillas y acentos (`"Azúcar"`, `"Cepita Naranja 1,5L"`). |
| `backend/internal/catalogo/adaptadores/http/importador_test.go` | `TestAPI_ImportarStarPOS_FlujoCompleto_CP12` | HTTP | `RF-49`, `CP-12`, `@PC-1 HU-05`, `RF-37`, `RN-21`, `RNF-12` | Prueba `GET /api/catalogo/importar/starpos/config`, `POST /previsualizar` y `POST /importar` vía `multipart/form-data` (`ARTICULOS1.csv` de ~435 KiB > 64 KiB) y `text/csv` (`;` Windows-1252 con `"Azúcar"`), reimportación con `actualizar_existentes=true` verificando `HISTORIAL_PRECIO` `IMPORTACION` y `LOG_AUDITORIA`, descarga en `/exportar?formato=csv|json` (cabeceras `Content-Type` y `Content-Disposition`), importes JSON en `*_centavos` enteros, y rechazo `400 datos_invalidos` ante campos desconocidos en `opciones` o `/exportar`. |
| `backend/internal/catalogo/adaptadores/http/importador_test.go` | `TestAPI_ImportarStarPOS_Limite10MiB_413` | HTTP | `RF-49`, `RNF-04` | Verifica aceptación de carga hasta exactamente `10 MiB` y rechazo `413 archivo_muy_grande` al superar `10 MiB + 1` byte (en `multipart/form-data`, `text/csv` y `/exportar`), manteniendo el tope `64 KiB` intacto en `opciones` y en los endpoints JSON comunes. |
| `backend/internal/catalogo/adaptadores/http/importador_test.go` | `TestAPI_ImportarStarPOS_FaltaDueno_409` | HTTP | `RN-21`, `RF-37`, `RF-49` | Verifica respuesta `409` con `{"error":{"codigo":"falta_dueno",...}}` en rioplatense y sin escrituras parciales al reimportar con `actualizar_existentes=true` cuando el Dueño no tiene PIN. |
| `backend/cmd/server/catalogo_test.go` | `TestRun_ImportadorStarPOS_ProtegerOrigenYConfig` | HTTP / proceso | `RF-49`, `CP-12`, `RNF-04` | Levanta el servidor real (`run`) verificando fallback a defaults si falta `importador_starpos.json`, carga del archivo en `DirConfig`, bloqueo `403` por `ProtegerOrigen` ante `Host`/`Origin` ajeno y flujo HTTP completo de previsualización, importación y actualización con `IMPORTACION` 100% offline. |

*Cobertura transversal existente:* `TestCatalogo_DominioSinInfraestructura` (`backend/internal/modulos_test.go`) verifica el aislamiento hexagonal de `catalogo/dominio` y `catalogo/servicio`, y `TestSinFloat_RNF12` (`backend/internal/shared/dinero/sinfloat_test.go`) verifica la ausencia de punto flotante en `parseo.go`.

## Verificación
- Comandos: `make test` y `make lint` (`go vet`, `staticcheck`, `CGO_ENABLED=0 go build`, `gofmt`), `python3 scripts/agentes/guardarrailes.py --base <commit-base>`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-06`.
- `make test-e2e`: no aplica (aún no existe frontend).
- Criterio manual para el Dueño: levantar `make dev`, subir `testdata/starpos/ARTICULOS.csv` y `testdata/starpos/ARTICULOS1.csv` con `curl -F archivo=@...` a `/previsualizar` y luego `/importar`, verificar en JSON `"Azúcar"` legible, `Ver1356` descartado por `04`, renumeraciones `4000+`, reimportación idempotente con `importados: 0`, exportación CSV vía `/exportar`, y prueba de actualización de costos/precios dejando `HISTORIAL_PRECIO` (`IMPORTACION`) tras correr `make dev-pin`.
- `[Persona]`: no aplica.

## Decisiones
- **ADR necesarios:** `docs/decisiones/0008-importador-starpos.md` (tabla auxiliar `importacion_mapeo` en `0003`, archivo `config/importador_starpos.json`, límite 10 MiB en subida CSV y confirmación de topes `$100.000.000` / `10.000` u/pack).
- **A confirmar en Parada 1:**
  1. Tope máximo `$100.000.000` (`10_000_000_000` centavos) para importes y `10.000` unidades/pack en catálogo.
  2. Creación de la migración `0003_importador_mapeo.sql` (tabla auxiliar `importacion_mapeo`) para garantizar idempotencia 100% de renumerados sin barra válida (`105`, `351`).
- **Propuestas al documento maestro:** ninguna (RF-49, RN-20, RN-21, 10.5 y CP-12 se cumplen sin editar el documento).
- **Dependencias nuevas:** ninguna.

## Revisores previstos
`revisor-alcance`, `revisor-dinero`, `revisor-datos`, `revisor-seguridad`, `verificador`.

## Fuera de alcance
- Categorización asistida por IA (`RF-62`) → `T-PC1-07`.
- Pantalla Svelte del Importador (`frontend/`) → post `T-PC1-08` (deuda registrada).
- Migración desde PostgreSQL de StarPOS (`RF-61`) → `T-PC1-27`.
- Redondeo de precios calculados al múltiplo (`RF-40` en alta/aumento masivo) y alta por API EAN → `T-PC1-20`.
- Búsqueda por código/pack en caja (`RN-20`) → `T-PC1-10`; balanza (`RF-03`) → `PC-4`; ofertas (`RF-14`) → `PC-5`; stock/vencimientos (`RF-19`, `RF-36`) → `PC-6`.

## Riesgos
- *Deadlock en SQLite (`MaxOpenConns=1`):* llamar a `CambiarPrecios` desde una transacción abierta colgaría; mitigado con helper transaccional `cambiarPreciosTx(ctx, tx, ...)`.
- *Redondeo intermedio en costos con 4–10 decimales:* calcular `costo` en centavos antes de multiplicar por `1 + iva/100` yerra por 1¢ en 46 filas de `ARTICULOS1.csv`; mitigado con división entera única en `dinero.ParsearCostoConIVA`.
- *Reimportación de renumerados sin barra válida (`105`, `351`):* sin `0003_importador_mapeo.sql` duplicaría 2 filas al reimportar; mitigado con `importacion_mapeo`.
- *Límite `64 KiB` de `LeerJSON`:* rechazaría `ARTICULOS1.csv` (435 KiB); mitigado con `MultipartReader` acotado a 10 MiB sin tocar `LeerJSON` ni escribir en `/tmp`.
- *DoS por strings numéricos gigantes o binarios disfrazados de `.csv`:* mitigado rechazando `0x00` y acotando largo numérico a 64 caracteres antes de exponenciar `10^(k+m)`.
- *Tests de `cmd/server/main_test.go` sin `importador_starpos.json`:* si el archivo fuera obligatorio para arrancar, rompería los tests existentes; mitigado cargándolo si existe y usando defaults si no está.
- *Sin PIN del Dueño al actualizar existentes (`actualizar_existentes=true`):* si cambian precios/costos sin PIN configurado, revierte toda la transacción con `409 falta_dueno`.

## Alternativas descartadas
- Redondear `costo` a centavos antes de sumar el IVA: descartada por diferir en 1¢ respecto al cálculo exacto en 46 filas reales.
- Subir globalmente `servidor.MaxCuerpo` de 64 KiB a 10 MiB: descartada porque debilitaría la protección del resto de los endpoints JSON y rompería `json_test.go`.
- Guardar el CSV subido en memoria/disco entre `previsualizar` e `importar`: descartada por introducir estado de sesión, limpieza y fallos ante reinicios.
- Agregar campos del importador a `config/features.json`: descartada porque `flags.Cargar` exige coincidencia exacta con 10.5 del documento maestro.
- Heurística por nombre para reimportar renumerados sin barra: descartada por fragilidad ante nombres repetidos (10 pares reales en `ARTICULOS1.csv`) frente a `importacion_mapeo`.
