# Propuesta 0144 — Ofertas para todo un grupo de precio

- Estado: aprobada por el Dueño (2026-12-26: «si hacelo asi, y que se puedan mezclar sabores»); programada; aplicada al maestro (v3.32)
- Tarea: T-NUE-147
- Secciones del documento maestro: RF-14, RF-93, RN-18, 7.2 (`OFERTA`) y CP-100

## Motivo

Para poner en oferta cuatro sabores había que hacer cuatro ofertas y cuatro carteles, y un «2 ×» no se podía mezclar.

## Texto propuesto

1. **RF-14:** «Una oferta de precio o por cantidad puede ser **para todo un grupo de precio** (RF-93): vale para cualquiera de sus productos, por cantidad se mezclan entre sí, y lleva un solo cartel con el nombre del grupo. Los combos y la venta cruzada siguen siendo por producto.»
2. **RF-93:** en lugar de «Las ofertas siguen siendo por producto.»: «Una oferta de precio o por cantidad puede ser de un solo producto o de todo el grupo (RF-14); la de todo el grupo sigue al grupo: el producto que se suma entra en la oferta y el que se saca sale.»
3. **RN-18:** «Una oferta por cantidad **de todo un grupo de precio** junta las unidades de cualquiera de sus productos (una común y una sin azúcar hacen un «2 ×»).»
4. **7.2, `OFERTA`:** `int grupo_precio_id`, nulo salvo en las de todo un grupo.
5. **CP-100:** oferta para todo un grupo, mezclando.

## Impacto

- Migración `0128_oferta_grupo.sql`. Las ofertas ya cargadas no cambian.
- API: `grupo_precio_id` al crear, modificar y simular; `grupo` en la salida.
- Quedan afuera los combos y la venta cruzada.
