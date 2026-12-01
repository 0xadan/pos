# Implementación — T-PC1-05

## Parte (a): catálogo, genéricos, historial y auditoría

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-11-30 | qa-pruebas | Pruebas de la parte (a), **sin código de producción** (ni esqueletos). Las validé contra un prototipo descartable armado fuera del árbol, en el scratchpad: todo en verde, también con `-race -count=2`. staticcheck da 0 y los guardarraíles dan 0 errores y 0 avisos. Probé además 4 mutaciones (rangos de PLU en la referencia, `activo`⇔`deleted_at`, `precio_actualizado_en` movido por el costo y `MismoNombre` solo ASCII): las 4 se detectan. El prototipo no queda en el repo. |

### Archivos de prueba
| Archivo (`backend/`) | Pruebas | Cubre |
| :--- | :--- | :--- |
| `migrations/catalogo_test.go` (nuevo) | `TestCatalogo_0001Intacta`, `_Columnas`, `_FormatoDeFecha`, `_RubrosYCategoriasIniciales`, `_GenericosIniciales`, `_ProductoChecks`, `_RubroCategoriaChecks`, `_UnicosEntreActivos`, `_NombresUnicos`, `_HistorialSoloAgregado`, `_MaestrosSinDelete` | 7.2, RF-59, RN-17, RN-20, RN-21, RF-37; res. 10, 12, 13 y 14 |
| `migrations/esquema_test.go` (ajuste) | `TestEsquema_TablasStrict`: la lista suma las 6 tablas del catálogo | 7.2 |
| `internal/catalogo/dominio/{ayudas,producto,rubro,historial,errores}_test.go` | reglas por tipo, `ValidarReferencia` (casos borde), cambio de tipo, nombre y marca (límites en runas), `MismoNombre`, `ValidarCategoria`, `CambiosDePrecio`, códigos y mensajes de error | RN-20, RF-37, RF-54, RF-59, RN-17; res. 1, 9 y 13 |
| `internal/catalogo/servicio/{ayudas,productos,genericos,rubros}_test.go` | alta sin historial; historial y auditoría de precio, precio/kg y costo; sin cambios no registra; atomicidad (auditoría que falla → nada); `falta_dueno`; cambio de tipo; `IMPORTACION`; unicidad, baja y reactivación; padre inactivo; genéricos; rubros y categorías | RF-37, RF-59, RN-21, HU-01, HU-02, HU-06; res. 1, 4, 9 y 13 |
| `internal/shared/servidor/json_test.go` (nuevo) | `LeerJSON` (64 KiB justos sí, uno más no; campos desconocidos; decimales, exponente, texto y desborde en centavos; dos valores), `ResponderError`, `ResponderJSON`, `NuevoMux` con registradores | API, RNF-07 |
| `internal/catalogo/adaptadores/http/{ayudas,productos,rubros}_test.go` | ABM, PUT completo (falta un campo → 400), filtros, paginación, `limite` > 500, 404, 409, historial, origen siempre MANUAL, `falta_dueno` | RF-37, RF-54, RF-59; res. 1, 7 y 8 |
| `cmd/server/catalogo_test.go` (nuevo) | `TestRun_CatalogoPorAPI`: `run` real, Host u Origin ajeno → 403 en `/api`, alta y cambio de precio del Jamón cocido, `PRECIO_CAMBIADO` del Dueño en «Caja PC» | RN-21, ADR 0003, HU-02 |
| `internal/modulos_test.go` (agregado) | `TestCatalogo_DominioSinInfraestructura`: el dominio no importa `database/sql`, `net/http`, `encoding/json`, `shared/db`, `auditoria`, `servidor`, adaptadores ni servicio; el servicio no importa `net/http`, `servidor` ni adaptadores | RNF-07 |

### API que fijan las pruebas (para dev-backend)
Lo decidí yo, dentro de lo que dice el plan. Si el arquitecto lo cambia, cada paquete tiene un solo archivo de ayudas para ajustar.

