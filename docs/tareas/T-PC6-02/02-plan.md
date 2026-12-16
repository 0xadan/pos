# Plan — T-PC6-02 Lista de reposición

Estado: **borrador** (modo `backend`; riesgo alto; pasa a `solo-claude` para Parada 1 y F3–F7)

## Resumen (lo que ve el Dueño)
El Dueño consulta la lista de reposición semanal (7 días por defecto, configurable 1–90 días) calculada por rotación neta de ventas y agrupada por proveedor (y grupo «Sin proveedor»), arma y edita borradores de pedidos (cantidades en milésimas y `unidades_por_pack` editables, opción «Incluir último costo»), obtiene el enlace `https://wa.me/549...` con el texto prearmado (o el texto para copiar si el proveedor no tiene teléfono válido) y al enviarlo deja el pedido `ENVIADO` inmutable con fecha y usuario. Todo anda 100 % offline y solo para el Dueño (`403` al Cajero). La pantalla queda diferida a `FRONTEND-PENDIENTE.md`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/shared/whatsapp/whatsapp.go` | nuevo | `NormalizarTelefonoAR` (`549` + 10 dígitos, paridad `whatsapp.ts`) y `Enlace` (`wa.me/<tel>?text=` con `%20`) |
| `backend/migrations/0047_pedidos_proveedor.sql` | nuevo | Tablas STRICT `pedido_proveedor` y `pedido_proveedor_item`, índices y triggers (`BORRADOR` editable; desde `ENVIADO` solo agregado; número provisorio) |
| `backend/migrations/esquema_test.go` + `pedidos_proveedor_test.go` | modif./nuevo | Suma ambas tablas a `TestEsquema_TablasStrict` y prueba CHECKs, triggers de inmutabilidad y reemplazo sin `recursive_triggers` |
| `backend/internal/catalogo/dominio/reposicion.go` | nuevo | Tipos de reposición y pedido, validaciones, armado de texto `wa.me` y total estimado con `shared/dinero` |
| `backend/internal/catalogo/dominio/errores.go` | modif. | `ErrPedidoNoEditable` (`pedido_no_editable`) y `ErrPedidoYaEnviado` (`pedido_ya_enviado`) |
| `backend/internal/catalogo/servicio/servicio.go` + `reposicion.go` | modif./nuevo | `FijarComercio`, puerto en `Repositorio`, casos de uso `Reposicion`, `Pedidos`, `Pedido`, `CrearPedido`, `ModificarPedido`, `DescartarPedido`, `EnviarPedido` |
| `backend/internal/catalogo/adaptadores/sqlite/reposicion.go` | nuevo | SQL ventas netas (`Confirmada`/`DevueltaParcial`, `(cantidad - devuelto) * pack`), último pack, CRUD `BORRADOR` y paso atómico a `ENVIADO` |
| `backend/internal/catalogo/adaptadores/http/reposicion.go` + `rutas.go` | nuevo/modif. | Handlers y registro de las 7 rutas `/api/reposicion` y `/api/pedidos*` |
| `backend/internal/shared/permisos/rutas.go` + `permisos_test.go` | modif. | Las 7 rutas en `permisos.Vedadas` (Dueño únicamente) |
| `backend/cmd/server/main.go` + `configuracion.go` | modif. | Inyecta `comercio.NombreFantasia` al iniciar y al actualizar `comercio.json` en caliente (`svcCatalogo.FijarComercio`) |
| `docs/decisiones/NNNN-reposicion-pedidos-proveedor.md` | nuevo | ADR de fórmula RF-18, formato `wa.me`, packs en milésimas y esquema RF-90 (reservar con `reservar.py` al aprobar) |

## Diseño
- **Módulos:** `shared/whatsapp` (puro, sin red/BD) y `catalogo` (dueño de `PROVEEDOR`, `PRODUCTO`, `COMPRA`; deja `Reposicion` reutilizable por T-PC6-03 y T-PC6-09). Sin puertos externos ni outbox; 100 % offline.
- **Datos (migración provisoria `0047_pedidos_proveedor.sql`):**
  - `pedido_proveedor(id, proveedor_id FK, usuario_id FK, estado CHECK('BORRADOR','ENVIADO','RECIBIDO','ANULADO'), incluye_costos 0/1, texto_enviado, enviado_en, cerrado_en, created_at, updated_at)` STRICT; CHECKs por estado (`BORRADOR` sin `texto_enviado`/`enviado_en`/`cerrado_en`; `ENVIADO` con `texto_enviado` no vacío, `enviado_en` y sin `cerrado_en`; `RECIBIDO`/`ANULADO` con `cerrado_en`). Triggers: `_sin_reemplazo`, `_enviado_sin_delete` (`OLD.estado <> 'BORRADOR'`), `_transiciones` (`BORRADOR→BORRADOR|ENVIADO`, `ENVIADO→RECIBIDO|ANULADO` sin tocar proveedor/usuario/costos/texto/enviado_en, finales inmutables).
  - `pedido_proveedor_item(id, pedido_id FK, producto_id FK, descripcion, cantidad_milesimas > 0, unidades_por_pack >= 1, cantidad_sugerida_milesimas NULL|>0, created_at, UNIQUE(pedido_id, producto_id))` STRICT. Sin `ON DELETE CASCADE` (el servicio borra ítems antes que cabecera en `BORRADOR`). Triggers: `_sin_reemplazo` (id o `(pedido_id,producto_id)`), `_solo_borrador_{insert,update,delete}` cuando `estado <> 'BORRADOR'`.
- **Fórmula y texto (decisiones conservadoras a validar en Parada 1):**
  - `Reposicion`: ventana `[hoy_AR - dias + 1, hoy_AR]` (def. `dias=7`, `1..90`) en `America/Argentina/Buenos_Aires` convertida a UTC; suma `(iv.cantidad_milesimas - iv.devuelto_milesimas) * MAX(iv.unidades_por_pack, 1) > 0` de ventas `Confirmada`/`DevueltaParcial` en productos activos `NORMAL`/`PESABLE` (sin `PRECIO_LIBRE`). Orden: `vendido_milesimas DESC, tickets DESC, nombre ASC, id ASC`. Pack sugerido: último `compra_item` si `>1`; sino único pack `>1` de `codigo_barra`; sino `1` (`PESABLE` siempre `1`). Productos sin proveedor van en `sin_proveedor` (`[]` si se filtra por `proveedor_id`).
  - Cantidades y texto `wa.me`: `cantidad_milesimas` en `1..9_999_999` (`NORMAL` y `PESABLE`), `cantidad_sugerida_milesimas` NULL o `1..9_999_999`, `unidades_por_pack` `1..9999` (`PESABLE` solo `1`). Encabezado: `<NombreFantasia> — Pedido <dd/mm/aaaa>` (o `Pedido <dd/mm/aaaa>` si `NombreFantasia` está vacío). Ítems: `- <Nombre> x <N>` (si `unidades_por_pack > 1` y múltiplo exacto: `- <Nombre> x <N> (<B> bultos x <U>)`; pesables `<1000` en `g`, `>=1000` en `kg` con coma argentina sin ceros de sobra). Si `incluye_costos=false`: cero `$`/importes; si `true`: muestra `ultimo_costo_centavos` y `Total estimado` con `dinero.ImporteLinea` + `dinero.FormatearPantalla`.
- **Estados (7.4) / Auditoría / Frontend:** columna simple (no toca 7.4); sin PIN ni `LOG_AUDITORIA` (prop. 0028, RN-21); pantalla diferida.

## Decisiones del Dueño delegado (Parada 1, vuelta 1)
- Sin filtro `rubro_id` en `GET /api/reposicion` (no lo pide RF-18/RF-90/HU-14); `rubro_id`/`rubro_nombre` quedan solo como datos de la respuesta.
- El proveedor de un borrador no se cambia (RF-90: pedido por proveedor); para otro proveedor se descarta y se crea uno nuevo.
- `enviar` sin teléfono válido (CP-70): el pedido pasa igual a `ENVIADO` (queda `texto_enviado` para copiar) y devuelve `url_whatsapp: null`. Va al ADR. Aserción en `TestHTTP_ReposicionYPedidos_HU14_CP70`.
- Valores literales de HU-14 en las pruebas: sugeridos 24 «Yerba 1kg» y 12 «Azúcar 1kg»; yerba editada a 36 (`cantidad_milesimas`=36000, `cantidad_sugerida_milesimas`=24000 conservada); texto con «Yerba 1kg x 36» y «Azúcar 1kg x 12», sin `$`; enlace `https://wa.me/5491112345678?text=…`. «Reposición por rotación»: ventas con stock apagado aparecen ordenadas por más vendidos.

