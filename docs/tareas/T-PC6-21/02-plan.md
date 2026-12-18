# Plan — T-PC6-21 Modelos de etiqueta del Dueño

Estado: **borrador** · Riesgo: **alto** (migración nueva) · Modo: frontend (backend + pantalla)

## Resumen (lo que ve el Dueño)
En el modal de etiquetas (Alt+E y Productos) hay un selector «Modelo» y, solo para el Dueño, el botón «Modelos». Ahí sube un SVG hecho afuera: antes de guardar, el sistema lo revisa (marcas, ancho 576, sin scripts ni enlaces), le muestra «Qué trae», cómo sale con un producto real y le deja imprimir una prueba; si no lo acepta, le dice por qué. También prueba, marca «Usar siempre este modelo» o elimina (la clásica no) y vuelve con «Volver a las etiquetas». El Cajero ve el selector e imprime con cualquier modelo activo; no sube, prueba, predetermina ni elimina. Con un fiambre tildado, un modelo sin precio por kilo y cada 100 g vuelve a la clásica con aviso. Si un modelo falla, sale la clásica. Se prueba con CP-76 (impresora falsa, golden).

## Decisiones (huecos del análisis, opción conservadora; van al ADR)
- D1 Cola: se reusa `cola_etiqueta` **sin columnas nuevas**. No se guarda el PNG: una pendiente se rasteriza de nuevo con el precio de ese momento (ADR 0021: la cola imprime precio actual). Desvío del hueco 1 a): menos migración, el reintento ya es la cola.
- D2 Rasteriza la pantalla al imprimir (ADR 0068); el backend valida PNG (576 × `alto_px` exacto, ≤ 1 MiB) y manda `GS v 0`. Respaldo: la pantalla imprime con la ruta clásica lo que no pudo rasterizar.
- D3 Letras: Liberation Sans/Serif y genéricas (`sans-serif`, `serif`); otra letra se acepta con aviso y sale en Liberation Sans.
- D4 Sin PIN ni `LOG_AUDITORIA` (igual que carteles, ADR 0068). Cajero (`Permitidas`): listar y ver modelos, `GET /api/etiquetas/datos` e `imprimir-modelo`; el selector se le muestra. Solo Dueño (`Vedadas`, 403 `sin_permiso`): subir, validar, eliminar, predeterminar, probar (las dos rutas) y `GET /api/productos/{id}/etiqueta` (solo lo usa «Probar»); el botón «Modelos» no se le muestra al Cajero.
- D5 Eliminar = baja lógica (`activo=0`, final). La clásica (svg NULL) no se da de baja. Sin DELETE. Los modelos no se editan: para cambiar uno se sube otro.
- D6 Topes: SVG ≤ 256 KiB, ≤ 2000 elementos, profundidad ≤ 32; ≤ 20 modelos activos subidos; nombre 1..60, único entre activos.
- D7 Alto: sale del `viewBox="0 0 576 H"`, H entero 1..4000 → `alto_px`. Clásica: `alto_px` NULL (no tiene alto fijo; 7.2 dice int: desvío anotado en el ADR).
- D8 Marca sin dato (`{{antes}}` sin precio anterior, `{{precio_kilo}}` en no pesable) queda vacía.
- D9 Un solo predeterminado (puede ser la clásica, que es el inicial); el selector arranca en él. Eliminar el predeterminado lo pasa a la clásica. El selector lista todos los activos y marca «No sirve para fiambres»; si hay un pesable tildado y el modelo elegido no sirve, la pantalla vuelve el selector a la clásica para todo el lote, con el aviso del boceto (`EtiquetasModeloPesableCambia`). El backend igual rechaza un pesable con un modelo que no sirve (409).
- D10 Un modelo por impresión (se elige al imprimir), no por fila.
- D11 Ubicación: modales que se abren con «Modelos» desde el modal de etiquetas (Alt+E de la caja y el de Productos) y vuelven con «Volver a las etiquetas». Sin ruta ni entrada en Productos › Más.
- D12 La pantalla muestra el SVG solo como imagen (`<img>`/canvas desde Blob), nunca insertado en el DOM ni con `{@html}`.
- D13 Validar antes de guardar: `POST /api/etiquetas/modelos/validar` (sin guardar) alimenta «Qué trae» y la vista previa; la prueba impresa acepta un SVG aún no guardado (validado en el servidor). `marcas` y `tiene_codigo_barras` se derivan del SVG guardado al leerlo (sin columnas nuevas); la clásica informa todas las marcas salvo `antes` y con código de barras.
- Desvíos aceptados por el Dueño delegado (2026-12-18), a registrar en el ADR: D1 (sin columnas en `cola_etiqueta`), D4 (sin PIN ni auditoría), D5 (baja lógica) y `alto_px` NULL en la clásica.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| **Tanda 1 — dominio** | | |
| `backend/internal/catalogo/dominio/modelo_etiqueta.go` | N | `ModeloEtiqueta`, errores (códigos abajo), topes, `TextosEtiqueta` |
| `backend/internal/catalogo/dominio/svg_modelo.go` | N | `ValidarSVGModelo([]byte) (Analisis, error)`: lista blanca con `encoding/xml`; deriva `alto_px`, `para_pesables`, avisos |
| `backend/internal/catalogo/dominio/textos_etiqueta.go` | N | Textos de marcas con `dinero.FormatearPantalla` y `MultiplicarDividir` (100 g = kg/10, mitad lejos de cero, como la clásica); fecha BA `dd/mm/aaaa`; `VersionEtiqueta` (sha256, 16 hex) |
| `backend/internal/catalogo/dominio/{svg_modelo,textos_etiqueta}_test.go` | N | Tabla (abajo) |
| **Tanda 2 — integración** | | |
| `backend/migrations/NNNN_modelo_etiqueta.sql` (+ `modelo_etiqueta_test.go`) | N | Tabla, clásica sembrada, índices y triggers |
| `backend/internal/catalogo/adaptadores/sqlite/modelos_etiqueta.go` | N | Repo: insertar (cuenta tope en la tx), listar, leer, baja, predeterminar |
| `backend/internal/catalogo/servicio/modelos_etiqueta.go` (+ test) | N | Validar (sin guardar), subir, listar, ver (con `marcas` y `tiene_codigo_barras`), baja, predeterminar; `DatosEtiquetas(ids)`, `DatosEtiquetaProducto(id)`; `ImprimirConModelo`; `ImprimirPrueba` de un modelo guardado o de un SVG sin guardar (ventana 10 s por huella en memoria) |
| `backend/internal/catalogo/servicio/servicio.go` | M | Puerto `ImpresoraEtiquetas` suma `ImprimirImagen(ctx, *raster.Mapa) error` |
| `backend/internal/catalogo/adaptadores/impresora/etiquetas.go` (+ test) | M | Adapta `ImprimirImagen` |
| `backend/internal/hardware/servicio/etiquetas.go` (+ test) | M | `ImprimirEtiquetaImagen`: `ImpresoImagen` + un `Enviar`, sin pulso |
| `backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go` (+ test), `rutas.go` | N/M | Rutas del contrato; `MaxBytesReader` por ruta |
| `backend/internal/shared/permisos/rutas.go` (+ test) | M | Rutas nuevas en `Permitidas` (listar, ver, datos, imprimir-modelo) o `Vedadas` (el resto), según D4 |
| `testdata/escpos/etiqueta-modelo.bin` + `backend/internal/catalogo/servicio/testdata/modelo-*.svg` | N | Golden y SVG de prueba (válido, sin precio, con href, pesable) |
| **Tanda 3 — pantalla: selector** | | |
| `frontend/src/lib/modelosEtiquetaApi.ts` (+ test) | N | Cliente y tipos del contrato |
| `frontend/src/lib/etiquetaModelo.ts` (+ test) | N | Puro: escapar XML, partir nombre (medidor inyectado: achica hasta 70 % y después 2 renglones; el precio solo se achica), barras EAN-13 en el recuadro (reusa `cartelesEan.ts`), letra fuera de lista → Liberation Sans |
| `frontend/src/lib/etiquetaModeloRaster.ts` | N | `DOMParser` + completar marcas + `fontFacesParaSvg` + `rasterizarSvg`/`aplanarYUmbral`/`pngGris1Bit` (reusa carteles) |
| `frontend/src/components/productos/SelectorModeloEtiqueta.svelte` | N | Combobox «Modelo» (todos los roles; «No sirve para fiambres») y botón «Modelos» (solo Dueño) |
| `frontend/src/components/productos/ColaEtiquetas.svelte` | M | Selector, imprimir con modelo, vuelta a la clásica con pesable, respaldo clásico y aviso de falla |
| **Tanda 4 — pantalla: modelos** | | |
| `frontend/src/components/productos/VistaEtiquetaModelo.svelte` | N | Miniatura del modelo con un producto, como `<img>` |
| `frontend/src/components/productos/ModelosEtiqueta.svelte` | N | `EtiquetaModelos` (lista, vacío, cargando, error, tope, otro predeterminado) y «Volver a las etiquetas» |
| `frontend/src/components/productos/SubirModeloEtiqueta.svelte` | N | `EtiquetaModeloNuevo` (vacío, con archivo, errores, red): valida antes de guardar, «Qué trae», prueba sin guardar |
| `frontend/src/components/productos/ProbarModeloEtiqueta.svelte` | N | `EtiquetaModeloProbar*` y `EtiquetaModeloPrueba*`: elegir producto, «Usar siempre este modelo», imprimir prueba |
| `frontend/src/components/productos/EliminarModeloEtiqueta.svelte` | N | `EtiquetaModeloEliminar` |
| `frontend/src/components/ModalEtiquetas.svelte`, `productos/ModalEtiquetas.svelte` | M | Abren los modales de modelos desde «Modelos» y vuelven a la cola |
| `frontend/e2e/etiquetas-modelos.spec.ts` | N | Flujo CP-76 y los dos roles |
| `docs/decisiones/NNNN-modelos-etiqueta.md`, `CLAUDE.md`, `CHANGELOG.md` | N/M | ADR; Hardware: `GS v 0` también para etiquetas con modelo |

