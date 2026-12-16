# Diseño — T-PC5-02 «Publicar» una oferta

Bocetos en `../pos-rediseno/bocetos/T-PC5-02/` (`project/*.dc.html`, PNG en `render/`, generador `gen/gen.py`). **Aprobado por el Dueño (2026-12-15) con los cambios de abajo.**

## Artboards (18)
- Pantalla, 1366×768: `Publicar` (posteo), `PublicarEstado` (HU-22), `PublicarCombo` (oferta de varios productos), `PublicarCopiado` (copiado + publicada), `PublicarBorrador` (borrador o vencida), `PublicarFinalizada`, `PublicarSinPortapapeles`, `PublicarSinInternet`, `PublicarNoCarga`.
- Piezas a tamaño real, 1080×1350 y 1080×1920: `PiezaUnicaPosteo/Estado`, `PiezaComboPosteo/Estado`, `PiezaGrillaPosteo/Estado`, `PiezaFindePosteo/Estado`, `PiezaSinFotoPosteo`.

## Base y patrones
- Base: `CartelImprimir` (modal con opciones a la izquierda y vista previa en panel `superficie-2`) y `ResumenCopiado` (pie con «✓ Copiado» y WhatsApp). Modal de 1100×700 (guía §2.3).
- Guía: segmentado §3.2 (formato), botón de opción de `CartelImprimir` (plantilla), campo §3.5 (texto), aviso de una línea §3.9 y `BackupNoCarga`, insignia §3.8 (publicada), deshabilitado §3.1, sin red §3.10.
- Piezas: no hay artboard de imagen para redes; se arman con la paleta (fondo, tinta, superficie, borde) y la jerarquía de los carteles (§6): precio, producto, «Antes» tachado, vigencia.

## Textos fijados por el maestro o el contrato
- «Copiar imagen», «Copiar texto», «Abrir WhatsApp Web» (HU-11); «Estado» (HU-22); «Oferta única», «Combo», «Grilla», «Fin de semana» (CU-04); «Posteo» (RF-73, entrada).
- `texto_propuesto` y `vigencia_texto` («Válido del 18/12 al 20/12.») tal cual los manda la API; «Publicada el dd/mm hh:mm» (entrada; se le sumó «✓»).

## Decisiones
1. «Publicar» es un modal sobre Ofertas, igual que el cartel: se abre sobre la lista o la ficha de T-PC5-01 sin cambiar su marco.
2. Las tres acciones van en el pie, en el orden de HU-11; al copiar, el botón pasa a «✓ Imagen copiada» / «✓ Texto copiado». «✓ Publicada el 15/12 10:20» queda a la izquierda del pie.
3. No se muestran las medidas en píxeles: la forma de la vista previa alcanza.
4. Plantillas: con un producto, «Oferta única» y «Fin de semana»; con dos o más, «Combo», «Grilla» y «Fin de semana». Las que no aplican se ven deshabilitadas, no se ocultan.
5. «Grilla» = una tarjeta por producto de la misma oferta (hasta 4, de a 2). «Fin de semana» = la misma pieza en negro con el rótulo «FIN DE SEMANA».
6. La pieza titula con cantidad + producto si hay uno solo y con el título de la oferta si hay varios (el título de HU-11 ya trae el precio y lo repetiría).
7. Sin foto: el nombre grande ocupa el lugar de la foto (`PiezaSinFotoPosteo`). Sin logo: nombre del comercio (plan, hueco 6).
8. Estado: nada importante en los 230 px de arriba ni en los 270 de abajo (los tapa WhatsApp).
9. Finalizada: aviso «Esta oferta ya terminó.»; se copia igual y no aparece «Publicada». El mensaje del 409 no se muestra.
10. Sin internet: aviso y «Abrir WhatsApp Web» deshabilitado; copiar sigue andando.

## Decisiones del Dueño (2026-12-15)
1. «Publicar» se abre desde un botón en cada fila Vigente de la lista y en la cabecera de la ficha (lo dibuja T-PC5-01).
2. «Grilla» = productos de una sola oferta. «Fin de semana» siempre disponible.
3. Texto propuesto sin repetir la oferta: «¡Oferta! <título>» + vigencia (se corrige en el backend).
4. Borrador o vencida: un solo aviso, «Esta oferta no está vigente.».
5. Finalizada: «Esta oferta ya terminó.», sin el mensaje literal del 409.
6. Sin «Guardar imagen» (a ideas). Nombre del comercio en vez de logo (plan, hueco 6; logo a ideas).
7. Nombres o precios largos: la letra se achica hasta dos líneas (al programar).