### Ajustes por el abogado del diablo (riesgo alto)
- **ENVIADO inmutable de verdad:** en `ENVIADO`, `texto_vista_previa` = `texto_enviado`, la URL sale solo de `texto_enviado` (más el teléfono actual del proveedor), y `ultimo_costo_centavos` / `total_costo_estimado_centavos` son `null` (solo se calculan en `BORRADOR`). Prueba: cambiar el costo y el nombre del producto después de enviar no cambia el `Pedido`.
- **Escape:** `Enlace` equivale a `encodeURIComponent` (casos `& + = # $ ñ — \n`, «Café & Leche»); prueba con vectores literales.
- **Paridad de teléfono:** vectores en `backend/internal/shared/whatsapp/testdata/telefonos.json`, que la prueba de Go lee y copia los de `frontend/src/lib/whatsapp.test.ts`.
- **Cantidades:** `NORMAL` exige múltiplo de 1000 (unidades enteras); `PESABLE` cualquier milésima. Tope `cantidad_milesimas` 1..999_999_999. La sugerida de `Reposicion` se informa completa; al armar un borrador la validación usa el mismo tope (así no rechaza su propia sugerencia).
- **Costo:** `ultimo_costo_centavos` es por unidad; total = `dinero.ImporteLinea(costo, cantidad_milesimas)` con control de desborde (`400 datos_invalidos` si no entra en `int64`); el pack solo se muestra. Prueba de borde de desborde.
- **Triggers de ítems:** `_solo_borrador_update` chequea el estado del pedido de `OLD.pedido_id` y de `NEW.pedido_id`; el `id` de la cabecera no cambia. Pruebas de mover ítem a un `ENVIADO`.
- **Rotación:** se suma por producto `(cantidad - devuelto) * pack` sobre las líneas de ventas `Confirmada`/`DevueltaParcial` (la fecha de la ventana es la de confirmación) y se exige suma > 0; líneas anuladas o negativas restan. Se confirma contra `item_venta` en F3.
- **Reintento de `enviar`:** el segundo `enviar` da `409 pedido_ya_enviado`; la pantalla recupera el pedido con `GET /api/pedidos/{id}`.
- **RF-18:** el cálculo por ventas queda cubierto; «+ sugerencias IA» queda en T-PC6-09 (RF-83) y la trazabilidad lo dice.