## Diseño
- Módulos: `catalogo` (dominio, servicio, sqlite, http, impresora) y `hardware/servicio`. `catalogo` no importa `hardware`; `shared/raster` sí (como `ofertas`). Sin cambios en `shared/dinero`.
- Puertos: `ImpresoraEtiquetas` (real: `hardware` → Epson; falso: `FakeImpresora` con bytes a archivo). Sin sistemas externos nuevos; todo offline.
- Datos, `NNNN_modelo_etiqueta.sql`: `modelo_etiqueta(id, nombre, svg, alto_px, para_pesables, predeterminado, activo, created_at, updated_at)` STRICT. CHECKs: `(svg IS NULL) = (alto_px IS NULL)`, `alto_px BETWEEN 1 AND 4000`, `length(CAST(svg AS BLOB)) <= 262144`, nombre 1..60, booleanos 0/1, `predeterminado = 0 OR activo = 1`, fechas con el GLOB de siempre. Índices únicos parciales: una sola fila `svg IS NULL`; un solo `predeterminado = 1`; `lower(nombre)` entre activos. Triggers: sin DELETE; `nombre`, `svg`, `alto_px`, `para_pesables`, `created_at` inmutables; `activo` 0→1 prohibido; la clásica no pasa a `activo=0`; respaldo del tope de 20 activos con svg (el servicio cuenta e inserta en la misma tx). Semilla: id 1 «Etiqueta clásica», svg NULL, `para_pesables=1`, `predeterminado=1`. Solo `INSERT`, nunca `REPLACE`. `cola_etiqueta` no cambia.
- Estados (7.4): ninguno. `cola_etiqueta` mantiene PENDIENTE → IMPRESA | DESCARTADA. Outbox: no.
- Validador (lista blanca, todo lo demás se rechaza):
  - Raíz `svg` en el espacio SVG, `viewBox="0 0 576 H"`; `width` ausente o 576/576px/576pt, `height` ausente o H.
  - Elementos: `svg g rect circle ellipse line polyline polygon path text tspan title desc`. Afuera: `script style image use a foreignObject defs` (y `clipPath`, `mask`, `pattern`, `filter`, gradientes, `animate*`).
  - Atributos: `id x y x1 y1 x2 y2 cx cy r rx ry width height d points transform fill stroke stroke-width stroke-linecap stroke-linejoin fill-rule font-family font-size font-weight font-style text-anchor dominant-baseline letter-spacing viewBox version xmlns data-ancho`. Afuera: `href`, `xlink:href`, `on*`, `style`, `class`, y cualquier otro espacio de nombres.
  - En valores: rechaza `url(`, `javascript:`, `data:`, `@import`, `expression(`, `&`. Rechaza DOCTYPE/ENTITY (`xml.Directive`) e instrucciones salvo la declaración XML.
  - Colores (`fill`, `stroke`): `none`, `black`, `white`, `#000`, `#fff`, `#000000`, `#ffffff`.
  - Marcas: solo en texto de `text`/`tspan`, exactamente las 6; una desconocida rechaza. `{{nombre}}` sola en su `text` (sin `tspan`), con `data-ancho` opcional (1..576; sin él, del `x` al borde según `text-anchor`). `{{nombre}}` y `{{precio}}` obligatorias. `para_pesables` = tiene `{{precio_kilo}}` y `{{precio_100g}}`.
  - `codigo_barras`: como mucho un `rect id="codigo_barras"` con x, y, width y height numéricos dentro del viewBox.
