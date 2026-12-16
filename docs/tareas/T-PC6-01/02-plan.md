# Plan — T-PC6-01 IA de listas de corredores

Estado: **aprobado con cambios en la Parada 1** (modo backend). La sección «Cambios de la Parada 1» manda sobre el resto.

## Resumen (lo que ve el Dueño)
El Dueño sube una lista de corredor (PDF, JPG o PNG ≤ 10 MiB) y elige el proveedor; la IA extrae texto literal (descripción, código, precio, pack, confianza; sin `cantidad`) y Go lo valida, convierte importes en `shared/dinero`, calcula el costo unitario por pack, cruza contra el catálogo y detecta ítems dudosos o packs ambiguos (sin tildar por defecto). La lectura no cambia costos, precios ni cotizaciones: registra el pedido (RN-24) y guarda el archivo en `listas/pendientes/`. Al confirmar, guarda cotizaciones históricas por `vigencia_desde` en `lista_proveedor_item` (sin pisar `producto.costo_centavos` ni precios de venta) y permite comparar proveedores normalizados a costo unitario por producto vía API (`POS_LLM=falso` en pruebas).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/NNNN_listas_proveedores.sql` | nuevo | `lectura_lista`, `lectura_lista_resultado`, `lista_proveedor_carga`, `lista_proveedor_item` (STRICT, solo agregado, índices) |
| `backend/internal/catalogo/dominio/lista_proveedor.go` | nuevo | Entidades `CargaLista`, `ListaProveedorItem`, `ComparacionProducto`, normalización unitaria y comparación vía `shared/dinero` |
| `backend/internal/catalogo/dominio/errores.go` | modif. | Errores de validación e idempotencia (`lista_ya_cargada`) |
| `backend/internal/catalogo/servicio/listas.go` | nuevo | `GuardarListaProveedor` (idempotente por `clave_solicitud`), `CompararListas`, `ListasProveedores`, `ListaProveedor` |
| `backend/internal/catalogo/adaptadores/sqlite/listas.go` | nuevo | Repositorio SQLite: inserción de carga + ítems, consulta por clave/archivo, última cotización por `(proveedor_id, producto_id)` |
| `backend/internal/catalogo/adaptadores/http/listas.go` + `rutas.go` | nuevo/modif. | `GET /api/compras/listas`, `GET /api/compras/listas/{id}`, `GET /api/compras/listas/comparar` |
| `backend/internal/compras_ia/dominio/lista.go` | nuevo | `DocumentoEntrada`, `LineaListaCruda`, `LineaLista`, `ValidarLecturaLista` (tope 500 líneas, `ParsearImporteAR`, `ParsearPack`, pack dudoso, sin `cantidad`) |
| `backend/internal/compras_ia/dominio/llm.go` | modif. | Puerto `LLM.LeerLista(ctx, clave, DocumentoEntrada) ([]LineaListaCruda, error)` |
| `backend/internal/compras_ia/dominio/errores.go` | modif. | `ErrListaInvalida`, `ErrListaMuyGrande`, `ErrLeyendoLista`, `ErrListaNoExiste`, `ErrListaVencida`, `ErrListaYaCargada`, `ErrListaRepetida`, `ErrTopeLecturasLista` |
| `backend/internal/compras_ia/servicio/lista.go` + `servicio.go` | nuevo/modif. | `LeerLista`, `ConfirmarLista`, `PurgarListas`; puertos `CatalogoLista`, `ArchivoListas`, `RegistroLecturasLista` |
| `backend/internal/compras_ia/servicio/config.go` + `config/ia.json` | modif. | `lista_confianza_minima` (1–100, def. 80) y `lista_lecturas_por_dia` (1–500, def. 30) |
| `backend/internal/compras_ia/adaptadores/boletas/disco.go` + `puerto.go` | modif. | Generalizar `Disco` (`NuevoCarpeta`) para `listas/` (`jpg`, `png`, `pdf`), `0600`/`0700`, candado y purga 24 h |
| `backend/internal/compras_ia/adaptadores/sqlite/lecturas.go` | modif. | Métodos para `lectura_lista` y `lectura_lista_resultado` (tope local diario, solo agregado) |
| `backend/internal/compras_ia/adaptadores/catalogo/lista.go` | nuevo | Implementa `CatalogoLista` sobre `catalogo/servicio` (proveedor, cruce, costo vigente, mejor otra cotización, guardar lista) |
| `backend/internal/compras_ia/adaptadores/gemini/lista.go` | nuevo | Interactions `store:false`: `type:"document"` para `application/pdf`, `type:"image"` para JPG/PNG, esquema estricto de strings + `confianza` |
| `backend/internal/compras_ia/adaptadores/falso/lista.go` | nuevo | Lectura fija determinista + `ResponderLista` programable para `make dev` y pruebas |
| `backend/internal/compras_ia/adaptadores/http/lista.go` + `rutas.go` | nuevo/modif. | `POST /api/compras/listas/leer`, `POST /api/compras/listas/confirmar` |
| `backend/internal/shared/permisos/rutas.go` | modif. | Agregar las 5 rutas nuevas a `permisos.Vedadas` (Cajero → `403 sin_permiso`) |
| `backend/cmd/server/main.go` + `llmclave.go` | modif. | Cablear `discoListas`, `CatalogoLista`, `LecturasLista` y `svcIA.PurgarListas(ctx)` al arrancar |
| `docs/decisiones/NNNN-listas-corredores-ia.md` + `CLAUDE.md` | nuevo/modif. | ADR (PDF vía Gemini `document`, cotizaciones separadas de costos reales, tablas extra) + sección «Red» de `CLAUDE.md` (F6) |
| `docs/propuestas/NNNN-listas-corredores.md` | nuevo | Propuesta al maestro: CU-03 sin `cantidad` en listas y tablas de soporte en §7.2/RN-24 (F6) |

## Diseño
- **Módulos:** `catalogo` (entidades de cotización y comparación, persistencia `lista_proveedor_*`, consulta) y `compras_ia` (lectura IA multimodal, validación hostil, tope diario, archivos pendientes y confirmación). `compras_ia` → `catalogo` solo vía `adaptadores/catalogo`; `catalogo` nunca importa `compras_ia`.
- **Puertos y adaptadores (real / falso):** `LLM.LeerLista` (`gemini/lista.go` Interactions `store:false`, `type:"document"` para PDF y `type:"image"` para JPG/PNG, sin reintento, `PlazoLeerLista = 60s` / `falso/lista.go`); `CatalogoLista` (`adaptadores/catalogo/lista.go`); `ArchivoListas` (`adaptadores/boletas` en `<POS_DIR_DATOS>/listas/`, `0600`/`0700`, fuera del backup); `RegistroLecturasLista` (`adaptadores/sqlite`).
- **Datos (`NNNN_listas_proveedores.sql`, STRICT, fechas UTC `2006-01-02T15:04:05.000Z`, solo agregado con triggers `*_sin_reemplazo`/`*_sin_update`/`*_sin_delete`):**
  - `lectura_lista` *(fuera de §7.2, ADR)*: `(id PK, lista_token UNIQUE, proveedor_id FK→proveedor, usuario_id FK→usuario, dispositivo_id FK→dispositivo, sha256_archivo CHECK(length=64), mime_type IN ('application/pdf','image/jpeg','image/png'), modelo, fecha_hora, created_at)`.
  - `lectura_lista_resultado` *(fuera de §7.2, ADR)*: `(lectura_id PK FK→lectura_lista, codigo, lineas >= 0, descartadas >= 0, created_at)`.
  - `lista_proveedor_carga` *(fuera de §7.2, ADR)*: `(id PK, lista_token UNIQUE, clave_solicitud UNIQUE, proveedor_id FK→proveedor, usuario_id FK→usuario, dispositivo_id FK→dispositivo, vigencia_desde YYYY-MM-DD, archivo_path UNIQUE, items_guardados > 0, created_at)`.
  - `lista_proveedor_item` *(§7.2 + `carga_id`, `created_at`, ADR)*: `(id PK, carga_id NOT NULL FK→lista_proveedor_carga, proveedor_id FK→proveedor, producto_id FK→producto, codigo_proveedor TEXT DEFAULT '' CHECK(length<=64), descripcion TEXT CHECK(length 1..200), unidades_por_pack INTEGER DEFAULT 1 CHECK(1..9999), precio_costo_centavos INTEGER CHECK(>0), vigencia_desde YYYY-MM-DD, confianza_pb INTEGER CHECK(0..10000), created_at, UNIQUE(carga_id, producto_id))`. Índice `(producto_id, proveedor_id, vigencia_desde DESC, id DESC)`.
- **Reglas de negocio y dinero (`shared/dinero`, RN-17, RN-24):**
  - **Cotización vs. costo real:** `ConfirmarLista` solo inserta en `lista_proveedor_carga` y `lista_proveedor_item`. **Cero escrituras** en `producto`, `compra`, `historial_precio`, `etiqueta` o `log_auditoria`.
  - **Normalización:** `precio_costo_centavos` es el costo de la presentación cotizada (`unidades_por_pack` unidades; `PESABLE` siempre `1`). Costo unitario = `dinero.MultiplicarDividir(precio_costo_centavos, 1, unidades_por_pack)`. Diferencia porcentual = `dinero.MultiplicarDividirHaciaCero(max-min, 10000, min)`.
  - **Validación hostil y dudosas:** archivo ≤ 10 MiB, magia estricta (`%PDF-`, JPEG, PNG), respuesta Gemini ≤ 1 MiB, tope `MaxLineasLista = 500` (exceso → `descartadas`), texto literal (`ParsearImporteAR`, `ParsearPack`), sin `cantidad`. `dudosa = true` si `confianza_pb < lista_confianza_minima*100`, `sin_cruce`, `ambiguo`, `codigo_sin_nombre`, `sin_costo`, `pack_invalido` (`tildable:false`, incluye `PESABLE` con pack ≥ 2), `pack_dudoso` (pack vacío pero descripción menciona `xN`/`bulto`/`caja`/`pack`/`fardo`), `repetido` (`tildable:false`), `variacion_grande` o `factor_sospechoso` contra costo vigente.
  - **Comparación:** última cotización por `(proveedor_id, producto_id)` (`vigencia_desde DESC, id DESC`), solo proveedores y productos activos, normalizada a `costo_unitario_centavos`. Funciona 100 % offline; leer sin internet o sin clave devuelve `503`/`409` sin frenar la caja.
- **Estados (7.4) y Outbox:** no aplican.
- **Frontend:** diferido (ver «Pantalla diferida»).

## Contrato de la API
Error estándar `{"error":{"codigo","mensaje"}}`. **Todas las rutas son solo Dueño** (Cajero → `403 sin_permiso`: «Esto lo puede hacer solo el Dueño.»). **Sin PIN** (RN-21).

| Ruta | Pide | Devuelve | Errores (código y mensaje) | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/compras/listas/leer?proveedor_id=N` | Binario crudo PDF (`%PDF-`), JPEG o PNG (≤ 10 MiB) | `200 {lista_token, proveedor_id, formato:"pdf"\|"jpg"\|"png", lineas:[LineaLista], descartadas, ya_cargada:{carga_id, proveedor_id, vigencia_desde}\|null, lecturas_restantes_hoy}` | `400 datos_invalidos` («Elegí el proveedor.» / «Ese proveedor no existe.»); `400 lista_invalida` «Ese archivo no se puede leer. Subí un PDF o una foto JPG o PNG.»; `413 lista_muy_grande` «El archivo es muy pesado (hasta 10 MB).»; `409 padre_inactivo` «El proveedor está dado de baja.»; `409 ia_desactivada` «La IA está desactivada.»; `409 ia_sin_clave` «Falta cargar la clave de la IA.»; `409 ia_clave_danada` «Volvé a cargar la clave de la IA.»; `409 leyendo_lista` «Ya se está leyendo una lista. Esperá que termine.»; `429 tope_lecturas` «Llegaste al tope de lecturas de listas de hoy.»; `502 ia_clave_rechazada` «La IA rechazó la clave. Revisala en Configuración.»; `502 ia_respuesta_invalida` «La IA contestó algo que no se entendió. Probá de nuevo.»; `503 ia_no_disponible` «No se pudo conectar con la IA. Probá más tarde.» | Solo Dueño; sin PIN |
| `POST /api/compras/listas/confirmar` | `{clave_solicitud, lista_token, proveedor_id, vigencia_desde:"AAAA-MM-DD", aceptar_lista_repetida:bool, lineas:[{producto_id, codigo_proveedor, descripcion, unidades_por_pack, precio_costo_centavos, confianza_pb}]}` | `201` (o `200` si `clave_solicitud` ya se usó) `CargaLista` con `items:[ItemLista]` y `aviso_archivo:string\|null` | `400 datos_invalidos` («Los datos enviados no son válidos.» / «Falta la clave de la solicitud.» / «Elegí una fecha de vigencia válida.» / «Confirmá al menos un producto de la lista.» / «Son demasiados productos para guardar juntos.» / «Ese producto está dos veces en la lista. Elegí una sola cotización.» / «Ese producto no existe.» / «Ese producto está dado de baja.» / «Los genéricos no se cargan en listas de proveedores.» / «El pack tiene que ser de 1 a 9999 unidades.» / «Los pesables se cotizan por kilo, no por pack.» / «El costo tiene que ser mayor que cero.» / «El costo es demasiado grande.» / «La confianza no es válida.» / «Elegí el proveedor.» / «Ese proveedor no existe.»); `409 padre_inactivo` «El proveedor está dado de baja.»; `404 lista_no_existe` «Esa lista no existe. Subila de nuevo.»; `410 lista_vencida` «Pasaron más de 24 horas desde que leíste la lista. Subila de nuevo.»; `409 lista_ya_cargada` «Esa lista ya se guardó.»; `409 lista_repetida` «Ese mismo archivo ya se cargó como lista. Confirmá si querés guardarlo de nuevo.»; `409 ia_desactivada` «La IA está desactivada.» | Solo Dueño; sin PIN |
| `GET /api/compras/listas/comparar?producto_id=&q=` | Query opcionales (`producto_id >= 1`, `q` texto) | `200 {productos:[{producto_id, producto_nombre, producto_tipo, costo_actual_centavos, costo_actual_real, mejor_proveedor_id, mejor_costo_unitario_centavos, diferencia_max_centavos, diferencia_max_pb\|null, cantidad_proveedores, cotizaciones:[{id, proveedor_id, proveedor_nombre, codigo_proveedor, descripcion, unidades_por_pack, precio_costo_centavos, costo_unitario_centavos, vigencia_desde, confianza_pb, es_mejor}]}]}` | `400 datos_invalidos` («El valor de producto_id no es válido.») | Solo Dueño; sin PIN |