```go
// catalogo/dominio
type Error struct{ Codigo, Mensaje string }          // *Error implementa error
var ErrNoExiste, ErrReferenciaRepetida, ErrCodigoGenericoRepetido, ErrPLURepetido,
    ErrNombreRepetido, ErrTieneActivos, ErrPadreInactivo, ErrFaltaDueno *Error
// datos_invalidos: un *Error con Codigo "datos_invalidos" y mensaje propio.
type Tipo string // TipoNormal "NORMAL", TipoPrecioLibre "PRECIO_LIBRE", TipoPesable "PESABLE"
type DatosProducto struct {
    Referencia *string; Nombre string; Marca *string; CategoriaID int64; Tipo Tipo
    CodigoGenerico *string; PLU *int64; CostoCentavos dinero.Centavos
    PrecioVentaCentavos, PrecioKgCentavos *dinero.Centavos; MargenEstimadoPB *dinero.PuntosBasicos
}
type Producto struct { // los campos de DatosProducto (embebido o repetidos) más:
    ID int64; CostoReal bool; PrecioActualizadoEn time.Time; Activo bool
    CreatedAt, UpdatedAt time.Time; DeletedAt *time.Time
}
func ValidarReferencia(ref string) error
func ValidarProducto(d DatosProducto) (DatosProducto, error) // devuelve el nombre y la marca recortados
func ValidarNombre(s string) (string, error)
func MismoNombre(a, b string) bool
type DatosCategoria struct{ RubroID int64; Nombre string; MargenObjetivoPB dinero.PuntosBasicos }
func ValidarCategoria(d DatosCategoria) (DatosCategoria, error)
type Rubro struct{ ID int64; Nombre string; Activo bool; CreatedAt, UpdatedAt time.Time; DeletedAt *time.Time }
type Categoria struct{ ID, RubroID int64; Nombre string; MargenObjetivoPB dinero.PuntosBasicos; Activo bool; CreatedAt, UpdatedAt time.Time; DeletedAt *time.Time }
type CampoPrecio string   // CampoPrecioVenta "PRECIO", CampoPrecioKg "PRECIO_KG", CampoCosto "COSTO"
type OrigenPrecio string  // OrigenManual, OrigenAumentoMasivo, OrigenCompra, OrigenImportacion, OrigenBoletaIA; método Valido() bool
type Precios struct{ CostoCentavos dinero.Centavos; PrecioVentaCentavos, PrecioKgCentavos *dinero.Centavos }
type CambioPrecio struct{ Campo CampoPrecio; Anterior, Nuevo *dinero.Centavos }
func CambiosDePrecio(antes, despues Precios) []CambioPrecio // orden PRECIO, PRECIO_KG, COSTO
type HistorialPrecio struct{ ID, ProductoID, UsuarioID int64; Campo CampoPrecio
    ValorAnteriorCentavos, ValorNuevoCentavos *dinero.Centavos; Origen OrigenPrecio; FechaHora time.Time }

// catalogo/adaptadores/sqlite (package sqlite)
func NuevoRepositorio(b *db.Base) *Repositorio

// catalogo/servicio
func Acciones() []string // incluye PRECIO_CAMBIADO y COSTO_CAMBIADO
func Nuevo(b *db.Base, repo <puerto del servicio>, r reloj.Reloj, aud *auditoria.Servicio) *Servicio
type FiltroProductos struct{ Tipo dominio.Tipo; CategoriaID int64; IncluirBajas bool; DesdeID int64; Limite int } // ceros = sin filtro
// Productos: CrearProducto, ModificarProducto(ctx,id,d), CambiarPrecios(ctx,id,dominio.Precios,origen),
//   BajaProducto, ReactivarProducto (error), Producto(ctx,id), Productos(ctx,filtro), Historial(ctx,id).
// Rubros: CrearRubro(ctx,nombre), ModificarRubro(ctx,id,nombre), BajaRubro, ReactivarRubro, Rubro(ctx,id), Rubros(ctx,incluirBajas).
// Categorías: CrearCategoria(ctx,d), ModificarCategoria(ctx,id,d), BajaCategoria, ReactivarCategoria,
//   Categoria(ctx,id), Categorias(ctx, rubroID /*0 = todos*/, incluirBajas).
// El servicio resuelve el actor: el Dueño (sin él → falta_dueno, solo si hay cambio de precio o costo) y «Caja PC».

// catalogo/adaptadores/http (package http)
func Rutas(svc *servicio.Servicio) func(*http.ServeMux)

// shared/servidor
func NuevoMux(version string, registradores ...func(*http.ServeMux)) *http.ServeMux // también vale un tipo con nombre
func LeerJSON(w http.ResponseWriter, r *http.Request, destino any) error
func ResponderJSON(w http.ResponseWriter, estado int, v any)
func ResponderError(w http.ResponseWriter, estado int, codigo, mensaje string)
```

