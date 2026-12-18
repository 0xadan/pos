# Plan — T-PC6-21 Modelos de etiqueta del Dueño

Estado: **borrador** · Riesgo: **alto** (migración nueva) · Modo: frontend (backend + pantalla)

## Resumen (lo que ve el Dueño)
En Productos › Más › «Modelos de etiqueta» sube un SVG hecho afuera; el sistema lo revisa (marcas, ancho 576, sin scripts ni enlaces) y le dice por qué no lo acepta. Ve el modelo con un producto real, imprime una prueba, lo marca predeterminado o lo elimina (la clásica no). En «Imprimir N etiquetas» (Alt+E y Productos) elige el modelo; los pesables solo ven los modelos con precio por kilo y por 100 g. Si un modelo falla, sale la clásica. Se prueba con CP-76 (impresora falsa, golden).

## Decisiones (huecos del análisis, opción conservadora; van al ADR)
- D1 Cola: se reusa `cola_etiqueta` **sin columnas nuevas**. No se guarda el PNG: una pendiente se rasteriza de nuevo con el precio de ese momento (ADR 0021: la cola imprime precio actual). Desvío del hueco 1 a): menos migración, el reintento ya es la cola.
- D2 Rasteriza la pantalla al imprimir (ADR 0068); el backend valida PNG (576 × `alto_px` exacto, ≤ 1 MiB) y manda `GS v 0`. Respaldo: la pantalla imprime con la ruta clásica lo que no pudo rasterizar.
- D3 Letras: Liberation Sans/Serif y genéricas (`sans-serif`, `serif`); otra letra se acepta con aviso y sale en Liberation Sans.
- D4 Sin PIN ni `LOG_AUDITORIA` (igual que carteles, ADR 0068); todas las rutas de modelos, solo Dueño (403 `sin_permiso`). El Cajero imprime siempre la clásica (rutas de hoy sin cambios).
- D5 Eliminar = baja lógica (`activo=0`, final). La clásica (svg NULL) no se da de baja. Sin DELETE. Los modelos no se editan: para cambiar uno se sube otro.
- D6 Topes: SVG ≤ 256 KiB, ≤ 2000 elementos, profundidad ≤ 32; ≤ 20 modelos activos subidos; nombre 1..60, único entre activos.
- D7 Alto: sale del `viewBox="0 0 576 H"`, H entero 1..4000 → `alto_px`. Clásica: `alto_px` NULL (no tiene alto fijo; 7.2 dice int: desvío anotado en el ADR).
- D8 Marca sin dato (`{{antes}}` sin precio anterior, `{{precio_kilo}}` en no pesable) queda vacía.
- D9 Un solo predeterminado (puede ser la clásica, que es el inicial). Eliminar el predeterminado lo pasa a la clásica. En un lote, los pesables con un modelo sin kilo/100 g salen con la clásica, con aviso.
- D10 Un modelo por impresión (se elige al imprimir), no por fila.
- D11 Ubicación: Productos › Más (junto a Sinónimos), no Configuración: Configuración pide PIN en cada cambio y acá no hay PIN (D4).
- D12 La pantalla muestra el SVG solo como imagen (`<img>`/canvas desde Blob), nunca insertado en el DOM ni con `{@html}`.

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
| `backend/internal/catalogo/servicio/modelos_etiqueta.go` (+ test) | N | Subir, listar, ver, baja, predeterminar; `DatosEtiquetas(ids)`, `DatosEtiquetaProducto(id)`; `ImprimirConModelo`; `ImprimirPrueba` (ventana 10 s por huella en memoria) |
| `backend/internal/catalogo/servicio/servicio.go` | M | Puerto `ImpresoraEtiquetas` suma `ImprimirImagen(ctx, *raster.Mapa) error` |
| `backend/internal/catalogo/adaptadores/impresora/etiquetas.go` (+ test) | M | Adapta `ImprimirImagen` |
| `backend/internal/hardware/servicio/etiquetas.go` (+ test) | M | `ImprimirEtiquetaImagen`: `ImpresoImagen` + un `Enviar`, sin pulso |
| `backend/internal/catalogo/adaptadores/http/modelos_etiqueta.go` (+ test), `rutas.go` | N/M | Rutas del contrato; `MaxBytesReader` por ruta |
| `backend/internal/shared/permisos/rutas.go` (+ test) | M | Rutas nuevas en `Vedadas` |
| `testdata/escpos/etiqueta-modelo.bin` + `backend/internal/catalogo/servicio/testdata/modelo-*.svg` | N | Golden y SVG de prueba (válido, sin precio, con href, pesable) |
| **Tanda 3 — pantalla** | | |
| `frontend/src/lib/modelosEtiquetaApi.ts` (+ test) | N | Cliente y tipos del contrato |
| `frontend/src/lib/etiquetaModelo.ts` (+ test) | N | Puro: escapar XML, partir nombre (medidor inyectado: achica hasta 70 % y después 2 renglones; el precio solo se achica), barras EAN-13 en el recuadro (reusa `cartelesEan.ts`), letra fuera de lista → Liberation Sans |
| `frontend/src/lib/etiquetaModeloRaster.ts` | N | `DOMParser` + completar marcas + `fontFacesParaSvg` + `rasterizarSvg`/`aplanarYUmbral`/`pngGris1Bit` (reusa carteles) |
| `frontend/src/components/productos/ModelosEtiqueta.svelte` | N | Lista, subir archivo, motivos de rechazo y avisos, predeterminar, eliminar |
| `frontend/src/components/productos/VistaModeloEtiqueta.svelte` | N | Vista previa con producto real (buscador) e «Imprimir prueba» |
| `frontend/src/components/productos/SelectorModeloEtiqueta.svelte` | N | Selector al imprimir (solo Dueño); pesables filtrados |
| `frontend/src/components/ModalEtiquetas.svelte`, `productos/ModalEtiquetas.svelte`, `productos/ColaEtiquetas.svelte` | M | Selector + imprimir con modelo y respaldo clásico |
| `frontend/src/views/Productos.svelte`, `frontend/src/lib/gestion.ts` | M | Ruta `#/productos/modelos-etiqueta` en «Más» |
| `frontend/e2e/etiquetas-modelos.spec.ts` | N | Flujo CP-76 |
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
- Frontend: sin lienzo. Artboards a imitar: `Etiquetas`/`EtiquetasCartelesEtiquetas` (modal y pie), `CartelImprimir` y `GaleriaModelos` (selector), `Sinonimos` (página de «Más»), `ProductoFoto` (subir archivo), `EtiquetaGondola` (vista previa). Boceto del `disenador` (estilo Almacén) aprobado antes de programar. Sin teclas nuevas: Alt+E y Enter siguen igual; el selector se usa con flechas o mouse. Ayuda `H` sin cambios.