- **`LineaLista`:** `{indice, descripcion, codigo_proveedor|null, precio_texto|null, pack_texto|null, unidad_pack|null, precio_costo_centavos|null, confianza_pb|null, dudosa, tildable, motivos:[...], producto:{id, nombre, tipo, categoria_id}|null, candidatos:[{id, nombre}], propuesta:{unidades_por_pack, precio_costo_centavos, costo_unitario_centavos}|null, revision:{costo_vigente_centavos, variacion_grande, factor_sospechoso}|null, mejor_otra_cotizacion:{proveedor_id, proveedor_nombre, costo_unitario_centavos, vigencia_desde}|null}`.
- **`CargaLista` / `ItemLista`:** `CargaLista` = `{id, lista_token, proveedor_id, proveedor_nombre, usuario_id, vigencia_desde, archivo_path, items_guardados, created_at, items:[ItemLista], aviso_archivo}` (`"La lista quedó guardada, pero el archivo no se pudo archivar."` solo si falla mover tras commit, si no `null`); `ItemLista` = `{id, producto_id, producto_nombre, producto_tipo, codigo_proveedor, descripcion, unidades_por_pack, precio_costo_centavos, costo_unitario_centavos, vigencia_desde, confianza_pb}`.
- **Eventos de WebSocket:** ninguno.

