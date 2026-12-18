# T-PC5-03 — Pantalla de carteles: implementación (modo frontend)

## Tanda 1 — piezas propias (hecha, 2026-12-17)
- `lib/`: `cartelesApi`, `cartelesRaster`, `cartelesLetras(+Tabla)`, `cartelesTextos`, `cartelesEan`, `cartelesModelos`, `cartelesModal`, `cartelesImprimir` (cada una con su prueba); `pedirCrudo` en `lib/api.ts`.
- `components/carteles/`: moldes `Molde80Vertical`, `Molde80Horizontal`, `MoldeTira`, `MoldeA4`, `MoldeFiambre`, `MoldeLista` (+ `Dibujo`, `dibujo.ts`, `dibujoA4.ts`, `medidas.ts`, `CodigoBarras`); `ModalCartel`, `TarjetaDondeVa`, `GaleriaModelos`, `ContadorCopias`, `PieCartel`, `ModalCartelesLote`, `ModalListaOfertas`, `VistaMolde` (elige el molde por medio).
- Letras Liberation 2.1.5 (OFL) en `components/carteles/letras/`, licencia en `docs/licencias/liberation-OFL.txt`.
- Pruebas: `make test-frontend` verde (Vitest 4201, eslint, svelte-check 0); e2e `carteles-raster.spec.ts` 4/4 con la CSP del backend (la letra en data URL anda: no se toca la CSP).

## Tanda 2 — backend (hecha, 2026-12-17)
- Retiro de `GET /api/ofertas/{id}/cartel.pdf`, del paquete `ofertas/adaptadores/cartel`, su permiso y sus pruebas; `armar_cartel` del asistente sin la clave `pdf` (decisión 12 ★A). `TestCartelPDFRetirado` → 404.
- `Partes.productos[]` suma `precio_normal_centavos` e `importe_centavos` (`dinero.ImporteLinea`), los dos en `Version`. `TestPartesCartel_PrecioPorProducto` y casos nuevos en `TestPartesCartel_VersionCambia`.
- `go test` de ofertas, compras_ia y permisos en verde.

## Decisiones de implementación
- Los moldes A4 y Fiambre dibujan la hoja entera; la imagen que va al backend es un cartel: se rasteriza la hoja a 2480 × 3508 y se recorta (2480 × 1754 de a 2; 1240 × 1754 de a 4). Con `porHoja` > 1 se manda la misma imagen `porHoja` veces a `pdf()`.
- El tamaño Epson sale del `viewBox` del molde dibujado: se gira si es apaisado; alto > 4000 puntos → «El cartel es demasiado largo.».
- Vidriera «Imprimir»: `window.open` dentro del clic y el PDF se le pone cuando llega; si el navegador la bloquea, se descarga.
- Textos propios no listados en el plan (a revisar por el delegado en F4): «No hay ofertas vigentes.» (lista vacía) y «N ofertas no salen en este tipo de cartel.» (lote).

## Diferencias con el lienzo (para el Dueño)
- **Góndola:** los artboards `Cartel80Horizontal2` son 72 × 45–52 mm y salen derechos (el plan decía 150 × 72 girada). Se respetó el artboard; el gigante pasó de 48 a 52 mm para poner precio por kilo y vigencia en la franja negra.
- **Precio por kilo** se suma en los moldes que no lo tenían dibujado (vertical «Precio gigante» y «De la semana», tiras) solo cuando hay `precio_unidad`.
- **Sin cuentas en la pantalla:** el «½ kg $745» de la verdulería pasa a «AHORRÁS $x»; el «medio kilo» del A4 pesable pasa a «$ X cada 100 g» (de `por_100_centavos`); «Las dos por c/u» del 2x1 sale solo si hay `cada_una`.
- Tira larga sin `porcentaje`: va el ahorro en lugar de «-20 %». Combo de la tira: hasta 4 productos.
- Sin fecha de corte en `Partes`: la franja del gigante lleva la vigencia completa.
- Tijeras ✂ de las líneas de corte: Liberation no tiene el glifo; queda la línea punteada.
- No dibujados en el lienzo, armados con las mismas piezas: A4 `condicion` (venta cruzada), 4 por hoja, `destacar: 'ahorro'` en A4 (en Fiambrería no cambia nada), fiambrería de un solo producto y producto por unidad en un combo de fiambrería (sin línea de precio por kilo).
- Nombres de modelos que el lienzo no muestra: «Verdulería», «Porcentaje», «2.ª al 50 %», «Por kilo», «Solo hoy», «Condición».

