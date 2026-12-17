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
