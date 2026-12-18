# Estado — T-DIS-14 Etiquetas por nombre y carteles con modelos propios

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Verificación final del Dueño: `make test`, `make lint` y las e2e afectadas (`productos-etiquetas`, `carteles-modelos` nueva; regresión: `carteles`, `carteles-cola`, `carteles-raster`, `etiquetas-modelos`) |
| Plan aprobado | sí (propuesta 0060 aprobada por el Dueño, 2026-12-18; sin parada de plan ni de diseño) |
| Etapa | DIS |
| Modo | completo (backend + pantalla, piezas y guía Almacén existentes) |
| Motor | claude |
| Migración | 0060_modelo_cartel (reservada con `reservar.py`) |
| ADR | 0078 |

## Hecho
- **A. Etiquetas por nombre** (RF-15, RF-87, RN-15): «Sumar» de `ColaEtiquetas` acepta nombre o código. Con letras busca con la búsqueda tolerante del consultor (`GET /api/caja/consultor?q=`, sin turno; estado propio de `crearEstadoBusqueda`, no toca la búsqueda de la caja); ↑/↓ mueven, Enter o clic suman el resaltado (`agregarProducto`). Solo dígitos + Enter y el lector, como antes. Enter con el campo vacío imprime y Supr descarta, como antes. Esc con una búsqueda escrita la borra sin cerrar el modal (las dos variantes).
- **B. Modelos de cartel** (RF-16, ADR 0078): tabla `modelo_cartel` (migración 0060) y `cola_cartel.modelo_cartel_id`; validador de etiquetas parametrizado (`ValidarSVGCartel`, `{{precio}}` obligatoria); rutas `/api/carteles/modelos…` solo del Dueño; prueba impresa reusada; `POST /api/carteles/imprimir?modelo_id=` con versión combinada (`VersionConModelo`), alto exacto y modelo activo también al reintentar; puerto `ofertas/servicio.ModelosCartel` con adaptador al catálogo.
- Pantalla: «Mis modelos» en el modal «Cartel» (`ModelosCartel.svelte`: lista, subir con revisión en el servidor y vista con la oferta, prueba impresa, baja con confirmación); los subidos en la galería de la Epson (`GaleriaModelos`) y en la vista previa (`VistaModeloCartel`, solo `<img>`); se imprimen con `modeloAPng` (el mismo rasterizado de las etiquetas, generalizado en `completarSvgModelo`).
- Pruebas Go (RF-16): validador de tabla, migración, servicio, HTTP, permisos y cola con modelo (con el catálogo real); golden `etiqueta-modelo.bin` reusado en la prueba impresa. Vitest: búsqueda de la cola, textos del cartel, cliente y galería.

## Diferencias deliberadas
- Los modelos subidos aparecen en los tres medios de la Epson (Góndola, Mostrador, Estante), no en la Vidriera: el SVG es de 576 de ancho y sale derecho, sin girar.
- Sin predeterminado de cartel: la galería ya recuerda el último modelo por medio y tipo de oferta (los subidos no se recuerdan).
- Los textos de las marcas se arman en la pantalla con `formatearPantalla` a partir de las `Partes` (importes calculados en Go), como los moldes fijos; no hay endpoint de textos como `GET /api/etiquetas/datos`.
- La búsqueda por nombre de la cola usa el consultor (sin turno) y no `GET /api/caja/busqueda` (exige turno), para que ande igual en Productos.

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | Partes A y B; `make test-frontend` y `go test` de los paquetes tocados en verde; e2e editadas o nuevas sin correr |
