# 0077 — Modelos de etiqueta del Dueño: un SVG hecho afuera, revisado con lista blanca y rasterizado en la pantalla

- Estado: aceptada (Dueño delegado, 2026-12-18; plan de T-PC6-21 aprobado en 2.ª vuelta, con abogado del diablo). Depende de la propuesta 0051 (RF-15, aplicada en v3.14) y extiende el camino de ADR 0068.
- Tarea: T-PC6-21
- Requisitos: RF-15, CP-76, 7.2 (`MODELO_ETIQUETA`). RN-21 no aplica (ver «Desvíos»).

## Contexto
La etiqueta de góndola sale con las letras de la Epson (ADR 0021). El Dueño quiere diseñar la suya afuera (Claude Design) y subirla como SVG. Un archivo de afuera es entrada hostil: puede traer scripts, enlaces o imágenes remotas. ADR 0068 ya resolvió imprimir una imagen 1 bit por `GS v 0` rasterizada en la pantalla para los carteles.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Go dibuja el SVG | Todo en el backend | Librería de gráficos y de letras nueva (ADR 0068 la descartó) |
| B. Validar el SVG en Go y rasterizar en la pantalla | Sin dependencias; la vista previa es lo que sale; el precio se calcula en Go | El navegador rasteriza: se prueba en Tauri y, después, en el celular |
| C. Sin validar, confiar en el archivo | Simple | Descartada: entrada hostil |

## Decisión
Opción B.
1. **Tabla `modelo_etiqueta`** (migración 0059): `id, nombre, svg, alto_px, para_pesables, predeterminado, activo, created_at, updated_at`, STRICT. La clásica es la fila 1 (`svg` NULL, `alto_px` NULL, sembrada, predeterminada). Sin DELETE; `nombre`, `svg`, `alto_px` y `para_pesables` inmutables; baja lógica final (`activo` 1→0). Un solo predeterminado, un solo nombre activo (sin distinguir mayúsculas), hasta 20 modelos subidos activos.
2. **Lista blanca** (`catalogo/dominio.ValidarSVGModelo`, `encoding/xml`): `viewBox="0 0 576 H"`, H de 1 a 4000; elementos de dibujo y texto; sin `script`, `style`, `image`, `use`, `foreignObject`, enlaces, `url(`, DOCTYPE, comentarios ni CDATA; colores solo blanco y negro; seis marcas (`{{nombre}}`, `{{precio}}`, `{{precio_kilo}}`, `{{precio_100g}}`, `{{antes}}`, `{{fecha}}`); `{{nombre}}` y `{{precio}}` obligatorias; el precio legible (negro, tamaño ≥ 8, dentro de la etiqueta). Topes: 256 KiB, 2000 elementos, profundidad 32. Se guarda y se sirve el SVG **re-serializado desde el árbol validado**, no los bytes subidos.
3. **Textos en Go** (`TextosEtiqueta`): los importes los calcula `shared/dinero` (100 g = kilo/10, mitad lejos de cero, como la clásica); la pantalla no hace cuentas de plata. `version` = sha256 (16 hex) de producto, tipo, textos y código de barras; se revisa otra vez bajo el candado justo antes de cada `Enviar`.
4. **Imprimir:** la pantalla completa las marcas, rasteriza (1 bit, 576 de ancho) y manda el PNG a `POST /api/etiquetas/imprimir-modelo`; el backend valida modelo activo, pendiente, versión, pesable compatible y el PNG (ancho 576, alto exacto, ≤ 1 MiB, con negros) y lo manda por `GS v 0` sin pulso. Una falla corta la tanda y deja la etiqueta PENDIENTE. `/imprimir` y `/imprimir-modelo` comparten el candado; una etiqueta ya impresa se saltea. Si un modelo no se puede armar, sale la clásica.
5. **Pantalla:** el SVG se muestra solo como imagen (`<img>`/canvas desde Blob), nunca en el DOM ni con `{@html}`. Las letras las genera la pantalla con nombres de una lista fija (Liberation Sans y Serif y genéricas); otra letra se acepta con aviso y sale en Liberation Sans.
6. **Prueba impresa** de un modelo guardado o de un SVG sin guardar (validado en el servidor), con ventana de 10 s por huella para que un doble clic no imprima dos veces.
7. **Roles:** el Cajero ve el selector, lista y ve los modelos y imprime con cualquiera activo. Subir, validar, probar, dar de baja y predeterminar son solo del Dueño (403 `sin_permiso` antes de leer el cuerpo).

## Desvíos aceptados por el Dueño delegado
- **D1:** `cola_etiqueta` no cambia. No se guarda el PNG: una pendiente se rasteriza de nuevo con el precio de ese momento (ADR 0021).
- **D4:** sin PIN ni `LOG_AUDITORIA`, igual que los carteles (ADR 0068).
- **D5:** eliminar es baja lógica; los modelos no se editan, se sube otro.
- `alto_px` NULL en la clásica (7.2 dice entero): no tiene alto fijo.

## Consecuencias
- `CLAUDE.md` (Hardware): `GS v 0` se usa para carteles y para etiquetas con modelo; el QR de la factura sigue con `GS ( k`.
- Sin dependencias nuevas.
- Se revierte dando de baja los modelos: queda la clásica.
- Pendiente `[Persona]`: primera impresión real en papel.