## Contrato de la API
Todas exigen sesión (`pos_sesion`) y son **solo Dueño** (`permisos.Vedadas`: Cajero `403 {"error":{"codigo":"sin_permiso","mensaje":"Esto lo puede hacer solo el Dueño."}}`). Sin PIN. Importes `*_centavos`, cantidades `*_milesimas`, fechas RFC 3339 UTC.
- **Errores comunes:** `400 datos_invalidos` («Ese número no es válido.», «Los datos enviados no son válidos.»); `404 no_existe` («Eso no existe.»); `409 falta_dueno` («Primero configurá el PIN del Dueño.»); `500 error_interno` («Algo falló. Probá de nuevo.»).
- **Objeto `Pedido` (detalle):** `{id, proveedor_id, proveedor_nombre, proveedor_telefono|null, telefono_normalizado|null, telefono_valido, usuario_id, usuario_nombre, estado, incluye_costos, texto_vista_previa, texto_enviado|null, url_whatsapp|null, total_costo_estimado_centavos, enviado_en|null, cerrado_en|null, created_at, updated_at, items:[{id, producto_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack, cantidad_sugerida_milesimas|null, ultimo_costo_centavos}]}`. (`url_whatsapp` = `"https://wa.me/549...?text=..."` si `telefono_valido`, sino `null`; nunca `wa.me/?text=`.)

