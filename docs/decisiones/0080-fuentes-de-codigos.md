# 0080 — Fuentes de códigos de barras: familia Open Food Facts con un pedido, Precios Claros y foto sugerida

- Estado: aceptada (Dueño, 2026-12-18, con la propuesta 0062: «sí, aplicá todo»). Cambia ADR 0021 en lo que se indica abajo.
- Tarea: T-DIS-22
- Requisitos: RF-12, CP-13 (sin cambios), RF-56 (camino de la foto), RN-21 (llaves con PIN), RNF-04.

## Contexto
El alta por código consultaba solo Open Food Facts de alimentos (API v2) y no ofrecía foto (ADR 0021). La investigación del 2026-12-18 sobre 17 códigos argentinos midió: familia Open Food Facts con un solo pedido, 13/17 con foto; Precios Claros, 10/17 con nombre, marca y presentación más prolijos y sin foto; UPCitemdb, 1/13; Mercado Libre, descartado por sus Términos.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Seguir solo con Open Food Facts v2 | Nada que cambiar | Sin limpieza, perfumería ni mascotas; sin foto |
| B. Cadena de fuentes en el servicio (familia OFF + Precios Claros), foto solo como sugerencia que baja el backend | Más aciertos; cada dato con su fuente; la pantalla no habla con terceros | Dos hosts más; Precios Claros no está documentada |
| C. Mostrar la foto remota directo en la pantalla | Menos código | Abre la CSP y la PC del local pide a terceros desde el navegador: descartada |
| D. UPCitemdb o Mercado Libre | — | Descartadas (aciertos y Términos); no se implementan |

## Decisión
Opción B.

1. **Qué reemplaza de ADR 0021.** «Solo Open Food Facts (mundo, API v2)» pasa a una lista de fuentes en orden, y «no se bajan imágenes» pasa a «se bajan solo cuando el Dueño lo pide». Lo demás de ADR 0021 sigue: solo viaja el código, `POS_EAN` (`openfoodfacts` = las fuentes reales, `falso`, `apagado`), caché en `CACHE_EAN`, sin conexión el alta sigue vacía.
2. **Orden y combinación** (`catalogo/servicio.ConsultarEAN`, `dominio.CombinarEAN`). Primero la familia Open Food Facts; a Precios Claros se le pregunta solo si hace falta: la primera no encontró el código o trajo un nombre pobre (vacío, menos de 6 letras o una sola palabra). Lo que ya está en la caché se usa siempre. El combinado toma nombre, marca y presentación de Precios Claros cuando existen y, si no, de la primera fuente que los tenga; la foto, de la primera fuente del orden que la traiga (hoy solo OFF). La respuesta dice de qué fuente vino cada dato (`fuentes.nombre|marca|cantidad`).
3. **Plazos.** Cada fuente, 3 s; toda la cadena, 5 s (`dominio.PlazoCadenaEAN`). Una fuente caída, lenta, apagada o con respuesta rara no frena el alta: se sigue con la otra o con los campos vacíos. La cadena no se corta si la pantalla deja de esperar (su corte sigue en 4 s, CP-13): lo que llegue queda en la caché.
4. **Open Food Facts universal.** `GET https://world.openfoodfacts.org/api/v3/product/{ean}?product_type=all&fields=code,product_type,product_name,product_name_es,brands,quantity,image_front_url,selected_images`. Responde 302 a la base que tiene el producto. Se siguen como máximo 2 saltos, solo https y solo a la lista cerrada de hosts de la API (abajo); cada salto cuenta en el tope de 15 pedidos por minuto. Respuesta de hasta 256 KiB.
5. **Precios Claros.** `GET https://d3e6htiiul5ek9.cloudfront.net/prod/producto?id_producto={ean}&lat=-34.6037&lng=-58.3816`. Se lee solo `producto{nombre, marca, presentacion}`; los precios por sucursal se ignoran. Un intento, sin redirecciones, 3 s, tope de 15 por minuto y respuesta de hasta 1 MiB (trae precios por sucursal).
6. **Coordenadas fijas.** `lat` y `lng` son constantes del código (`preciosclaros.Latitud`, `Longitud`): el centro de la Ciudad de Buenos Aires. Nunca son las del local ni salen de la configuración ni de datos del comercio.
7. **Solo viaja el código.** Antes de salir se valida que sea EAN-8 o EAN-13 con dígito verificador (`dominio.EsEANConsultable`); lo demás no se consulta. `User-Agent` genérico `POS-Almacen/<versión>`, sin `Referer`, sin cookies. En el registro va solo el código y la fuente.
8. **Caché** (sin migración). `cache_ean.respuesta_json` pasa a `{"v":2,"fuentes":{"<fuente>":{…}}}`, una entrada por fuente con su fecha; la columna `fuente` guarda los nombres unidos con «+». Una fila sin `v` es del formato viejo: sirve como entrada de la fuente de su columna, se vuelve a consultar y, si la consulta falla, sigue sirviendo. Las fallas no se guardan. Una fuente apagada no borra su entrada: simplemente no se usa.
9. **Foto sugerida.** La consulta del alta devuelve `foto_sugerida: {url, fuente, licencia, enlace}` o `null`. `url` es una ruta de este sistema (`/api/catalogo/ean/{codigo}/foto-sugerida`); la dirección remota no viaja a la pantalla y las rutas reciben el **código**, nunca una dirección: el servidor la saca de su caché y la vuelve a validar. Nada se descarga solo: la miniatura se pide cuando el Dueño ve la sugerencia y la foto se guarda cuando toca «Usar esta foto» (`POST /api/productos/{id}/foto/sugerida`, con el código del propio producto). En el alta, sin id todavía, se baja justo después de crear el producto.
10. **Descarga** (`openfoodfacts.Descargador`). Solo https, host de la lista cerrada de imágenes, sin usuario, consulta ni fragmento, extensión `.jpg`, `.jpeg` o `.png`, dirección de hasta 512 letras; no sigue ninguna redirección; tipo `image/jpeg` o `image/png`; hasta 2 MiB; 5 s; tope de 30 por minuto. Se guarda por el camino de una foto subida (RF-56: se decodifica y se vuelve a codificar, en `<POS_DIR_DATOS>/fotos/`).
11. **Atribución.** Queda en un archivo al lado de la foto (`<foto>.atribucion.json`: fuente, licencia y enlace a la ficha), sin columna nueva; no entra en el backup, igual que las fotos. La ficha la muestra debajo de la foto (`foto_atribucion`). Quitar el fondo la conserva; subir otra foto o quitarla la saca. La línea general («Datos y fotos de productos: Open Food Facts (ODbL, CC BY-SA) y Precios Claros.») va en Configuración › Precios y stock › «Códigos de barras», detrás del «?».
12. **Llaves.** `fuentes_codigos: {openfoodfacts, preciosclaros}` en `features.json`, opcional (si falta, las dos prendidas), editable con PIN y de efecto inmediato.
13. **Roles.** La consulta del código sigue abierta al Cajero (alta rápida). La miniatura y «Usar esta foto» son solo del Dueño (`permisos.Vedadas`).