- Textos (Go): `nombre`; `precio` (pesable: por kg); `precio_kilo` y `precio_100g` (solo pesable); `antes` (cola: regla de `SinPrecioAnteriorSiNoCorresponde`; producto: anterior del historial si difiere); `fecha` (`precio_actualizado_en`, BA). `version` = sha256 de producto_id, tipo, textos y código de barras.
- Imprimir con modelo: valida todo antes de mandar nada (modelo activo, pendiente, pesable compatible, versión, PNG). Después, en orden, bajo `muEtiq`: vuelve a calcular la versión, decodifica (`raster.Decodificar` + semáforo `shared/imagen`), un `Enviar` fuera de tx y marca IMPRESA con `UPDATE … WHERE estado='PENDIENTE'`. Una falla corta la tanda (como la clásica). Doble clic: lo ya IMPRESO se saltea.
- Frontend: base, los artboards del Dueño en `../pos-rediseno/almacen/project` (`Etiquetas`, `EtiquetaModelos`, `EtiquetaModeloNuevo`, `EtiquetaModeloEliminar`) y los estados de `../pos-rediseno/bocetos/T-PC6-21/project` (`EtiquetasModelo*`, `EtiquetaModelos*`, `EtiquetaModeloNuevo*`, `EtiquetaModeloProbar*`, `EtiquetaModeloPrueba*`). Los textos de error salen del contrato (uno por código). Sin teclas nuevas: Alt+E, Esc y Enter siguen igual; el selector se usa con flechas o mouse. Ayuda `H` sin cambios.

