# Plan — T-PC6-18 Carteles de ofertas con los modelos del Dueño

Estado: **borrador** (modo backend; F3 espera que se aplique la propuesta 0043 al maestro)

## Resumen (lo que ve el Dueño)
El backend calcula al centavo todo lo que dice un cartel (antes, precio, ahorro, % para abajo, «Llevás 3 y pagás…», precio por kilo o litro si el producto tiene contenido neto) y dice qué modelos del lienzo le sirven a cada oferta. La pantalla (T-PC5-03) dibuja el modelo y manda la imagen: si es para la Epson, sale como imagen por la cola de carteles (si la impresora no responde, queda en la cola para reintentar o descartar); si es A4, vuelve un PDF con 1, 2 o 4 carteles por hoja. El producto suma «contenido neto» opcional (g o ml). Se prueba con `make test`: partes de los cuatro tipos, golden ESC/POS, PDF validado y la impresora falsa.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/NNNN_carteles_contenido_neto.sql` (+ `_test.go`) | nuevo | `producto.contenido_milesimas`, `producto.unidad_contenido` y tabla `cola_cartel` |
| `backend/internal/catalogo/dominio/producto.go`, `adaptadores/sqlite/*`, `adaptadores/http/productos.go` | modif. | contenido neto: validar, guardar, exponer; campos **opcionales** en el cuerpo |
| `backend/internal/shared/raster/raster.go` | nuevo | PNG → mapa de 1 bit (`image/png`, umbral entero), con tamaño y peso máximos antes de decodificar |
| `backend/internal/ofertas/dominio/partes.go` | nuevo | `PartesCartel(o, ahora, zona)` y `Modelos(partes)`: pura, solo funciones de `shared/dinero` |
| `backend/internal/ofertas/dominio/presentacion.go` | nuevo | «500 g», «1,5 L» desde milésimas |
| `backend/internal/ofertas/adaptadores/catalogo/adaptador.go` | modif. | `ItemOferta` suma contenido, unidad y primer EAN-13/8 de unidad |
| `backend/internal/ofertas/servicio/carteles.go` | nuevo | partes por id, lote y vigentes; cola: encolar, imprimir, reintentar, descartar, listar; PDF |
| `backend/internal/ofertas/adaptadores/sqlite/cola_cartel.go` | nuevo | repositorio de `cola_cartel` |
| `backend/internal/ofertas/adaptadores/impresora/carteles.go` | nuevo | adaptador del puerto `ImpresoraCarteles` sobre `hwservicio.ImpresoraEtiquetas` |
| `backend/internal/ofertas/adaptadores/http/carteles.go` + `rutas.go` | nuevo/modif. | rutas del contrato |
| `backend/internal/hardware/dominio/imagen.go` | nuevo | `ImpresoImagen(r raster.Raster, copias)`: `ESC @`, `GS v 0` por franjas, avance y corte por copia, sin pulso |
| `backend/internal/hardware/servicio/etiquetas.go` | modif. | `ImprimirCartel(ctx, r, copias)`: una sola llamada a `Enviar` |
| `testdata/escpos/cartel-prueba.bin` | nuevo | golden de la imagen de prueba (generada en la prueba, sin PNG binario versionado) |
| `backend/internal/shared/pdf/documento.go`, `imagen.go`, `pdfprueba/validar.go` | modif./nuevo | `(*Pagina).Imagen` (XObject 1 bit, `FlateDecode` con `compress/zlib`); el validador revisa la imagen |
| `backend/internal/shared/permisos/rutas.go` | modif. | rutas nuevas vedadas al Cajero |
| `backend/cmd/server/main.go` | modif. | cableado de la cola de carteles y el adaptador de impresora |

## Diseño
- **Módulos:** `ofertas` (partes, cola, PDF), `catalogo` (contenido neto), `hardware` (ESC/POS), `shared/raster` y `shared/pdf` (puros). `ofertas/dominio` no importa `hardware` ni `raster`.
- **Puertos:** `ImpresoraCarteles` en `ofertas/servicio` (real: `hwservicio.ImpresoraEtiquetas` con `POS_IMPRESORA`; falso: `FakeImpresora` que escribe a `impresora-falsa.bin`). Sin red externa.
- **Partes (todo en centavos `int64`, milésimas y pb; cuentas con `ImporteLinea`, `MultiplicarDividir` y `ProporcionPB` de `shared/dinero`):** PRECIO: antes = precio normal vigente; CANTIDAD: antes = `ImporteLinea(normal, N×1000)`, cada una = `MultiplicarDividir(X,1,N)`; COMBO: antes = Σ `ImporteLinea(normal, cantidad)`; ahorro = antes − precio; % = `ProporcionPB(ahorro, antes)/100` (dos truncados: nunca de más). CRUZADA: sin precio, antes ni %; condición y descuento tal cual la oferta. Precio por unidad: con contenido, por kg o l = `MultiplicarDividir(precio, 1000, N×contenido)` y por 100 g/ml = `MultiplicarDividir(precio, 100, N×contenido)` (una sola división, mitad lejos de cero); pesable: por kg = precio, por 100 g = `MultiplicarDividir(precio,1,10)`. Sin contenido ni pesable: `null`.
- **Datos:** migración `NNNN_carteles_contenido_neto.sql` (provisoria 0050; la define `carril.sh integrar`):
  - `ALTER TABLE producto ADD COLUMN contenido_milesimas INTEGER CHECK (NULL o 1..1.000.000)` y `unidad_contenido TEXT CHECK (NULL o 'G','ML')` (nombres de 7.2 según 0043); triggers que exigen las dos o ninguna.
  - `cola_cartel` (STRICT, **requiere propuesta**: 7.2 no la tiene): `id`, `oferta_id` (NULL = lista), `descripcion` (≤ 120), `copias` 1..10, `alto_px` 1..4000, `huella` (sha256 hex del PNG), `imagen_png BLOB` (≤ 1 MiB), `estado` PENDIENTE→IMPRESA|DESCARTADA, `impresa_en`, `created_at`, `updated_at`. CHECK: `imagen_png` no nula ⇔ PENDIENTE (la imagen se vacía al pasar a final: la fila es el registro, la imagen no). Índice único `huella` WHERE PENDIENTE (dos clics = un cartel). Triggers como `cola_etiqueta`: sin DELETE, sin REPLACE, campos inmutables, finales.
- **Estados (7.4):** no toca venta, cobro ni comprobante. Ciclo de la cola igual al de `cola_etiqueta`.
- **Impresión e idempotencia:** encolar en una transacción; imprimir fuera de toda transacción con un candado de una tanda por vez; marcar IMPRESA con `UPDATE … WHERE estado='PENDIENTE'`. Falla (`ErrNoEnviado`/`ErrIncierto`) = queda PENDIENTE con aviso; una IMPRESA no se vuelve a imprimir. Sin ventana corta, sin pulso, nunca dentro de una venta.
- **ESC/POS:** `GS v 0 0`, 72 bytes por fila, franjas de 128 filas (constante); bit 1 = negro. PDF: DeviceGray 1 bit (bit 1 = blanco), un XObject por imagen; sin imágenes la salida queda byte a byte igual que hoy.
- **Outbox:** no aplica (no hay venta).
- **Frontend:** diferido (ver «Pantalla diferida»). Rutas viejas: `GET /api/ofertas/{id}/cartel.pdf` y `ArmarCartel` quedan sin cambios hasta que T-PC5-03 los deje de usar.

## Contrato de la API
Todas vedadas al Cajero (403 `sin_permiso`, como el resto de ofertas), sin PIN ni auditoría (ADR 0068: RN-21 no aplica). Errores en JSON `{codigo, mensaje}`.
| Ruta | Pide | Devuelve | Errores (código y mensaje al usuario) |
| :--- | :--- | :--- | :--- |
| `GET /api/ofertas/{id}/cartel` | — | 200 `Partes` (abajo), cualquier estado de la oferta | 400 `datos_invalidos` «El id no es válido.»; 404 `no_existe` «Esa oferta no existe.» |
| `GET /api/ofertas/carteles?ids=1,2,3` o `?vigentes=1` | hasta 20 ids; o las ACTIVA vigentes ahora, por vencimiento | 200 `{ "carteles": [Partes…], "total": n }` (`total` = cuántas había) | 400 `datos_invalidos` «Elegí entre 1 y 20 ofertas.» / «Pedí ids o vigentes, no los dos.»; 404 `no_existe` «La oferta 7 no existe.» |
| `POST /api/carteles/imprimir?copias=1&oferta_id=5` | cuerpo crudo `image/png`, 576 px de ancho exactos, alto 1..4000, ≤ 1 MiB; `copias` 1..10 (1 por defecto); `oferta_id` opcional (sin él, «Lista de ofertas») | 201 `Cartel` con `estado` `IMPRESA`, o `PENDIENTE` + `mensaje` «La impresora no responde. El cartel quedó en la cola.» | 400 `imagen_invalida` «La imagen no es un PNG válido.» / «El cartel para la Epson tiene que medir 576 puntos de ancho.» / «El cartel es demasiado largo.»; 413 `imagen_muy_grande` «La imagen pesa demasiado.»; 400 `datos_invalidos` «Las copias van de 1 a 10.»; 404 `no_existe`; 409 `cola_llena` «Hay 50 carteles en la cola. Imprimí o descartá alguno.» |
| `GET /api/carteles?estado=PENDIENTE` | `PENDIENTE` (por defecto), `IMPRESA` o `DESCARTADA` | 200 `[Cartel…]` por orden de alta | 400 `datos_invalidos` «Ese estado de cartel no existe.» |
| `POST /api/carteles/{id}/imprimir` | — | 200 `Cartel` (igual que arriba) | 404 `no_existe` «Ese cartel no existe.»; 409 `cartel_no_pendiente` «Ese cartel ya no está en la cola.» |
| `POST /api/carteles/{id}/descartar` | — | 204 | 404 / 409 iguales |
| `POST /api/carteles/pdf` | JSON `{ "por_hoja": 1\|2\|4, "imagenes_png": ["<base64>", …] }`, 1..20 imágenes, cada una ≤ 1 MiB, 300 dpi: 1 → 2480×3508 (vertical) o 3508×2480 (apaisada, se gira); 2 → 2480×1754; 4 → 1240×1754; cuerpo ≤ 28 MiB | 200 `application/pdf`, `attachment; filename="carteles.pdf"`; páginas A4 verticales, en orden, la última puede ir incompleta | 400 `datos_invalidos` «Elegí 1, 2 o 4 carteles por hoja.» / «Mandá entre 1 y 20 carteles.»; 400 `imagen_invalida` «El cartel 3 no mide lo que pide la hoja (2480 × 1754).»; 413 `imagen_muy_grande` |
- **`Partes`:** `oferta_id`, `tipo`, `titulo`, `banda` («OFERTA», «LLEVANDO N», «COMBO», «PROMO»), `comercio` (`nombre_fantasia`, `""` si falta), `productos: [{producto_id, nombre, cantidad_milesimas, pesable, presentacion (str|null), codigo_barras (str|null)}]`, `precio_centavos`, `antes_centavos`, `ahorro_centavos`, `porcentaje` (entero, para abajo), `cada_una_centavos`, `condicion` (str), `descuento_centavos`/`descuento_pb` (solo CRUZADA), `precio_unidad: {unidad "KG"|"L", por_unidad_centavos, por_100_centavos, llevando}`, `vigencia: {desde, hasta (UTC RFC 3339), dias, texto}`, `modelos: {vertical, horizontal, tira, a4}` (listas de ids). Lo que no aplica va `null`.
- **Modelos:** 80 mm vertical y horizontal: `precio_gigante`, `semana` (PRECIO/CANTIDAD/COMBO) + `estrella`, `antes_ahora`, `cinta` (solo con ahorro > 0 y % ≥ 1). Tira: `verduleria` (PRECIO), `dos_por_uno` (CANTIDAD), `combo` (COMBO). A4: `precio`, `porcentaje` (con % ≥ 1 o CRUZADA en %), `dos_por_uno` (CANTIDAD), `segunda_al_50` (CANTIDAD de 2 con ahorro = 50 % exacto del normal), `pesable` (producto pesable), `solo_hoy` (`dias` = 1), `fiambreria` (COMBO), `condicion` (CRUZADA). CRUZADA: nada en 80 mm ni tira.
- **`Cartel`:** `{id, oferta_id|null, descripcion, copias, alto_px, estado, impresa_en|null, created_at, mensaje?}` (nunca la imagen).
- **Producto:** `GET/POST/PUT /api/productos…` suman `contenido_milesimas` (int|null, 1 = 1 g o 1 ml) y `unidad_contenido` (`"G"|"ML"|null`). En POST y PUT son opcionales: ausentes en PUT = se conservan. Errores 400 `datos_invalidos`: «Cargá el contenido y su unidad, o ninguno.», «El contenido neto va solo en productos por unidad.», «El contenido neto no es válido.»
- **WebSocket:** ninguno.

## Pantalla diferida (solo en modo backend)
- T-PC5-03 (modal «Cartel», lote «Imprimir carteles» y «Lista de ofertas» desde Ofertas, carteles en `Alt+E`), ficha de producto con «Contenido neto». Molde SVG, letra OFL, conversión a 1 bit, vista previa y el aviso de CRUZADA salteadas son de la pantalla. F7 actualiza la entrada de T-PC5-03 en `FRONTEND-PENDIENTE.md` con este contrato.
- Para probar en pantalla: imprimir desde el modal, cola con reintento y descarte, PDF de 1/2/4, ficha con contenido neto. [Persona]: primera impresión real en la TM-T20II.

## Plan de pruebas
Pruebas primero en cada tanda; todas con SQLite temporal e impresora falsa.
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestPartesCartel_CuatroTipos` | tabla | RF-16: antes, ahorro, % para abajo (33,33 → 33), cada una, CRUZADA sin precio, ahorro ≤ 0 → nulos, % < 1 → nulo | `ofertas/dominio/partes_test.go` |
| `TestPartesCartel_PrecioPorUnidad` | tabla | sin contenido → `null`; 500 g, 1,5 L, llevando N; pesable; COMBO sin línea | ídem |
| `TestModelosPorTipo` | tabla | modelos de cada tipo y condición | ídem |
| `TestContenidoNeto_*` | tabla + integración | dominio, migración (CHECK y triggers), API (opcional, PUT conserva) | `catalogo/…`, `migrations/` |
| `TestRaster_*` | tabla | ancho ≠ 576 rechazado, alto y peso máximos, no-PNG, umbral, `DecodeConfig` antes de decodificar | `shared/raster/raster_test.go` |
| `TestImpresoImagen_Golden` | golden | `GS v 0` por franjas, copias, sin pulso | `hardware/dominio/imagen_test.go` |
| `TestPDFImagen_PorHoja` | integración | 1, 2, 4 por hoja y apaisada pasan `pdfprueba`; el stream descomprime a filas × ⌈ancho/8⌉ | `shared/pdf/imagen_test.go` |
| `TestColaCartel_*` | integración | encolar, falla → PENDIENTE, reintento, IMPRESA no repite, doble clic (huella), descartar, cola llena, imagen vaciada | `ofertas/servicio/carteles_test.go` |
| `TestCPNuevo0043_CartelCantidadPorLaCola` | integración HTTP | CP nuevo de 0043: oferta por cantidad → partes al centavo, % para abajo, imagen por la cola con `GS v 0` | `ofertas/adaptadores/http/carteles_test.go` |
| `TestRutasCarteles_*` | integración HTTP | contrato completo, errores y 403 al Cajero | ídem + `permisos/carteles_test.go` |

## Tandas (F3)
1. **Datos y partes:** migración, contenido neto en catálogo, `PartesCartel`/`Modelos`, adaptador de catálogo, `GET /api/ofertas/{id}/cartel` y `GET /api/ofertas/carteles`.
2. **Epson:** `shared/raster`, `ImpresoImagen` + golden, `ImprimirCartel`, cola de carteles y sus cuatro rutas, permisos, cableado en `main.go`.
3. **PDF:** imagen en `shared/pdf` y `pdfprueba`, `POST /api/carteles/pdf`.

## Verificación
- `make test`, `make lint`; `make test-e2e` **entera** (cambia la respuesta de `/api/productos`, que ya existía).
- Criterio manual: crear una oferta 3 × $2.500 de un producto de $1.000 con 500 g y pedir `GET /api/ofertas/{id}/cartel` (antes $3.000, ahorro $500, 16 %, $1.666,67 por kg); mandar un PNG de 576 px y ver la fila IMPRESA y los bytes en `impresora-falsa.bin`.
- [Persona]: primera impresión real del cartel en la TM-T20II (junto con T-PC5-03).

## Decisiones
Huecos de `01-analisis.md`, con la opción conservadora (propuesto al Dueño delegado):
1. Propuesta 0043 sin aplicar: se toma su texto; **F3 no empieza** hasta que el Dueño la aplique (marca [Bloquea]) (propuesto al Dueño delegado).
2. Rutas vedadas al Cajero, sin PIN ni auditoría (propuesto al Dueño delegado).
3. Tabla nueva `cola_cartel` con el ciclo de `cola_etiqueta`; la imagen se vacía al quedar final; tope 50 pendientes; doble envío = el mismo cartel (huella) (propuesto al Dueño delegado).
4. Imagen Epson: 576 px exactos, alto ≤ 4000, ≤ 1 MiB, cualquier PNG umbralizado a 1 bit (propuesto al Dueño delegado).
5. PDF a 300 dpi con tamaño exacto por hoja (2480×3508 o apaisada, 2480×1754, 1240×1754); hoja siempre vertical, sin márgenes propios (el molde trae los suyos) (propuesto al Dueño delegado).
6. Lote: hasta 20 ofertas por pedido y 10 copias; la pantalla imprime el lote cartel por cartel (propuesto al Dueño delegado).
7. «Lista de ofertas»: la arma la pantalla como imagen con `GET /api/ofertas/carteles?vigentes=1` y la manda por `/api/carteles/imprimir` sin `oferta_id` (propuesto al Dueño delegado).
8. Contenido neto: `contenido_milesimas` (1 = 1 g o 1 ml) con `G` o `ML`, las dos o ninguna, solo productos NORMAL (propuesto al Dueño delegado).
9. Pesable en CRUZADA: sin precio por kg, solo condición; COMBO tampoco lleva precio por kg (varios productos) (propuesto al Dueño delegado).
10. «Antes» con el precio vigente del producto al pedir el cartel (propuesto al Dueño delegado).
11. % < 1 o ahorro ≤ 0: no se muestra el % (y con ahorro ≤ 0 tampoco antes ni ahorro); se apagan los modelos que los necesitan (propuesto al Dueño delegado).
12. `cartel.pdf` y `ArmarCartel` no se tocan en esta tarea; se retiran con T-PC5-03 (propuesto al Dueño delegado).
- **ADR:** completar 0068 (cola, límites, franjas, tamaños A4) en F6; no hace falta número nuevo.
- **Propuesta al maestro:** nueva y corta para sumar `COLA_CARTEL` a 7.2 (reservar número con `reservar.py numero propuesta T-PC6-18`); el CP nuevo y RF-16 salen de 0043.
- **CLAUDE.md (F6):** Hardware: «`GS v 0` solo para los carteles de ofertas (ADR 0068); el QR de la factura sigue con `GS ( k`»; Stack: carteles como imagen con `image/png` y `compress/zlib`, sin dependencias nuevas. Revisar skills que digan que `GS v 0` no se implementa.
- **Dependencias nuevas:** ninguna (`image/png`, `compress/zlib`, `crypto/sha256`, `encoding/base64` de la biblioteca estándar).

## Carriles (§11)
- Números: migración provisoria (la pone `integrar`); propuesta a reservar; ADR 0068 ya existe.
- Zonas calientes de §11: **ninguna** (sin `frontend/`, sin cobro, sin `config/atajos.json`, sin cambios al plan). Archivos de cableado con choque aditivo: `cmd/server/main.go`, `shared/permisos/rutas.go`, `CLAUDE.md`, `CHANGELOG.md`. Sin `config/*.json` nuevo (límites como constantes).

## Riesgo y revisores previstos
**Riesgo: alto** (migración y cálculos de importes). revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pruebas, revisor-seguridad (cuerpos grandes en `cmd/server`, límites antes de decodificar).

## Fuera de alcance
- Molde, letra, conversión a imagen, vista previa, teclas (T-PC5-03). Escalera por cantidad y «Producto nuevo» (`docs/ideas.md`). Etiquetas de góndola como imagen (tarea aparte). Aplicar 0043 al maestro (Dueño).

## Riesgos
- La conversión a imagen depende del navegador; el backend solo valida tamaño (se prueba en T-PC5-03 y AND-1).
- Un PUT viejo de producto borraría el contenido: por eso los campos son opcionales y ausentes se conservan (prueba propia).
- Memoria con PDF de 20 hojas: se decodifica una imagen por vez y se guarda solo el mapa de 1 bit.
- Reintento tras `ErrIncierto` puede repetir papel (no plata); el aviso lo dice.
- Descartada: guardar la imagen en archivos aparte (consistencia archivo/fila); reusar `cola_etiqueta` (rompe «una pendiente por producto»).
