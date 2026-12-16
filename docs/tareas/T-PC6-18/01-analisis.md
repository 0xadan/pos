# Análisis — T-PC6-18 Carteles de ofertas con los modelos del Dueño

## Tarea (del plan)
> Backend de los carteles del lienzo (Epson 80 mm vertical, horizontal, tira; A4 de 1, 2 o 4): `GET /api/ofertas/{id}/cartel` (partes calculadas con `shared/dinero` y modelos por tipo), `POST /api/carteles/imprimir` (PNG 576 puntos → `GS v 0` por franjas, por la cola de etiquetas), `POST /api/carteles/pdf` (imagen en el escritor PDF de ADR 0061, `FlateDecode`), lote y «Lista de ofertas»; contenido neto opcional en el producto con migración (RF-16 según propuesta 0043; ADR 0068). La pantalla es T-PC5-03.

Marcas: [Bloquea] depende de aplicar la propuesta 0043 al maestro (el maestro sigue en v3.11 con RF-16 «Carteles A4/PDF»). Se toma el texto de la propuesta 0043 como vigente; **falta aplicarla** (lo hace el Dueño). Modo backend: toda la tarea es backend; la pantalla queda en `FRONTEND-PENDIENTE.md` (T-PC5-03).

## En alcance (Backend)
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-16 (0043) | Carteles Epson 80 mm (vertical, horizontal, tira, como imagen) y A4/PDF (1, 2, 4); precio por kg/l con contenido neto o pesable; lote y «Lista de ofertas» en un ticket | total, sin molde ni vista previa |
| 7.2 PRODUCTO (0043) | `contenido_milesimas` (opcional) y `unidad_contenido` (`G`\|`ML`\|vacío) | columnas + API de producto; migración nueva |
| ADR 0068 | Molde en pantalla, datos y salida en backend; `GS v 0` solo para carteles; sin dependencias nuevas | total |
| ADR 0061 | Escritor PDF propio; suma imágenes y reemplaza el PDF de texto | extender `shared/pdf` |
| ADR 0021 / RF-15 | Cola de etiquetas (`Alt+E`): reintento, sin ventana corta, nunca en una venta | reusar la cola |
| RF-14, RN-18 | Tipos y datos de la oferta | solo leer |
| RN-21 | Cartel no está en la lista de sensibles; ADR 0068: «RN-21 no aplica» | sin PIN ni auditoría |

### Tipos de oferta y partes (todo en `shared/dinero`, centavos `int64`; hoy `ArmarCartel` solo arma texto)
- **PRECIO** (1 producto): precio = `PrecioCentavos`; antes = precio normal del producto; ahorro = antes − precio; % = ahorro×10000/antes truncado (hacia abajo, nunca promete de más).
- **CANTIDAD** (N unidades por `PrecioCentavos`): condición «Llevás N y pagás $X»; cada una = X/N (redondeo mitad lejos de cero); antes = N × normal; ahorro = antes − X; % igual. El precio por kg/l también «llevando N».
- **COMBO** (≥ 2 productos distintos): precio = `PrecioCentavos`; antes = Σ normal × cantidad; ahorro y % como arriba.
- **CRUZADA** (disparadores + complemento): sin precio único; solo la condición «Llevando A: $X/Y% menos en B». Los modelos de 80 mm quedan apagados (aprobado en el diseño); en A4 solo el molde texto/%.
- **Pesable:** precio por kg y por 100 g (kg/10, mitad lejos de cero); las ofertas no pesables (salvo CRUZADA) no admiten pesables hoy.
- **Precio por unidad:** solo con contenido neto (precio × 1000 / contenido por kg o litro, ídem por 100 g) o pesable; sin dato, no hay línea.
- Modelos por tipo: 80 mm (Precio gigante, Estrella=ahorro, Antes y ahora, Cinta=%, De la semana, Lista) para PRECIO/CANTIDAD/COMBO; Tira (2x1, combo, verdulería); A4 (precio, %, 2x1, 2.ª al 50 %, pesable, solo hoy, fiambrería). Fuera: escalera y «Producto nuevo».
- Datos que muestra cada modelo: banda, comercio (`nombre_fantasia`), producto, presentación (contenido neto), antes, precio, ahorro, %, condición, precio por kg/l y por 100 g, vigencia (días y texto), EAN-13.

### Salidas
- **Imagen Epson:** PNG de 576 px de ancho exacto, 1 bit; validar ancho, alto máximo y peso máximo; `GS v 0` por franjas en `hardware/dominio` con golden en `testdata/escpos/`; entra por la cola de etiquetas, sin ventana corta, con N copias.
- **PDF A4:** imagen en 1, 2 o 4 por hoja (300 dpi), `FlateDecode` con `compress/zlib`.
- **Lote:** varias ofertas (cada una con su modelo); CRUZADA se saltea y se informa cuántas salen. **Lista de ofertas:** un ticket largo con las vigentes (o las elegidas).

