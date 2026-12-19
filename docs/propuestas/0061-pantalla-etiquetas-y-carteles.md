# Propuesta 0061 — Pantalla «Etiquetas y carteles» y ayudas detrás del «?» (sección 11)

- Estado: aprobada y aplicada (Dueño, 2026-12-18, v3.17; sobre los bocetos de `../pos-rediseno/mejora-interfaz-3/` 03 a 06: «apruebo todas»)
- Detectada en: pedido del Dueño (2026-12-18: «siento que hay varias pantallas… mucha redundancia», «mucho texto de explicaciones»)
- Secciones del documento maestro: 11 (pantallas), RF-15, RF-16

## Motivo
Etiquetas de góndola y carteles de oferta están repartidos en siete ventanas (modal de Productos, el mismo en la caja, modal «Cartel» por oferta, lote, «Lista de ofertas», «Modelos de etiqueta» y «Mis modelos de cartel»). Además hay frases explicativas fijas en muchas pantallas.

## Texto propuesto (sección 11)
> **Etiquetas y carteles** (Gestión, grupo «Día a día»): una pantalla con tres pestañas, «Etiquetas de góndola», «Carteles de oferta» y «Mis modelos». En las dos primeras se elige a la izquierda (buscador por nombre o código, casillas, pendientes de imprimir arriba) y a la derecha están el modelo, la vista previa, las copias e «Imprimir». El botón «Etiquetas» de Productos, el «Cartel» de cada oferta y `Alt+E` en la caja abren esta pantalla con lo que corresponde ya elegido. «Lista de ofertas» se imprime desde la pestaña de carteles.
>
> **Ayudas**: el texto explicativo fijo se muestra solo en pantallas vacías, en errores y al tocar el «?» junto al título.

Otros cambios menores aprobados el mismo día (sin texto en el maestro salvo la fila de 11): «Control» queda solo como pestaña de Informes; «Facturación pendiente» se llama «Facturas pendientes» en la barra; un solo «Guardar · PIN» por sección de Configuración.

## Impacto
- Requisitos: RF-15 y RF-16 no cambian de alcance (misma cola, mismos modelos, mismos permisos); cambia dónde se opera.
- Tareas: T-DIS-18 y T-DIS-19.
- Código: se reusan `ColaEtiquetas`, `ColaCarteles`, `ModalCartel`, `GaleriaModelos`, `ModelosEtiqueta`, `ModelosCartel`; sin cambios de backend ni de migraciones.