| Ruta | Pide | Devuelve | Errores específicos |
| :--- | :--- | :--- | :--- |
| `GET /api/reposicion` | query opc.: `dias` (1–90, def. 7), `proveedor_id` | `200 {dias, desde_fecha, hasta_fecha, grupos:[{proveedor_id, proveedor_nombre, proveedor_activo, telefono\|null, telefono_normalizado\|null, telefono_valido, items:[ItemRepo]}], sin_proveedor:[ItemRepo]}` (`ItemRepo`: `{producto_id, nombre, marca\|null, tipo, rubro_id, rubro_nombre, categoria_id, categoria_nombre, vendido_milesimas, cantidad_sugerida_milesimas, tickets, unidades_por_pack, ultimo_costo_centavos, costo_real}`) | `400 datos_invalidos` («Elegí entre 1 y 90 días.») |
| `GET /api/pedidos` | query opc.: `estado` (`BORRADOR\|ENVIADO\|RECIBIDO\|ANULADO`), `proveedor_id`, `desde_id` (>0), `limite` (1–500, def. 100) | `200 [{id, proveedor_id, proveedor_nombre, telefono_valido, usuario_id, usuario_nombre, estado, incluye_costos, cantidad_items, enviado_en\|null, cerrado_en\|null, created_at, updated_at}]` (orden `id DESC`) | `400 datos_invalidos` («Elegí un estado válido.», «Ese número no es válido.») |
| `POST /api/pedidos` | `{proveedor_id, incluye_costos, items:[{producto_id, cantidad_milesimas, unidades_por_pack, cantidad_sugerida_milesimas\|null}]}` | `201` con `Pedido` (`estado:"BORRADOR"`) | `400 datos_invalidos` (proveedor/ítems/duplicado/`PRECIO_LIBRE`/cantidad/pack/pesable/sugerida); `404 no_existe` (proveedor); `409 padre_inactivo` («El proveedor está dado de baja.» / «El producto está dado de baja.») |
| `GET /api/pedidos/{id}` | — | `200` con `Pedido` | `400`, `404 no_existe` |
| `PUT /api/pedidos/{id}` | igual que `POST /api/pedidos` (reemplazo completo en `BORRADOR`; `proveedor_id` no cambia: si viene distinto al del pedido, `400 datos_invalidos`) | `200` con `Pedido` | los de `POST /api/pedidos` + `404 no_existe` + `409 pedido_no_editable` («Ese pedido ya se envió y no se puede editar.») |
| `POST /api/pedidos/{id}/descartar` | — | `204 No Content` | `404 no_existe`, `409 pedido_no_editable` («Ese pedido ya se envió y no se puede editar.») |
| `POST /api/pedidos/{id}/enviar` | vacío/`{}` (conserva `incluye_costos` del borrador) o `{"incluye_costos": bool}`; guarda `usuario_id` del actor Dueño que envía | `200` con `Pedido` (`estado:"ENVIADO"`, `texto_enviado`, `enviado_en`, `usuario_id`, `url_whatsapp\|null`) | `404 no_existe`, `409 padre_inactivo` («El proveedor está dado de baja.»), `409 pedido_ya_enviado` («Ese pedido ya fue enviado.») |
- **Eventos de WebSocket:** ninguno.

## Pantalla diferida (solo en modo backend)
- Vista «Reposición y proveedores» (solo Dueño): lista sugerida por proveedor y «Sin proveedor» (días, filtros), armado/edición de `BORRADOR` (cantidades, pack, «Incluir último costo», descartar, historial) y «Enviar por WhatsApp» (`url_whatsapp` o «Sin teléfono» + «Copiar texto» de `texto_vista_previa`). Teclas: ninguna (van con diseño). Playwright diferido: `@PC-6` HU-14 («Reposición por rotación», «Pedido al proveedor desde la reposición») y `CP-70`.

## Plan de pruebas
Trazado a `RF-18`, `RF-90`, `RN-05`, `RN-21`, `RNF-03`, `RNF-12`, `RNF-14`, `CP-70` y `HU-14` (@PC-6).

### Tanda 1 — Dominio y migración
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestNormalizarTelefonoAR_ParidadYCP70` | tabla Go | `RF-90`, `CP-70` (`011 15-1234-5678`→`5491112345678`, `+54 9 11…`, paridad `whatsapp.test.ts`, inválidos→`""`) | `backend/internal/shared/whatsapp/whatsapp_test.go` |
| `TestEnlace_TextoEncodedYSinTelefono` | tabla Go | `RF-90`, `CP-70` (`https://wa.me/549...?text=` con `%20`, inválido→`""`/`null`, nunca `wa.me/?text=`) | `backend/internal/shared/whatsapp/whatsapp_test.go` |
| `TestPedidoProveedor_Validaciones` | tabla Go | `RF-90`, `RNF-12` (proveedor/ítems/duplicado/`PRECIO_LIBRE`/cantidad `<=0` o `>9_999_999`/`PESABLE` pack>1/pack `0` o `10000`/sugerida NULL o `<=0`) | `backend/internal/catalogo/dominio/reposicion_test.go` |
| `TestPedidoProveedor_TextoWhatsApp` | tabla Go | `RF-90`, `RNF-12`, `CP-70`, `HU-14` (sin costos=cero `$`; con costos=`dinero.ImporteLinea`+`FormatearPantalla`; bultos; pesables `g`/`kg`; con/sin `NombreFantasia`) | `backend/internal/catalogo/dominio/reposicion_test.go` |
| `TestEsquema_TablasStrict` | migración | `RNF-14` (`pedido_proveedor` y `pedido_proveedor_item` STRICT) | `backend/migrations/esquema_test.go` |
| `TestMigracion0046_ChecksEInmutabilidad` | migración | `RF-90`, `RNF-14` (CHECKs, `ENVIADO` inmutable ante `UPDATE`/`DELETE`/`INSERT OR REPLACE`, ítems `_solo_borrador`, borrado `BORRADOR` sin `recursive_triggers`, `ENVIADO→RECIBIDO\|ANULADO` abierto para T-PC6-03) | `backend/migrations/pedidos_proveedor_test.go` |