## Contrato de la API
Sin PIN. Errores `{ "codigo", "mensaje" }`, un solo texto por código (los del boceto cuando hay; `«X»`/`N` se completan). Cajero en una ruta solo Dueño: 403 `sin_permiso` «Esto lo hace el Dueño.», antes de leer el cuerpo.
Modelo (`M`): `{id, nombre, clasica, alto_px, para_pesables, predeterminado, marcas:[…], tiene_codigo_barras}`; `marcas` ⊂ `nombre, precio, precio_kilo, precio_100g, antes, fecha`.

Errores del SVG (`validar`, subir y prueba sin guardar), todos 400 salvo el primero:
- 413 `modelo_muy_grande` «El archivo es muy pesado. Puede pesar hasta 256 KB.»
- `svg_invalido` «Este archivo no es un modelo. Tiene que ser un archivo SVG.»
- `svg_ancho` «El modelo mide N de ancho. Tiene que medir 576, que es el ancho del papel.» (sin ancho legible: «El modelo no dice su ancho. Tiene que medir 576, que es el ancho del papel.»)
- `svg_alto` «El alto del modelo tiene que ir de 1 a 4000.»
- `svg_sin_nombre` «A este modelo le falta el nombre del producto. Tiene que decir {{nombre}} donde va el nombre.»
- `svg_sin_precio` «A este modelo le falta el precio. Tiene que decir {{precio}} donde va el precio.»
- `svg_marca_desconocida` «La marca {{X}} no existe.»
- `svg_enlace` (`href`, `url(`, `<image>`) «El modelo trae un enlace o una imagen de afuera. Tiene que estar todo dentro del archivo: sacá el enlace y volvé a subirlo.»
- `svg_no_permitido` «El modelo trae X, que no se permite.» (scripts, estilos, `foreignObject`, `use`, comentarios, DOCTYPE)
- `svg_atributo` «El modelo usa el atributo X, que no se permite.»
- `svg_color` «El modelo usa el color X: solo blanco y negro.»
- `svg_precio_ilegible` (A4) «El precio del modelo tiene que ser negro, de tamaño 8 o más y quedar dentro de la etiqueta.»
- `svg_codigo_barras` «El recuadro codigo_barras tiene que ser un rectángulo dentro del modelo.»
- `svg_muy_complejo` «El modelo tiene demasiados elementos.»