**HTTP.** Las listas son arreglos JSON en orden de id. `desde_id` es exclusivo. Las fechas van en RFC 3339 UTC: se aceptan `…T12:00:00.000Z` y `…T12:00:00Z`. Una alta responde 201 con la entidad. Baja y reactivar responden 200 o 204. `DELETE` sobre un producto da 405. Todo cuerpo de respuesta de las rutas del catálogo es `application/json`, también los 404. Los cuerpos de producto llevan estas claves: `referencia, nombre, marca, categoria_id, tipo, codigo_generico, plu, costo_centavos, precio_venta_centavos, precio_kg_centavos, margen_estimado_pb`. Las de categoría: `rubro_id, nombre, margen_objetivo_pb`. La de rubro: `nombre`. La respuesta de producto suma `id, costo_real, precio_actualizado_en, activo, created_at, updated_at, deleted_at`, y la de historial lleva `id, producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora`.

### Supuestos para que el arquitecto confirme (no los dice el plan textualmente)
1. **CHECK por tipo en la base:** NORMAL no lleva precio/kg. PESABLE no lleva precio por unidad (lo implica "cambio de tipo deja precios en NULL"). PRECIO_LIBRE exige `margen_estimado_pb` también en SQL (criterio 16).
2. **Tope de 1.000.000 pb también en SQL**, para `producto.margen_estimado_pb` y `categoria.margen_objetivo_pb` (resolución 13).
3. **Historial:** "anterior ≠ nuevo" también rechaza los dos NULL. Los triggers de solo agregado dicen "solo agregado", como en 0001.
4. **`GET /api/rubros?incluir_bajas=true`** existe. El plan solo lo nombra para productos, pero sin eso no hay forma de ver los rubros de baja para reactivarlos. Un valor no booleano en `incluir_bajas` da 400.
5. `limite` negativo o no numérico, `desde_id` o `categoria_id` no numéricos y `tipo` desconocido dan 400. `limite=0` no se prueba.
6. **Categoría inexistente en un alta:** las pruebas solo exigen que dé error, sin fijar el código.
7. Una marca en blanco queda `nil` o `""`: las dos valen.
8. El detalle (`detalle_json`) de `PRECIO_CAMBIADO` y `COSTO_CAMBIADO` no se fija.
9. En la parte (b), los cuerpos de producto suman `proveedor_id`. Como la resolución 7 exige todos los campos, b va a tener que actualizar las ayudas de las pruebas HTTP y la de `cmd/server`.

### Ajuste de pruebas existentes
- `migrations/esquema_test.go`, `TestEsquema_TablasStrict`: la lista exacta de tablas suma `categoria, codigo_barra, historial_precio, producto, proveedor, rubro`. **Amplía lo permitido.** Sin este cambio, la prueba fallaría con la implementación correcta.

### Rojo obtenido (repo real, sin código de producción)
`go test ./...` dejó estos resultados: los paquetes de `shared` (salvo `servidor`) en verde, igual que antes, y también las `TestRun*` existentes.

| Paquete / prueba | Falla por |
| :--- | :--- |
| `migrations`: `TestCatalogo_*` (11) | falta `0002_catalogo.sql` ("no such table: rubro/categoria/…"; "falta 0002_catalogo.sql") |
| `migrations`: `TestEsquema_TablasStrict` | tablas = las 5 de 0001; faltan las 6 del catálogo |
| `internal/catalogo/dominio` | build: "no non-test Go files" (no existe el paquete) |
| `internal/catalogo/servicio`, `…/adaptadores/http` | setup: no existen `adaptadores/sqlite`, `servicio` ni `http` |
| `internal/shared/servidor` | build: `undefined: servidor.LeerJSON`, `ResponderJSON`, `ResponderError` (el registrador variádico también falta) |
| `internal`: `TestCatalogo_DominioSinInfraestructura` | "catalogo/dominio no tiene código Go" (también servicio) |
| `cmd/server`: `TestRun_CatalogoPorAPI` | `GET /api/rubros = 404` (rutas sin registrar) |

`go vet` y `make lint` no pasan hasta que existan los paquetes: es lo esperado al no tener esqueletos. Las pruebas nuevas pasan gofmt.

