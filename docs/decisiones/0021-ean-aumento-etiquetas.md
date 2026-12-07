# 0021 — Alta por EAN con Open Food Facts, caché, aumento masivo, cola de etiquetas y `POS_EAN`

- Estado: aceptada (2026-12-06)
- Tarea: T-PC1-20
- Requisitos: RF-12, RF-13, RF-15, RF-40 (propuesta 0002), CP-13, HU-05, HU-06, 7.2 (`CACHE_EAN`, `COLA_ETIQUETA`), 11.1

## Contexto
El documento maestro pide tres cosas que todavía no existían: consultar una API pública de códigos al dar de alta un EAN (RF-12), hacer un aumento masivo que deje las etiquetas en cola (RF-13) e imprimir etiquetas de góndola de 80 mm con precio por kg y /100 g (RF-15, 11.1). Hay que fijar la fuente, el formato de la consulta, la caché, los límites de la llamada externa y el esquema de la cola, porque el maestro solo dice "API de códigos de barras" y no define columnas ni motivos.

Los hosts de Open Food Facts no respondieron desde el entorno de desarrollo al investigar (`01b-api-ean.md`): el formato de respuesta sale de la documentación oficial, sin captura en vivo. Queda pendiente verificar una respuesta real antes de depender de ella en la PC del local.

## Opciones

### Fuente de códigos (RF-12)
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Open Food Facts (sin clave, ODbL) | gratis, sin clave, cobertura global | cobertura argentina baja; exige atribución |
| B. Open Food Facts + UPCitemdb de respaldo | más cobertura | segundo proveedor, otra política de límites, más superficie externa |
| C. Proveedor pago | datos más completos | costo y clave, fuera del espíritu offline-first |

**Elegida: A.** El Dueño eligió solo Open Food Facts (1). Sin cobertura, el alta sigue con campos vacíos.

### Caché y "no encontrado"
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. `CACHE_EAN` sin vencimiento; "no encontrado" vence a 30 días; errores no se cachean | evita repetir consultas; un producto nuevo en OFF aparece al mes | un dato encontrado puede quedar viejo (no se actualiza solo) |
| B. Todo vence a 30 días | datos frescos | más consultas, más riesgo de límite |
| C. Guardar también los errores | menos llamadas en corte de red | un corte de internet quedaría "grabado" como no encontrado |

**Elegida: A.** Un EAN encontrado no vence (el nombre rara vez cambia y el Dueño puede editarlo). Los errores de red o límite nunca se guardan.

## Decisión

### Open Food Facts (adaptador `catalogo/adaptadores/openfoodfacts`)
- Mundo (`world.openfoodfacts.org`) y endpoint v2 `GET /api/v2/product/{ean}.json?fields=code,product_name,product_name_es,brands,quantity`. Solo viaja el EAN y la lista de campos. La base URL es configurable por constructor (las pruebas usan `httptest`).
- `User-Agent: POS-Almacen/<versión>`, genérico: sin contacto, nombre del comercio, CUIT ni IP propia (sin dependencias nuevas: `net/http`).
- Timeout: 3 s en el backend (contexto con deadline y `http.Client{Timeout: 3s}`), 4 s en el frontend (`AbortSignal`, para que la respuesta del backend llegue antes de que la pantalla se rinda). Un solo intento, sin reintento.
- Tope de 15 consultas por minuto en memoria (la doc de OFF fija 15/min por IP para lecturas de producto); una consulta a la vez (mutex). Si se pasa el tope, responde `sin_conexion` sin llamar.
- Límite de respuesta: se leen como máximo 256 KiB (`io.LimitReader`); el resto no se lee.
- Redirecciones: solo `https` y el mismo host, máximo 2 saltos; cualquier otra redirección es `sin_conexion`.
- Clasificación: 200 con `status: 1` y nombre → `encontrado`; 404, `status: 0` o sin nombre → `no_encontrado`; 429, 503, timeout o red caída → `sin_conexion`.
- Limpieza de campos (cada campo): UTF-8 inválido o U+FFFD fuera; tabulaciones, saltos y U+0085/U+2028/U+2029 pasan a espacio; controles C0/C1, DEL y formato Unicode (bidi, ancho cero, BOM, U+00AD) fuera; recorte a 100 runas. El nombre sale de `product_name_es` o, si falta, `product_name`; a la cantidad se le suma `quantity` si no viene en el nombre.
- Logs: solo el EAN y el resultado.
- Atribución ODbL: cuando el dato vino de OFF, el alta muestra el texto "Datos de Open Food Facts" (en la caja y en `#/productos`). No se descargan imágenes (CC BY-SA).
- `POS_EAN` (`shared/config`): `openfoodfacts` (defecto), `falso` (mapa fijo de pruebas) o `apagado` (siempre `sin_conexion`). Un valor inválido no arranca el servidor. `make dev-backend` y el e2e fijan `POS_EAN=falso`; `TestSinEANReal` impide que las pruebas automáticas usen la red.

