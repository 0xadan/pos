# Plan — T-PC1-07 Categorización con IA

Estado: **aprobado** (2026-12-01)

## Resumen
El Dueño carga la clave de Gemini (API o `pos-server llm-clave`, con PIN y auditoría; no se vuelve a mostrar), pide sugerencias de rubro, categoría y marca de a lotes (no escribe nada) y confirma lo que quiere aplicar. Se prueba con adaptador falso y `httptest`.

Dos partes, mismo patrón que T-PC1-04/05: **(a)** clave, config, puerto y adaptadores; **(b)** sugerir y aplicar.

## Archivos (rutas bajo `backend/`)
- (a) `migrations/0004_secreto.sql`
- (a) `internal/compras_ia/dominio/{llm,clave,errores}.go`
- (a) `internal/compras_ia/servicio/{servicio,config}.go`
- (a) `internal/compras_ia/adaptadores/{gemini,falso,sqlite,http}/`
- (a) `internal/shared/config/config.go` (`POS_LLM=gemini|falso`, por defecto gemini; otro valor no arranca)
- (a) `cmd/server/{main.go,inicio.go,llmclave.go}`, `internal/modulos_test.go`, `config/ia.json`, `Makefile` (`dev` con `POS_LLM=falso`, `dev-ia-clave`)
- (b) `internal/compras_ia/dominio/categorizacion.go`, `internal/compras_ia/adaptadores/catalogo/lector.go`
- (b) `internal/catalogo/{dominio,servicio,adaptadores/http}/categorizacion.go`, `adaptadores/http/rutas.go`
- Docs: `docs/decisiones/0009-ia-categorizacion-clave.md`, `CHANGELOG.md`

## Interfaces
```go
// compras_ia/dominio
type ProductoACategorizar struct{ ID int64; Nombre, Marca, Categoria string }
type RubroDisponible struct{ ID int64; Nombre string; Categorias []string }
type PedidoCategorizacion struct{ Productos []ProductoACategorizar; Rubros []RubroDisponible }
type SugerenciaCruda struct{ ProductoID, RubroID int64; Categoria, Marca string; ConfianzaPct int }
type LLM interface{ SugerirCategorias(ctx context.Context, clave registro.Secreto, p PedidoCategorizacion) ([]SugerenciaCruda, error) }
var ErrLLMClaveRechazada, ErrLLMNoDisponible, ErrLLMRespuestaInvalida error
// ValidarClave: 1–256, ASCII imprimible, sin espacios (sin chequear prefijo)
// ValidarSugerencias(lote, rubros, crudas, generalID, actuales) (ok []Sugerencia, sin []SinSugerencia)

// compras_ia/servicio
type AlmacenClave interface {
  Leer(ctx, q db.Ejecutor) (registro.Secreto, error)  // ErrSinClave, cifrado.ErrSecretoDanado
  Guardar(ctx, tx db.Ejecutor, c registro.Secreto, ahora time.Time) (reemplazo bool, err error)
  Borrar(ctx, tx db.Ejecutor) (habia bool, err error)
}
type LectorCatalogo interface {
  CategoriaGeneral(ctx) (int64, error) // "General" de "Almacén"
  ProductosACategorizar(ctx, categoriaID, desdeID int64, limite int) ([]ProductoCatalogo, *int64, error) // activos, sin genéricos 01–09
  RubrosConCategorias(ctx) ([]dominio.RubroDisponible, map[string]int64, error)
}
type Autorizador interface{ RequierePIN(ctx, s usuarios.Solicitud) (usuarios.Autorizacion, error) }
func Nuevo(d Deps) *Servicio // Base, Reloj, Auditoria, Almacen, Catalogo, LLM, Autorizador, Config, IAHabilitada, DuenoID, DispositivoID, Logger
func (s) Estado(ctx); GuardarClave(ctx, pin, clave, origen); BorrarClave(ctx, pin, origen); SugerirCategorias(ctx, PedidoSugerencia)
func Acciones() []string // {"CONFIGURACION_CAMBIADA"}

// catalogo/servicio
func (s *Servicio) AplicarCategorizacion(ctx, items []dominio.CambioCategorizacion) (dominio.ResultadoCategorizacion, error)
// adaptadores
gemini.Nuevo(gemini.Config{Endpoint, Modelo, APIRevision, MaxOutputTokens}, *http.Client)
falso.Nuevo() // Responder programable, registra Llamadas
// cmd/server
runLLMClave(ctx, getenv, LectorPIN, args []string, stdout, stderr) error
```