## Pantalla diferida (solo en modo backend)
- Sección «Listas de corredores» dentro de Compras IA: subida PDF/JPG/PNG + proveedor, grilla de revisión (dudosas en amarillo sin pre-tildar; `tildable:false` bloqueado; edición de producto/pack/costo; texto literal al lado del número convertido; comparación con `costo_vigente` y `mejor_otra_cotizacion`), `vigencia_desde` y confirmación explícita; vista comparativa (`GET /api/compras/listas/comparar`) e historial (`GET /api/compras/listas`).
- Teclas: ninguna (`L` eliminada en §5). Pendiente en UI: flujo Playwright con `POS_LLM=falso`, CP-17 y CP-54 en pantalla.

## Plan de pruebas
### Tanda 1 — Dominio
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestValidarLecturaLista_HostilYLimites_CP54` | tabla | RF-17, CU-03, RN-24, CP-54 (prompt injection, no-string, >500 líneas descartadas, sin `cantidad`) | `backend/internal/compras_ia/dominio/lista_test.go` |
| `TestValidarLecturaLista_ImportePackYDudosas_CP17` | tabla | RF-17, CU-03, CP-17, RNF-12 (`ParsearImporteAR`, `ParsearPack`, `pack_invalido`/PESABLE→`tildable:false`, `pack_dudoso`, `repetido`, `variacion_grande`/`factor_sospechoso`) | `backend/internal/compras_ia/dominio/lista_test.go` |
| `TestListaProveedor_CostoUnitarioYDiferencia_RF17` | tabla | RF-17, RNF-12 (`MultiplicarDividir` sin float, `MultiplicarDividirHaciaCero`) | `backend/internal/catalogo/dominio/lista_proveedor_test.go` |
| `TestListaProveedor_ComparacionEmpatesYFechas_RF17` | tabla | RF-17, §7.2 (normalización, empates, mejor proveedor, `vigencia_desde`) | `backend/internal/catalogo/dominio/lista_proveedor_test.go` |
### Tanda 2 — Integración, migración, adaptadores, servicio y HTTP
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestMigracion_ListasProveedores_StrictYSoloAgregado` | integración | §7.2, RN-24 (tablas STRICT, triggers `sin_update`/`sin_delete`/`sin_reemplazo`, CHECK/UNIQUE) | `backend/migrations/listas_proveedores_test.go` |
| `TestGeminiLeerLista_MultimodalYSeguridad` | httptest | RF-17, RN-24, RNF-04/08 (`type:"document"` `%PDF-`, `type:"image"` JPG/PNG, `store:false`, `x-goog-api-key`, sin secretos/contenido en `slog`) | `backend/internal/compras_ia/adaptadores/gemini/lista_test.go` |
| `TestGeminiLeerLista_HostilTruncadaYTamano` | httptest | RN-24, CP-54 (`status != "completed"`/truncada, respuesta >1 MiB, JSON hostil) | `backend/internal/compras_ia/adaptadores/gemini/lista_hostil_test.go` |
| `TestDiscoListas_PendientesPermisosYPurga24h` | integración | RN-24, RNF-04 (`listas/pendientes/`, `0600`/`0700`, purga 24 h) | `backend/internal/compras_ia/adaptadores/boletas/disco_listas_test.go` |
| `TestServicioLeerLista_TopeConcurrenciaYNoMuta` | integración | RF-17, RN-24, RNF-06 (no escribe costos/catálogo/auditoría, tope día local, `leyendo_lista`) | `backend/internal/compras_ia/servicio/lista_test.go` |
| `TestServicioConfirmarLista_IdempotenciaYNoPisaCosto` | integración | RF-17, CU-03, RN-17, RN-21 (`clave_solicitud`, `lista_token` 409, `lista_vencida` 410, `lista_repetida` 409/`aceptar_lista_repetida`, cero cambios `costo_centavos`/`log_auditoria`, historial `vigencia_desde`) | `backend/internal/compras_ia/servicio/lista_test.go` |
| `TestCatalogoListas_HistorialYComparacion` | integración | RF-17, RN-17, §7.2 (idempotencia SQLite, última cotización por `vigencia_desde`, activos) | `backend/internal/catalogo/servicio/listas_test.go` |
| `TestHTTP_ListasProveedores_DosProveedores_Acepta` | HTTP E2E | RF-17, CU-03, RN-17, RNF-07, *Acepta* T-PC6-01 (`POS_LLM=falso`, 2 proveedores/packs, `comparar`, nada cambia antes de confirmar ni `costo_centavos` después) | `backend/cmd/server/listas_proveedores_test.go` |
| `TestHTTP_ListasProveedores_Permisos403Cajero` | HTTP E2E | RN-24, RNF-04 (403 Cajero en las 5 rutas de listas) | `backend/cmd/server/listas_proveedores_test.go` |
| `TestHTTP_ListasProveedores_OfflineSinIA` | HTTP E2E | RF-17, RN-24 (`GET /api/compras/listas/comparar` y `GET /api/compras/listas` funcionan offline sin IA) | `backend/cmd/server/listas_proveedores_test.go` |

