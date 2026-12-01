# Implementación — T-PC1-07

## Parte (a): clave, config, puerto y adaptadores

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-12-01 | dev-backend | Parte (a) implementada: migración 0004, `compras_ia/{dominio,servicio}`, adaptadores `sqlite`, `gemini`, `falso` y `http`, `POS_LLM`, `config/ia.json`, subcomando `llm-clave`, cableado en `cmd/server` y `Makefile` (`dev` con `POS_LLM=falso`, `dev-ia-clave`). Pruebas sin cambios. `make test` y `make lint` en verde; `go test -race` en `compras_ia/...` y `cmd/server` en verde; guardarraíles sin errores (1 aviso previo en `inicio.go`). |
| 2026-12-01 | qa-pruebas | Pruebas de la parte (a), **sin código de producción** (ni esqueletos). Las validé contra un prototipo descartable armado fuera del árbol, en el scratchpad: todo en verde, también con `-race -count=2` en `compras_ia/...`. `go vet` y staticcheck no marcan nada en las pruebas. Probé una mutación (el adaptador Gemini sigue redirecciones) y las 4 redirecciones la detectan. El prototipo no queda en el repo. |

### Pruebas en rojo (antes de implementar)
| Archivo (`backend/`) | Pruebas | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `migrations/secreto_test.go` (nuevo) | `TestSecreto_0004` | falta `0004_secreto.sql` | ✅ |
| `migrations/esquema_test.go` (ajuste) | `TestEsquema_TablasStrict`: la lista suma `secreto` | aserción: falta la tabla `secreto` | ✅ |
| `internal/shared/config/config_test.go` (ajuste + nueva) | `TestPOSLLM`; `TestCargarDefaults` y `TestCargarAnulaciones` suman `LLM: "gemini"` | no compila: `Config.LLM` no existe | ✅ |
| `internal/compras_ia/dominio/{clave,errores}_test.go` | `TestValidarClave`, `TestErrores_SinClaveNiCuerpo` | no compila: el paquete no tiene código | ✅ |
| `internal/compras_ia/servicio/config_test.go` | `TestConfigIA` | ídem (y falta `config/ia.json`) | ✅ |
| `internal/compras_ia/servicio/clave_test.go` | `TestGuardarClave_PINYAuditoria`, `_PINIncorrecto_NoGuarda`, `_SinDueno`, `_Invalida_NoPidePIN`, `TestBorrarClave`, `TestEstado` | ídem | ✅ |
| `internal/compras_ia/adaptadores/sqlite/clave_test.go` | `TestAlmacen_GuardaCifradoYReinicio`, `_Reemplazo`, `_Borrar`, `_Danada`, `_SinClave` | ídem | ✅ |
| `internal/compras_ia/adaptadores/gemini/gemini_test.go` | `TestGemini_Pedido`, `_RespuestaOK`, `_ClasificaErrores`, `_SinFuga`, `_SinReintentos` | ídem | ✅ |
| `internal/compras_ia/adaptadores/falso/falso_test.go` | `TestFalso_PorDefecto`, `_Responder`, `_Concurrente` | ídem | ✅ |
| `internal/compras_ia/adaptadores/http/clave_test.go` | `TestAPI_Estado`, `_PutClave`, `_BorrarClave`, `_ClaveNuncaEnRespuestas` | ídem | ✅ |
| `cmd/server/llmclave_test.go` (nuevo) | `TestLLMClave_Carga`, `_Reemplaza`, `_Borra`, `_SinPIN`, `_PINIncorrecto`, `_ClaveInvalida`, `_Pipe`, `_ArgumentoDesconocido`, `_SinFuga` | no compila: `runLLMClave` no existe | ✅ |
| `cmd/server/ia_test.go` (nuevo) | `TestRun_ClaveIAPorAPI` (rutas bajo ProtegerOrigen, `falta_dueno`, `CONFIGURACION_CAMBIADA` aceptada, reinicio), `TestRun_POSLLM`, `TestRun_ConfigIA` | ídem (mismo paquete) | ✅ |
| `internal/modulos_test.go` (agregado) | `TestComprasIA_DominioSinInfraestructura` | aserción: `compras_ia/dominio` y `servicio` sin código | ✅ |
| `internal/modulos_test.go` (agregado) | `TestNingunModuloImportaComprasIA` (S7) | **ya pasa**: es un guardarraíl | — |