## Reglas de diseño
- **Validación de la salida:** id fuera del lote se descarta; id repetido descarta todas sus filas; rubro inexistente, categoría vacía o >100, marca >60 → `invalida`; sin respuesta → `sin_respuesta`; categoría existente por `MismoNombre`, si no es nueva; `confianza_pb`=pct×100 recortada a 0–10000.
- **Preselección:** `aplicar_categoria` si difiere y la actual es "General"; `aplicar_marca` si no está vacía, difiere y la actual está vacía.
- **Gemini:** clave solo en `x-goog-api-key`; `store:false`; `thinking_level:"minimal"`; esquema JSON; `Api-Revision`; sin redirecciones ni reintentos; lee ≤1 MiB; 401/403 → rechazada; otros HTTP, 3xx, red y timeout → no disponible; 2xx no `completed`, JSON inválido o campos de más → respuesta inválida. Los errores nunca llevan cuerpo ni cabeceras.
- **Falso (sin Responder):** primer rubro, primera categoría distinta de "General" (o "Varios"), sin marca, confianza 50.
- **Guardar/borrar clave:** validar → `RequierePIN` → transacción (almacén + auditoría con `autorizado_por`, detalle `{"ajuste":"ia_clave","operacion":"cargada|reemplazada|borrada","origen":"api|terminal"}`). Borrar sin clave: OK sin auditoría.
- **Sugerir:** flag → clave → lote (vacío: no llama) → rubros → LLM con timeout → validar. No escribe ni guarda estado.
- **Aplicar:** una transacción; categorías nuevas una sola vez, margen 3000 pb, reutiliza la activa con igual nombre; si categoría o marca actuales no coinciden → `cambiado`; baja, genérico, categoría/rubro inactivo, datos inválidos o sin cambios → `invalido`; sin historial ni auditoría; error de base revierte todo.

## Datos
```sql
CREATE TABLE secreto (
  proposito     TEXT PRIMARY KEY,  -- CHECK 1–128 ASCII
  valor_cifrado TEXT NOT NULL CHECK (valor_cifrado GLOB 'v1:?*'),
  created_at    TEXT NOT NULL,     -- CHECK de formato de fecha como las demás
  updated_at    TEXT NOT NULL
) STRICT;
```
Propósito `llm.clave_api`. Configuración, no registro: permite `DELETE`.

`config/ia.json` (carga estricta; sin archivo, valores por defecto):
```json
{"modelo":"gemini-3.5-flash-lite","endpoint":"https://generativelanguage.googleapis.com/v1beta/interactions","api_revision":"2026-05-20","lote":50,"timeout_segundos":60,"max_output_tokens":8192}
```
Topes: endpoint `https://`; lote 1–100; timeout 5–300; tokens 256–65536.

## API (errores `{"error":{"codigo","mensaje"}}`, `servidor.LeerJSON`)
| Ruta | Pedido | Respuesta |
| :--- | :--- | :--- |
| `GET /api/ia/estado` | — | `{"habilitada","clave":"configurada|falta|danada","modelo","lote"}` |
| `PUT /api/ia/clave` | `{"clave","pin"}` | 204 |
| `POST /api/ia/clave/borrar` | `{"pin"}` | 204 |
| `POST /api/ia/categorizacion/sugerir` | `{"categoria_id":null,"desde_id":0,"limite":null}` | `{"sugerencias":[{"producto_id","nombre","marca_actual","categoria_actual":{"id","nombre","rubro_id"},"sugerencia":{"rubro_id","rubro","categoria_id","categoria","marca","confianza_pb"},"aplicar_categoria","aplicar_marca"}],"sin_sugerencia":[{"producto_id","motivo"}],"siguiente_desde_id"}` |
| `POST /api/catalogo/categorizacion/aplicar` (1–200) | `{"items":[{"producto_id","categoria_id_actual","marca_actual","categoria_id","categoria_nueva":{"rubro_id","nombre"},"marca"}]}` | `{"aplicados":[],"categorias_creadas":[{"id","rubro_id","nombre"}],"rechazados":[{"producto_id","motivo","mensaje"}]}` |