## Pruebas en rojo (antes de implementar)
Ver la tabla "Rojo obtenido".

## Implementación parte (a) — dev-backend (2026-11-30)
Retomada después del corte por límite de uso. Al retomar, `git status` mostraba solo las pruebas, sin código de producción, así que se implementó todo desde cero. Los supuestos 1–4 de QA se aceptan, como indicó el orquestador.

### Archivos (`backend/`, salvo los que se indican)
| Archivo | Qué |
| :--- | :--- |
| `migrations/0002_catalogo.sql` (nuevo) | Las seis tablas STRICT (también `proveedor` y `codigo_barra`, completas para la parte b), índices únicos parciales, triggers `_sin_delete` y de solo agregado del historial, y los datos iniciales (4 rubros, 5 categorías y genéricos 01–06). |
| `internal/catalogo/dominio/{errores,rubro,producto,historial}.go` (nuevos) | `Error` con código y mensaje, reglas por tipo, `ValidarReferencia`, `ValidarNombre`, `MismoNombre` (`strings.EqualFold`), `ValidarCategoria`, `CambiosDePrecio`. |
| `internal/catalogo/servicio/{servicio,rubros,productos}.go` (nuevos) | Puerto `Repositorio`, `Acciones()`, `Actor` (Dueño + «Caja PC»), ABM, `CambiarPrecios` y el historial y la auditoría en la misma transacción. |
| `internal/catalogo/adaptadores/sqlite/{repositorio,rubros,productos,historial}.go` (nuevos) | Consultas sobre `db.Ejecutor`. Las lecturas del servicio van por `Lector()`. Un índice único que falla se traduce a 409 (respaldo). |
| `internal/catalogo/adaptadores/http/{rutas,rubros,productos}.go` (nuevos) | Rutas, PUT completo (`leerCompleto`), filtros y paginación, errores de dominio → 400/404/409 y 500 genérico al log. |
| `internal/shared/servidor/json.go` (nuevo), `servidor.go` | `LeerJSON`, `ResponderJSON`, `ResponderError`. `NuevoMux` acepta registradores. |
| `cmd/server/inicio.go`, `main.go` | Acciones del catálogo en la auditoría; servicio y rutas del catálogo bajo `ProtegerOrigen`. |
| `docs/decisiones/0007-modulo-catalogo.md` (nuevo), `docs/decisiones/README.md` | ADR en estado "propuesta". |
| `CHANGELOG.md` | Entrada de T-PC1-05 (primera parte). |

### Resultado
- `make test`: en verde. Son 1220 pruebas y subpruebas, 268 de nivel superior, y unas 67 de esas 268 son de esta tarea. Ninguna falla.
- `go test -race -count=1` en catálogo, servidor y `cmd/server`: en verde.
- `make lint` (vet, staticcheck, build sin CGO, gofmt): en verde.
- `make guardarrailes BASE=8fb6c91`: 0 errores y 1 aviso. El aviso es en `cmd/server/inicio.go:164`, el log de "clave de datos generada" que ya existía (T-PC1-04). Aparece porque ahora el archivo está modificado; esta tarea no tocó esa línea.
- No se cambió ninguna prueba.

## Correcciones de la revisión, parte a, ronda 1 (dev-backend, 2026-11-30)
Hallazgos 1, 2, 4, 5, 6, 7 y 8 de `04-revision.md`. En cada uno escribí primero la prueba y la vi fallar; después corregí.

