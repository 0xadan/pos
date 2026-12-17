# Propuesta 0052 — «Lista de ofertas» de las ofertas elegidas (7.2 `COLA_CARTEL`, RF-16)

- Estado: rechazada; el Dueño eligió la alternativa B (2026-12-17): se saca el botón «Lista de ofertas» de la barra de selección
- Detectada en: T-PC5-03, plan de pantalla (Parada 1, 1.ª vuelta del Dueño delegado, 2026-12-17)
- Sección del documento maestro: 7.2 (entidad `COLA_CARTEL`); RF-16 (sección 3)

## Motivo
El diseño de Ofertas que aprobó el Dueño el 2026-12-16 (`docs/tareas/T-PC5-03/diseno.md`, «Aprobado por el Dueño», punto 2) tiene dos botones «Lista de ofertas». El de la cabecera imprime todas las vigentes. El de la barra de selección imprime **solo las elegidas**. El maestro solo prevé la lista de las vigentes:
- En `COLA_CARTEL`, `oferta_id` nulo quiere decir «Lista de ofertas», y no hay dónde guardar qué ofertas lleva una lista.
- El backend arma la versión de una lista sin oferta con las vigentes. Por eso la lista de las elegidas siempre se rechaza como desactualizada (409), al imprimir y al reintentar desde `Alt+E`.

## Texto actual
7.2, entidad `COLA_CARTEL` (línea `oferta_id`):
> `        int oferta_id FK "NULL = Lista de ofertas"`

RF-16 (última oración):
> Se pueden imprimir varias ofertas en lote y una «Lista de ofertas» vigentes en un ticket.

## Texto propuesto
7.2, entidad `COLA_CARTEL`, una columna nueva debajo de `oferta_id`:
> `        int oferta_id FK "NULL = Lista de ofertas"`
> `        string ofertas_ids "ids de las ofertas de la lista, separados por coma; NULL = las vigentes"`

RF-16 (última oración):
> Se pueden imprimir varias ofertas en lote y una «Lista de ofertas» en un ticket, con las vigentes o con las ofertas elegidas.

Historial de decisiones: una fila «La "Lista de ofertas" puede ser de las vigentes o de las ofertas elegidas; la cola guarda cuáles para controlar la versión al reintentar (propuesta 0052)».

## Impacto
- Requisitos / CP: RF-16 suma la lista de las elegidas. No cambia CP-73. La prueba de la lista de las elegidas la agrega T-PC5-03.
- Tareas del plan: T-PC5-03 (Tanda 2 del backend y el botón de la barra en la Tanda 3). La tarea no cierra hasta que el Dueño responda.
- Código:
  - Migración aditiva: `cola_cartel.ofertas_ids TEXT NULL`. Hay que sumar la columna al trigger de inmutabilidad. Solo puede tener valor si `oferta_id` es nulo.
  - `GET /api/ofertas/carteles?ids=` devuelve `version`, que es la `VersionLista` de esas ofertas en el orden pedido.
  - `POST /api/carteles/imprimir` acepta `ids=1,2,3` sin `oferta_id`. Con `ids` y `oferta_id` juntos responde 400.
  - El reintento (`POST /api/carteles/{id}/imprimir`) recalcula la versión contra esos mismos ids. Si alguna oferta ya no se puede imprimir, responde 409 `oferta_no_imprimible`.
- **Riesgo alto**, porque hay migración: revisan revisor-datos y revisor-pruebas.
- ADR 0068: se actualizan la sección de versión y la de la cola.

## Alternativas
- **B. Sacar el botón «Lista de ofertas» de la barra de selección.** Queda solo el de la cabecera (las vigentes), sin migración y sin tocar el maestro. Cambia un diseño de Ofertas que aprobó el Dueño, así que también lo decide él.
- Imprimir la lista de las elegidas sin control de versión: un cambio de precio podría salir con datos viejos, en contra de ADR 0068. Descartada.