### Caché (`0010_etiquetas_ean.sql`, tabla `cache_ean`)
- Columnas como 7.2: `codigo` PK, `fuente`, `respuesta_json`, `consultado_en`. `respuesta_json` guarda solo los campos pedidos, ≤ 16 KiB, con `CHECK json_valid`.
- "No encontrado" se guarda como `{"encontrado":false}` y vence a 30 días. Lo encontrado no vence. Errores (`sin_conexion`, `no_consultable`) no se guardan.
- Si la fila no entra en 16 KiB, se loguea y se responde sin cachear (la caché no frena el alta).
- Es una caché: admite upsert y no es tabla de registro.
- El servicio consulta primero el producto existente (`existe_producto`, sin red), después la caché y por último el puerto.

### Aumento masivo (RF-13, RF-40)
- Selección: productos activos `NORMAL` (`precio_venta`) y `PESABLE` (`precio_kg`) que cumplen **todos** los filtros dados (categoría, rubro, marca sin distinguir mayúsculas, proveedor; al menos uno). No toca `PRECIO_LIBRE`, costo ni precio de pack (el pack se avisa en la vista previa). Solo aumentos positivos: pb de 1 a 1.000.000 o importe mayor a 0 y hasta `$100.000.000`. La baja se hace a mano (hueco 7).
- Cálculo en `catalogo/dominio` con `shared/dinero`: por %, `base + AplicarPorcentaje(base, pb)` al centavo (mitad lejos de cero), y después redondeo hacia arriba al múltiplo `redondeo_precio_multiplo_centavos`. Por `$`, `base + valor` sin redondeo (RF-40).
- Vista previa obligatoria: `PrevisualizarAumento` devuelve filas antes/después y una **huella** (sha256 del pedido, ids y precios actuales). `AplicarAumento(pedido, huella)` recalcula dentro de una transacción; si la huella cambió, responde 409 `vista_previa_vencida` (también evita un doble envío). Sin filas que cambien, 409 `nada_para_aumentar`.
- Un error en un solo producto (desborde, validación) hace rollback de **todo el lote** y responde 409 con el nombre del producto.
- Por cada producto: historial con origen `AUMENTO_MASIVO`, auditoría `PRECIO_CAMBIADO` (sin PIN) con `lote` = huella en `detalle_json`, y una etiqueta `AUMENTO_MASIVO`.
- Pedido de la API: `POST /api/catalogo/aumento/previsualizar` y `POST /api/catalogo/aumento` con `{filtro, tipo: PORCENTAJE|IMPORTE, valor_pb|valor_centavos, huella}`.

### Costo + margen (decisión del Dueño, opcional)
- `PrecioDesdeCosto(costo, margen_pb)` = `costo + AplicarPorcentaje(costo, margen_pb)`, redondeado hacia arriba al múltiplo. **El margen es un recargo sobre el costo** (decisión del Dueño). Ejemplo con múltiplo de $50: costo $800 y margen de 3.000 pb (30 %) → $800 + $240 = $1.040 → $1.050.
- `POST /api/catalogo/precio-sugerido` con `{costo_centavos, categoria_id}`; exige costo > 0 y categoría. El precio se puede editar después y se guarda tal cual.

### Cola de etiquetas (`COLA_ETIQUETA`)
- Columnas de 7.2 (`producto_id`, `motivo`, `estado`, `impresa_en`) más `created_at` y `updated_at` (ver Consecuencias).
- Motivos: `AUMENTO_MASIVO`, `PRECIO_MANUAL` (cambio manual de PRECIO o PRECIO_KG, decisión 5), `MANUAL` (encolado a mano desde la cola). El alta no encola. `IMPORTACION`, `COMPRA` y `BOLETA_IA` no encolan. `PRECIO_LIBRE` no encola (no tiene precio).
- Una sola `PENDIENTE` por producto: índice único parcial `(producto_id) WHERE estado='PENDIENTE'` y un trigger `BEFORE INSERT` que rechaza un segundo insert. Si ya hay una pendiente, el encolado actualiza el motivo.
- Estados: `PENDIENTE` → `IMPRESA` o `DESCARTADA`; ambos finales. `impresa_en` es obligatorio si y solo si `IMPRESA`. `id`, `producto_id` y `created_at` no cambian (trigger). No hay DELETE (trigger).
- No toca los estados de 7.4 (venta, intento de cobro, comprobante).
- No usa outbox: la cola ya es el reintento (hueco 13).

