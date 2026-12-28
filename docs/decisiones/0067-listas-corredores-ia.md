# 0067 — Listas de corredores con IA: PDF directo a Gemini, cotizaciones separadas de costos reales y comparación por costo unitario

- Estado: aceptada (2026-12-16; backend en T-PC6-01, pantalla pendiente en `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`)
- Tarea: T-PC6-01
- Requisitos: RF-17 (IA para listas de corredores), CU-03 (pasos 1–4 para listas), RN-17 (costos reales vs. estimados), RN-21 (auditoría solo si se tocan costos o precios), RN-24 (IA: solo Dueño, dato hostil, tope y registro), RNF-04, RNF-06, RNF-07, RNF-08, RNF-12 (centavos `int64`, pb), CP-17, CP-54

## Contexto
El Dueño recibe listas de precios de corredores (PDF o foto) con códigos, descripciones, precios y packs distintos a los del catálogo. Hoy compara a mano entre proveedores. RF-17 pide que la IA lea la lista, la cruce con el catálogo y que el Dueño compare proveedores, sin que nada se aplique solo.

Tres problemas hay que resolver:
1. **Formato de entrada.** Las boletas (ADR 0057) entran como imagen. Las listas llegan en PDF, que hay que mandar a Gemini sin convertirlo.
2. **Qué pasa con el precio leído.** RN-17 dice que una cotización no es un costo real. Si la lista pisara `producto.costo_centavos`, la utilidad, el margen y los avisos de costo quedarían con un número que nadie compró.
3. **Cómo se compara.** Cada corredor cotiza por pack distinto (caja de 12, bulto de 6, kilo). Comparar precios brutos da resultados falsos.

El maestro no fija el formato del PDF ni cómo se separa cotización de costo real. Las tablas nuevas se proponen en la propuesta 0042 (pendiente del Dueño). Mientras tanto, este ADR las documenta.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. PDF directo a Gemini (`type: "document"`), JPG/PNG como `image`, ≤ 10 MiB | Sin dependencias nuevas; el modelo lee tablas y el texto del PDF; mismo patrón que las boletas | El PDF sale entero a Google; el tamaño y la cantidad de páginas quedan limitados por el modelo |
| B. Convertir el PDF a imágenes en Go y mandar páginas | Control del tamaño por página | Requiere librería de render PDF (dependencia nueva) o un proceso externo; más código para el mismo resultado |
| C. Extraer texto del PDF en Go y mandar texto | Sin imagen; menos datos a Google | Un PDF escaneado no tiene texto; las tablas se rompen al extraer; librería nueva |
| A′. Cotizaciones en la tabla de costos (`producto.costo_centavos`) | Una sola fuente de costo | Viola RN-17: una cotización pasa a ser costo real y mueve utilidad y margen sin compra |
| B′. Cotizaciones en tablas propias, separadas de los costos | Los costos reales no cambian; la comparación tiene su propia fuente | Tablas extra fuera de §7.2 (se proponen en 0042) |