| Ruta | Rol | Pide | Devuelve | Errores |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/etiquetas/modelos` | Cajero y Dueño | — | `{modelos:[M]}` (activos, la clásica primero) | — |
| `GET /api/etiquetas/modelos/{id}` | Cajero y Dueño | — | `M` + `svg` (null en la clásica) | 404 `no_existe` «Ese modelo no existe.» |
| `POST /api/etiquetas/modelos/validar` | Dueño | `{svg}` (cuerpo ≤ 300 KiB) | `{alto_px, para_pesables, marcas, tiene_codigo_barras, avisos:[…]}`; no guarda | errores del SVG |
| `POST /api/etiquetas/modelos` | Dueño | `{nombre, svg}` (≤ 300 KiB) | 201 `{modelo: M, avisos}` | errores del SVG · 400 `datos_invalidos` «Poné un nombre de hasta 60 letras.» · 409 `modelo_repetido` «Ya hay un modelo que se llama «X».» · 409 `modelos_tope` «Ya hay 20 modelos. Eliminá uno para subir otro.» |
| `POST /api/etiquetas/modelos/{id}/predeterminado` | Dueño | — | `M` (idempotente) | 404 `no_existe` · 409 `modelo_de_baja` «Ese modelo ya se eliminó.» |
| `POST /api/etiquetas/modelos/{id}/baja` | Dueño | — | `M` (idempotente) | 404 `no_existe` · 409 `modelo_clasico` «La etiqueta clásica no se puede eliminar.» |
| `GET /api/etiquetas/datos?ids=1,2` | Cajero y Dueño | ids de la cola, 1..20 | `{etiquetas:[{etiqueta_id,producto_id,pesable,codigo_barras,textos:{nombre,precio,precio_kilo,precio_100g,antes,fecha},precio_centavos,version}]}` (sin las no pendientes) | 400 `datos_invalidos` «Elegí de 1 a 20 etiquetas.» · 409 `etiqueta_sin_precio` (texto existente) |
| `GET /api/productos/{id}/etiqueta` | Dueño | — | lo mismo sin `etiqueta_id` | 404 `no_existe` «Ese producto no existe.» · 409 `etiqueta_sin_precio` |
| `POST /api/etiquetas/imprimir-modelo` | Cajero y Dueño | `{modelo_id, etiquetas:[{id, version, png (base64)}]}` 1..20, PNG ≤ 1 MiB, cuerpo ≤ 28 MiB | `{impresas:[ids], fallida_id, mensaje}` (forma de `/imprimir`) | 404 `no_existe` · 409 `modelo_de_baja` · 400 `modelo_clasico` «La clásica se imprime sin imagen.» · 409 `modelo_no_sirve_pesable` «Este modelo no sirve para fiambres. Le falta el precio por kilo y cada 100 g.» · 409 `etiqueta_desactualizada` «Cambió el precio de X. Armá la etiqueta de nuevo.» · 400 `imagen_invalida` «La imagen no tiene el tamaño del modelo.» · 413 `imagen_muy_grande` «La imagen pesa más de 1 MB.» |
| `POST /api/etiquetas/modelos/{id}/prueba` | Dueño | `{producto_id, version, png}` | `{impresa:true, repetida:bool}` (misma huella < 10 s: no reimprime) | 404 `no_existe` · 409 `modelo_de_baja` · 400 `modelo_clasico` · 409 `modelo_no_sirve_pesable` · 409 `etiqueta_desactualizada` · 400 `imagen_invalida` · 413 `imagen_muy_grande` · 200 `{impresa:false, mensaje:«La impresora no responde. La prueba no se imprimió.»}` |
| `POST /api/etiquetas/modelos/prueba` | Dueño | `{svg, producto_id, version, png}` (SVG sin guardar, validado igual que al subir; cuerpo ≤ 1,5 MiB) | igual que la anterior; huella = SVG re-serializado + producto + versión, misma ventana de 10 s | errores del SVG · los de la anterior salvo `no_existe`/`modelo_de_baja`/`modelo_clasico` |
- Mensajes solo de pantalla (sin código): «No se pudieron cargar los modelos.», «No se pudo guardar el modelo. Probá de nuevo.», «El modelo «X» no se pudo armar. Las etiquetas salieron con la clásica.», ««X» no sirve para fiambres. Con el jamón en la lista se imprime con «Clásica».» (nombre del pesable), «Desde ahora se usa «X».», «Salió la etiqueta de prueba.».
- Rutas de hoy (`/api/etiquetas`, `/imprimir`, `/descartar`) sin cambios.
- WebSocket: ninguno.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestValidarSVGModelo` (válido; sin `{{precio}}`; sin `{{nombre}}`; `href` externo y `xlink:href`; `url(`; `<script>`, `<style>`, `<image>`, `<foreignObject>`, `<use>`; `on*`; DOCTYPE/ENTITY; marca desconocida; ancho ≠ 576; alto 0 y 4001; color gris; tope de bytes y de elementos; `codigo_barras` fuera) | tabla | RF-15, CP-76 | `dominio/svg_modelo_test.go` |
| `TestValidarSVGModelo_ParaPesables` (con y sin kilo/100 g) y avisos de letra | tabla | CP-76 | ídem |
| `TestTextosEtiqueta` (unidad, pesable 100 g mitad lejos de cero, antes vacío, fecha BA, versión cambia con el precio) | tabla | RF-15 | `dominio/textos_etiqueta_test.go` |
| Migración: semilla, clásica sin baja ni DELETE, inmutables, un predeterminado, tope, sin REPLACE | integración | CP-76 | `migrations/modelo_etiqueta_test.go` |
| `TestModelos_SubirImprimirCP76`: válido se guarda e imprime con datos del producto (golden); los otros dos rechazados con motivo; clásica no se elimina | integración + golden | CP-76 | `servicio/modelos_etiqueta_test.go` |
| Pesable con modelo sin kilo → 409; versión vieja → 409; PNG de otro alto → 400; doble clic no reimprime; falla corta la tanda y deja PENDIENTE | integración | RF-15 | ídem |
| `TestValidar` (no guarda; devuelve alto, pesables, marcas, código de barras, avisos; mismos errores que subir) y GET con `marcas`/`tiene_codigo_barras` (clásica incluida) | integración | CP-76 | `servicio/modelos_etiqueta_test.go`, `http/…` |
| Prueba impresa: modelo guardado y SVG sin guardar (válido imprime; inválido da el código; misma huella < 10 s `repetida`; impresora caída `impresa:false`) | integración + golden | CP-76 | ídem |
| HTTP por ruta y por rol: Cajero 200 en listar, ver, datos e imprimir-modelo; 403 (antes de leer el cuerpo) en validar, subir, predeterminar, baja, las dos pruebas y `productos/{id}/etiqueta`; Dueño 200 en todas; 413; un solo texto por código; `Permitidas`/`Vedadas` completos | integración | CP-76 | `http/modelos_etiqueta_test.go`, `permisos` |
| `etiquetaModelo.test.ts` (escape, partir nombre, barras, letras) y `modelosEtiquetaApi.test.ts` | Vitest | RF-15 | `frontend/src/lib/` |
| Desde Alt+E, «Modelos» → subir válido (Qué trae y vista previa antes de guardar, prueba sin guardar) → guardar; sin precio y con href → motivo del boceto; clásica sin «Eliminar»; con un fiambre tildado el selector vuelve a la clásica; imprimir con modelo vacía la cola; «Volver a las etiquetas»; Cajero ve el selector sin «Modelos» e imprime con modelo | Playwright | CP-76 | `e2e/etiquetas-modelos.spec.ts` |

