# 0078 — Modelos de cartel del Dueño: tabla `modelo_cartel` aparte, el mismo validador y la misma cola de carteles

- Estado: aceptada (Dueño, 2026-12-18: propuesta 0060 aprobada, «va a ser igual que cuando se imprime una etiqueta»).
- Tarea: T-DIS-14
- Requisitos: RF-16 (texto de la propuesta 0060), 7.2 (`MODELO_CARTEL`), RN-21 (solo el Dueño; ver «Consecuencias»). Extiende ADR 0068 (carteles como imagen) y ADR 0077 (modelos de etiqueta).

## Contexto
Los carteles de oferta salen con los modelos fijos del sistema (ADR 0068). El Dueño ya sube sus modelos de etiqueta (ADR 0077) y quiere lo mismo para los carteles de la Epson 80 mm: un SVG de 576 de ancho con marcas que el sistema completa, elegido en la galería del modal «Cartel» con su vista previa. La propuesta 0060 deja al ADR decidir entre una tabla nueva o una columna `tipo` en `modelo_etiqueta`.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Columna `tipo` en `modelo_etiqueta` | Una tabla para los dos | La migración 0059 no se edita: habría que borrar y rehacer en una migración nueva los índices únicos (`una_clasica`, `un_predeterminado`, `nombre_activo`) y los triggers de tope y de baja para que miren el tipo, y sumar `WHERE tipo = 'ETIQUETA'` a cada consulta de etiquetas. Un olvido mete un cartel en el selector de etiquetas o cuenta 20 entre los dos. La clásica, `para_pesables` y el predeterminado no tienen sentido en un cartel |
| B. Tabla nueva `modelo_cartel` | Migración solo aditiva: `modelo_etiqueta`, sus índices, triggers y consultas no cambian. Sin clásica ni predeterminado ni `para_pesables` | Dos tablas parecidas (el código se comparte igual: validador, rasterizado y prueba impresa) |

## Decisión
Opción B, la de menor riesgo: no toca nada de lo que hoy imprime etiquetas.
1. **Tabla `modelo_cartel`** (migración 0060): `id, nombre, svg, alto_px, activo, created_at, updated_at`, STRICT. Sin DELETE ni REPLACE; `nombre`, `svg`, `alto_px` y `created_at` inmutables; baja lógica final (`activo` 1→0); un nombre por modelo activo (sin distinguir mayúsculas, como 0059); hasta 20 activos (el servicio cuenta en la transacción y un trigger respalda).
2. **Mismo validador** (`catalogo/dominio`): la lista blanca de ADR 0077 se parametriza con las reglas de cada tipo (marcas permitidas, obligatorias y de precio legible). `ValidarSVGModelo` (etiquetas) no cambia; `ValidarSVGCartel` usa las marcas `{{nombre}}`, `{{precio}}`, `{{precio_antes}}`, `{{ahorro}}`, `{{porcentaje}}`, `{{condicion}}`, `{{vigencia}}`, `{{precio_kilo}}`, `{{precio_100g}}`, `{{precio_litro}}`, `{{precio_100ml}}`, `{{presentacion}}` y `{{comercio}}`, y el recuadro `codigo_barras`. **Solo `{{precio}}` es obligatoria**; `{{nombre}}`, si está, va sola en su texto (como en la etiqueta). Las marcas de precio tienen que ser legibles. Mismos topes (256 KiB, 2000 elementos, profundidad 32, alto 1..4000) y se guarda el SVG re-serializado.
3. **Rutas** (`/api/carteles/modelos…`: listar, ver, validar, subir, baja, prueba de uno guardado y de uno sin guardar), **todas solo del Dueño** (403 `sin_permiso` antes de leer el cuerpo), como los carteles. La prueba impresa reusa la de las etiquetas (PNG 576 × alto exacto, con negros, ventana de 10 s por huella, fuera de la cola).
4. **Textos:** los importes vienen calculados en Go en las `Partes` del cartel (ADR 0068); la pantalla solo les da formato (`formatearPantalla`), igual que los moldes fijos. Las marcas se completan en una sola pasada (un nombre con `{{precio}}` sale tal cual) con el mismo código que las etiquetas.
5. **Galería:** los modelos subidos aparecen en los medios de la Epson (Góndola, Mostrador, Estante) después de los fijos, con su vista con los datos de la oferta; no en la Vidriera (A4). Se muestran solo como imagen (`<img>` con data URL), nunca en el DOM.
6. **Imprimir:** misma cola `cola_cartel`, mismo `POST /api/carteles/imprimir` (con `modelo_id`) y mismo `GS v 0`. La cola suma `modelo_cartel_id` (NULL = modelo fijo; inmutable; solo con una oferta, nunca con la lista). La **versión** de un cartel con modelo es sha256 (16 hex) de la versión de las partes y del id del modelo (`ofertas/dominio.VersionConModelo`): la pantalla manda la de la oferta y el backend la combina. La imagen tiene que medir 576 × el alto del modelo. Reintentar recalcula la versión y exige que el modelo siga activo; si se dio de baja, 409 `modelo_de_baja` y el cartel solo se descarta.
7. **Puerto:** el módulo `ofertas` pregunta por el modelo con `servicio.ModelosCartel` (alto o error), implementado en `ofertas/adaptadores/catalogo` sobre el servicio del catálogo; `ofertas` no lee la tabla.

## Consecuencias
- Migración 0060 aditiva (tabla nueva, columna nueva con su trigger de inmutabilidad y otro que la exige con oferta). Se revierte dando de baja los modelos: quedan los fijos.
- Sin PIN ni `LOG_AUDITORIA`, como los carteles (ADR 0068) y los modelos de etiqueta (ADR 0077, D4): las rutas son solo del Dueño.
- Sin dependencias nuevas.
- Pendiente `[Persona]`: primera impresión real de un cartel con modelo propio en papel.