## Verificación
- Comandos: `make test`, `make lint`. (`make test-e2e`: no aplica en modo backend, sin cambios de contrato existente.)
- Criterio manual: con `POS_LLM=falso` en `make dev`, leer y confirmar listas de dos proveedores y verificar `GET /api/compras/listas/comparar` (costo unitario normalizado, sin tocar `producto.costo_centavos`).
- `[Persona]`: ninguna.

## Decisiones
- **ADR necesarios:** `NNNN-listas-corredores-ia.md` (provisorio; PDF vía Gemini `type:"document"` ≤ 10 MiB, cotizaciones separadas de costos reales, historial por `vigencia_desde`, comparación unitaria, tablas extra, `listas/` fuera del backup) + actualizar `CLAUDE.md` («Red») en F6.
- **Propuestas al maestro:** `NNNN-listas-corredores.md` (provisorio; CU-03 sin `cantidad` en listas y tablas `LECTURA_LISTA*`/`LISTA_PROVEEDOR_CARGA` en §7.2/RN-24).
- **Dependencias nuevas:** ninguna.

## Carriles
- Números provisorios: migración `NNNN`, ADR `NNNN`, propuesta `NNNN` (reservar al aprobar el plan).
- Zonas calientes: ninguna.

## Revisores previstos
`revisor-alcance`, `verificador`, `revisor-dinero`, `revisor-datos`, `revisor-seguridad`, `revisor-pruebas` (riesgo alto), `revisor-rendimiento`. Sin `revisor-caja` ni `disenador` (modo backend §12.2).