| # | Prueba (falló antes de corregir) | Corrección |
| :--- | :--- | :--- |
| 1 | `servicio`: `TestDuenoSinPIN_FaltaDueno_Resolucion1`. `http`: `TestAPI_DuenoSinPIN_Resolucion1`. `cmd/server`: `TestRun_CatalogoPorAPI` ahora prueba el arranque real: sin PIN, el PUT da 409 `falta_dueno`; después corre `dueno-pin`, rearranca y el PUT da 200 | El puerto `DuenoID` pasó a ser `Dueno(ctx, q) (id, tienePIN, err)`, y `actor` exige `pin_hash` no nulo. CHANGELOG corregido: dice cómo cargar el PIN |
| 2 | `servicio`: `TestCambiarPrecios_NoEnviadoNoCambia` (antes, el costo quedaba en 0 y el historial decía `COSTO 300000→0`). `dominio`: `TestPreciosCon_NoEnviadoNoCambia` | `CambiarPrecios` recibe `dominio.PreciosACambiar` (punteros; nil = no cambia) y se fusiona con `Precios.Con`. Contrato en el ADR 0007 |
| 4 | `migrations`: `TestCatalogo_SinReemplazo`. Prueba `INSERT OR REPLACE`, `REPLACE` e `INSERT OR IGNORE` sobre los cuatro maestros (y sobre el historial), desde la conexión del programa y desde una sin `recursive_triggers`. Sin `recursive_triggers`, los maestros se pisaban en silencio | Triggers `*_sin_reemplazo` en rubro, categoría, proveedor y producto |
| 5 | `migrations`: `TestCatalogo_HistorialCostoSinNULL` | CHECK: si el campo es `COSTO`, anterior y nuevo no son NULL |
| 6 | `migrations`: `TestCatalogo_ProveedorTopesDeTexto` | CHECK de largo: teléfono ≤ 40, contacto ≤ 100 y días de visita ≤ 100 caracteres. El dominio de la parte b tiene que usar los mismos topes |
| 7 | `http`: `TestAPI_DatoQueSobraRecortado` (antes devolvía un mensaje de 5015 caracteres) | `recortarClave`: hasta 40 caracteres y «…»; las claves cortas se siguen nombrando |
| 8 | — | Las dos tablas de desvíos quedaron en una sola (abajo) |

**Pruebas que se ajustaron** (por el cambio de contrato, no por error de QA):
- `servicio/ayudas_test.go` y `http/ayudas_test.go`: "con Dueño" ahora quiere decir con `pin_hash`. Se agregaron `armar(t, duenoSinPIN, …)` y `armarAPI` para el caso del primer arranque.
- `servicio/productos_test.go`: las llamadas a `CambiarPrecios` usan `dominio.PreciosACambiar`.
- `cmd/server/catalogo_test.go`: suma el tramo sin PIN, como se describe arriba.

**Prueba manual del plan:** con `make dev`, primero hay que correr `make dev-pin`. Si no, el cambio a $13.000 da 409 `falta_dueno`.

**Resultado:**
- `make test`: en verde. Son 1259 pruebas y subpruebas, 276 de nivel superior, sin fallas.
- `go test -race -count=1` en catálogo, `cmd/server` y migraciones: en verde.
- `make lint`: en verde.
- Guardarraíles: 0 errores y el mismo aviso de antes en `inicio.go:164`, una línea que viene de T-PC1-04.

## Parte b — pruebas primero (qa-pruebas, 2026-11-30)
Decisión del Dueño aplicada: el precio de pack se audita (`PRECIO_PACK_CAMBIADO`) y **no** va a `HISTORIAL_PRECIO`. Incluye la resolución 3.

| Archivo (`backend/`) | Pruebas | Cubre |
| :--- | :--- | :--- |
| `internal/shared/cuit/cuit_test.go` (nuevo) | 2 | RF-66, resolución 6 |
| `internal/catalogo/dominio/codigo_barra_test.go` (nuevo) | 2 | RF-34, criterios 4 y 13, resolución 5 |
| `internal/catalogo/dominio/proveedor_test.go` (nuevo) | 4 | RF-66, criterio 19, resolución 6, HU-20 |
| `internal/catalogo/dominio/errores_test.go` | +1 caso | `codigo_barra_repetido` |
| `internal/catalogo/servicio/codigos_test.go` (nuevo) | 12 | RF-34, RN-21, criterios 12–14, resoluciones 1, 3, 5 y 11 |
| `internal/catalogo/servicio/proveedores_test.go` (nuevo) | 6 | RF-66, HU-20, resoluciones 2, 6, 9 y 12 |
| `internal/catalogo/adaptadores/http/codigos_test.go` (nuevo) | 4 | API de códigos, resoluciones 1, 3 y 7 |
| `internal/catalogo/adaptadores/http/proveedores_test.go` (nuevo) | 3 | API de proveedores, `proveedor_id`, resolución 2 |
| `migrations/catalogo_test.go` | +3 | CHECKs de `codigo_barra` y `proveedor`, DELETE real |
| `servicio/ayudas_test.go`, `http/ayudas_test.go` | ajuste | `datosDe` copia `ProveedorID`; el cuerpo de producto lleva `proveedor_id` (PUT completo) |