## Verificación
- `make test-frontend` por tanda de pantalla (3 y 4); al cierre `make test`, `make lint` y e2e de las specs afectadas (`specs_afectadas.py`; toca Alt+E de la caja).
- Manual del Dueño: subir un SVG de Claude Design, ver la vista previa, imprimir prueba.
- [Persona] (avisar, no marcada en el plan): primera impresión real en papel.

## Decisiones
- ADR `NNNN-modelos-etiqueta.md` (borrador): Contexto propuesta 0051. Decisión D1–D13, lista blanca, topes, contrato y que se extiende el camino de ADR 0068 a etiquetas sin cola de imágenes. Consecuencias: `CLAUDE.md` Hardware («`GS v 0` para carteles y etiquetas con modelo»); desvíos aceptados por el Dueño delegado: D1, D4 (sin PIN ni auditoría; el Cajero imprime con modelo), D5 y `alto_px` NULL en la clásica (7.2). Cómo se revierte: dar de baja los modelos (queda la clásica).
- Propuestas al maestro: ninguna (7.2 y RF-15 ya en v3.14; el desvío de `alto_px` NULL queda en el ADR, aceptado por el Dueño delegado).
- Dependencias nuevas: ninguna.
- Carriles: reservar migración y ADR (`reservar.py`) al aprobar. Zonas: `pantalla-etiquetas` y `caja` (Alt+E). `pantalla-productos` y `configuracion` no se tocan (D11: sin ruta ni entrada en Productos).

