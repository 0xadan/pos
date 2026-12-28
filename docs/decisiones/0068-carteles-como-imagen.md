# 0068 — Carteles de ofertas como imagen: un solo molde en la pantalla, salida por la Epson (`GS v 0`) y por PDF

- Estado: aceptada (Dueño delegado, 2026-12-16; plan de T-PC6-18 aprobado en 2.ª vuelta). Depende de las propuestas 0043 (RF-16, aplicada en v3.12) y 0045 (`COLA_CARTEL`, aplicada en v3.12).
- Tarea: T-PC6-18 (backend) y T-PC5-03 (pantalla)
- Requisitos: RF-16 (texto de la propuesta 0043), RF-15 (misma cola de impresión y mismo ciclo), RN-21 no aplica (sin PIN ni auditoría para los carteles; ver «Consecuencias»).

## Contexto
Los carteles del lienzo (`Cartel80Vertical`, `Cartel80Vertical2`, `Cartel80Horizontal2`, `Cartel80Tira`, `CartelA4*`, `CartelTipos`, `FiambreA4*`) llevan bloques negros, estrellas, letra condensada y números gigantes. Con las letras propias de la Epson no salen. ADR 0043 descartó `GS v 0` solo para el QR de la factura (alcanza `GS ( k`). ADR 0061 hizo un PDF de texto que no sigue el diseño.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Todo en el backend (Go dibuja la imagen y el PDF) | La pantalla solo pide | Librería de fuentes nueva (`golang.org/x/image`) y fuente TTF; cada modelo se escribe dos veces (vista previa y salida) y pueden no coincidir |
| B. Molde en la pantalla, datos y salida en el backend | Un modelo se escribe una vez; la vista previa es lo que sale; la plata se calcula en Go; sin dependencias en Go | La conversión a imagen depende del navegador (Tauri en Mint y, en AND-1, el celular): hay que probarla en los dos |
| C. Solo texto de la Epson (`CartelTermica`) | Lo más simple | No se parece al diseño; el Dueño lo descartó |

## Decisión
Opción B.
1. **Datos:** `GET /api/ofertas/{id}/cartel` devuelve las partes ya calculadas en Go con `shared/dinero`: banda, producto, presentación, antes, precio, ahorro, porcentaje (redondeado para abajo: nunca promete de más), condición, precio por kilo o litro y por 100 g, días y texto de vigencia, y los modelos que le sirven a ese tipo de oferta. La pantalla no hace cuentas de plata. Las funciones nuevas de redondeo viven en `shared/dinero` (`PorcentajeHaciaAbajo`, `PrecioCadaUna`, `PrecioPorMedida`); `ofertas/dominio` no divide importes.
2. **Molde:** componentes de la pantalla en SVG, copiados de los artboards del lienzo. La letra condensada es un archivo OFL incluido en el frontend (sin internet), igual en la PC y en el celular.
3. **Imagen:** la pantalla convierte el cartel a una imagen de 1 bit: 576 puntos de ancho para la Epson (72 mm a 8 puntos/mm) y 300 dpi para A4. El código de barras EAN-13 se dibuja en la imagen. El alfa se aplana sobre blanco: lo transparente sale blanco, nunca negro.
4. **Epson:** `POST /api/carteles/imprimir` recibe la imagen PNG, valida el ancho exacto y un alto y peso máximos, la convierte a `GS v 0` por franjas en `hardware/dominio` y la manda por la **cola propia `cola_cartel`** (no por `cola_etiqueta`: una fila de etiqueta es de un producto y un cartel es de una oferta o de la lista). Mismo ciclo que las etiquetas (PENDIENTE → IMPRESA | DESCARTADA, con reintento y descarte), listada en `Alt+E` junto con las etiquetas. Sin ventana corta, sin pulso de cajón, nunca dentro de una venta. Golden en `testdata/escpos/`.
5. **A4:** `POST /api/carteles/pdf` envuelve las imágenes en un PDF con el escritor de ADR 0061 (imagen con `FlateDecode` de `compress/zlib`): 1, 2 o 4 carteles por hoja, hoja A4 vertical. «Guardar PDF» lo guarda; «Imprimir» lo abre con el visor del sistema si la ventana no imprime.
6. **Sin dependencias nuevas en Go.** La letra OFL es un archivo nuevo del frontend y se anota en `CLAUDE.md` con su versión.

### Versión de las partes
- (T-PC5-03, pantalla) Cada producto de `Partes` suma `precio_normal_centavos` (por kilo si es pesable, por unidad si no) e `importe_centavos` (`dinero.ImporteLinea` en Go) para la línea de fiambrería «$ 12.000 el kilo · 100 g = $ 1.200»; los dos entran en `version`. Al actualizar, los carteles PENDIENTE de antes quedan desactualizados y solo se descartan. Letra: Liberation 2.1.5 (OFL), archivos en `frontend/src/components/carteles/letras/`; licencia en `docs/licencias/liberation-OFL.txt`. Las letras se cargan con `FontFace` (la CSP no permite `<style>` en línea) y dentro del SVG como data URL.
- `version` = sha256 (primeros 16 caracteres hex) de: importes, ids de productos, nombres y presentación de cada producto, código de barras, estado, vigencia (con los días de la semana, si se eligieron) y `updated_at` de la oferta. Cambiar un nombre también cambia la versión.
- La lista de «Lista de ofertas» (`?vigentes=1`) lleva la versión de la lista: sha256 de las versiones de las vigentes, en orden.
- Imprimir, reintentar y el PDF exigen la versión que mandó la pantalla y la recalculan: si no coincide, 409 `cartel_desactualizado` («La oferta cambió. Armá el cartel de nuevo.»). Así la imagen nunca sale con datos viejos.
- Imprimible solo ACTIVA y con `hasta` en el futuro (desde futuro sí). Si no, 409 `oferta_no_imprimible` («Esa oferta no está activa o ya venció.»). Un cartel de BORRADOR se ve en `GET …/cartel` pero no sale.