### Impresión de la etiqueta (RF-15, 11.1)
- Composición en `hardware/dominio/etiqueta.go` (`ComponerEtiqueta(DatosEtiqueta, columnas) []Linea`). Un corte por etiqueta. Nombre en negrita (2 líneas como máximo), precio con doble alto y doble ancho, en `PESABLE` `$ x/kg` grande y `$ y/100 g` (`precio_kg/10`, mitad lejos de cero), código de barras del primer EAN-13 o EAN-8 **de unidad** válido (sin EAN no hay barra), y `Precio al dd/mm/aaaa` en Buenos Aires. PC858, columnas 42 o 48.
- Puerto `ImpresoraEtiquetas` en `catalogo/servicio`; adaptador `catalogo/adaptadores/impresora` sobre `hardware/servicio`. `catalogo` no importa `hardware`.
- `ImprimirEtiquetas(ids)` lee las PENDIENTE, arma los datos con el precio y la fecha de ese momento, llama a la impresora **fuera de toda transacción** y marca `IMPRESA` con una transacción corta solo si se escribió todo. Una falla deja la etiqueta `PENDIENTE` y corta la tanda. Un mutex evita dos tandas a la vez.
- Sin ventana corta (ADR 0018): la cola es el reintento.

### API y pantallas
- `GET /api/catalogo/ean/{codigo}` → `{estado, nombre, marca, cantidad, fuente, desde_cache, producto_id}`; `estado` ∈ `encontrado | no_encontrado | sin_conexion | no_consultable | existe_producto`.
- `GET /api/productos/{id}/codigos`; `GET /api/productos` suma `texto`, `rubro_id`, `marca`, `proveedor_id` (filtros combinables; `texto` = contiene en nombre, referencia o marca, o código exacto).
- `GET /api/etiquetas` (sin `estado` = PENDIENTE), `POST /api/etiquetas` con `{producto_id | codigo}`, `POST /api/etiquetas/{id}/descartar`, `POST /api/etiquetas/imprimir` con `{ids}`.
- Pantalla `#/productos` (pestañas Productos, Categorías y rubros, Aumento, Etiquetas): gestión, sin modos de caja. `Alt+E` (modo Escaneo, sin cobro abierto) abre `ModalEtiquetas`, que usa el modo de campo de código: la lectura agrega el producto a la cola. Enter imprime las tildadas, Supr descarta solo con el campo vacío, Esc o `Alt+V` cierran. `config/atajos.json` ya tenía `Alt+E` (sin cambios).
- La caja: `ModalProductoRapido` consulta el EAN al abrir y al leer; si el usuario ya escribió algo, no lo pisa.

## Consecuencias
- Cambios en `CLAUDE.md`: sí (`POS_EAN` y Open Food Facts en Stack, Comandos, Hardware y Pruebas). Se regenera con `python3 scripts/agentes/generar.py`. No se agregan dependencias ni versiones.
- **Columnas extra en `cola_etiqueta`:** `created_at` y `updated_at` no están en 7.2. Se agregan por la convención de las migraciones previas (orden de la cola y fecha de descarte). Están en `0010_etiquetas_ean.sql`, la migración de esta tarea. No cambian el significado de 7.2. Propuesta 0012 para incorporarlas al maestro.
- **Comentario de la migración 0010 inexacto:** dice que "sin `recursive_triggers` no dispara el trigger de DELETE". La conexión de escritura de la app tiene `recursive_triggers(ON)` (`shared/db/base.go`), así que en la app sí dispara. El trigger `BEFORE INSERT` que rechaza el `REPLACE` se mantiene como defensa para conexiones sin ese pragma (por ejemplo, una consola de SQLite; `reemplazo_test.go` lo verifica). La migración 0010 no se edita (ya aplicada en el registro de cambios: solo hacia adelante).
- **Deuda conocida:** los filtros `marca` y `texto` de la lista de productos distinguen mayúsculas solo en ASCII (SQLite no tiene una función Unicode propia); el aumento masivo usa `EqualFold`, que sí compara Ñ y acentos. Por eso el aumento nunca incluye menos productos que la lista; puede incluir más. Queda para una tarea futura de catálogo.
- Riesgo: una etiqueta puede salir a medias por falla de la impresora y quedar `PENDIENTE` (se reimprime; riesgo aceptado).
- Lote grande en la conexión única de escritura: medir con 2.000 productos (objetivo < 2 s); queda por medir. Si no alcanza, partir por categoría.
- Atribución de OFF en la caja: solo texto en el modal, sin prueba e2e (la prueba unitaria cubre la lógica). Aceptado.
- Pendiente de verificación: una respuesta real de Open Food Facts con red (`POS_EAN=openfoodfacts`). El fixture se armó con la forma documentada.

## Cómo se revierte
- Poner `POS_EAN=apagado`: no se consulta la red y el alta sigue con campos vacíos. No hace falta tocar código.
- Quitar el cableado de `catalogo/adaptadores/openfoodfacts` y el puerto `ConsultorEAN` de `main.go` (vuelve a no haber consulta). La caché y la cola quedan como tablas sin uso (no se borran: solo agregado).
- Las etiquetas encoladas se descartan con `Supr` o `POST /api/etiquetas/{id}/descartar`. El aumento masivo no se deshace solo: se corrige con otro aumento (historial y auditoría quedan como registro).
