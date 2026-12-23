# Propuesta 0068 — Etiquetas, Carteles y Modelos: los modelos del sistema se pueden eliminar y las tres pestañas trabajan igual

- Estado: propuesta (pedido del Dueño, 2026-12-22; ya programada, falta aplicar el texto al documento maestro)
- Detectada en: revisión de «Etiquetas» y sus pestañas (2026-12-22)
- Sección del documento maestro: RF-15, RF-16, 7.2 (`MODELO_CARTEL_FIJO`, `MODELO_CARTEL_PREDETERMINADO`) y 11 (pantallas)

## Motivo

Las tres pestañas hacían lo mismo de tres maneras distintas, y los modelos que trae el sistema no se podían sacar. El Dueño pidió más consistencia y poder eliminar modelos («tambie quisiera que se puedan eliminar los modelos», «lo que me recomiendes pero hace los 6 puntos», 2026-12-22).

## Texto actual

> **RF-15** […] Se pueden eliminar, salvo la etiqueta clásica del sistema. Al imprimir se elige el modelo.

> **RF-16** […] aparecen en la galería de modelos con su vista previa. […]

> Sección 11, «Etiquetas y carteles»: Pantalla de Gestión (grupo «Día a día») con tres pestañas: «Etiquetas de góndola», «Carteles de oferta» y «Mis modelos». […]

## Texto propuesto

> **RF-15** (se reemplaza «Se pueden eliminar, salvo la etiqueta clásica del sistema. Al imprimir se elige el modelo.») **Se pueden eliminar todos menos la etiqueta clásica: los que subió el Dueño, para siempre; los del sistema se pueden volver a poner. Al imprimir se elige el modelo; los productos a los que ese modelo no les sirve (un pesable con uno sin precio por kilo) salen con la clásica, y la pantalla avisa antes cuántos son.**

> **RF-16** (se agrega) **Los modelos de cartel del sistema también se pueden eliminar y volver a poner, salvo los que hacen falta para que ninguna oferta quede sin cartel (Verdulería, 2x1, Combo, Precio, Condición y al menos uno entre Precio gigante y De la semana). Se puede marcar un modelo de cartel como el que se usa siempre; si no sirve para la oferta o el lugar, se usa el último usado.**

> Sección 11: **Pantalla de Gestión con tres pestañas: «Etiquetas», «Carteles» y «Modelos». En las dos primeras se elige a la izquierda (buscador, casillas, pendientes de imprimir arriba, «Quitar de la lista») y a la derecha están el modelo, la vista previa e «Imprimir». «Modelos» muestra todos los modelos de etiqueta y de cartel, los del sistema y los subidos, con «Usar siempre», «Probar» y eliminar.**

En 7.2:

> `MODELO_CARTEL_FIJO`: `clave` (PK), `activo`, `updated_at`. `MODELO_CARTEL_PREDETERMINADO`: una sola fila, con un modelo del sistema, uno subido o ninguno. `MODELO_ETIQUETA` suma `fabrica` (clave del modelo del sistema; NULL en la clásica y en los subidos).

## Impacto

- Pruebas: CP-76 (el selector ya no vuelve a la clásica con un pesable tildado: avisa e imprime ese con la clásica).
- Código: migración 0066, ADR 0082.
- La cola de carteles ya no muestra en pantalla los impresos y descartados; los datos siguen guardados y en `GET /api/carteles?estado=`.