`go test ./...` en el árbol real: fallan solo `migrations`, `internal` (modulos), `shared/config`, `cmd/server` y los seis paquetes de `compras_ia` (sin código). El resto sigue en verde.

### Firmas que fijan las pruebas (el plan no las define)
```go
// shared/config
Config.LLM string // "gemini" (por defecto, también con POS_LLM vacío) | "falso"; otro valor → error que nombra POS_LLM

// shared/auditoria (Ajustes: se define acá)
const AccionConfiguracionCambiada = "CONFIGURACION_CAMBIADA"

// compras_ia/dominio
func ValidarClave(c registro.Secreto) error // ErrClaveInvalida
var ErrClaveInvalida, ErrSinClave error     // sentinelas, junto a las ErrLLM* del plan; mensajes distintos, sin "{" ni "http"
// ProductoACategorizar, RubroDisponible, PedidoCategorizacion, SugerenciaCruda, LLM: como en el plan

// compras_ia/servicio
type Config struct{ Modelo, Endpoint, APIRevision string; Lote, TimeoutSegundos, MaxOutputTokens int } // comparable
func ConfigPorDefecto() Config
func CargarConfig(ruta string) (Config, error) // sin archivo = defaults; estricta: falta, sobra o null → error
type Deps struct{ Base *db.Base; Reloj reloj.Reloj; Auditoria *auditoria.Servicio; Almacen AlmacenClave;
    Catalogo LectorCatalogo; LLM dominio.LLM; Autorizador Autorizador; Config Config; IAHabilitada bool;
    DuenoID, DispositivoID int64; Logger *slog.Logger } // Catalogo puede ir nil en la parte (a)
const OrigenAPI = "api"; const OrigenTerminal = "terminal"
func (s *Servicio) Estado(ctx) (EstadoIA, error) // EstadoIA{Habilitada bool; Clave string /*configurada|falta|danada*/; Modelo string; Lote int}
func (s *Servicio) GuardarClave(ctx, pin, clave registro.Secreto, origen string) error
func (s *Servicio) BorrarClave(ctx, pin registro.Secreto, origen string) error
// Solicitud de PIN: Accion CONFIGURACION_CAMBIADA, OperadorID = DuenoID, DispositivoID de Deps.
// Errores de RequierePIN se devuelven envueltos (errors.Is con usuarios.Err*).

// compras_ia/adaptadores/sqlite
func NuevoAlmacenClave(c *cifrado.Cifrador) *AlmacenClave // propósito "llm.clave_api"; Leer/Guardar/Borrar del plan

// compras_ia/adaptadores/falso
type LLM struct{ Responder func(context.Context, registro.Secreto, dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) }
func Nuevo() *LLM
func (*LLM) Llamadas() []Llamada // copia; Llamada{Clave registro.Secreto; Pedido dominio.PedidoCategorizacion}; seguro con varias goroutines

// compras_ia/adaptadores/gemini
type Cliente struct{…}; func Nuevo(Config, *http.Client) *Cliente // no sigue redirecciones aunque el *http.Client no lo diga

// compras_ia/adaptadores/http
func Rutas(svc *servicio.Servicio, logger *slog.Logger) func(*http.ServeMux)
```

**Formato de salida del modelo** (lo pide el esquema y lo lee el adaptador): `{"sugerencias":[{"producto_id","rubro_id","categoria","marca","confianza"}]}`, con `confianza` en por ciento. Un campo de más (arriba o en una sugerencia), un tipo equivocado o dos valores JSON → `ErrLLMRespuestaInvalida`. Los campos de más en el **sobre** de Interactions (`id`, `usage`…) se aceptan.