### Cola `cola_cartel`
- Una fila por cartel: `oferta_id` (NULL = lista), `version`, `descripcion` (≤ 120), `copias` 1..10, `alto_px` 1..4000, `huella` (sha256 del PNG), `imagen_png` (≤ 1 MiB) y estado.
- **Tope:** 20 PENDIENTE. Se cuenta e inserta en la misma transacción de escritura del encolado (una sola conexión de escritura); un trigger de respaldo rechaza la 21.ª. Peor caso ≈ 20 MiB en `pos.db`.
- **Duplicados por huella:** índice único sobre la huella con estado PENDIENTE. Misma huella con las mismas copias → 200 con el cartel existente, sin encolar otra vez. Misma huella con otras copias → 409 `cartel_en_cola`. Una huella IMPRESA hace menos de 10 s → 200 sin reimprimir (un doble clic no imprime dos veces). Pasados 10 s, un clic más reimprime: es la vía para repetir una copia.
- **Un `Enviar` por copia:** antes de cada copia se graba `intento_en`; después se manda esa copia fuera de toda transacción. El candado del dispositivo se toma y se suelta en cada copia, así el ticket o el pulso del cajón de una venta pasan entre copias. Si falla, las copias que faltan quedan PENDIENTE, y `intento_en` marca `puede_haber_salido` (la pantalla avisa antes de reintentar: puede repetir papel, nunca plata).
- **Cierre:** IMPRESA con `UPDATE … WHERE estado = 'PENDIENTE'` y la imagen a NULL. Sin reintento automático.
- **Inmutabilidad:** triggers que impiden DELETE y solo dejan cambiar `estado`, `imagen_png` (a NULL), `impresa_en`, `intento_en` y `updated_at`; los estados finales no vuelven.
- **REPLACE:** el repositorio usa `INSERT`, nunca `REPLACE`. Aclaración (revisor de datos): la conexión de escritura abre con `recursive_triggers` activo (RNF-14, `shared/db`). Por eso un REPLACE sobre una fila existente también dispararía el trigger de DELETE y se rechazaría. El comentario de la migración `0055` dice lo contrario («sin `recursive_triggers` no dispara»); no se edita porque la migración ya está aplicada. Lo que manda es el comportamiento de la conexión.

### Límites
| Qué | Valor |
| :--- | :--- |
| Ancho de la imagen para la Epson | 576 px exactos (72 mm a 8 px/mm) |
| Alto de la imagen para la Epson | 1..4000 px |
| Peso del PNG para la Epson | ≤ 1 MiB |
| Franjas de `GS v 0` | 128 filas por franja, 72 bytes por fila (576 / 8); bit 1 = negro |
| Copias por cartel | 1..10 |
| Pendientes en la cola | 20 (tope) |
| Lote por ids (`GET /api/ofertas/carteles?ids=`) | 1..20 ids |
| Lista de vigentes (`?vigentes=1`) | hasta 200, por vencimiento; `total` y `truncada` cuentan el resto |
| Doble clic (ventana para no reimprimir) | 10 s desde la impresión |
| Tamaños A4 a 300 dpi | 1 cartel → 2480 × 3508 (vertical; si la imagen es apaisada, 3508 × 2480 y se gira); 2 carteles → 2480 × 1754; 4 carteles → 1240 × 1754. Otro tamaño, 400 `imagen_invalida` |
| PDF por pedido | 1..20 imágenes, cada PNG ≤ 1 MiB; cuerpo ≤ 28 MiB (`MaxBytesReader` propio de la ruta; 413 `imagen_muy_grande`) |
| Imagen decodificada | se valida con `DecodeConfig` (ancho, alto, peso) antes de `png.Decode`; una por vez en el PDF |

## Consecuencias
- `CLAUDE.md`, Hardware: «`GS v 0` (imagen) no se implementa» pasa a «`GS v 0` solo para los carteles de ofertas (ADR 0068); el QR de la factura sigue con `GS ( k`».
- `CLAUDE.md`, Stack: los carteles como imagen usan `image/png` y `compress/zlib` de la biblioteca estándar, sin dependencias nuevas.
- El PDF de texto de ADR 0061 queda reemplazado; el escritor PDF se conserva y suma imágenes (`/XObject` 1 bit, `DeviceGray`, `FlateDecode`).
- Las rutas de carteles son solo del Dueño (403 `sin_permiso` al Cajero) y no piden PIN ni dejan fila en `LOG_AUDITORIA` (plan de T-PC6-18, «Contrato de la API»). Si el Dueño quiere PIN o auditoría para imprimir, es una decisión aparte.
- Papel térmico: se borra con sol y calor; los bloques negros gastan papel y tardan un poco más. La primera impresión real la hace el Dueño ([Persona]).
- Un precio normal que baja después de imprimir no se controla en el papel: queda en `docs/ideas.md`.
- Las etiquetas de góndola (RF-15) pueden usar el mismo camino en una tarea aparte.

## Cómo se revierte
Volver a la opción C para 80 mm (`CartelTermica`) y al PDF de texto de ADR 0061. La API de partes se conserva.