## Decisión
1. **PDF directo a Gemini.** `POST /api/compras/listas/leer` recibe el archivo crudo (PDF con magia `%PDF-`, JPEG o PNG, ≤ 10 MiB). Un PDF va como `type: "document"`; JPG y PNG como `type: "image"`. Interactions con `store: false`, clave solo en `x-goog-api-key`, sin reintento, plazo de 120 s (60 s hasta el 2026-12-23: una lista larga no llegaba). Respuesta de Gemini ≤ 1 MiB; si `status != "completed"` o el JSON está truncado, `ErrLLMRespuestaInvalida`. No se agrega ninguna dependencia a `go.mod`.
2. **Texto literal y validación en Go.** El modelo devuelve strings (`precio_texto`, `pack_texto`), `confianza` y `descripcion`, sin `cantidad`. `shared/dinero` convierte el precio (`ParsearImporteAR`) y el pack (`ParsearPack`). Más de `MaxLineasLista = 500` líneas se descartan y se cuentan. Las líneas dudosas quedan sin tildar.
3. **Cotizaciones separadas de costos reales (RN-17).** `ConfirmarLista` escribe solo en `lista_proveedor_carga` y `lista_proveedor_item`. **Cero escrituras** en `producto`, `compra`, `historial_precio`, `etiqueta` ni `log_auditoria`. El precio de venta y el costo vigente no cambian. Para cambiar un costo, el Dueño usa la compra o la boleta, como siempre.
4. **Historial por `vigencia_desde`.** Cada carga tiene una fecha de vigencia (`AAAA-MM-DD`, obligatoria, ≤ hoy en America/Argentina/Buenos_Aires). Se guardan todas las cargas. La cotización vigente de un par `(proveedor, producto)` es la de `vigencia_desde` más nueva; a igualdad, la de `id` más alto. Una carga mal hecha se corrige subiendo la lista de nuevo: la más nueva gana. No hay anulación de cargas (queda en `docs/ideas.md`).
5. **Comparación por costo unitario.** `precio_costo_centavos` es el costo de la presentación cotizada (`unidades_por_pack` unidades; los pesables siempre `1`). El costo unitario es `dinero.MultiplicarDividir(precio_costo_centavos, 1, unidades_por_pack)`. La diferencia porcentual entre el mínimo y el máximo es `dinero.MultiplicarDividirHaciaCero(max − min, 10000, min)`. Si el costo unitario queda en menos de un centavo, `ConfirmarLista` rechaza la línea (`400 datos_invalidos`); en la comparación, `diferencia_max_pb` queda en `null` si el mínimo es 0. Nada de `float`.
6. **Idempotencia (patrón ADR 0062).** `lista_proveedor_carga.clave_solicitud` es UNIQUE y `hash_solicitud` es el sha256 hex del cuerpo normalizado. Misma clave y mismo hash → `200` con la carga original. Misma clave con otro hash → `409 clave_repetida`. Una lista ya guardada con otra clave → `409 lista_ya_cargada`. Un reintento con la misma clave después de 24 h devuelve la carga original (no `lista_vencida`).
7. **Proveedor tomado de la lectura.** `confirmar` usa el proveedor de `lectura_lista` (por `lista_token`). Si el cuerpo trae otro `proveedor_id`, `400 datos_invalidos` («Esa lista se leyó para otro proveedor.»).
8. **Tope y registro (RN-24).** `lectura_lista` se inserta **antes** de llamar a Gemini y cuenta para el tope aunque falle. `lectura_lista_resultado` se inserta después, también cuando falla. El tope diario es `lista_lecturas_por_dia` (30 por defecto, rango 1–500, `config/ia.json`), contado por día local. Las dos tablas son solo de agregado.
9. **Archivos.** El pendiente va a `<POS_DIR_DATOS>/listas/pendientes/<lista_token>.<ext>` (0600, carpeta 0700). Al confirmar, se mueve a `listas/<lista_token>.<ext>` después del commit; si el movimiento falla, la carga queda guardada y la respuesta trae `aviso_archivo`. La purga borra los pendientes de más de 24 h sin confirmar (arranque y reintento). La carpeta `listas/` **no entra en el backup**: el paquete copia solo el `VACUUM INTO` de `pos.db`, `config/` y los secretos.
10. **Permisos.** Las tres rutas (`POST …/listas/leer`, `POST …/listas/confirmar`, `GET …/listas/comparar`) son solo del Dueño (`permisos.Vedadas`; Cajero → `403 sin_permiso`) y no piden PIN (RN-21, sin auditoría porque nada cambia). El historial de cargas no tiene ruta en esta etapa.
11. **Sin dependencias nuevas.** Gemini y la base se usan con `net/http` y `modernc.org/sqlite`, como las boletas.

### Tablas extra fuera de §7.2
Mientras la propuesta 0042 no se aprueba, el esquema de `backend/migrations/0049_listas_proveedores.sql` (migración provisoria) tiene:
- `lectura_lista` (token, proveedor, usuario, dispositivo, `sha256_archivo`, `mime_type`, modelo, fecha y hora). Registro de lecturas para el tope.
- `lectura_lista_resultado` (`lectura_id`, código, líneas, descartadas). Solo agregado.
- `lista_proveedor_carga` (token, `clave_solicitud` UNIQUE, `hash_solicitud`, proveedor, usuario, dispositivo, `vigencia_desde`, `items_guardados > 0`).
- `lista_proveedor_item` (es el de §7.2 con dos agregados: `carga_id` NOT NULL y `created_at`). Tiene `UNIQUE(carga_id, producto_id)` e índice `(producto_id, proveedor_id, vigencia_desde DESC, id DESC)` para la comparación. La `vigencia_desde` se repite en el ítem para que el índice la cubra sin unir con la carga; el valor es el mismo que el de la carga.

Las tablas son STRICT, con fechas UTC `2006-01-02T15:04:05.000Z` y triggers `*_sin_update`, `*_sin_delete` y `*_sin_reemplazo`.

## Consecuencias
- El Dueño ve la comparación sin que un precio de corredor cambie su costo, su margen ni su precio de venta.
- Una lista de 500 líneas o un PDF pesado no traban la caja: el tope y el límite de bytes se aplican antes de llamar a Gemini.
- La comparación es offline: funciona sin IA ni internet, porque solo lee cotizaciones guardadas.
- Un PDF sale entero a Google; las listas de corredores no tienen datos de clientes, pero el archivo queda en `listas/` (0600, fuera del backup) hasta la purga o la confirmación.
- Cambios en `CLAUDE.md`: sí, una línea en «Stack» y una en «Red» (ver T-PC6-01, F6). Gemini recibe el PDF o la foto solo con la acción «Leer lista».
- Pendiente del maestro: propuesta 0042 (CU-03 sin `cantidad` en listas, paso 5 que no corre para listas, tablas de §7.2 y tope en RN-24).
- Pantalla: sección «Listas de corredores» en Compras IA, en `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`.

## Cómo se revierte
- Quitar las rutas de `backend/internal/compras_ia/adaptadores/http/rutas.go` y `backend/internal/catalogo/adaptadores/http/rutas.go`, y las tres entradas de `permisos.Vedadas`.
- Las tablas de la migración 0049 son solo hacia adelante: no se borran (RF-74). Quedan vacías o con cotizaciones que nadie lee.
- Borrar `<POS_DIR_DATOS>/listas/` con el Dueño presente, si hace falta liberar espacio.