`categoria_id` y `categoria_nueva` son excluyentes; `marca` null = no cambia; `categoria_id` null en la sugerencia = categoría nueva.

| código | HTTP | mensaje |
| :--- | :--- | :--- |
| `ia_desactivada` | 409 | La IA está desactivada. |
| `ia_sin_clave` | 409 | Falta cargar la clave de la IA. (también clave dañada, con Warn) |
| `ia_clave_rechazada` | 502 | La IA rechazó la clave. Revisala en Configuración. |
| `ia_no_disponible` | 503 | No se pudo conectar con la IA. Probá más tarde. |
| `ia_respuesta_invalida` | 502 | (mismo mensaje) |
| `clave_invalida` | 400 | La clave no es válida. |
| `pin_formato`/`pin_incorrecto`/`falta_dueno`/`datos_invalidos`/`no_existe` | 400/403/409/400/404 | los existentes |

Rechazo `cambiado`: «El producto cambió mientras revisabas. Volvé a pedir la sugerencia.»

**CLI** `pos-server llm-clave [borrar]`: exige PIN configurado; PIN y clave sin eco; no admite pipe; «Listo: la clave de la IA quedó guardada.» / «Listo: se borró la clave de la IA.»

## Verificación
`make test`, `make lint` (`test-e2e` no aplica). Manual: `make dev-pin`, `make dev-ia-clave`, `make dev` (falso), `curl` a estado/sugerir (no cambia nada) y aplicar un ítem. Opcional, fuera de `make test`: probar con clave real.

## Decisiones
ADR 0009 (tabla `secreto`, Gemini Interactions `store:false`, `config/ia.json`, `POS_LLM`, escritura en catálogo, auditoría, subcomando, sin redirecciones). Sin dependencias nuevas. Sin propuestas al documento maestro.

## Revisores previstos
revisor-alcance, verificador, revisor-seguridad, revisor-datos.

## Fuera de alcance
Pantallas; cambio del flag (T-PC1-24); alta por EAN; fotos/boletas/listas/textos; `CUIT_RUBRO`; multimodal; sugerencias guardadas; reintentos.

## Riesgos
Eco de la clave en errores; inyección desde nombres del CSV; costo (sin reintentos); nivel gratuito de Gemini usa los datos; cuerpos de error de Interactions sin confirmar (se clasifica por HTTP); un lote puede traer menos de `limite` por los genéricos.

## Ajustes tras el plan de pruebas (mandan sobre lo anterior)
- Gemini: además de 401/403, un 400 con `API_KEY_INVALID` es clave rechazada (se mira el cuerpo sin registrarlo). 404 (modelo mal configurado) sigue como no disponible, con Warn del estado HTTP.
- `ia_respuesta_invalida`: «La IA contestó algo que no se entendió. Probá de nuevo.»
- Producto repetido en la respuesta: `sin_sugerencia` con motivo `invalida`.
- Clave dañada: código `ia_sin_clave`, mensaje «Volvé a cargar la clave de la IA.»
- `CONFIGURACION_CAMBIADA` se define en `internal/shared/auditoria` y se registra una sola vez (la reutiliza T-PC1-24).
- El falso puede proponer «Varios» como categoría nueva: es intencional.
- (Revisión) Aplicar acepta de 1 a **100** ítems, no 200: 200 no entran en el tope de 64 KiB del cuerpo.