**Rojo (antes de implementar), `go test -count=1 ./...`:**
- `shared/cuit`: no compila, no existe el paquete (`no non-test Go files`).
- `catalogo/dominio`: no compila: faltan `ValidarCodigoBarra`, `ValidarPack`, `DatosCodigoBarra`, `DatosProveedor`, `Proveedor`, `ValidarProveedor`, `ErrCodigoBarraRepetido` y `DatosProducto.ProveedorID`.
- `catalogo/servicio`: no compila: faltan `AgregarCodigo`, `ModificarCodigo`, `QuitarCodigo`, `CrearProveedor`, `ModificarProveedor`, `Proveedor`, `Proveedores`, `BajaProveedor`, `ReactivarProveedor`, `AccionPrecioPackCambiado` y `ProveedorID`.
- `catalogo/adaptadores/http`: compila; fallan 16 pruebas. Las de productos (también las de la parte a) dan 400 «Sobra el dato proveedor_id.». Las de proveedores dan 404 en `/api/proveedores`, porque la ruta no existe.
- `migrations`: en verde. Es lo esperado: el esquema de 0002 ya trae las tablas.
- El resto, en verde.

**Decisiones nuevas (ESTADO.md), con pruebas en rojo:**
- **Quitar un código con precio de pack:** una `PRECIO_PACK_CAMBIADO` con `entidad_id` = producto que lo tenía y `detalle_json` `{codigo, valor_anterior_centavos: precio, valor_nuevo_centavos: null}`.
- **Moverlo:** dos filas en orden. La del origen (precio → null) y la del destino (null → precio nuevo).
- **Sin precio:** no se audita. Sin PIN, 409 `falta_dueno`.
  - Servicio: `TestQuitarCodigo_ConPrecio_Auditado`, `TestMoverCodigo_ConPrecio_Auditado`, `TestPrecioPack_FaltaDueno_Resolucion1` y `TestPrecioPack_Atomico_RN21`.
  - HTTP: `TestAPI_Codigos_ProductoDeBajaYAuditoria` y `TestAPI_Codigos_FaltaDueno_Resolucion1`.
- **Agregar o mover hacia un producto dado de baja:** 409 `padre_inactivo`. Quitar y mover desde uno dado de baja anda (`TestCodigo_ProductoDeBaja_Decision`, más la prueba HTTP de arriba).
- **Proveedor dado de baja:** 409 `padre_inactivo` con el mensaje «El proveedor está dado de baja.» (`TestProducto_ProveedorID_Resolucion2` y `TestAPI_ProductoConProveedor_Resolucion2`).
- **CUIT:** sin validar prefijos (casos `99`, `11` y `00` en `cuit_test.go` y en el dominio) y puede repetirse (`TestProveedor_CUITRepetible` y `TestAPI_Proveedores_Errores`).
- **Rojo:** `cuit`, `dominio` y `servicio` siguen sin compilar por los mismos símbolos que faltan. `http` tiene 17 pruebas en rojo: «Sobra el dato proveedor_id.» y 404 en `/api/proveedores`.

## Implementación parte b — dev-backend (2026-11-30)
Contra las pruebas de qa-pruebas de la parte b, sin cambiar expectativas ni `0002_catalogo.sql`.