### Escenarios y pruebas
- Sin escenario Gherkin propio (RF-16 no tiene HU con `@PC-5`/`@PC-6`; HU-11 cubre solo la publicación). Verificar por CP nuevo propuesto en 0043: cartel 80 mm de una oferta por cantidad sale por la cola con `GS v 0`, ahorro y % al centavo, % hacia abajo. Sin impresora real; primera impresión real [Persona].

### Reglas de CLAUDE.md que aplican
- Dinero en centavos, % en puntos básicos, redondeo solo en `shared/dinero`; sin `float`.
- Cola de etiquetas: reintento, idempotente, nunca dentro de una venta; offline (todo local, sin red).
- Migraciones solo hacia adelante (número reservado con `reservar.py`); sin dependencias nuevas en Go.
- Cambiar la línea de Hardware de `CLAUDE.md` («`GS v 0` no se implementa») al cerrar; ADR 0068 se completa con el plan.
- Todas las rutas nuevas, expuestas por API; clasificar en `permisos/rutas.go`.

## Fuera de alcance
- Molde SVG, letra OFL, conversión a imagen, vista previa, modal, teclas → T-PC5-03 (diseño aprobado).
- Escalera por cantidad y «Producto nuevo» → `docs/ideas.md`. Etiquetas de góndola con el nuevo estilo (RF-15) → tarea aparte.
- Aplicar la propuesta 0043 al maestro y el CP nuevo → Dueño.

## Dependencias
- Usa: T-PC5-03 (ruta `GET /api/ofertas/{id}/cartel.pdf` y `ArmarCartel`, se reemplazan), cola de etiquetas (T-PC1-20), `hardware/dominio`, `shared/pdf`, `shared/dinero`.
- Deja listo para: T-PC5-03 (pantalla) y, a futuro, etiquetas de góndola como imagen.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Propuesta 0043 sin aplicar al maestro | a) seguir con su texto y anotar «falta aplicar» b) esperar | a | no (aviso al Dueño) |
| 2 | Permiso de los carteles | a) todas las rutas vedadas al Cajero, sin PIN (como `cartel.pdf` y el ABM de ofertas) b) abiertas al Cajero | a | no |
| 3 | Cola: la `cola_etiqueta` es una por producto con motivo fijo | a) tabla nueva `cola_cartel` (imagen y copias) con el mismo ciclo PENDIENTE/IMPRESA/DESCARTADA, listada en `Alt+E` b) reusar la cola actual | a (no toca la restricción de una pendiente por producto) | no |
| 4 | Límites de la imagen | a) 576 px exactos; alto ≤ 4000 px (≈ 50 cm); PNG ≤ 1 MiB; 1 bit o gris umbralizado b) más holgado | a | no |
| 5 | Imagen para PDF: tamaño por hoja | a) ancho fijo por modelo y 300 dpi; validar el ancho esperado por 1/2/4 b) cualquiera | a | no |
| 6 | Lote: tope de carteles y copias | a) 20 ofertas y 10 copias por pedido b) sin tope | a | no |
| 7 | «Lista de ofertas»: se arma en backend (texto/ESC/POS con `Linea`) o la pantalla manda imagen | a) imagen de la pantalla por `/api/carteles/imprimir` (ADR 0068) y el backend expone `GET /api/ofertas/cartel/lista` con las partes b) texto ESC/POS propio | a | no |
| 8 | Contenido neto: cantidad y unidad (G, ML); unidades sueltas | a) `contenido_milesimas` > 0 con `unidad_contenido` G o ML, ambas o ninguna; el precio por unidad es por kg o litro (+100 g/100 ml) b) más unidades | a | no |
| 9 | Pesable en oferta CRUZADA: ¿qué cartel? | a) sin cartel de precio por kg, solo condición b) bloquear | a | no |
| 10 | «Antes» con precio normal que cambió después de crear la oferta | a) usar el precio vigente del producto al pedir el cartel b) congelar al activar | a (es lo que cobra la caja) | no |
| 11 | % cuando ahorro < 1 % (trunca a 0) | a) no mostrar el % y dar solo el ahorro b) mostrar 0 % | a | no |

## Riesgos
- Papel térmico y bloques negros: primera impresión real [Persona].
- Proceso: la conversión a imagen depende del navegador (Tauri/PWA); el backend solo valida y no puede garantizar que coincida con la vista previa.