## Plan de pruebas
Solo Go (`make test`): SQLite en `t.TempDir()`, `Reloj` falso, clave de datos en carpeta temporal, `httptest.Server` para Gemini (nunca el endpoint real), LLM falso. Clave centinela `CLAVE-CENTINELA-T07` (nunca `AIza…` real). "Sin fuga" = la centinela no aparece en el `slog` capturado, en ninguna respuesta HTTP, en `stdout`/`stderr` del CLI, en `detalle_json` de auditoría ni en los errores (`err.Error()`). Sin Vitest ni Playwright (no hay frontend ni caja).

### Parte a (rutas bajo `backend/`)
| Archivo | Prueba | Cita | Tipo |
| :--- | :--- | :--- | :--- |
| `migrations/esquema_test.go` | `TestSecreto_0004` (STRICT, CHECK de propósito, `v1:?*`, fechas; 0001–0003 intactas; `DELETE` permitido) | RNF-04 | integración |
| `internal/compras_ia/dominio/clave_test.go` | `TestValidarClave` (tabla: vacía, 1, 256, 257, espacio, tab, no ASCII, sin chequear prefijo) | RNF-04 | tabla |
| `internal/compras_ia/dominio/errores_test.go` | `TestErrores_SinClaveNiCuerpo` | RNF-04 | tabla |
| `internal/compras_ia/servicio/config_test.go` | `TestConfigIA` (sin archivo = defaults; campo desconocido; endpoint no `https`; lote 0/1/100/101; timeout 4/5/300/301; tokens 255/256/65536/65537) | RNF-06 | tabla |
| `internal/shared/config/config_test.go` | `TestPOSLLM` (vacío = gemini, `falso`, otro valor no arranca) | RNF-07 | tabla |
| `internal/compras_ia/adaptadores/sqlite/clave_test.go` | `TestAlmacen_GuardaCifradoYReinicio` (en la base no está el plano; reabrir base + cifrador y descifrar); `TestAlmacen_Reemplazo`; `TestAlmacen_Borrar`; `TestAlmacen_Danada` (otro propósito / byte alterado → `ErrSecretoDanado`); `TestAlmacen_SinClave` | RNF-04 | integración |
| `internal/compras_ia/adaptadores/gemini/gemini_test.go` | `TestGemini_Pedido` (clave solo en `x-goog-api-key`, no en URL; `store:false`; `thinking_level`; esquema; `Api-Revision`; sin `temperature`); `TestGemini_RespuestaOK` (concatena `model_output`, ignora otros pasos); `TestGemini_ClasificaErrores` (tabla: 401/403 → rechazada; 400/404/429/500/503, 3xx sin seguir, red cortada, timeout → no disponible; `incomplete`, JSON roto, campo de más, cuerpo >1 MiB → inválida); `TestGemini_SinFuga` (401 y 500 con eco de la clave en cuerpo y cabeceras); `TestGemini_SinReintentos` (una sola llamada) | RF-62, RNF-04, RNF-06 | integración (`httptest`) |
| `internal/compras_ia/adaptadores/falso/falso_test.go` | `TestFalso_PorDefecto` (primer rubro, primera categoría ≠ "General", sin marca, 50); `TestFalso_Responder` y `Llamadas` | RNF-08 | tabla |
| `internal/compras_ia/servicio/clave_test.go` | `TestGuardarClave_PINYAuditoria` (cargada/reemplazada, `autorizado_por`, detalle `ia_clave` sin la clave); `TestGuardarClave_PINIncorrecto_NoGuarda`; `TestGuardarClave_SinDueno`; `TestGuardarClave_Invalida_NoPidePIN`; `TestBorrarClave` (con clave: auditada; sin clave: OK sin auditoría); `TestEstado` (configurada/falta/dañada) | RN-21, RNF-04 | integración |
| `internal/compras_ia/adaptadores/http/clave_test.go` | `TestAPI_Estado`; `TestAPI_PutClave` (204, 400 `clave_invalida`, 403 `pin_incorrecto`, 409 `falta_dueno`, campo desconocido); `TestAPI_BorrarClave`; `TestAPI_ClaveNuncaEnRespuestas` (recorre todas las rutas y el log) | RN-21, RNF-04 | integración |
| `cmd/server/llmclave_test.go` | `TestLLMClave_Carga` / `_Reemplaza` / `_Borra` (lector PIN falso, mensajes del plan); `_SinPIN`; `_PINIncorrecto`; `_Pipe` (no terminal → error); `_SinFuga` (stdout/stderr/log); origen `terminal` en auditoría | RN-21, RNF-04 | integración |
| `cmd/server/main_test.go`, `internal/modulos_test.go` | rutas registradas; `CONFIGURACION_CAMBIADA` aceptada por la auditoría; `compras_ia/dominio` sin infraestructura; ningún módulo de caja importa `compras_ia` | RNF-07, S7 | integración |