| Archivo (`backend/`, salvo los que se indican) | Qué |
| :--- | :--- |
| `internal/shared/cuit/cuit.go` (nuevo) | `Normalizar` (guiones fuera, 11 dígitos ASCII, dígito verificador; sin prefijos) y `ErrInvalido`. |
| `internal/catalogo/dominio/codigo_barra.go` (nuevo) | `DatosCodigoBarra`, `CodigoBarra`, `ValidarCodigoBarra` (mismas reglas que la referencia), `ValidarPack`, `MismoPrecioPack`. |
| `internal/catalogo/dominio/proveedor.go` (nuevo) | `DatosProveedor`, `Proveedor`, `ValidarProveedor` (recorta, blancos → nil, topes de 0002, CUIT sin guiones). |
| `internal/catalogo/dominio/{errores,producto}.go` | `ErrCodigoBarraRepetido`; `ErrProductoDeBaja` y `ErrProveedorDeBaja` (código `padre_inactivo`, mensajes «El producto está dado de baja.» y «El proveedor está dado de baja.»); `DatosProducto.ProveedorID` (> 0 si viene). |
| `internal/catalogo/servicio/servicio.go` | `AccionPrecioPackCambiado` en `Acciones()`; el puerto suma códigos y proveedores. |
| `internal/catalogo/servicio/codigos.go` (nuevo) | `AgregarCodigo`, `ModificarCodigo` (cambia pack y mueve), `QuitarCodigo`. `PRECIO_PACK_CAMBIADO` en la misma transacción, detalle `{codigo, valor_anterior_centavos, valor_nuevo_centavos}`, entidad = producto: alta con precio (null→p), cambio (a→b), quitar (p→null), mover (origen p→null y destino null→p', en ese orden). Sin precio no se audita ni pide Dueño. |
| `internal/catalogo/servicio/proveedores.go` (nuevo) | ABM de proveedores sin auditoría; nombre único entre activos con `MismoNombre`; baja con productos permitida; `proveedorActivo`. |
| `internal/catalogo/servicio/productos.go` | Alta: proveedor activo si viene. `guardar`: proveedor activo solo si cambia (resolución 2); NORMAL → otro tipo con códigos da `datos_invalidos` (resolución 3, pendiente 5 de 06-cierre). |
| `internal/catalogo/adaptadores/sqlite/{codigos,proveedores}.go` (nuevos), `productos.go`, `repositorio.go` | Persistencia; `proveedor_id` en producto; `codigo_barra.codigo` repetido → `codigo_barra_repetido` (respaldo). Se quitó `Repositorio.base` (hallazgo 10, pendiente 5): `NuevoRepositorio(*db.Base)` conserva la firma. |
| `internal/catalogo/adaptadores/http/{codigos,proveedores}.go` (nuevos), `productos.go`, `rutas.go` | `POST /api/productos/{id}/codigos` (201), `PUT|DELETE /api/codigos/{codigo}` (200 / 204), `/api/proveedores` (lista con `incluir_bajas`, alta 201, `GET`/`PUT {id}`, `POST …/baja|reactivar` 204). `proveedor_id` en el cuerpo y la respuesta de producto. Sin GET de códigos. |
| `cmd/server/catalogo_test.go` | Ajuste mecánico: el cuerpo del Jamón suma `"proveedor_id": nil` (PUT completo). Lo anticipó QA (supuesto 9); la expectativa no cambia. |
| `CHANGELOG.md` | Entrada de la segunda parte. |

**Reglas aplicadas (decisiones de ESTADO.md):**
- Agregar o mover hacia un producto dado de baja: 409 `padre_inactivo`, «El producto está dado de baja.». Cambiar el pack de un código que sigue en un producto dado de baja, quitarlo o moverlo desde ahí: permitido.
- Destino de un movimiento inexistente: 400 (`datos_invalidos`, como la categoría); producto inexistente en el alta (`POST productos/{id}/codigos`): 404.
- Orden de chequeos del destino: existe → activo → NORMAL.
- `ModificarCodigo` sin cambios (mismo producto, unidades y precio) no escribe ni toca `updated_at`.
- Código mal formado: `PUT` da 400; `DELETE` da 404 (no puede estar cargado).

**Resultado:**
- `make test`: en verde, 1424 pruebas y subpruebas, sin fallas.
- `go test -race -count=1` en catálogo y `cmd/server`: en verde.
- `make lint` (vet, staticcheck, build sin CGO, gofmt): en verde.
- `make guardarrailes BASE=a2c2984`: 0 errores, 0 avisos.

## Correcciones de la revisión, parte b (dev-backend, 2026-11-30)
Todos los revisores aprobaron; estas son las correcciones pedidas.

| # | Prueba | Corrección |
| :--- | :--- | :--- |
| 1 (IMPORTANTE, fiscal) | `shared/cuit`: `TestNormalizar_GuionesEnCualquierPosicion_RF66` y `TestNormalizar_NoRecortaEspacios_RF66` (pasan: fijan lo que ya hacía) | Comentario del paquete: `Normalizar` solo verifica 11 dígitos, guiones en cualquier posición y dígito verificador; no valida prefijos ni recorta espacios (recorta quien llama, como `ValidarProveedor`). PC-3 decide si agrega validación propia para la CUIT emisora (RN-16). |
| 2 | `servicio`: `TestPrecioPack_DetalleConUnidades_RN21`. **Falló antes** (claves ausentes) | `detalle_json` de `PRECIO_PACK_CAMBIADO` suma `unidades_anterior` y `unidades_nueva` (siempre presentes; null cuando el producto no tenía o no se queda con el código: alta, quitar y cada lado de una movida). Cuándo se audita no cambió. |
| 3 | `adaptadores/sqlite/respaldo_test.go` (nuevo): `TestRespaldo_CodigoRepetido_RF34`, `TestRespaldo_ProveedorRepetido_RF66` (alta y modificación, con mayúsculas) | Sin cambio de código. Comprobé con una mutación (sin los casos de `traducirUnico`) que las dos fallan. |
| 4 | `servicio`: `TestCodigo_CambiarPackEnProductoDeBaja` (pasa: fija la decisión) | Sin cambio de código: cambiar el pack de un código que sigue en un producto dado de baja anda y deja `PRECIO_PACK_CAMBIADO`. |
| 5 | — | CHANGELOG: la parte b dice que un código no puede ser 01–09 ni 100–399; de la parte a se sacó «Los proveedores y los códigos de barras llegan en la segunda parte». |

**Resultado:** `make test` en verde (1442 pruebas y subpruebas, sin fallas); `make lint` en verde; `-race` en catálogo y `shared/cuit` en verde; guardarraíles 0 errores y 0 avisos.

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| La prueba de proceso va en `cmd/server/catalogo_test.go` y no en `main_test.go` (qa-pruebas) | Archivo propio para no mezclar; mismo paquete y mismas ayudas | No | — |
| `codigo_barra` lleva `created_at` y `updated_at`, que el plan no nombra | Sin fechas no se puede sincronizar el snapshot de la PWA ni saber cuándo se agregó un código. La prueba no exige el juego exacto de columnas | No | — |
| El puerto `Repositorio` vive en `servicio` y no en `dominio` | Sus métodos reciben `db.Ejecutor` (infraestructura), y la prueba de módulos prohíbe que el dominio importe `shared/db` | No | — |
| `Rutas(svc)` también tiene la variante `RutasConRegistro(svc, logger)` | La firma que fijó QA no lleva registro. El servidor usa la variante para que los 500 queden en su log; `Rutas` usa `slog.Default()` | No | — |
| Sin `limite`, la lista de productos devuelve hasta 500. `limite=0` da 400 (el rango es 1–500) | El plan no fija un valor por defecto, y una respuesta sin tope no conviene | No | — |
| Baja y reactivar responden 204 sin cuerpo | QA acepta 200 o 204 | No | — |
| CHECKs de largo en la base: nombre 1–100, marca ≤ 60, notas ≤ 500, teléfono ≤ 40, contacto ≤ 100, días de visita ≤ 100, CUIT de 11 dígitos | Respaldo de los límites del plan y del hallazgo 6. Se cuentan en caracteres (`length` de SQLite) | No | — |
| `falta_dueno` también cuando el Dueño no tiene PIN; la resolución 1 del plan decía "no existe el usuario" | Hallazgo 1 de la revisión: el Dueño aprobó "sin PIN no se cambian precios" | Sí: hay que correr `dueno-pin` antes de cambiar precios | Revisión ronda 1 |
| `CambiarPrecios` recibe `PreciosACambiar` (nil = no cambia) en lugar de `Precios` | Hallazgo 2 de la revisión; contrato en el ADR 0007 | No | Revisión ronda 1 |
| Triggers `*_sin_reemplazo` también en los maestros | Hallazgo 4: sin ellos, una conexión sin `recursive_triggers` pisaba un maestro | No | Revisión ronda 1 |
| ADR 0007 queda en "propuesta" | Se acepta en el cierre (hallazgo 9) | No | — |
| `cmd/server/catalogo_test.go` suma `proveedor_id: null` al cuerpo (parte b, dev-backend) | La resolución 7 exige el PUT completo; QA lo anticipó en el supuesto 9. No cambia la expectativa | No | — |
| `NuevoRepositorio(*db.Base)` conserva el parámetro aunque ya no lo guarda | Pendiente 5 (hallazgo 10): se quitó `Repositorio.base`, sin tocar el armado ni las pruebas | No | — |
| Movimiento a un producto inexistente da 400 y alta en uno inexistente da 404 | Lo fijan las pruebas (el destino del PUT va en el cuerpo, como la categoría) | No | — |