**Detalles que fijan las pruebas:**
- API: `GET` y `DELETE` sobre `/api/ia/clave` dan 405. `falta_dueno` cubre `ErrSinDueno` y `ErrPINSinConfigurar`. `pin_formato` 400 y `pin_incorrecto` 403, con el mensaje de `usuarios`. El JSON inválido o con un campo desconocido da 400 `datos_invalidos`. El estado tiene exactamente 4 claves.
- CLI: `args` es lo que va después de `llm-clave` (`nil` o `{"borrar"}`; cualquier otro → error sin leer). El lector falso contesta según el mensaje: si dice «PIN», devuelve el PIN; si no, la clave. **El mensaje para pedir la clave no puede contener «PIN».** `borrar` no pide la clave. Sin PIN del Dueño, el error va a stderr y menciona «PIN». Un PIN incorrecto deja `PIN_RECHAZADO` con `accion_solicitada = CONFIGURACION_CAMBIADA`.
- Servidor: `config/ia.json` se lee de `POS_DIR_CONFIG`. Sin archivo, toma los valores por defecto; si el archivo es inválido, no arranca. El servidor acepta `CONFIGURACION_CAMBIADA` en la auditoría.
- Migración: el propósito tiene que ser ASCII imprimible (se rechazan `ñ` y `\n`). No se prueba «número en propósito»: en STRICT, SQLite convierte 12 a `'12'` sin pérdida.
- Gemini: el timeout se prueba con un contexto de 200 ms y un servidor que espera la cancelación (sin `Sleep`). La red cortada se prueba con `Hijack` + `Close`. El log se captura con un logger sin filtro de secretos (más estricto) **inyectado** al cliente, sin `slog.SetDefault` (ronda 1).

### Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| `TestSecreto_0004` va en `migrations/secreto_test.go`, no en `esquema_test.go` | Una migración, un archivo, como `importador_test.go` (0003) | no | — |
| Las pruebas de proceso de la IA van en `cmd/server/ia_test.go`, no en `main_test.go` | Mismo motivo; `main_test.go` ya es largo | no | — |
| `ErrSinClave` y `ErrClaveInvalida` en `compras_ia/dominio` | El plan nombra `ErrSinClave` sin decir dónde va. En `dominio`, el adaptador sqlite no depende del servicio | no | — |
| `TestConfigIA` suma «falta un campo», «campo nulo», «modelo/api_revision vacíos» y «dos objetos» | «Carga estricta», como `importador_starpos.json` | no | — |
| `TestNingunModuloImportaComprasIA` ya pasa | Es un guardarraíl de S7 | no | — |
| `servicio.Acciones()` no existe; `CONFIGURACION_CAMBIADA` es `auditoria.AccionConfiguracionCambiada` y se suma una sola vez en `inicializar` | Ajustes del plan: se define en `shared/auditoria` y la reutiliza T-PC1-24; con `Acciones()` en el módulo quedaría registrada dos veces | no | — |
| `LectorCatalogo` queda como interfaz vacía en la parte (a) | Sus tipos (`ProductoCatalogo`) son de la parte (b); `Deps.Catalogo` va nil | no | — |
| Auditoría de la clave: `entidad = "configuracion"`, `entidad_id` NULL | El plan no lo fija; `configuracion` sirve también para T-PC1-24 | no | — |
| `llm-clave` pide la clave **antes** que el PIN, una sola vez (sin repetir) y no lee `features.json` ni `ia.json` | Una clave mal pegada no gasta un intento de PIN (como la API: validar → PIN). Para guardar o borrar la clave no hace falta la configuración de la IA | sí (orden de las preguntas) | — |
| Gemini: el `*http.Client` del servidor lleva `Timeout = timeout_segundos`, además del plazo por contexto de la parte (b) | Tope por llamada aunque alguien llame sin plazo (RNF-06) | no | — |
| Gemini: el cuerpo va con `io.NopCloser` (sin `GetBody`) | Así `net/http` no reintenta el POST por su cuenta en una conexión cortada | no | — |
| Gemini registra solo el estado HTTP (Warn) o `plazo_vencido` (errores de red); nunca cuerpo, cabeceras ni el texto del error. **Corregido en la ronda 1:** ya no usa `slog.Default()`; `gemini.Nuevo(cfg, hc, logger)` recibe el logger de `registro.Nuevo` (con filtro; nil = descarta) | El texto de un error de red puede citar la URL. `slog.Default()` quedaba fuera del filtro de secretos (hallazgo de seguridad) | no | — |
| HTTP: JSON inválido → 400 `datos_invalidos` «Los datos enviados no son válidos.» (el del catálogo), sin registrar el error de decodificación; lo inesperado → 500 `error_interno` | El error de `encoding/json` puede citar un campo desconocido que sea la clave | no | — |
| ADR 0009 sin escribir | Fuera del pedido de esta parte (código + bitácora); queda para el cierre | no | — |


