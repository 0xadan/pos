# 0135 — Fotos de internet por código de barras: Carrefour, Jumbo y búsqueda de las que faltan

- Estado: aceptada (Dueño, 2026-12-26, propuesta 0148, T-NUE-151)
- Cambia: ADR 0080 (fuentes y hosts de fotos) y ADR 0095 (cuándo se consultan)

## Contexto

Muestra del 2026-12-26 con 50 códigos del local: Open Food Facts, 28 con foto; con Carrefour, 43; con Carrefour y Jumbo, 44. Vea repite el catálogo de Jumbo; Día y Más Online no sumaron casi nada. La búsqueda de imágenes de Google se cierra el 2027-01-01 y no admite clientes nuevos.

## Decisión

1. **Fuentes de foto** (`adaptadores/supermercados`): `GET /api/catalog_system/pub/products/search?fq=alternateIds_Ean:{ean}` en `www.carrefour.com.ar` y `www.jumbo.com.ar`. Solo viaja el código; `User-Agent` genérico; 3 s; sin reintento ni redirecciones; 30 pedidos por minuto cada una; respuesta de hasta 2 MiB. Se toma solo la presentación con el mismo código. No completan nombre ni marca.
2. **Hosts de fotos nuevos:** `carrefourar.vteximg.com.br` y `jumboargentina.vteximg.com.br`. La descarga sigue las reglas de ADR 0080, con tope de 120 por minuto.
3. **Orden de preferencia:** Carrefour, Jumbo, Open Food Facts. En el alta se consultan a la vez que la cadena, sin alargarla.
4. **«Buscar fotos que faltan»** (`/api/fotos-internet`, solo el Dueño): recorre de fondo los productos activos sin foto con EAN válido, del más vendido al menos, uno cada 3 s. A Open Food Facts le pregunta solo si los supermercados no la tienen. Se corta a las 5 fallas seguidas. No sigue sola después de reiniciar: al volver a tocarla continúa, porque lo encontrado queda en `cache_ean`.
5. **Nada se guarda solo:** el Dueño revisa. Lo descartado queda marcado en `cache_ean` (`descartada`), sin migración, y se puede elegir igual desde la ficha.
6. **Llave** `fuentes_codigos.supermercados`; si falta, prendida.
7. **Sin restricción para publicar**, por decisión del Dueño. La fuente queda guardada junto a la foto.

## Riesgos aceptados

- Las fotos de los supermercados no son de uso libre y sus términos no se revisaron.
- Los catálogos no están comprometidos como servicio: pueden cambiar o cerrarse.