## Contrato de la API
Todas: solo Dueño (Cajero: 403 `sin_permiso` «Esto lo hace el Dueño.»), sin PIN. Errores `{ "codigo", "mensaje" }`.
| Ruta | Pide | Devuelve | Errores |
| :--- | :--- | :--- | :--- |
| `GET /api/etiquetas/modelos` | — | `{modelos:[{id,nombre,clasica,alto_px,para_pesables,predeterminado}]}` (activos, la clásica primero) | — |
| `GET /api/etiquetas/modelos/{id}` | — | modelo + `svg` (null en la clásica) | 404 `no_existe` «Ese modelo no existe.» |
| `POST /api/etiquetas/modelos` | `{nombre, svg}` (≤ 300 KiB el cuerpo) | 201 `{modelo, avisos:[…]}` | 413 `modelo_muy_grande` «El archivo pesa más de 256 KB.» · 400 `datos_invalidos` «Poné un nombre de hasta 60 letras.» · 400 `svg_invalido` «Ese archivo no es un SVG que se pueda leer.» · 400 `svg_ancho` «El modelo tiene que medir 576 de ancho.» · 400 `svg_alto` «El alto tiene que ir de 1 a 4000.» · 400 `svg_sin_nombre` «Le falta la marca {{nombre}}.» · 400 `svg_sin_precio` «Le falta la marca {{precio}}.» · 400 `svg_marca_desconocida` «La marca {{x}} no existe.» · 400 `svg_no_permitido` «Tiene <script>: no se permiten scripts, estilos ni imágenes.» · 400 `svg_enlace` «Tiene un enlace (href o url): no se permiten.» · 400 `svg_atributo` «Usa el atributo X, que no se permite.» · 400 `svg_color` «Usa el color X: solo blanco y negro.» · 400 `svg_codigo_barras` «El recuadro codigo_barras tiene que ser un rectángulo dentro del modelo.» · 400 `svg_muy_complejo` «Tiene demasiados elementos.» · 409 `modelo_repetido` «Ya hay un modelo con ese nombre.» · 409 `modelos_tope` «Ya hay 20 modelos. Eliminá alguno.» |
| `POST /api/etiquetas/modelos/{id}/predeterminado` | — | modelo (idempotente) | 404 `no_existe` · 409 `modelo_de_baja` «Ese modelo ya se eliminó.» |
| `POST /api/etiquetas/modelos/{id}/baja` | — | modelo (idempotente) | 404 `no_existe` · 409 `modelo_clasico` «La etiqueta clásica no se puede eliminar.» |
| `GET /api/etiquetas/datos?ids=1,2` | ids de la cola, 1..20 | `{etiquetas:[{etiqueta_id,producto_id,pesable,codigo_barras,textos:{nombre,precio,precio_kilo,precio_100g,antes,fecha},precio_centavos,version}]}` (sin las no pendientes) | 400 `datos_invalidos` «Elegí de 1 a 20 etiquetas.» · 409 `etiqueta_sin_precio` (existente) |
| `GET /api/productos/{id}/etiqueta` | — | lo mismo sin `etiqueta_id` | 404 `no_existe` · 409 `etiqueta_sin_precio` |
| `POST /api/etiquetas/imprimir-modelo` | `{modelo_id, etiquetas:[{id, version, png (base64)}]}` 1..20, PNG ≤ 1 MiB, cuerpo ≤ 28 MiB | `{impresas:[ids], fallida_id, mensaje}` (forma de `/imprimir`) | 404 `no_existe` · 409 `modelo_de_baja` · 400 `modelo_clasico` «La clásica se imprime sin imagen.» · 409 `modelo_no_sirve_pesable` «Ese modelo no tiene precio por kilo: los pesables salen con la clásica.» · 409 `etiqueta_desactualizada` «Cambió el precio de X. Armá la etiqueta de nuevo.» · 400 `imagen_invalida` «La imagen no tiene el tamaño del modelo.» · 413 `imagen_muy_grande` |
| `POST /api/etiquetas/modelos/{id}/prueba` | `{producto_id, version, png}` | `{impresa:true, repetida:bool}` (misma huella < 10 s: no reimprime) | los de arriba · 200 con `{impresa:false, mensaje}` si falla la impresora |
- Rutas de hoy (`/api/etiquetas`, `/imprimir`, `/descartar`) sin cambios; el Cajero sigue con la clásica.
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
| HTTP: códigos, 403 al Cajero, 413, `Vedadas` completo | integración | CP-76 | `http/modelos_etiqueta_test.go`, `permisos` |
| `etiquetaModelo.test.ts` (escape, partir nombre, barras, letras) y `modelosEtiquetaApi.test.ts` | Vitest | RF-15 | `frontend/src/lib/` |
| Subir válido y ver vista previa; subir sin precio y con href → motivo; pesable no ofrece el modelo; clásica sin «Eliminar»; imprimir con modelo vacía la cola | Playwright | CP-76 | `e2e/etiquetas-modelos.spec.ts` |