### Parte b
| Archivo | Prueba | Cita | Tipo |
| :--- | :--- | :--- | :--- |
| `internal/compras_ia/dominio/categorizacion_test.go` | `TestValidarSugerencias` (tabla: id fuera del lote; id repetido; rubro inexistente; categoría vacía/100/101; marca 60/61; categoría existente por `MismoNombre` vs nueva; confianza −5/0/50/100/150 → 0/0/5000/10000/10000; producto sin fila → `sin_respuesta`); `TestPreseleccion` (General→otra: tildada; no General: destildada; marca vacía→nueva: tildada; marca cargada: destildada; igual: destildada) | RF-62, HU-05 | tabla |
| `internal/compras_ia/adaptadores/catalogo/lector_test.go` | `TestLector_General`; `TestLector_Productos` (solo activos, sin genéricos 01–09, filtro de categoría, paginación `desde_id`/siguiente); `TestLector_Rubros` | RF-62 | integración |
| `internal/compras_ia/servicio/categorizacion_test.go` | `TestSugerir_NoEscribe_HU05` (snapshot de `producto`, `categoria`, `LOG_AUDITORIA`, `historial` antes/después idéntico); `TestSugerir_FlagApagado` (no llama); `TestSugerir_SinClave` / `_ClaveDanada` (no llama, Warn sin clave); `TestSugerir_LoteVacio_NoLlama`; `TestSugerir_Timeout` (contexto, sin `Sleep`); `TestSugerir_ErroresLLM` (rechazada / no disponible / inválida, nada escrito) | RF-62, HU-05, RNF-06, RNF-04 | integración |
| `internal/catalogo/servicio/categorizacion_test.go` | `TestAplicar_SoloSubconjunto_HU05` (3 sugeridos, confirma 2: el 3.º intacto); `TestAplicar_CategoriaNuevaUnaVez` (dos productos, una fila, margen 3000 pb); `_ReutilizaActiva`; `_Cambiado` (categoría o marca actual distinta); `_Invalidos` (baja, genérico, categoría/rubro inactivo, sin cambios, `categoria_id` y `categoria_nueva` juntos, ninguno); `_MarcaNullNoCambia`; `_ErrorDeBaseRevierteTodo`; `_SinHistorialNiAuditoria` | RF-62, HU-05 | integración |
| `internal/catalogo/adaptadores/http/categorizacion_test.go` | `TestAPI_Aplicar` (0 y 201 ítems → 400; mensaje `cambiado`; forma de respuesta) | RF-62 | integración |
| `internal/compras_ia/adaptadores/http/categorizacion_test.go` | `TestAPI_Sugerir` (forma de respuesta, `categoria_id` null = nueva, `siguiente_desde_id`; 409/502/503 con los mensajes del plan; ninguna respuesta con la clave) | RF-62, RNF-04 | integración |
| `cmd/server/catalogo_test.go` | `TestFlujo_SugerirYConfirmar_HU05` (servidor completo con `POS_LLM=falso`: importar → sugerir → base sin cambios → aplicar subconjunto → solo eso cambia) | HU-05, RF-62 | integración |
| `internal/compras_ia/adaptadores/gemini/gemini_test.go` | `TestGemini_NombresHostiles` (nombre con instrucciones y comillas: va escapado en `input`, salida igual validada) | RF-62 | integración (`httptest`) |

Cierre: `make test` y `make lint`. Prueba con clave real: manual y opcional del Dueño, fuera de `make test`.