## Parte (b): sugerir y aplicar

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-12-01 | dev-backend | Parte (b) implementada: `compras_ia/dominio/categorizacion.go`, `compras_ia/servicio/categorizacion.go`, `compras_ia/adaptadores/catalogo/lector.go`, `compras_ia/adaptadores/http/categorizacion.go` (ruta sugerir), `catalogo/{dominio,servicio,adaptadores/http}/categorizacion.go` (ruta aplicar en `rutas.go`), `cmd/server` (`svcCatalogo` antes de `armarIA`, que recibe el lector). Pruebas del QA sin cambios; se suman pruebas para los puntos abiertos (ver abajo). `make test` y `make lint` en verde; `go test -race` en `compras_ia/...`, `catalogo/...` y `cmd/server` en verde; guardarraíles sin errores (el mismo aviso previo en `inicio.go`). |
| 2026-12-01 | qa-pruebas | Pruebas de la parte (b), **sin código de producción** (ni esqueletos). Validadas contra un prototipo descartable en el scratchpad (fuera del árbol): todo `go test ./...` en verde, también con `-race`; `go vet` y staticcheck sin hallazgos en las pruebas. El prototipo destapó un supuesto mal en `TestSugerir_Paginacion` (en Almacén/Almacén los genéricos 05 y 06 van antes: un lote puede venir vacío con siguiente) y la prueba quedó corregida. El prototipo no queda en el repo. |

### Pruebas en rojo (antes de implementar)
| Archivo (`backend/`) | Pruebas | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `internal/compras_ia/dominio/categorizacion_test.go` | `TestValidarSugerencias`, `TestPreseleccion` | no compila: faltan `ProductoCatalogo`, `RubroCatalogo`, `ValidarSugerencias`… | ✅ |
| `internal/compras_ia/adaptadores/catalogo/lector_test.go` | `TestLector_General`, `_Productos`, `_Rubros` | el paquete no tiene código | ✅ |
| `internal/compras_ia/servicio/categorizacion_test.go` | `TestSugerir_NoEscribe_HU05`, `_Paginacion`, `_FlagApagado`, `_SinClave`, `_ClaveDanada`, `_LoteVacio_NoLlama`, `_Timeout`, `_ErroresLLM` | no compila (falta el lector y `SugerirCategorias`) | ✅ |
| `internal/compras_ia/adaptadores/http/categorizacion_test.go` | `TestAPI_Sugerir`, `TestAPI_Sugerir_SinIA` | no compila (mismo paquete que el lector) | ✅ |
| `internal/compras_ia/adaptadores/gemini/hostiles_test.go` | `TestGemini_NombresHostiles` | no compila: falta `dominio.ValidarSugerencias`. **Arrastra a las pruebas de la parte (a) del mismo paquete** hasta que exista el dominio de la parte (b) | ✅ |
| `internal/catalogo/servicio/categorizacion_test.go` | `TestAplicar_SoloSubconjunto_HU05`, `_CategoriaNuevaUnaVez`, `_ReutilizaActiva`, `_Cambiado`, `_Invalidos`, `_MarcaNullNoCambia`, `_ErrorDeBaseRevierteTodo`, `_SinHistorialNiAuditoria` | no compila: faltan `dominio.CambioCategorizacion` y `AplicarCategorizacion` (arrastra al resto del paquete) | ✅ |
| `internal/catalogo/adaptadores/http/categorizacion_test.go` | `TestAPI_Aplicar` | aserción: 404 en `POST /api/catalogo/categorizacion/aplicar` | ✅ |
| `cmd/server/categorizacion_test.go` (nuevo) | `TestFlujo_SugerirYConfirmar_HU05` | aserción: `sugerir = 404` (el importador y la carga de la clave ya andan) | ✅ |