## Verificación
- `make test-frontend` por tanda de pantalla; al cierre `make test`, `make lint` y e2e de las specs afectadas (`specs_afectadas.py`; toca Alt+E de la caja).
- Manual del Dueño: subir un SVG de Claude Design, ver la vista previa, imprimir prueba.
- [Persona] (avisar, no marcada en el plan): primera impresión real en papel.

## Decisiones
- ADR `NNNN-modelos-etiqueta.md` (borrador): Contexto propuesta 0051. Decisión D1–D12, lista blanca, topes, contrato y que se extiende el camino de ADR 0068 a etiquetas sin cola de imágenes. Consecuencias: `CLAUDE.md` Hardware («`GS v 0` para carteles y etiquetas con modelo»), `alto_px` NULL en la clásica (desvío de 7.2), sin PIN. Cómo se revierte: dar de baja los modelos (queda la clásica).
- Propuestas al maestro: ninguna (7.2 y RF-15 ya en v3.14; el desvío de `alto_px` NULL queda en el ADR y, si el revisor lo pide, propuesta menor).
- Dependencias nuevas: ninguna.
- Carriles: reservar migración y ADR (`reservar.py`) al aprobar. Zonas: `pantalla-etiquetas`, `pantalla-productos` y `caja` (Alt+E). `configuracion` no se toca (D11).