### Tanda 2 — Integración SQLite, permisos y API HTTP
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestReposicionSQLite_RotacionYPacks` | integración | `RF-18`, `RN-05`, `RNF-12`, `HU-14` (ventas `Confirmada`/`DevueltaParcial` netas×pack, exclusiones, bordes AR `dias=7` y `1..90`, `sin_proveedor`, filtros, orden, pack última compra > único `codigo_barra` > `1`) | `backend/internal/catalogo/adaptadores/sqlite/reposicion_test.go` |
| `TestPedidosSQLite_CicloBorradorYEnviado` | integración | `RF-90`, `RNF-14`, `CP-70` (CRUD `BORRADOR`, envío atómico a `ENVIADO` con `texto_enviado`/`enviado_en`/`usuario_id`, inmutabilidad post-envío, paginado/filtros) | `backend/internal/catalogo/adaptadores/sqlite/reposicion_test.go` |
| `TestHTTP_ReposicionYPedidos_HU14_CP70` | HTTP+SQLite | `RF-18`, `RF-90`, `RN-05`, `RNF-03`, `CP-70`, `HU-14` (flujo offline completo, `wa.me/5491112345678` sin/con costos, sin teléfono→`null`+texto, `409` post-envío y `padre_inactivo`, `400` en queries/body) | `backend/internal/catalogo/adaptadores/http/reposicion_test.go` |
| `TestVedadas_ReposicionYPedidos` | unitaria | `RN-21` (las 7 rutas en `permisos.Vedadas`, no en `Permitidas`) | `backend/internal/shared/permisos/permisos_test.go` |
| `TestHTTP_Cajero403_ReposicionYPedidos` | HTTP+SQLite | `RN-21` (`403 sin_permiso` Cajero y acceso Dueño en las 7 rutas) | `backend/internal/catalogo/adaptadores/http/reposicion_test.go` |

## Verificación y Decisiones
- **Comandos:** `make test`, `make lint`. `make test-e2e`: no aplica (modo `backend`, sin cambios de contrato en rutas/permisos existentes). **`[Persona]`:** ninguna.
- **ADR:** `docs/decisiones/NNNN-reposicion-pedidos-proveedor.md` (reservar al aprobar). **Propuestas / Dependencias / Zonas calientes:** ninguna. **Migración:** `0047_pedidos_proveedor.sql` (provisoria).

## Revisores previstos, Riesgo y Fuera de alcance
- **Riesgo: alto** (§6: migración nueva `0047_pedidos_proveedor.sql`, rutas vedadas en `shared/permisos`, cálculos en `Milesimas`/`Centavos`).
- **Revisores previstos (F4):** `revisor-alcance`, `verificador`, `revisor-datos`, `revisor-dinero`, `revisor-seguridad`, `revisor-pruebas`, `revisor-rendimiento`.
- **Fuera de alcance:** T-PC6-03 (agenda, RF-43, `COMPRA.pedido_id`, `RECIBIDO`/`ANULADO`, CP-71); T-PC6-04 (stock `RF-19`/`RN-05`); T-PC6-09 (borradores IA `RF-83`); T-PC6-01 (`RF-17`); T-AND2-03 (`RF-78`); `frontend/`.
- **Riesgos:** triggers abiertos para `ENVIADO→RECIBIDO|ANULADO` de T-PC6-03; 7 rutas en `permisos.Vedadas`; paridad de `shared/whatsapp` con `whatsapp.test.ts`.