`go test ./...` en el árbol real: fallan solo esos 8 paquetes; el resto sigue en verde.

### Firmas que fijan las pruebas
```go
// compras_ia/dominio
type ProductoCatalogo struct{ ID int64; Nombre, Marca string /* "" = sin marca */; CategoriaID int64; Categoria string; RubroID int64 }
type CategoriaCatalogo struct{ ID int64; Nombre string }
type RubroCatalogo struct{ ID int64; Nombre string; Categorias []CategoriaCatalogo }
const MotivoSinRespuesta = "sin_respuesta"; const MotivoInvalida = "invalida"
type Sugerencia struct {
    Producto ProductoCatalogo // como estaba al pedir
    RubroID int64; Rubro string
    CategoriaID int64 // 0 = categoría nueva
    Categoria, Marca string // recortadas; Categoria con el nombre guardado si existe
    ConfianzaPB dinero.PuntosBasicos
    AplicarCategoria, AplicarMarca bool
}
type SinSugerencia struct{ ProductoID int64; Motivo string }
func ValidarSugerencias(lote []ProductoCatalogo, rubros []RubroCatalogo, crudas []SugerenciaCruda, generalID int64) ([]Sugerencia, []SinSugerencia)
    // ambas en el orden del lote; no modifica la entrada; lote vacío → nada
var ErrIADesactivada error // sentinela nueva, junto a las demás

// compras_ia/servicio
type LectorCatalogo interface {
    CategoriaGeneral(ctx) (int64, error)                                  // Almacén/General
    ProductosACategorizar(ctx, categoriaID, desdeID int64, limite int) ([]dominio.ProductoCatalogo, *int64, error)
        // categoriaID 0 = todas; desde exclusivo; activos sin genéricos; orden por id; página ≤ límite
    RubrosConCategorias(ctx) ([]dominio.RubroCatalogo, error)              // activos, rubros y categorías por id
}
type PedidoSugerencia struct{ CategoriaID *int64 /* nil = General */; DesdeID int64; Limite int /* 0 = Config.Lote */ }
type ResultadoSugerencia struct{ Sugerencias []dominio.Sugerencia; SinSugerencia []dominio.SinSugerencia; SiguienteDesdeID *int64 }
func (s *Servicio) SugerirCategorias(ctx, PedidoSugerencia) (ResultadoSugerencia, error)
    // errores: dominio.ErrIADesactivada, dominio.ErrSinClave, cifrado.ErrSecretoDanado (con Warn), dominio.ErrLLM* (errors.Is)
    // contexto del LLM con plazo = timeout_segundos

// compras_ia/adaptadores/catalogo
func NuevoLector(svc *catservicio.Servicio) *Lector // lee por el servicio del catálogo

// catalogo/dominio
type CategoriaNueva struct{ RubroID int64; Nombre string }
type CambioCategorizacion struct {
    ProductoID, CategoriaIDActual int64; MarcaActual string // "" = sin marca
    CategoriaID *int64; CategoriaNueva *CategoriaNueva; Marca *string // nil = no cambia
}
const MotivoCambiado = "cambiado"; const MotivoInvalido = "invalido"
type RechazoCategorizacion struct{ ProductoID int64; Motivo, Mensaje string }
type ResultadoCategorizacion struct{ Aplicados []int64; CategoriasCreadas []Categoria; Rechazados []RechazoCategorizacion }

// catalogo/servicio
func (s *Servicio) AplicarCategorizacion(ctx, []dominio.CambioCategorizacion) (dominio.ResultadoCategorizacion, error)
```

