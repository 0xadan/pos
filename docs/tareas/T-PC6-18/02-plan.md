# Plan — T-PC6-18 Carteles de ofertas con los modelos del Dueño

Estado: **aprobado (Dueño delegado, 2.ª vuelta, 2026-12-16) con las precisiones de abajo**; F3 espera que el Dueño aplique la propuesta 0043 al maestro y decida la 0045

## Resumen (lo que ve el Dueño)
El backend calcula al centavo todo lo que dice un cartel (antes, precio, ahorro, % para abajo, «Llevás 3 y pagás…», precio por kilo o litro si el producto tiene contenido neto) y dice qué modelos del lienzo le sirven a cada oferta. La pantalla (T-PC5-03) dibuja el modelo y manda la imagen con la versión de los datos que usó: si la oferta cambió, el backend la rechaza. Para la Epson sale como imagen por la cola de carteles (si la impresora no responde, queda en la cola); para A4 vuelve un PDF con 1, 2 o 4 carteles por hoja. El producto suma «contenido neto» opcional (g o ml). Se prueba con `make test`: partes de los cuatro tipos, golden ESC/POS, PDF validado bit a bit y la impresora falsa.

## Cambios de la Parada 1
1. `Partes.version` (sha256 de importes, estado, vigencia y `updated_at` de la oferta, 16 hex); imprimir, reintentar y PDF la exigen y la recalculan: 409 `cartel_desactualizado`. `cola_cartel.version`.
2. `Partes.estado` y `vigente_ahora`; imprimir y PDF solo con ACTIVA no vencida (desde futuro sí): 409 `oferta_no_imprimible`. `dias` = duración en días locales; `solo_hoy` = `dias` 1 y vigente hoy.
3. `dos_por_uno` solo con N = 2 y precio = normal exacto.
4. Cola propia `cola_cartel` con versión (ADR 0068 se corrige en F6).
5. Un `Enviar` por copia; la impresora se cede entre copias.
6. Duplicados: misma huella PENDIENTE (mismas copias → 200 igual; otras → 409 `cartel_en_cola`); IMPRESA hace < 10 s → 200 sin reimprimir; `intento_en` antes de `Enviar` → `puede_haber_salido`.
7. Redondeos en funciones nuevas de `shared/dinero`; ninguna división de importes en `ofertas/dominio`.
8. `?vigentes=1` con tope 200 y `{carteles, total, truncada, salteadas}`; lote por ids, tope 20.
9. Pruebas que atrapan: PDF bit a bit con polaridad, PNG con alfa sobre blanco, 413 por `MaxBytesReader` por ruta.
10. Trigger de inmutabilidad acotado; tope 20 pendientes; contenido neto vedado a pesables también en la base.
11. Precio normal que baja después de imprimir: fuera de alcance (`docs/ideas.md`).
12. Sin `make test-e2e` por tarea (§12.2): el cambio de `/api/productos` es aditivo, con campos opcionales.

