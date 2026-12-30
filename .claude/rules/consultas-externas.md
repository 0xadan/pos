---
paths:
  - "backend/internal/compras_ia/**"
  - "backend/internal/**/adaptadores/{openfoodfacts,preciosclaros,supermercados,eancomun,mercadopago,gemini,wsaa,wsfe,google}/**"
  - "backend/internal/catalogo/servicio/{ean,foto,categorizacion}*.go"
  - "backend/internal/backups/adaptadores/**"
  - "backend/internal/ofertas/servicio/{combos,publicacion}*.go"
  - "backend/internal/pos/servicio/{limite_mp,poller_qr,seguidor_qr}.go"
  - "backend/internal/pagos/servicio/{transferencias,cobros_recibidos,facturas_cierre,mercadopago}.go"
  - "backend/cmd/server/*.go"
  - "config/ia.json"
---
# Consultas externas e IA

Se carga sola al leer o editar un archivo de este tema: qué sale a internet, cuándo y con qué datos. Índice de reglas: `docs/sistema/README.md`.

## Red: qué sale y cuándo

- **Red**: en la fase PC el backend escucha solo en `127.0.0.1`.
  - Tailscale (ADR 0142): el backend no sale a internet por esto. El servicio de Tailscale del sistema habla con sus servidores para la red y, con `tailscale serve`, para el certificado HTTPS de `<pc>.<red>.ts.net`. Funnel queda apagado y se rechaza en el backend.
  - Las consultas externas son las fuentes de códigos por EAN, que envían solo el código (ADR 0021, ADR 0080): la familia Open Food Facts (`world.openfoodfacts.org`, `world.openbeautyfacts.org`, `world.openproductsfacts.org` y `world.openpetfoodfacts.org`) y Precios Claros (`d3e6htiiul5ek9.cloudfront.net`, con el código y unas coordenadas fijas del centro de CABA, nunca las del local), solo al dar de alta un código que no está en la caché, o cuando el Dueño toca «Usar la foto sugerida» en un producto ya guardado (ADR 0095; la foto no se baja al buscar); Carrefour y Jumbo (`www.carrefour.com.ar`, `www.jumbo.com.ar`; fotos en `carrefourar.vteximg.com.br` y `jumboargentina.vteximg.com.br`), que reciben solo el código, en esos mismos momentos y, junto con Open Food Facts, cuando el Dueño toca «Buscar fotos que faltan» (ADR 0135); las fotos de Open Food Facts (`images.` + las mismas cuatro bases) solo cuando el Dueño ve la foto sugerida o toca «Usar esta foto»; y Mercado Pago (`api.mercadopago.com`) solo al conectar, verificar, listar o elegir la caja o terminal Point (`GET /terminals/v1/list`) de una cuenta de cobro (ADR 0029, ADR 0034), al crear, consultar, cancelar o devolver una orden de cobro QR o Point, de una venta o de una deuda con QR (`type: "point"`, ADR 0030, ADR 0034, ADR 0128), y a `GET /v1/payments/search` mientras hay una transferencia abierta en caja (ADR 0032; si el ticket es anterior, la primera búsqueda llega hasta que se creó, con tope de 12 h, ADR 0113) o una espera de transferencia en un cobro de cuenta (ADR 0102) o cada 30–60 s para las cuentas marcadas con `ver_cobros` en el poller de cobros recibidos (ADR 0033), y antes de facturar solo un cobro recibido o al pedir «Facturar» a mano, para ver si tiene devolución (ADR 0114).
  - En caja las consultas salen cada 2 s por cuenta solo mientras esa cuenta tiene un intento abierto; ambos pollers comparten la espera ante 429 (el `Retry-After` de Mercado Pago se acota a 2–120 s; sin encabezado, 4, 8, 16 y 30 s; ADR 0031) y el candado por cuenta, sin consultar antes (ADR 0031, ADR 0033, ADR 0034). La espera de transferencia del cobro de cuenta usa el mismo control (ADR 0102).
  - ARCA (WSAA, homologación o producción según `POS_ARCA`) solo al probar la conexión de un CUIT o al pedir un TA (ADR 0037).
  - WSFEv1 (`wswhomo` o `servicios1` según `POS_ARCA`) solo al facturar, consultar un comprobante o refrescar las condiciones IVA del receptor (`FEParamGetCondicionIvaReceptor`, como máximo una vez por día y después de emitir, nunca al abrir el cobro; ADR 0038, ADR 0041).
  - Google Drive (ADR 0051) solo al conectar (pedir el código y sondear hasta que se autoriza, en `oauth2.googleapis.com`), al refrescar el access token (`oauth2.googleapis.com`), al desconectar (revocar el token, `oauth2.googleapis.com`) y, en `www.googleapis.com`, al crear la carpeta «POS Backups», subir un backup o consultar una subida; la cola sube un backup por vez y nunca dentro de la transacción del cierre.
  - El access token de Drive y el de WSFEv1 viajan en el encabezado de autorización (el de WSFEv1 va en `<Auth>` del SOAP; el `refresh_token` de Drive va en el cuerpo de `/token` y `/revoke`, como exige Google); ningún token va en la URL ni en logs.
  - Gemini (`generativelanguage.googleapis.com`) recibe la foto de un producto solo cuando se pide «Quitar fondo» (RF-56, ADR 0053); la clave va únicamente en `x-goog-api-key`. Las fotos viven en `<POS_DIR_DATOS>/fotos/` y no entran en el backup.
  - Gemini (`generativelanguage.googleapis.com`) recibe también la consulta del Dueño al asistente y los resultados de sus funciones de lectura (lista blanca de ADR 0058), solo cuando el Dueño pregunta; los costos y márgenes van en esos resultados (RN-24 no los veda). La clave va únicamente en `x-goog-api-key`.
  - Gemini recibe títulos, productos, precios de venta y vigencia de las ofertas elegidas solo con «Proponer con IA» (ADR 0089): sin costos, sin reintento, `store:false`, clave en `x-goog-api-key`, dentro del cupo diario del asistente.
  - Gemini recibe los nombres de los productos de una idea de combo o venta cruzada solo al aceptarla, con la IA prendida (RF-85, ADR 0108): sin precios ni costos, `store:false`, clave en `x-goog-api-key`, un pedido por vez y dentro del cupo diario del asistente. Si falla, el título es la frase de la idea («A + B: llevá los dos y ahorrá»).
  - Gemini recibe, al armar una oferta desde una idea de combo (RF-85), solo los nombres de los productos, sin precios ni costos, dentro del cupo diario (propuesta 0097).
  - Gemini recibe nombre y marca de los productos (o de las filas del archivo de StarPOS) y los rubros y categorías solo cuando el Dueño pide sugerencias de categoría (RF-62).
  - Gemini también recibe la foto de una boleta solo con la acción explícita «Leer boleta» (RF-41, ADR 0057): una por vez, sin reintento, `store:false`, clave en `x-goog-api-key`, tope diario `boleta_lecturas_por_dia`. Las fotos viven en `<POS_DIR_DATOS>/boletas/` y no entran en el backup.
  - Gemini también recibe la foto de una boleta cuando el Dueño la adjunta al asistente y pide «cargala» (RF-83, ADR 0073): va solo al lector de boletas con esquema, nunca al asistente que conversa, y cuenta en el mismo tope `boleta_lecturas_por_dia`.
  - Gemini también recibe el PDF o la foto de una lista de corredor solo con la acción explícita «Leer lista» (RF-17, ADR 0067): una por vez, sin reintento, `store:false`, clave en `x-goog-api-key`, tope diario `lista_lecturas_por_dia`. Los archivos viven en `<POS_DIR_DATOS>/listas/` y no entran en el backup.
  - El subcomando `pos-server homologacion` (ADR 0049) habla con WSAA y WSFEv1 de homologación solo al correrlo a mano, con `POS_ARCA=homologacion` (incluye `FECompUltimoAutorizado`, `FECompConsultar` y `FEParamGetCondicionIvaReceptor` dentro de la corrida); nunca abre la base del local.

