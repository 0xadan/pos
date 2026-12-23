# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Cajero** de un almacén, verdulería y fiambrería en Argentina. Atiende apurado, con clientes esperando, muchas veces no es técnico. Trabaja con lector de códigos, teclado y mouse.
- **Dueño**, que también atiende la caja (confirmado el 2026-12-22: «estamos los 2»). Además carga productos y compras, controla precios y márgenes, cierra la caja, factura y revisa cómo va el negocio.

## Product Purpose

Punto de venta a medida que reemplaza a StarPOS: vender y cobrar rápido, facturar en ARCA cada pago digital, y llevar catálogo, compras, fiado, cierres e informes en una sola PC. Éxito: el cajero cobra sin levantar las manos del teclado y sin dudar de qué pasó con un pago; el Dueño resuelve su gestión sin jerga técnica.

## Positioning

Hecho para un solo local y sus reglas reales: varias cuentas de cobro con CUIT distinto, una factura por cada pago digital, pesables y genéricos de precio libre, fiado con límite, y atajos de teclado compatibles con StarPOS que el cajero ya sabe de memoria.

## Operating Context

- PC del local: Elipos 4210 (i5-4210U, 4 GB de RAM), Linux Mint Xfce, Tauri 2 (WebKitGTK). Resolución sin confirmar: tiene que entrar en 1024×768 y 1366×768 y escalar hasta 1920×1080.
- Aplicación de escritorio para mouse y teclado. No es táctil: sin botones gigantes ni teclado numérico en pantalla.
- Lector de códigos, impresora Epson TM-T20II de 80 mm con cajón, balanza etiquetadora, QR impreso de Mercado Pago, terminal Point.
- En la caja mandan el teclado y el lector (modos Escaneo, Búsqueda y Modal). Toda acción tiene además un control visible para el mouse. Los atajos no van escritos en los botones: se ven al mantener Alt o en la ayuda `H`.
- Funciona sin internet para efectivo, fiado, medios a mano, búsqueda y cierre.

## Capabilities and Constraints

- Requisitos y reglas: `docs/analisis-funcional.md` (v3.19) y `CLAUDE.md`. El diseño es libre; las reglas del negocio no.
- Inventario funcional de pantallas: `../pos-rediseno/desde-cero/INVENTARIO.md`.
- Liviano: sin desenfoques, sombras pesadas, animaciones largas ni librerías nuevas.
- Fichas con todo a la vista: sin plegables ni «Más datos».
- Importes como `$1.250,50`. Textos en español rioplatense, cortos y sin jerga.
- Solo tema claro. Android queda fuera por ahora.

## Brand Commitments

- Local: «El Molino», Luis Braille 763.
- Letra Inter, ya incluida en el proyecto (ADR 0076); otra letra solo con aprobación del Dueño.
- El rediseño no toma nada de los estilos anteriores («Mostrador», «Almacén»).

## Evidence on Hand

- Datos reales del comercio en `config/comercio.json`; atajos en `config/atajos.json`.
- Exportes de StarPOS en `testdata/starpos/`.
- No hay logo ni fotos de marca: no inventarlos.

## Product Principles

1. La venta no se frena: nada tapa el ticket ni le roba el foco al lector.
2. Siempre se sabe qué pasó con la plata: cobrado, esperando, incierto o rechazado, dicho con palabras.
3. El teclado es el camino rápido y el mouse el camino visible; ninguno es el único.
4. El Dueño ve todo de un vistazo; el cajero ve solo lo que necesita.
5. Lo delicado pide PIN y deja rastro; lo irreversible se confirma.

## Accessibility & Inclusion

Contraste AA como mínimo. Ningún estado se comunica solo con color: lleva ícono o palabra. Foco de teclado siempre visible. `Enter` confirma y `Esc` cierra.