## Revisores previstos
revisor-alcance, verificador, revisor-datos, revisor-seguridad, revisor-pruebas (riesgo alto), revisor-dinero (textos de pesables), revisor-caja, disenador.

## Fuera de alcance
- Editor de modelos, etiquetas desde el celular (T-AND1-02), que el Cajero suba, pruebe o administre modelos, modelo por fila de la cola (D10), guardar el PNG en la cola, carteles.

## Riesgos
- El navegador (Tauri/Mint y, después, el celular) rasteriza distinto: Playwright compara el PNG; papel real con el Dueño.
- SVG hostil: lista blanca estricta, sin DOM (solo `<img>`), topes de bytes, elementos y profundidad.
- Precio que cambia entre datos e impresión: versión revisada justo antes de cada `Enviar`.
- Pantalla grande (selector + 4 modales con sus estados): partida en las tandas 3 y 4; si igual no cabe, se propone partir la tarea.
- El Cajero imprime con modelos del Dueño (D4): no puede subir ni cambiar ninguno; el SVG que recibe ya pasó la lista blanca y se muestra solo como imagen (D12).
- Descartado: tabla `cola_etiqueta_imagen` (duplica la cola); PIN (inconsistente con carteles); Go dibuja la imagen (dependencias nuevas, ADR 0068); página en Productos › Más (la UI del Dueño son modales desde etiquetas).

## Ajustes por el abogado del diablo (ronda 1)
- A1 Validador: rechaza comentarios, CDATA y toda codificación que no sea UTF-8; se guarda y sirve el SVG **re-serializado desde el árbol validado**, no los bytes subidos. Caso nuevo en `TestValidarSVGModelo` (marca partida por comentario/CDATA).
- A2 Backend rechaza con `imagen_invalida` un PNG sin un mínimo de píxeles negros (en blanco); la pantalla cae a la clásica. Prueba.
- A3 Bajo `muEtiq`, antes de cada `Enviar`, se relee `estado='PENDIENTE'`; `/imprimir` y `/imprimir-modelo` comparten el candado. Prueba con dos pedidos concurrentes. La pantalla no cae a la clásica tras un timeout del pedido con modelo sin volver a consultar la cola.
- A4 Los `text` de `{{precio}}`, `{{precio_kilo}}`, `{{precio_100g}}` exigen fill negro, `font-size` mínimo (≥ 8), x/y dentro del viewBox y sin `transform` en ellos ni en sus ancestros.
- A5 El 403 del Cajero en las rutas solo Dueño sale antes de leer el cuerpo; `image.DecodeConfig` (576 × `alto_px` exacto) antes de `raster.Decodificar`; base64 decodificado por etiqueta.
- A6 `font-family` solo `[A-Za-z0-9 ,-]`; el `<style>`/`@font-face` lo genera solo la pantalla con nombres de lista fija, nunca copia el valor del modelo.
- A7 Reemplazo de marcas en una sola pasada por nodo de texto (`textContent`); caso con producto llamado `{{precio}}` en `etiquetaModelo.test.ts`.
- Retoque de diseño al programar: la tarjeta «Clásica» dice «Sirve para fiambres» (no «Nombre, código de barras y precio»), también en gen.py (MOD) del boceto.