## Fuera de alcance
- Modificar `producto.costo_centavos`, precios de venta o encolar etiquetas desde listas.
- Lista de reposición (T-PC6-02), agenda proveedores (T-PC6-03), stock opcional (T-PC6-04), vencimientos (T-PC6-05), tablero auditoría (T-PC6-06), borradores IA (T-PC6-09), pantallas Svelte / Playwright.

## Riesgos
- **Riesgo: alto** (§6: migración nueva, dinero en `shared/dinero`, permisos Dueño/Cajero e IA externa con datos hostiles).
- **Prompt injection / datos hostiles (RN-24, CP-54):** esquema estricto de strings, lectura sin mutar catálogo, topes de bytes/líneas, clave solo en `x-goog-api-key`, sin contenido en `slog`.
- **Pack mal interpretado o PDF truncado:** `pack_invalido`/`pack_dudoso`/`variacion_grande`/`factor_sospechoso` sin tildar; `status != "completed"` o JSON truncado → `ErrLLMRespuestaInvalida`.
- **Descartadas:** (1) pisar `producto.costo_centavos` (viola RN-17); (2) librería PDF en `go.mod` (innecesaria con `type:"document"`); (3) sobrescribir lista anterior (pierde `vigencia_desde`); (4) comparar brutos sin dividir por pack; (5) mezclar en `lectura_boleta`.