**Detalles que fijan las pruebas:**
- Validación: el id 0 o ajeno al lote se descarta en silencio; la categoría existente se busca solo en el rubro sugerido; `"Lacteos"` ≠ `"Lácteos"` (resolución 9).
- Preselección de categoría: solo si la actual es la `generalID` recibida y la sugerida es otra (o nueva).
- Lector: el lote puede venir vacío con `siguiente` (genéricos). `siguiente` > `desde` y ≥ el último id de la página; recorrer hasta `nil` da todos.
- Sugerir: lote vacío → sin llamada, sin error. Con error del LLM no devuelve sugerencias. Una sola llamada (sin reintentos). No escribe nada (foto de `rubro`, `categoria`, `producto`, `codigo_barra`, `historial_precio`, `log_auditoria`, `outbox`, `secreto`, `usuario`, `importacion_mapeo`).
- Aplicar: se aplica lo válido aunque haya rechazos; los rechazos y aplicados van en el orden de los ítems; `updated_at` = ahora; precios y `precio_actualizado_en` intactos; una categoría nueva que ningún ítem aceptado usa **no se crea**; una de baja con el mismo nombre no se reactiva (se crea otra); el mismo nombre en otro rubro es otra categoría; producto inexistente → rechazado.
- API sugerir: `marca_actual` null = sin marca; `sugerencia.categoria_id` null = nueva; `sugerencias` y `sin_sugerencia` siempre arreglos; `limite` null = el de la config; campo desconocido o tipo equivocado → 400 `datos_invalidos`.
- API aplicar: 200; campos exactos de `categorias_creadas` (`id`, `rubro_id`, `nombre`) y de `rechazados` (`producto_id`, `motivo`, `mensaje`); listas siempre arreglos; 0, `null` o 101 ítems → 400; 100 ítems en el peor caso se aceptan (ronda 1; antes 201/200); `marca_actual` null = sin marca; campo desconocido (también dentro de un ítem) → 400; `GET` → 405.
- Servidor: con `POS_LLM=falso`, sugerir sobre lo importado propone Almacén/«Almacén» (rubro de menor id, primera categoría ≠ General) con 5000 pb. El lector necesita el servicio del catálogo **antes** de armar la IA (hoy `svcCatalogo` se arma después de `armarIA`).

### Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| `RubrosConCategorias` devuelve `[]dominio.RubroCatalogo` (con ids) en lugar de `([]RubroDisponible, map[string]int64)` | Un tipo con ids es más claro que un mapa con clave armada; el servicio arma `RubroDisponible` (solo nombres) para el LLM | no | — |
| `ProductoCatalogo` va en `compras_ia/dominio` | La necesita `ValidarSugerencias` (preselección) y el puerto la usa | no | — |
| `ErrIADesactivada` en `compras_ia/dominio` | Sentinela como las demás; el plan no dice dónde | no | — |
| `TestSugerir_Paginacion` y `TestAPI_Sugerir_SinIA` suman a lo del plan | Cubren `siguiente_desde_id`, el límite y los 409 | no | — |
| La prueba de nombres hostiles va en `gemini/hostiles_test.go` y usa `dominio.ValidarSugerencias` | "salida igual validada" del plan; hasta implementar (b), el paquete `gemini` no compila sus pruebas | no | — |
| El flujo va en `cmd/server/categorizacion_test.go`, no en `catalogo_test.go` | Mismo criterio que en (a): una función, un archivo | no | — |
| "ninguno" en `_Invalidos` = sin `categoria_id`, sin `categoria_nueva` y sin marca | Se cumple con cualquiera de las dos lecturas del plan; **queda abierto** si un ítem con solo `marca` (sin categoría) es válido | no | — |

**Abierto (no lo fijan las pruebas):** `marca: ""` en aplicar (¿borra la marca o es inválido?); rango de `limite` en sugerir (¿1–100 o hasta `lote`?); ítems repetidos en aplicar. **Resuelto por el orquestador** (ver la tabla siguiente).

### Puntos abiertos resueltos (orquestador) y pruebas que se suman
| Punto | Resolución | Prueba (`backend/`) |
| :--- | :--- | :--- |
| `marca: ""` (o en blanco) en aplicar | ítem `invalido` «Falta la marca.»; no borra la marca. `null` = no cambia | `catalogo/servicio/categorizacion_test.go` `TestAplicar_Marca` |
| Ítem solo con `marca` (sin `categoria_id` ni `categoria_nueva`) | válido | ídem |
| Sin ningún cambio | `invalido` (ya lo cubría `_Invalidos/ninguno`) | — |
| `limite` en sugerir | 1–100 (`servicio.MaxLimite` = tope de `lote`); `null` = lote de config; 0 o 101 → 400 `datos_invalidos`. También `desde_id` < 0 y `categoria_id` ≤ 0 → 400 | `compras_ia/servicio` `TestSugerir_PedidoInvalido`; `compras_ia/adaptadores/http` `TestAPI_Sugerir` (subpruebas «límite de 1 a 100» y «datos inválidos» ampliada) |
| `producto_id` repetido en aplicar | 400 `datos_invalidos` «Un producto está repetido.» (todo el pedido, nada se aplica) | `catalogo/servicio` `TestAplicar_LoteInvalido`; `catalogo/adaptadores/http` `TestAPI_Aplicar/producto_repetido` |

