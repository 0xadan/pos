# Plan — T-PC5-03 Carteles A4/PDF

Estado: **borrador** · Modo backend (§12.2) · Riesgo: **bajo** (no toca cobro, fiscal, caja ni migraciones)

## Resumen (lo que ve el Dueño)
Por API, el Dueño pide el cartel de una oferta y recibe un PDF A4 vertical de una página con el nombre del comercio, el título, los productos, el precio (o la regla) y la vigencia, listo para imprimir desde el sistema. Sale aunque la oferta esté en borrador o terminada. Sin internet, sin foto ni logo. Se prueba con `make test` (tabla de dominio por tipo, golden del PDF, validación estructural e integración HTTP con SQLite). La pantalla queda diferida.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/internal/shared/pdf/{documento,winansi,metricas}.go` (+ `_test.go`) | N | Escritor PDF 1.4 mínimo: una o más páginas A4, texto Helvetica/Helvetica-Bold (base-14, WinAnsiEncoding); tabla UTF-8→WinAnsi; anchos AFM para medir y centrar |
| `backend/internal/shared/pdf/pdfprueba/validar.go` | N | Validador estructural que usan solo las pruebas (xref, `startxref`, `/Length`, `%%EOF`, MediaBox) |
| `backend/internal/ofertas/dominio/cartel.go` (+ `cartel_test.go`) | N | `Cartel` y `ArmarCartel` (pura): textos del cartel por tipo de oferta |
| `backend/internal/ofertas/dominio/porcentaje.go` | N | `FormatearPorcentaje(pb)` («15 %», «12,5 %»); se mueve desde `servicio/ofertas.go` |
| `backend/internal/ofertas/servicio/ofertas.go` | M | `porcentaje` pasa a usar `dominio.FormatearPorcentaje` (mismo texto) |
| `backend/internal/ofertas/servicio/cartel.go` (+ `cartel_test.go`) | N | `(s) Cartel(ctx, id)`: lee la oferta (`Oferta`), zona de Buenos Aires y nombre del comercio; `ConComercio(nombre)` |
| `backend/internal/ofertas/adaptadores/cartel/pdf.go` (+ `pdf_test.go`, `testdata/carteles/*.pdf`) | N | Maqueta el `Cartel` sobre `shared/pdf` (tamaños, ajuste y cortes de línea) y devuelve los bytes |
| `backend/internal/ofertas/adaptadores/http/rutas.go` | M | `GET /api/ofertas/{id}/cartel.pdf` |
| `backend/internal/shared/permisos/rutas.go` (+ `ofertas_test.go`) | M | La ruta nueva en `Vedadas` (como el resto del ABM de ofertas) |
| `backend/cmd/server/main.go`, `backend/cmd/server/ofertas_test.go` | M | `svcOfertas.ConComercio(comercio.NombreFantasia)`; prueba HTTP punta a punta |
| `docs/decisiones/0061-carteles-pdf-propio.md`, `CHANGELOG.md` | N/M | ADR del escritor PDF propio; cambio visible |

## Diseño
- **Módulos:** `ofertas` (contenido y ruta) y `shared/pdf` (formato). No hay sistema externo: generar un PDF es serializar, como armar JSON o ESC/POS, así que no hay puerto ni adaptador falso. Offline: nada sale de la PC.
- **Dónde vive el escritor:** `shared/pdf`, porque no sabe nada de ofertas (páginas y textos) y sirve para cualquier PDF A4 futuro sin que otro módulo importe `ofertas`. Descartado `ofertas/adaptadores/pdf`: mezclaría formato y maqueta, y el siguiente PDF lo duplicaría. La maqueta propia del cartel va en `ofertas/adaptadores/cartel`.
- **Escritor (`shared/pdf`):** PDF 1.4 sin compresión y determinista (sin fechas ni `/ID`: el golden no cambia). Objetos: Catalog, Pages, Page (`/MediaBox [0 0 595 842]`), contenido, dos fuentes Type1 base-14 (`Helvetica`, `Helvetica-Bold`, `/Encoding /WinAnsiEncoding`), Info (`/Producer (POS)`). Encabezado `%PDF-1.4` + línea binaria; xref de entradas de 20 bytes; trailer con `/Size`, `/Root`, `/Info`; `startxref` y `%%EOF`. API: `Nuevo()`, `(d) Pagina()`, `(p) Texto(x, y, fuente, puntos, texto)`, `Ancho(fuente, puntos, texto)` (en milésimas de punto, enteros), `(d) Bytes()`. Coordenadas en puntos enteros (sin `float` en la interfaz; los números del contenido se escriben con 2 decimales fijos desde enteros).
- **WinAnsi:** tabla propia: ASCII imprimible tal cual; Latin-1 0xA1–0xFF (acentos, ñ/Ñ, ü, ¡, ¿, º, ª, °, «, ») por su código; de 0x80–0x9F solo `…` `–` `—` `‘` `’` `“` `”` `•`. Todo lo demás (incluido `€`, emojis, controles y UTF-8 inválido) sale `?`. Las cadenas escapan `(`, `)` y `\`, así un título no puede inyectar operadores PDF. Anchos de las AFM estándar de Helvetica y Helvetica-Bold (dato público de Adobe), por código WinAnsi.
- **Contenido (`dominio.ArmarCartel(o Oferta, comercio string, zona *time.Location) (Cartel, error)`, pura):** `Cartel{Comercio, Titulo, Productos []string, Destacado, Detalle, Vigencia}`. Importes con `dinero.FormatearPantalla` («$1.250,50», «$3.500»); nada de `float`.
  - Producto: nombre si la cantidad es 1 u.; «2 x Yogur» si es otra; pesable (solo en CRUZADA) «100 g de Queso» o «1,5 kg de Queso» (≥ 1000 g, coma decimal sin ceros sobrantes).
  - PRECIO: `Destacado` = precio de la oferta. CANTIDAD: «N x $X» (`CantidadMinima`, `PrecioCentavos`). COMBO: productos con cantidades y `Destacado` = precio del combo.
  - Sin precio de lista ni «antes»: el cartel muestra solo el precio o la regla de la oferta.
  - CRUZADA: `Destacado` = «$N menos» o «15 % menos» (`FormatearPorcentaje`); `Detalle` = «Llevando <disparadores>: $N menos en <complemento>» (o «… 15 % menos en …»), con los productos unidos por «, » y « y ».
  - `Vigencia`: «Del dd/mm/aaaa al dd/mm/aaaa» con `VigenciaDesde`/`VigenciaHasta` en America/Argentina/Buenos_Aires (`time/tzdata`, igual que `catalogo/servicio/compras.go`); mismo día: «Válida el dd/mm/aaaa». El modelo de T-PC5-01 siempre trae las dos fechas: no hay variante «hasta agotar stock» (no se inventa).
  - `Comercio`: `nombre_fantasia` de `comercio.json` (ya leído en `main.go`); vacío → sin encabezado. `ofertas` no importa `hardware`: recibe el texto.
  - Un tipo desconocido → error interno (no pasa: la base tiene CHECK).
- **Maqueta (`adaptadores/cartel`):** A4 vertical, márgenes de 40 pt, todo centrado. De arriba abajo: comercio (Helvetica 22), título (Bold 54 → baja hasta 28, hasta 3 líneas), productos (Helvetica 26 → 14 hasta que entren, cada uno cortado con «…» si no entra), destacado (Bold 150 → baja hasta que entre en 515 pt), detalle (Bold 30, hasta 3 líneas), vigencia (Helvetica 22, abajo). Un texto que no entra en su bloque se corta con «…»: nunca se sale de la hoja. Una oferta por página, una página por PDF.
- **Servicio:** `Cartel(ctx, id)` usa `Oferta(ctx, id)` (lectura, sin escribir nada): cualquier estado y vigencia. Sin PIN ni auditoría (no está en RN-21), sin outbox, sin estados de 7.4.
- **Datos:** sin migración ni columnas nuevas. **Frontend:** diferido.

## Contrato de la API
| Ruta | Pide | Devuelve | Errores (código y mensaje) | Permiso / PIN |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/ofertas/{id}/cartel.pdf` | — (sin cuerpo ni parámetros) | `200`, `Content-Type: application/pdf`, `Content-Disposition: inline; filename="cartel-oferta-<id>.pdf"`, `Cache-Control: no-store`; cuerpo: PDF 1.4 de una página A4 | `400 datos_invalidos` «El identificador de la oferta no es válido.»; `404 no_existe` «Esa oferta no existe.»; `403 sin_permiso` «Esto lo puede hacer solo el Dueño.» (Cajero); sin sesión, lo de siempre en `/api`; `500 error_interno` «Algo falló. Probá de nuevo.» | Dueño (vedada al Cajero, como el resto de `/api/ofertas`); sin PIN |
- Los errores van en JSON (`{"error":{"codigo","mensaje"}}`), como el resto de la API; solo el 200 es PDF.
- Cualquier estado (`BORRADOR`, `ACTIVA`, `FINALIZADA`) y vigencia: siempre 200 si existe.
- Contenido del PDF: ver «Diseño → Contenido». Eventos de WebSocket: ninguno.

## Pantalla diferida
- Pantalla de Ofertas (lista y detalle): botón «Cartel A4» por oferta que abre `GET /api/ofertas/{id}/cartel.pdf` para ver e imprimir (en Tauri, verificar si el webview lo muestra o hay que abrirlo con el visor del sistema). Tecla, si se quiere una: con la pantalla (`config-atajos`).
- Sin escenarios `@PC-5` ni CP propios; queda para probar en pantalla la aceptación del plan: abrir el cartel de una oferta desde la lista (Playwright: la descarga responde `application/pdf`).

## Plan de pruebas
| Prueba | Tipo · tanda | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestWinAnsi_Codificar` (á é í ó ú ñ Ñ ü ¡ ¿ º ° « » … → su byte; `€`, emoji, `\n`, UTF-8 inválido → `?`) | tabla · 1 | RF-16 (acentos) | `shared/pdf/winansi_test.go` |
| `TestCadena_Escapa` (`(`, `)`, `\` escapados; no se cierra la cadena) | tabla · 1 | RF-16 | `shared/pdf/documento_test.go` |
| `TestAncho_Helvetica` (anchos conocidos de las AFM, normal y Bold) | tabla · 1 | RF-16 | `shared/pdf/metricas_test.go` |
| `TestDocumento_Estructura` (con `pdfprueba.Validar`: `%PDF-1.4`, cada offset de xref apunta a `N 0 obj`, `startxref` apunta a `xref`, `/Size`, `/Length` real del stream, `%%EOF` al final, `/MediaBox [0 0 595 842]`, fuentes con WinAnsiEncoding) y `TestDocumento_Determinista` | integración · 1 | RF-16, aceptación «PDF A4» | `shared/pdf/documento_test.go` |
| `TestValidar_DetectaRoturas` (offset corrido, sin `%%EOF`, `/Length` mal → error) | tabla · 1 | confianza del validador | `shared/pdf/pdfprueba/validar_test.go` |
| `TestFormatearPorcentaje` (1500 → «15 %», 1250 → «12,5 %», 1205 → «12,05 %») | tabla · 2 | RF-16 | `ofertas/dominio/cartel_test.go` |
| `TestArmarCartel_PorTipo`: PRECIO «$1.250,50»; CANTIDAD «2 x $3.500»; COMBO con «2 x Yogur»; CRUZADA en pesos con «100 g de Queso» y en % «12,5 % menos»; comercio vacío → sin encabezado | tabla · 2 | RF-16, RF-14, aceptación (producto, precio, vigencia) | `ofertas/dominio/cartel_test.go` |
| `TestArmarCartel_Vigencia` (borde de zona: hasta `2027-01-01T02:59:59Z` → «31/12/2026»; mismo día → «Válida el …») | tabla · 2 | RF-16, convención de fechas | `ofertas/dominio/cartel_test.go` |
| `TestCartel_Golden` (un PDF por tipo en `testdata/carteles/`, regenerable con `-actualizar`; cada uno pasa `pdfprueba.Validar` y contiene el precio, el producto y la vigencia codificados en WinAnsi, sin precio de lista) | golden · 3 | RF-16, aceptación | `ofertas/adaptadores/cartel/pdf_test.go` |
| `TestCartel_TextoLargo` (título de 200 caracteres y combo de 12 productos: todo dentro de los márgenes, con «…») | tabla · 3 | RF-16 | `ofertas/adaptadores/cartel/pdf_test.go` |
| `TestServicio_Cartel` (SQLite temporal: BORRADOR futuro y FINALIZADA generan; id inexistente → `no_existe`; usa el comercio inyectado; no escribe en la base ni en `LOG_AUDITORIA`) | integración · 4 | RF-16, huecos 2 y 4 | `ofertas/servicio/cartel_test.go` |
| `TestCartel_HTTP` (Dueño: 200 con `application/pdf`, `Content-Disposition` y PDF válido; 404 y 400 en JSON; Cajero 403 `sin_permiso`) | integración · 4 | RF-16, RN-21, T-PC4-02 | `cmd/server/ofertas_test.go` |
| `rutasABMOfertas` suma la ruta nueva (+ `TestPermisos_TodosLosPatronesClasificados` existente) | tabla · 4 | T-PC4-02 | `shared/permisos/ofertas_test.go` |

## Verificación
- `make test` y `make lint`. Sin `make test-e2e`: no toca la caja ni el frontend.
- Criterio para el Dueño: con `make dev`, crear una oferta por API y abrir `http://127.0.0.1:7070/api/ofertas/<id>/cartel.pdf` con la sesión del Dueño; el cartel muestra producto, precio y vigencia con acentos. [Persona]: no aplica.

## Decisiones
- Huecos del análisis con la opción conservadora: hueco 1 sin precio de lista (el cartel muestra solo el precio o la regla de la oferta); una oferta por página A4 vertical; sin foto ni logo; se genera en cualquier estado y vigencia; sin PIN ni auditoría; encabezado solo con el nombre de fantasía.
- **ADR 0061** (número a reservar): escritor PDF propio con la biblioteca estándar (como la firma CMS de ADR 0037) en `shared/pdf`; base-14 sin incrustar fuentes, WinAnsi propio, sin compresión, determinista. Descartadas: librería PDF (dependencia nueva fuera del stack) e imprimir A4 por CUPS (fuera de alcance).
- Idea para el Dueño: «precio anterior tachado en el cartel» → `docs/ideas.md` (se escribe en la implementación).
- Propuestas al maestro: ninguna. Dependencias nuevas: ninguna. Migraciones: ninguna.
- Números a reservar: solo el ADR. Zonas calientes: ninguna (no toca `frontend/`, `config/atajos.json`, cobro, caja ni el plan).

## Revisores previstos
revisor-alcance, revisor-dinero (formato de importes y porcentajes), verificador; revisor-pruebas opcional (golden y validador).

## Tandas
1. `shared/pdf` + `pdfprueba` (rojo → verde). 2. `dominio/cartel.go` + `FormatearPorcentaje`. 3. Maqueta y goldens. 4. Servicio, ruta, permisos, `main.go` y prueba HTTP. 5. ADR, CHANGELOG; en F7, `FRONTEND-PENDIENTE.md`.

## Fuera de alcance
Imagen para WhatsApp y plantillas (T-PC5-02); foto del producto (T-PC5-04); carteles del asistente (RF-83, PC-6); varias ofertas en un PDF; impresión directa por CUPS; logo.

## Riesgos
- Bajo: solo agrega una ruta de lectura y código nuevo; el único cambio a código existente es mover `porcentaje` (cubierto por las pruebas de ofertas actuales).
- Si el frontend guardara `vigencia_hasta` a las 00:00 del día siguiente en Buenos Aires, el cartel mostraría ese día; el contrato de T-PC5-01 arma el fin de día (23:59:59.999), y la prueba de borde lo fija.
- Glifos fuera de WinAnsi salen `?` (aceptado, igual que PC858 en el ticket).
