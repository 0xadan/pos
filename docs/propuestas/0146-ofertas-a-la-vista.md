# Propuesta 0146 — Ofertas a la vista: al buscar, repetir, desde el grupo y antes de que terminen

- Estado: aprobada por el Dueño (2026-12-26: «si, … arrancá con las mejoras»); programada; aplicada al maestro (v3.34)
- Tarea: T-NUE-149
- Secciones del documento maestro: RF-14, RF-63, RF-93 y CP-102

## Motivo

Al buscar solo se veían las ofertas de precio, una terminada había que armarla de nuevo, la de un grupo se empezaba buscando un producto y Hoy avisaba recién cuando la oferta ya había terminado.

## Texto propuesto

- **RF-14:** «Una oferta terminada se puede **repetir**: abre una nueva con los mismos datos, desde hoy y por la misma cantidad de días. Hoy avisa las ofertas que terminan hoy o mañana.»
- **RF-63:** «Con una oferta por cantidad vigente que le gane al precio de hoy, el botón y la búsqueda muestran también «2 por $3.500».»
- **RF-93:** «Desde la ficha del grupo, «Armar oferta» abre una oferta nueva para todo el grupo.»
- **CP-102:** ofertas a la vista.

## Impacto

- Sin migración ni rutas nuevas. API: `oferta_cantidad` (`oferta_id`, `cantidad`, `precio_centavos` o null) en el panel, la búsqueda, el consultor y el código de la caja.
- Entre varias por cantidad se muestra la que deja la unidad más barata. En el botón, si además hay una oferta de precio, va la de precio.
- Los botones de productos por unidad salen solo en «Más usados» y sin código de barras (RF-63), así que ahí se verá poco: el lugar principal es la búsqueda.
- «Repetir» crea una oferta nueva: la terminada y sus ventas no cambian, y vuelve a controlar el margen mínimo (RN-25).