## Huecos para F4/F5
- `svgAPng` (cadena SVG → PNG con letras) solo se prueba en el e2e de la sonda; falta un e2e del modal entero (Tanda 3).
- En A4 de a 2 y de a 4 la línea de corte cae en el borde del recorte: puede colarse un pixel gris (ver en la impresión real, [Persona]).

## Tanda 3 — integración en Ofertas (hecha, 2026-12-17)
- `ListaOfertas`: «Cartel» por fila, columna de casillas de 44 px, barra azul (`AvisoGestion` info: «N elegidas», «Imprimir carteles», ✕ suelta la selección; sin «Lista de ofertas», propuesta 0052 B), «Lista de ofertas» en la cabecera. `FichaOferta`: «Cartel» en la cabecera y «Imprimir cartel» en el aviso «✓ Oferta guardada.» (solo oferta ACTIVA). Todo solo con `rol === 'DUENO'`. `lib/ofertasSeleccion.ts` (tope 20 del lote).
- Bug corregido en `ModalListaOfertas`: con pocas ofertas la tira quedaba más ancha que alta y se giraba (el backend rechazaba: no medía 576). `tamanoDestino` suma `sinGirar` para la lista.
- e2e `carteles.spec.ts` (10 pruebas). El combo de fiambrería con pesables no se puede armar por API (solo van en CRUZADA): la prueba arma el combo con productos por unidad y completa las `Partes` con `page.route`.
- Diferencias con el lienzo: el aviso conserva el texto «✓ Oferta guardada.» de T-PC5-01 (no se cambió para no romper sus pruebas); «1 elegida» en singular; el «AHORRÁS $500» se ve en el modelo «Estrella» (el primero, «Precio gigante», no lo lleva). Capturas 1366×768: se adjuntan al informe de Playwright (`captura(...)`); la comparación lado a lado queda para el diseñador.

## Correcciones de la comparación del diseñador (hecha, 2026-12-17)
- Todos los hallazgos de `comparacion.md` corregidos: letras con `FontFace` (la CSP bloqueaba el `<style>` en línea; el e2e ahora comprueba `document.fonts` y que no haya error de CSP), Góndola en 2 columnas, estado «Cargando…» como el dibujo, «Imprimir» apagado en crema y a 20 px, orden «Cartel · Publicar · Editar», barra «N elegidas» sin ícono, fila elegida solo con fondo, «Por hoja» compacto, contador apagado y medidas de la lista.
- «Por hoja» 1·2·4 también en Fiambrería (lienzo `CartelFiambre`): `MoldeFiambre` dibuja de a 4 con el mismo cartel a la mitad (como A4); el revisor de alcance pidió que no se ofreciera una opción sin molde y se resolvió dibujándolo.
- Textos propios agregados: «Máximo 20 ofertas.» en la barra de selección al llegar al tope (las otras casillas se apagan). Tras `cartel_desactualizado` el mensaje queda en el pie mientras se rearma.
- Componentes compartidos de gestión con props aditivas (`ajustada` en `FilaGestion`/`TablaGestion`, `sinIcono` y `resto` en `AvisoGestion`, `compacto` en `Segmentado`): por defecto no cambian nada; e2e de gestión (47) y ofertas (29) en verde.
- Para el Dueño delegado (sin cambiar el maestro): orden de los modelos, formato de importes con centavos y «Válido del…» quedan como están (ver 06-cierre).
