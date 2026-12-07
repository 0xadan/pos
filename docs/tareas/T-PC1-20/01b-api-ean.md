### Investigación: Open Food Facts por EAN (T-PC1-20, RF-12)
Consulta: 2026-12-06. Los hosts openfoodfacts.org no respondieron desde esta red (timeout), así que NO hay captura en vivo: el fixture de abajo se armó con la forma documentada (sin verificar en vivo).

- Endpoint: `GET https://world.openfoodfacts.org/api/v2/product/{ean}.json?fields=code,product_name,product_name_es,brands,quantity,categories`. `fields` (separados por coma) limita la respuesta; sin él viene todo el producto (pesado). v2 figura como "deprecated pero soportado"; v3 (3.6, 2026-05-27) es la recomendada. Para RF-12 alcanza v2; dejar la URL base y la versión configurables.
- Campos útiles: `product_name` (idioma por defecto del producto), `product_name_es` (sufijo de idioma; no figura en la doc oficial consultada, es convención conocida), `brands` (texto con comas), `quantity` (texto libre, ej. "500 g"), `categories` (texto con comas). Todo puede faltar o venir vacío: preferir `product_name_es`, si no `product_name`.
- No existe: el changelog oficial dice que en lecturas de producto se devuelve HTTP 404 (antes 200). El cuerpo trae `"status":0,"status_verbose":"product not found","code":"<ean>"`. Existe: 200 con `"status":1,"status_verbose":"product found"`. Recomendación: tratar 404 o `status==0` como "no existe" (alta manual, no es error), y también `status==1` con `product` vacío o sin nombre.
- Límites (doc oficial de API): lecturas de producto 15/min por IP; búsquedas 10/min; pasarse puede banear la IP; límites globales devuelven 503. Para un POS alcanza (una consulta por alta manual), pero conviene: una consulta por EAN a la vez, sin reintento automático agresivo, caché del resultado en la base local.
- User-Agent: es obligatorio uno propio. Formato oficial: `AppName/Version (ContactEmail)`; la guía de escaneo muestra otro estilo (`App - Plataforma - Versión - URL`). Conflicto con la regla del proyecto: el formato pide un contacto, pero el POS no puede llevar datos del comercio ni del Dueño. Propuesta: `POS-Almacen/<version>` genérico, sin email. Si OFF exigiera contacto, el Dueño decide una casilla genérica del proyecto (no personal). Nunca enviar nombre, CUIT ni IP propia en la consulta; solo el EAN viaja.
- Timeouts: la doc no fija valores. Sugerencia propia: timeout total 5 s (contexto con deadline), un solo intento; si falla (timeout, 503, 429, sin internet) se sigue con alta manual sin bloquear la caja (offline primero). No usar reintento a ciegas.
- Dominio: existen subdominios por país (ej. `ar.openfoodfacts.org`) pero la doc de API solo documenta `world.openfoodfacts.org`; los datos son una única base global. Usar `world`. Con `ar` no hay ganancia comprobada y el 404 por país no está documentado.
- Licencia: base bajo ODbL; contenidos individuales bajo Database Contents License; imágenes bajo CC BY-SA. Atribución: mostrar "Datos de Open Food Facts" (o "(c) Open Food Facts contributors") con enlace a openfoodfacts.org / su página de copyright donde se muestren esos datos; share-alike aplica si se publica una base derivada. Uso interno de un POS (copiar nombre/marca a un producto propio) es de bajo riesgo, pero conviene: nota de atribución en la pantalla de alta cuando el dato vino de OFF y en la ayuda/acerca de. No descargar imágenes (CC BY-SA). Guía comunitaria, no asesoramiento legal.
- Diferencias con la skill / maestro: no hay skill de OFF; a confirmar si el maestro (RF-12) dice versión o dominio.
- Impacto: adaptador `ConsultaEAN` (puerto) con falso; lectura de `fields` mínimo; mapear nombre = `product_name_es`||`product_name`, marca, cantidad; no cargar categorías como rubro sin confirmar. Registrar solo EAN en logs.

Fixture mínimo (200, forma documentada; EAN ficticio):
```json
{"code":"7790000000017","product":{"code":"7790000000017","product_name":"Galletitas de agua","product_name_es":"Galletitas de agua","brands":"Marca Ejemplo","quantity":"300 g","categories":"Snacks, Galletitas"},"status":1,"status_verbose":"product found"}
```
No existe (HTTP 404): `{"code":"7790000000999","status":0,"status_verbose":"product not found"}`

Fuentes (consultadas 2026-12-06):
- [Introducción a la API (límites, UA)](https://openfoodfacts.github.io/openfoodfacts-server/api/)
- [Tutorial API (producto por código, fields, status)](https://openfoodfacts.github.io/openfoodfacts-server/api/tutorial-off-api/)
- [Scanning barcodes (UA, status 0)](https://openfoodfacts.github.io/openfoodfacts-server/api/tutorials/scanning-barcodes)
- [Changelog API (404 en producto inexistente)](https://openfoodfacts.github.io/documentation/docs/Product-Opener/api/ref-api-and-product-schema-change-log/)
- [Licencia y atribución](https://openfoodfacts.github.io/openfoodfacts-server/api/tutorials/license-be-on-the-legal-side) y [ODBL License (wiki)](https://wiki.openfoodfacts.org/ODBL_License)
- [API Fields (wiki, forma de status 0)](https://en.wiki.openfoodfacts.org/API_Fields)