## Códigos de barras y fotos

- Códigos de barras (RF-12, ADR 0080): fuentes en orden, la familia Open Food Facts con un solo pedido (API v3, `product_type=all`; hasta 2 saltos entre sus cuatro bases) y Precios Claros (coordenadas fijas del centro de CABA, constantes del código); `net/http`, sin dependencias nuevas; `User-Agent` genérico `POS-Almacen/<versión>`; 3 s por fuente y 5 s toda la cadena; caché por fuente en `cache_ean`. La foto es solo una sugerencia: la baja el backend cuando el Dueño la ve o toca «Usar esta foto», y se guarda con su atribución junto a la foto. Variable `POS_EAN`: `openfoodfacts` (por defecto: las fuentes reales), `falso` o `apagado`; llave `fuentes_codigos` (con PIN) para prender o apagar cada fuente (ver `docs/decisiones/0021-ean-aumento-etiquetas.md` y `0080-fuentes-de-codigos.md`).
- Fotos de internet (RF-12, RF-56, ADR 0135): Carrefour y Jumbo, solo la foto y solo con el código (`net/http`, 3 s, 30 pedidos por minuto cada una), llave `fuentes_codigos.supermercados`. «Buscar fotos que faltan» recorre de fondo los productos sin foto, uno cada 3 s; ninguna se guarda sin que el Dueño la acepte. Con `POS_EAN=falso` o `apagado` no se consultan.

## IA

- Asistente IA de consultas (RF-82, RN-24, ADR 0058/0059): Interactions stateless (`store:false`) con function calling sobre un catálogo cerrado de 16 funciones (12 de lectura y 4 de borrador, ADR 0073), modelo `gemini-3.5-flash-lite`, 6 pasos, 90 s y cupo diario (`config/ia.json`, 30 por defecto); solo para el Dueño verificado, en la PC o en el celular (T-AND1-03); necesita las llaves `ia_module_enabled` (viene prendida, ADR 0009) y `asistente_enabled` (viene apagada). La clave de la IA se carga por terminal (`pos-server llm-clave`) o desde Configuración › Asistente e IA con el PIN del Dueño (ADR 0079).
- Listas de corredores con IA (RF-17, ADR 0067): PDF directo a Gemini (`type: "document"`, ≤ 10 MiB; JPG/PNG como `image`), cotizaciones separadas de costos reales (RN-17) y comparación por costo unitario; sin dependencias nuevas.