## Cambios de la Parada 1 (Dueño delegado + abogado del diablo, 2026-12-15)
Mandan sobre lo de arriba.
1. **Rutas:** quedan 3 — `POST /api/compras/listas/leer`, `POST /api/compras/listas/confirmar`, `GET /api/compras/listas/comparar` (solo `producto_id` y `q`). Sin historial de cargas (`GET /api/compras/listas` y `/{id}` fuera). 3 rutas en `permisos.Vedadas`; las pruebas de 403 y offline se ajustan (offline: solo `comparar`).
2. **Motivos de dudosa:** sin `pack_dudoso`. Quedan los de boletas: `confianza_baja`, `sin_cruce`, `ambiguo`, `codigo_sin_nombre`, `sin_costo`, `pack_invalido`, `repetido`, `variacion_grande`, `factor_sospechoso`.
3. **Costo unitario < 1 centavo:** `ConfirmarLista` rechaza la línea (`400 datos_invalidos` «El costo por unidad queda en menos de un centavo. Revisá el pack.»). En la comparación, `diferencia_max_pb = null` si el mínimo es 0 (defensa). Prueba en `TestListaProveedor_CostoUnitarioYDiferencia_RF17`.
4. **Proveedor:** `confirmar` toma el proveedor de `lectura_lista` (por `lista_token`); si el cuerpo trae otro `proveedor_id` → `400 datos_invalidos` «Esa lista se leyó para otro proveedor.» Con prueba.
5. **`vigencia_desde`:** obligatoria, ≤ hoy en America/Argentina/Buenos_Aires (si no, `400` «Elegí una fecha de vigencia válida.»).
6. **Comparación:** última cotización por `(proveedor, producto)` (`vigencia_desde DESC, id DESC`), con `vigencia_desde` visible en cada cotización para que el Dueño vea la antigüedad. Sin tope de días ni anulación de cargas (anulación y antigüedad máxima → `docs/ideas.md`). Una carga mal hecha se corrige subiendo la lista de nuevo (la más nueva gana).
7. **Idempotencia (patrón ADR 0062):** `lista_proveedor_carga.hash_solicitud` (sha256 hex del cuerpo normalizado). Misma `clave_solicitud` y mismo hash → `200` con la carga original; con otro hash → `409 clave_repetida` «Esa solicitud ya se usó con otros datos.» Con prueba.
8. **Archivo:** sin columna `archivo_path` ni campo en la API. El archivo pendiente es `listas/pendientes/<lista_token>.<ext>` y al confirmar se mueve a `listas/<lista_token>.<ext>` (después del commit; si falla, `aviso_archivo`). Fuera del backup.
9. **RN-24 registro:** `lectura_lista` se inserta **antes** de llamar al LLM (cuenta para el tope aunque falle, como boletas) y `lectura_lista_resultado` después, también cuando falla. Explícito en `TestServicioLeerLista_TopeConcurrenciaYNoMuta`.
10. **Propuesta al maestro (F6):** CU-03 sin `cantidad` en listas, **el paso 5 (actualizar costos/precios/etiquetas) no corre para listas** (RN-17: una cotización no es un costo real), y tablas `LECTURA_LISTA*`/`LISTA_PROVEEDOR_CARGA` en §7.2/RN-24. Sigue el mismo camino que las propuestas 0036/0038 (tablas en ADR mientras tanto).
11. **Ronda 1 de F4:** `GET /api/compras/listas/comparar` agrega `hay_mas: bool` (true si había más de 500 productos y se cortó; el tope se aplica en SQL pidiendo 501). La consulta elige los productos y toma por (producto, proveedor) una sola fila por `lista_proveedor_item_ultima`; el filtro acepta además un lote de `producto_id` (interno).

Huecos de `01-analisis.md`: #1 a #6 → opción a (Dueño delegado).