## Hosts permitidos (lista cerrada, solo https)
| Uso | Hosts |
| :--- | :--- |
| Consulta de la familia Open Food Facts | `world.openfoodfacts.org`, `world.openbeautyfacts.org`, `world.openproductsfacts.org`, `world.openpetfoodfacts.org` |
| Consulta de Precios Claros | `d3e6htiiul5ek9.cloudfront.net` |
| Fotos (solo con «Usar esta foto» o al ver la sugerencia) | `images.openfoodfacts.org`, `images.openbeautyfacts.org`, `images.openproductsfacts.org`, `images.openpetfoodfacts.org` |

## Qué se verificó en vivo y qué sale de la documentación
- **Verificado el 2026-12-18** (investigación previa a la tarea, con respuestas reales): el pedido universal `product_type=all` responde 302 hacia una de las cuatro bases y ahí 200 con `product_type` y los campos `product_name`, `product_name_es`, `brands`, `quantity`, `image_front_url` (unos 400 px y 18 KB) y `selected_images.front.display.es` cuando existe; el límite documentado de 15 lecturas por minuto por IP; la ruta y la forma de `producto` en Precios Claros y que exige `lat` y `lng`.
- **Tomado de la documentación, sin verificar en vivo:** la forma exacta del sobre de la API v3 (`product` dentro del objeto, ausente o `status` de falla = no encontrado). Por eso el lector es tolerante: campos de otro tipo se ignoran y lo que no se entiende cuenta como no encontrado.
- **Sin verificar en vivo:** los cuatro hosts de imágenes (se armaron por la convención `images.<base>`). Si una base sirve sus fotos desde otro host, esa foto no se ofrece (la dirección no pasa la lista) y el alta sigue igual; ampliar la lista es un cambio de código con su prueba.
- Durante la tarea y en las pruebas no se consultó ninguna fuente real: solo `httptest` y adaptadores falsos.

## Desvíos respecto del pedido
- **Webp no se acepta** en la descarga: la biblioteca estándar no lo decodifica y la foto se vuelve a codificar como una subida. Sin dependencias nuevas.
- **Sin migración:** el formato de la caché se versiona dentro de `respuesta_json` y la atribución va en un archivo junto a la foto.
- **Una llave con dos casillas** en vez de dos llaves sueltas. La lista 10.5 del documento maestro no la nombra: queda para una propuesta (la tarea no edita el maestro).
- **El corte de la pantalla sigue en 4 s** (CP-13): la cadena del backend puede tardar 5 s, termina sola y guarda en la caché.

## Riesgos aceptados (propuesta 0062)
- Precios Claros no es una API documentada: puede cambiar o cerrarse sin aviso. El alta sigue con las otras fuentes y la llave la apaga.
- Las fotos de Open Food Facts son CC BY-SA 3.0: exigen atribución, que queda guardada y visible.

## Consecuencias
- `CLAUDE.md` («Stack», «Red» y «Pruebas automáticas») nombra los hosts nuevos.
- Ninguna prueba del backend escribe los hosts reales de corrido: la guarda de `cmd/server/sin_ean_real_test.go` cubre las cuatro bases y Precios Claros.