### Desvíos de la implementación (parte b)
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| `compras_ia/dominio` importa `catalogo/dominio` (`MismoNombre`, `MaxNombre`, `MaxMarca`) | Un solo criterio de nombre igual y de largos (resolución 9). El guardarraíl de módulos no lo prohíbe | no | — |
| Sentinela nueva `dominio.ErrPedidoInvalido` (compras_ia) | El servicio valida `limite`/`desde_id`/`categoria_id` además de la API; el HTTP la traduce a 400 `datos_invalidos` | no | — |
| `armarIA` recibe el `LectorCatalogo` (nil en `llm-clave`) | El lector necesita `svcCatalogo`, que ahora se arma antes que la IA | no | — |
| Lector: pide `limite+1` filas para saber si hay más; `siguiente` = último id revisado (genéricos incluidos) | Evita una última página vacía cuando la página justa es la final; cumple «siguiente ≥ último id de la página» | no | — |
| Orden de chequeo en aplicar: existe → baja → genérico → forma del ítem → `cambiado` → destino (categoría/rubro activos) → sin cambios | Un producto de baja o genérico no se informa como `cambiado` | no | — |
| Validación del lote de aplicar (1–100, repetidos) en `catalogo/dominio.ValidarLoteCategorizacion`, llamada por el servicio | La API y el servicio dicen lo mismo; 400 sale por `responderFallo` | no | — |
| `ValidarSugerencias(lote, rubros, crudas, generalID)` sin el parámetro `actuales` del plan | Lo actual (categoría y marca al pedir) ya viaja en cada `ProductoCatalogo` del lote; un segundo argumento repetiría el dato y podría contradecirlo. Firma fijada por las pruebas del QA | no | — |
| **Ronda 1:** `MaxItemsCategorizacion` = 100 (el plan decía 200); 101 → 400 `datos_invalidos` «Son demasiados productos juntos (hasta 100).» | En el peor caso (IDs de 19 cifras, `marca_actual` y `marca` de 60 letras y `categoria_nueva` de 100, con tildes) 200 ítems no entran en `servidor.MaxCuerpo` (64 KiB). 100 = tope de sugerir; el peor caso mide 63 011 bytes. Prueba: `TestAPI_Aplicar/100_ítems_en_el_peor_caso_se_aceptan`. Decisión del orquestador | sí (tope del lote) | — |

~~**Riesgo para el orquestador:** 200 ítems con nombres largos pueden pasar los 64 KiB de `MaxCuerpo`.~~ Resuelto en la ronda 1 bajando el tope a 100 (ver la tabla).

## Correcciones de revisión — ronda 1

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-12-01 | dev-backend | (1) Gemini recibe el `*slog.Logger` inyectado (el de `registro.Nuevo`, por `armarIA`); `TestGemini_SinFuga` lo inyecta sin `slog.SetDefault` y además exige que el 500 quede en ese logger. (2) `MaxItemsCategorizacion` = 100, prueba HTTP del peor caso (100 ítems, 63 011 bytes) → 200; las pruebas de 200/201 pasan a 100/101. (3) `main.go`: `len(os.Args) >= 2` en el caso `llm-clave`. (4) Comentarios: "parte (a)/(b)" en `compras_ia/servicio/servicio.go`; lectura y escritura en la misma transacción en `catalogo/servicio/categorizacion.go`; `EqualFold` más amplio que `NOCASE` a propósito en `MismoNombre` y en `categoriaPorNombre`. Filas de desvío de `ValidarSugerencias` y del máximo 100. `make test` y `make lint` en verde. |