## Revisores previstos
revisor-alcance, verificador, revisor-datos, revisor-seguridad, revisor-pruebas (riesgo alto), revisor-dinero (textos de pesables), revisor-caja, disenador.

## Fuera de alcance
- Editor de modelos, etiquetas desde el celular (T-AND1-02), modelos para el Cajero, guardar el PNG en la cola, carteles.

## Riesgos
- El navegador (Tauri/Mint y, después, el celular) rasteriza distinto: Playwright compara el PNG; papel real con el Dueño.
- SVG hostil: lista blanca estricta, sin DOM (solo `<img>`), topes de bytes, elementos y profundidad.
- Precio que cambia entre datos e impresión: versión revisada justo antes de cada `Enviar`.
- Pantalla grande y sin lienzo: si el boceto no cabe en una sesión, partir la tanda 3 (propuesta al orquestador).
- Descartado: tabla `cola_etiqueta_imagen` (duplica la cola); PIN (inconsistente con carteles); Go dibuja la imagen (dependencias nuevas, ADR 0068).

## Ajustes por el abogado del diablo (ronda 1)
- A1 Validador: rechaza comentarios, CDATA y toda codificación que no sea UTF-8; se guarda y sirve el SVG **re-serializado desde el árbol validado**, no los bytes subidos. Caso nuevo en `TestValidarSVGModelo` (marca partida por comentario/CDATA).
- A2 Backend rechaza con `imagen_invalida` un PNG sin un mínimo de píxeles negros (en blanco); la pantalla cae a la clásica. Prueba.
- A3 Bajo `muEtiq`, antes de cada `Enviar`, se relee `estado='PENDIENTE'`; `/imprimir` y `/imprimir-modelo` comparten el candado. Prueba con dos pedidos concurrentes. La pantalla no cae a la clásica tras un timeout del pedido con modelo sin volver a consultar la cola.
- A4 Los `text` de `{{precio}}`, `{{precio_kilo}}`, `{{precio_100g}}` exigen fill negro, `font-size` mínimo (≥ 8), x/y dentro del viewBox y sin `transform` en ellos ni en sus ancestros.
- A5 El 403 del Cajero sale antes de leer el cuerpo; `image.DecodeConfig` (576 × `alto_px` exacto) antes de `raster.Decodificar`; base64 decodificado por etiqueta.
- A6 `font-family` solo `[A-Za-z0-9 ,-]`; el `<style>`/`@font-face` lo genera solo la pantalla con nombres de lista fija, nunca copia el valor del modelo.
- A7 Reemplazo de marcas en una sola pasada por nodo de texto (`textContent`); caso con producto llamado `{{precio}}` en `etiquetaModelo.test.ts`.