## Precisiones de la 2.ª vuelta (Dueño delegado, obligatorias; mandan sobre lo de arriba)
1. **e2e en F5:** `GET/POST/PUT /api/productos` ya existen y cambian su respuesta: corre `make test-e2e` entera en F5 (ORQUESTADOR §12.3, fila F5). Deja sin efecto el «sin e2e» de los cambios.
2. **Mensaje de `oferta_no_imprimible`:** «Esa oferta no está activa o ya venció.» (la oferta solo tiene BORRADOR, ACTIVA y FINALIZADA).
3. **409 del PDF:** pruebas con nombre `TestCartelesPDF_VersionVieja409` y `TestCartelesPDF_OfertaNoImprimible409`.
4. **Versión con los textos:** el hash de `version` suma nombre y presentación de cada producto (y el código de barras); `TestPartesCartel_VersionCambia` cubre el cambio de nombre.
5. **Número del CP:** al aplicarse la 0043, `TestCPNuevo0043_…` cita el `CP-XX` asignado en el maestro.
6. **Tope de 20 pendientes:** se cuenta y se inserta en la misma transacción de escritura del encolado (una sola conexión de escritura), con prueba de la 21.ª rechazada.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/NNNN_carteles_contenido_neto.sql` (+ `_test.go`) | nuevo | `producto.contenido_milesimas`, `producto.unidad_contenido`, triggers, tabla `cola_cartel` |
| `backend/internal/catalogo/dominio/producto.go`, `adaptadores/sqlite/*`, `adaptadores/http/productos.go` | modif. | contenido neto: validar, guardar, exponer; campos opcionales en el cuerpo |
| `backend/internal/shared/dinero/cartel.go` (+ `_test.go`) | nuevo | `PorcentajeHaciaAbajo`, `PrecioCadaUna`, `PrecioPorMedida` |
| `backend/internal/shared/raster/raster.go` | nuevo | PNG → mapa de 1 bit (`image/png`), alfa sobre blanco, límites antes de decodificar |
| `backend/internal/ofertas/dominio/partes.go`, `presentacion.go` | nuevo | `PartesCartel`, `Modelos`, `Version`; «500 g», «1,5 L» |
| `backend/internal/ofertas/adaptadores/catalogo/adaptador.go` | modif. | `ItemOferta` suma contenido, unidad y primer EAN-13/8 de unidad |
| `backend/internal/ofertas/servicio/carteles.go` | nuevo | partes, lote y vigentes; cola (encolar, imprimir, reintentar, descartar, listar); PDF |
| `backend/internal/ofertas/adaptadores/sqlite/cola_cartel.go` | nuevo | repositorio de `cola_cartel` |
| `backend/internal/ofertas/adaptadores/impresora/carteles.go` | nuevo | adaptador del puerto `ImpresoraCarteles` sobre `hwservicio.ImpresoraEtiquetas` |
| `backend/internal/ofertas/adaptadores/http/carteles.go` + `rutas.go` | nuevo/modif. | rutas del contrato, con `MaxBytesReader` propio por ruta |
| `backend/internal/hardware/dominio/imagen.go` | nuevo | `ImpresoImagen(r)`: `ESC @`, `GS v 0` por franjas, avance y corte; una copia, sin pulso |
| `backend/internal/hardware/servicio/etiquetas.go` | modif. | `ImprimirCartel(ctx, r)`: un `Enviar` (una copia) |
| `testdata/escpos/cartel-prueba.bin` | nuevo | golden (el PNG de prueba se genera en la prueba) |
| `backend/internal/shared/pdf/documento.go`, `imagen.go`, `pdfprueba/validar.go` | modif./nuevo | `(*Pagina).Imagen` (XObject 1 bit, `FlateDecode` con `compress/zlib`); el validador revisa la imagen |
| `backend/internal/shared/permisos/rutas.go`, `backend/cmd/server/main.go` | modif. | rutas vedadas al Cajero; cableado |

## Diseño
- **Módulos:** `ofertas` (partes, cola, PDF), `catalogo` (contenido neto), `hardware` (ESC/POS), `shared/dinero`, `shared/raster` y `shared/pdf` (puros). `ofertas/dominio` no importa `hardware` ni `raster`.
- **Puertos:** `ImpresoraCarteles` en `ofertas/servicio` (real: `hwservicio.ImpresoraEtiquetas` con `POS_IMPRESORA`; falso: `FakeImpresora`). Sin red externa.
- **Partes (centavos `int64`, milésimas, pb):** PRECIO: antes = precio normal vigente; CANTIDAD: antes = `ImporteLinea(normal, N×1000)`, cada una = `dinero.PrecioCadaUna(X, N)`; COMBO: antes = Σ `ImporteLinea(normal, cantidad)`; ahorro = antes − precio; % = `dinero.PorcentajeHaciaAbajo(ahorro, antes)` (33,99 % → 33). CRUZADA: sin precio, antes ni %; condición y descuento tal cual. Precio por unidad = `dinero.PrecioPorMedida(precio, N×contenido)` → por kg o l y por 100 g/ml, una sola división cada uno, mitad lejos de cero; pesable: por kg = precio, por 100 g = `PrecioPorMedida(precio, 1000)`. Sin contenido ni pesable: `null`. `ofertas/dominio` no divide importes por su cuenta.
- **Versión:** `Version(partes)` = sha256 de importes, ids de productos, estado, vigencia y `updated_at` de la oferta, en los primeros 16 hex. Lista: sha256 de las versiones de las vigentes en orden. Se recalcula al imprimir, al reintentar y al hacer el PDF.
- **Imprimible:** ACTIVA y `hasta` > ahora (desde futuro permitido). `dias` = días locales de Buenos Aires de `desde` a `hasta` inclusive; `solo_hoy` = `dias` 1 y `vigente_ahora`.
- **Datos:** migración `NNNN_carteles_contenido_neto.sql` (provisoria 0050; la define `carril.sh integrar`):
  - `producto.contenido_milesimas INTEGER CHECK (NULL o 1..1.000.000)` y `unidad_contenido TEXT CHECK (NULL, 'G' o 'ML')` (7.2 según 0043). Triggers BEFORE INSERT/UPDATE de `producto`: las dos o ninguna, y nada si `tipo` ≠ NORMAL.
  - `cola_cartel` (STRICT; propuesta **0045** la suma a 7.2): `id`, `oferta_id` (NULL = lista), `version` (16 hex), `descripcion` (≤ 120), `copias` 1..10, `alto_px` 1..4000, `huella` (sha256 hex del PNG), `imagen_png BLOB` (≤ 1 MiB), `estado` PENDIENTE→IMPRESA|DESCARTADA, `intento_en`, `impresa_en`, `created_at`, `updated_at`. CHECK `imagen_png` no nula ⇔ PENDIENTE (se vacía al cerrar). Índice único `huella` WHERE PENDIENTE. Triggers: sin DELETE ni REPLACE; un UPDATE solo cambia `estado`, `imagen_png` (a NULL), `impresa_en`, `intento_en` y `updated_at`; finales. Tope 20 PENDIENTE (≈ 20 MiB de peor caso en `pos.db`).
- **Estados (7.4):** no toca venta, cobro ni comprobante. Ciclo igual al de `cola_etiqueta`.
- **Impresión:** encolar en una transacción. Candado propio de la cola (un cartel por vez, solo entre carteles). Antes de cada copia: grabar `intento_en`; después `Enviar` de esa copia fuera de toda transacción. El candado del dispositivo vive en el adaptador (`usblp`, por `Enviar`): se toma y se suelta en cada copia, así el ticket o el pulso del outbox de una venta pasan entre copias y nunca esperan más de una copia. Al terminar todas: IMPRESA con `UPDATE … WHERE estado='PENDIENTE'` e imagen a NULL. Una falla corta las copias que faltan y deja PENDIENTE; `intento_en` lo marca `puede_haber_salido`. Sin reintento automático, sin ventana corta, sin pulso, nunca dentro de una venta.
- **ESC/POS:** `GS v 0 0`, 72 bytes por fila, franjas de 128 filas (constante); bit 1 = negro. **PDF:** DeviceGray 1 bit (bit 1 = blanco), un XObject por imagen; sin imágenes la salida queda byte a byte igual que hoy.
- **Outbox:** no aplica. **Frontend:** diferido. `GET /api/ofertas/{id}/cartel.pdf` y `ArmarCartel` no cambian.

## Contrato de la API
Todas vedadas al Cajero (403 `sin_permiso`), sin PIN ni auditoría (ADR 0068). Errores JSON `{codigo, mensaje}`. Comunes de imprimir, reintentar y PDF: 409 `cartel_desactualizado` «La oferta cambió. Armá el cartel de nuevo.»; 409 `oferta_no_imprimible` «Esa oferta no está activa o ya venció.».
| Ruta | Pide | Devuelve | Errores (código y mensaje) |
| :--- | :--- | :--- | :--- |
| `GET /api/ofertas/{id}/cartel` | — | 200 `Partes` (cualquier estado) | 400 `datos_invalidos` «El id no es válido.»; 404 `no_existe` «Esa oferta no existe.» |
| `GET /api/ofertas/carteles?ids=1,2,3` | 1..20 ids | 200 `{carteles, total, truncada:false, salteadas}` | 400 «Elegí entre 1 y 20 ofertas.» / «Pedí ids o vigentes, no los dos.»; 404 «La oferta 7 no existe.» |
| `GET /api/ofertas/carteles?vigentes=1` | — | 200 `{carteles (hasta 200, por vencimiento), total, truncada, salteadas, version}` | — |
| `POST /api/carteles/imprimir?copias=1&oferta_id=5&version=…` | cuerpo crudo `image/png`, 576 px de ancho exactos, alto 1..4000, ≤ 1 MiB; `copias` 1..10; `version` obligatoria (de la oferta, o de la lista si no hay `oferta_id`) | 201 `Cartel` IMPRESA, o PENDIENTE + `mensaje` «La impresora no responde. El cartel quedó en la cola.»; 200 `Cartel` existente si la huella está PENDIENTE con las mismas copias o quedó IMPRESA hace < 10 s (no reimprime) | 400 `imagen_invalida` «La imagen no es un PNG válido.» / «El cartel para la Epson tiene que medir 576 puntos de ancho.» / «El cartel es demasiado largo.»; 413 `imagen_muy_grande` «La imagen pesa demasiado.»; 400 `datos_invalidos` «Las copias van de 1 a 10.» / «Falta la versión del cartel.»; 404 `no_existe`; 409 `cartel_en_cola` «Ese cartel ya está en la cola.»; 409 `cola_llena` «Hay 20 carteles en la cola. Imprimí o descartá alguno.» |
| `GET /api/carteles?estado=PENDIENTE` | `PENDIENTE` (por defecto), `IMPRESA` o `DESCARTADA` | 200 `[Cartel…]` por orden de alta | 400 «Ese estado de cartel no existe.» |
| `POST /api/carteles/{id}/imprimir` | — (recalcula la versión) | 200 `Cartel` | 404 «Ese cartel no existe.»; 409 `cartel_no_pendiente` «Ese cartel ya no está en la cola.»; 409 `cartel_desactualizado` (solo se puede descartar) |
| `POST /api/carteles/{id}/descartar` | — | 204 | 404 / 409 `cartel_no_pendiente` |
| `POST /api/carteles/pdf` | JSON `{por_hoja: 1\|2\|4, imagenes: [{png: "<base64>", oferta_id: n\|null, version}]}`, 1..20, cada PNG ≤ 1 MiB a 300 dpi: 1 → 2480×3508 o 3508×2480 (se gira); 2 → 2480×1754; 4 → 1240×1754; cuerpo ≤ 28 MiB | 200 `application/pdf`, `attachment; filename="carteles.pdf"`, hojas A4 verticales | 400 «Elegí 1, 2 o 4 carteles por hoja.» / «Mandá entre 1 y 20 carteles.»; 400 `imagen_invalida` «El cartel 3 no mide lo que pide la hoja (2480 × 1754).»; 413 `imagen_muy_grande` |
- **`Partes`:** `oferta_id`, `version`, `tipo`, `estado`, `vigente_ahora`, `titulo`, `banda` («OFERTA», «LLEVANDO N», «COMBO», «PROMO»), `comercio`, `productos: [{producto_id, nombre, cantidad_milesimas, pesable, presentacion, codigo_barras}]`, `precio_centavos`, `antes_centavos`, `ahorro_centavos`, `porcentaje` (entero, para abajo), `cada_una_centavos`, `condicion`, `descuento_centavos`/`descuento_pb` (CRUZADA), `precio_unidad: {unidad "KG"|"L", por_unidad_centavos, por_100_centavos, llevando}`, `vigencia: {desde, hasta (UTC RFC 3339), dias, solo_hoy, texto}`, `modelos: {vertical, horizontal, tira, a4}`. Lo que no aplica va `null`.
- **Modelos:** 80 mm vertical y horizontal: `precio_gigante`, `semana` (PRECIO/CANTIDAD/COMBO) + `estrella`, `antes_ahora`, `cinta` (ahorro > 0 y % ≥ 1). Tira: `verduleria` (PRECIO), `dos_por_uno` (CANTIDAD con N = 2 y precio = normal exacto), `combo` (COMBO). A4: `precio`, `porcentaje` (% ≥ 1 o CRUZADA en %), `dos_por_uno` (misma regla), `segunda_al_50` (N = 2 y ahorro = 50 % exacto del normal), `pesable`, `solo_hoy`, `fiambreria` (COMBO), `condicion` (CRUZADA). CRUZADA: nada en 80 mm ni tira (cuenta en `salteadas`).
- **`Cartel`:** `{id, oferta_id|null, version, descripcion, copias, alto_px, estado, puede_haber_salido, impresa_en|null, created_at, mensaje?}` (nunca la imagen).
- **Producto:** `GET/POST/PUT /api/productos…` suman `contenido_milesimas` (int|null, 1 = 1 g o 1 ml) y `unidad_contenido` (`"G"|"ML"|null`); opcionales, ausentes en PUT = se conservan. 400 `datos_invalidos`: «Cargá el contenido y su unidad, o ninguno.», «El contenido neto va solo en productos por unidad.», «Sacá el contenido neto antes de pasarlo a pesable.», «El contenido neto no es válido.»
- **WebSocket:** ninguno.

## Pantalla diferida (solo en modo backend)
- T-PC5-03: modal «Cartel», lote «Imprimir carteles» y «Lista de ofertas», carteles en `Alt+E` (avisar si `puede_haber_salido` antes de reintentar; un desactualizado solo se descarta), ficha de producto con «Contenido neto». Molde, letra OFL, conversión a 1 bit y aviso de CRUZADA salteadas son de la pantalla.
- F7 anota en `FRONTEND-PENDIENTE.md`: este contrato; un clic después de impreso reimprime pasados 10 s; `cartel.pdf` y `ArmarCartel` se retiran con esa pantalla. [Persona]: primera impresión real en la TM-T20II.

## Plan de pruebas
Pruebas primero en cada tanda; SQLite temporal e impresora falsa.
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestPorcentajeHaciaAbajo`, `TestPrecioCadaUna`, `TestPrecioPorMedida` | tabla | 33,99 → 33; mitad lejos de cero; desborde | `shared/dinero/cartel_test.go` |
| `TestPartesCartel_CuatroTipos` | tabla | RF-16: antes, ahorro, %, cada una, CRUZADA, ahorro ≤ 0 y % < 1 → nulos | `ofertas/dominio/partes_test.go` |
| `TestPartesCartel_PrecioPorUnidad` | tabla | sin contenido → `null`; 500 g, 1,5 L, llevando N; pesable; COMBO sin línea | ídem |
| `TestPartesCartel_DiasYSoloHoy` | tabla | días locales en el borde de medianoche (UTC−3); `solo_hoy` solo vigente hoy | ídem |
| `TestPartesCartel_VersionCambia` | tabla | cambia con precio, estado, vigencia o `updated_at` | ídem |
| `TestModelosPorTipo` | tabla | todos los modelos; 3 × $2.500 sobre $1.000 sin `dos_por_uno`; 2 × normal sí | ídem |
| `TestContenidoNeto_*` | tabla + integración | dominio, migración (CHECK y triggers, pesable rechazado en la base), API (PUT conserva; pasar a pesable da 400) | `catalogo/…`, `migrations/` |
| `TestColaCartel_TriggerInmutable` | integración | solo cambian los cinco campos permitidos | `migrations/` |
| `TestRaster_*` | tabla | ancho ≠ 576, alto y peso, no-PNG, umbral, alfa con RGB 0 transparente → blanco, `DecodeConfig` antes | `shared/raster/raster_test.go` |
| `TestImpresoImagen_Golden` | golden | `GS v 0` por franjas, sin pulso | `hardware/dominio/imagen_test.go` |
| `TestPDFImagen_PorHoja` | integración | 1, 2, 4 y apaisada pasan `pdfprueba`; descomprime y compara bit a bit un patrón (1 = blanco) | `shared/pdf/imagen_test.go` |
| `TestColaCartel_TresCopiasTresEnvios` | integración | un `Enviar` por copia | `ofertas/servicio/carteles_test.go` |
| `TestColaCartel_FallaQuedaPendiente`, `_ReintentoNoRepiteImpresa`, `_Descartar`, `_ColaLlena20`, `_ImagenVaciadaAlCerrar` | integración | ciclo de la cola | ídem |
| `TestColaCartel_MismaHuellaMismasCopias`, `_MismaHuellaOtrasCopias409`, `_DobleClicImpresaMenos10s`, `_PuedeHaberSalido` | integración | duplicados e `intento_en` | ídem |
| `TestColaCartel_VersionVieja409`, `_ReintentoDesactualizado409`, `_OfertaNoImprimible409`, `_DesdeFuturoImprime` | integración | versión y estado | ídem |
| `TestCartelesVigentes_BordeHoraYZona`, `_ListaTope200Truncada`, `_LotePorIds`, `_Salteadas` | integración | lista y lote | ídem |
| `TestCPNuevo0043_CartelCantidadPorLaCola` | integración HTTP | CP nuevo de 0043: partes al centavo, % para abajo, imagen por la cola con `GS v 0` | `ofertas/adaptadores/http/carteles_test.go` |
| `TestRutasCarteles_*`, `TestCarteles_CuerpoGrande413` | integración HTTP | contrato, errores, 403 al Cajero; 413 sin leer el cuerpo entero (imprimir y PDF) | ídem + `permisos/carteles_test.go` |

## Tandas (F3)
1. **Datos y partes:** funciones de `shared/dinero`, migración, contenido neto, `PartesCartel`/`Modelos`/`Version`, adaptador de catálogo, `GET /api/ofertas/{id}/cartel` y `/api/ofertas/carteles`.
2. **Epson:** `shared/raster`, `ImpresoImagen` + golden, `ImprimirCartel`, cola de carteles y sus cuatro rutas, permisos, cableado.
3. **PDF:** imagen en `shared/pdf` y `pdfprueba`, `POST /api/carteles/pdf`.

## Verificación
- `make test`, `make lint` y `make test-e2e` entera (precisión 1: cambia la respuesta de `/api/productos`).
- Criterio manual: oferta 3 × $2.500 de un producto de $1.000 con 500 g → `GET /api/ofertas/{id}/cartel` (antes $3.000, ahorro $500, 16 %, $1.666,67 por kg); PNG de 576 px con esa `version` → fila IMPRESA y bytes en `impresora-falsa.bin`.

## Decisiones
Huecos de `01-analisis.md`, con la opción conservadora (aprobadas por el Dueño delegado en la Parada 1, con los cambios de arriba):
1. Propuesta 0043 sin aplicar: se toma su texto; F3 no empieza hasta que se aplique.
2. Rutas vedadas al Cajero, sin PIN ni auditoría.
3. Cola propia `cola_cartel`, mismo ciclo que `cola_etiqueta`, listada en `Alt+E`; versión, imagen vaciada al cerrar, tope 20, duplicados por huella.
4. Imagen Epson: 576 px exactos, alto ≤ 4000, ≤ 1 MiB, PNG umbralizado a 1 bit, alfa sobre blanco.
5. PDF a 300 dpi con tamaño exacto por hoja; hoja vertical; el molde trae sus márgenes.
6. Lote: hasta 20 ofertas y 10 copias; la pantalla imprime cartel por cartel.
7. «Lista de ofertas»: imagen de la pantalla con `?vigentes=1` (tope 200) por `/api/carteles/imprimir` sin `oferta_id`, con la versión de la lista.
8. Contenido neto: `contenido_milesimas` con `G` o `ML`, las dos o ninguna, solo NORMAL (dominio y base).
9. CRUZADA y COMBO sin precio por kg.
10. «Antes» con el precio vigente al pedir el cartel (la versión lo ata).
11. % < 1 o ahorro ≤ 0: sin %, y con ahorro ≤ 0 sin antes ni ahorro; se apagan los modelos que los necesitan.
12. `cartel.pdf` y `ArmarCartel` no se tocan; se retiran con T-PC5-03.
- **ADR (F6):** completar 0068 con cola, versión, límites, franjas, copias y tamaños A4, y cambiar «por la cola de etiquetas» por «cola propia `cola_cartel`, mismo ciclo, listada en `Alt+E`».
- **Propuesta:** 0045 (reservada; la escribe el Dueño delegado) suma `COLA_CARTEL` a 7.2. RF-16 y el CP nuevo salen de 0043.
- **CLAUDE.md (F6):** Hardware: «`GS v 0` solo para los carteles de ofertas (ADR 0068); el QR de la factura sigue con `GS ( k`»; Stack: carteles como imagen con `image/png` y `compress/zlib`. Revisar skills que digan que `GS v 0` no se implementa.
- **Dependencias nuevas:** ninguna (`image/png`, `compress/zlib`, `crypto/sha256`, `encoding/base64`).

## Carriles (§11)
- Números: migración provisoria (la pone `integrar`); propuesta 0045 reservada; ADR 0068 ya existe.
- Zonas calientes de §11: ninguna. Cableado con choque aditivo: `cmd/server/main.go`, `shared/permisos/rutas.go`, `CLAUDE.md`, `CHANGELOG.md`. Sin `config/*.json` nuevo.

## Riesgo y revisores previstos
**Riesgo: alto** (migración y redondeos en `shared/dinero`). revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pruebas, revisor-seguridad (cuerpos grandes en `cmd/server`, límites antes de decodificar).

## Fuera de alcance
- Molde, letra, conversión a imagen, vista previa y teclas (T-PC5-03). Escalera por cantidad y «Producto nuevo». Etiquetas de góndola como imagen. Aplicar 0043 al maestro.
- Un precio normal que baja después de imprimir no se controla en papel: a `docs/ideas.md` (aviso de carteles impresos cuando cambia el precio).

## Riesgos
- La conversión a imagen depende del navegador; el backend solo valida tamaño (se prueba en T-PC5-03 y AND-1).
- Un PUT viejo de producto borraría el contenido: campos opcionales y ausentes se conservan (prueba propia).
- Memoria con PDF de 20 hojas: una imagen decodificada por vez; se guarda solo el mapa de 1 bit.
- Reintento tras `puede_haber_salido` puede repetir papel (no plata); la pantalla avisa.
- Descartadas: imagen en archivos aparte (consistencia archivo/fila); reusar `cola_etiqueta` (rompe «una pendiente por producto»).
