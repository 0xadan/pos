# Estado — T-DIS-18 Pantalla «Etiquetas y carteles»

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Correr `make test`, `make lint` y las e2e afectadas (`e2e/etiquetas-y-carteles.spec.ts` nueva y las editadas) |
| Plan aprobado | sí (propuesta 0061, decisión del Dueño) |
| Etapa | DIS |
| Modo | frontend |
| Motor | claude |

## Hecho
- Pantalla `#/etiquetas` «Etiquetas y carteles» en «Día a día» (después de Ofertas), con pestañas y subrutas `#/etiquetas`, `/carteles`, `/modelos` (`views/Etiquetas.svelte`, `components/etiquetas/`, `lib/etiquetasPantalla.ts`). El Cajero ve solo «Etiquetas de góndola».
- Etiquetas de góndola: buscador por nombre o código, «N elegidos», «Quitar de la lista», «Pendientes de imprimir», «Todos los productos», columna de modelos, vista grande «1 de N» e «Imprimir N etiquetas». El lector suma la etiqueta (RN-15).
- Carteles de oferta: cola de pendientes arriba, ofertas vigentes con casillas, «Dónde va» (4 botones), galería, vista, copias, «Imprimir N carteles» e «Imprimir lista de ofertas»; Vidriera A4/PDF sigue.
- Mis modelos: grupos «De etiqueta» y «De cartel» (Probar, Dar de baja con confirmación, «+ Subir un modelo»).
- Atajos: Productos «Etiquetas · N», Ofertas «Cartel» y selección múltiple, asistente y `Alt+E`/menú de la caja navegan a la pantalla (`stores/eleccionEtiquetas.svelte.ts` pasa lo tildado). `#/productos/etiquetas` redirige. Se sacó «Lista de ofertas» del encabezado de Ofertas.
- Borrado de lo sin uso: `ModalEtiquetas`, `ModalCartel`, `ModalCartelesLote`, `ModalListaOfertas`, `SelectorModeloEtiqueta` y sus pruebas; flags `etiquetasAbierto`/`descartar_etiqueta` del teclado de la caja.
- e2e editadas sin correr: productos-etiquetas, carteles, carteles-cola, carteles-modelos, etiquetas-modelos, gestion-diseno-a, gestion-revision, modales-diseno-d, asistente-borradores, caracterizacion-atajos y -modales (fila `etiquetas` excluida), ayudas.ts. Nueva: `etiquetas-y-carteles.spec.ts`.

## Diferencias deliberadas
- Sin copias por etiqueta: la API no las tiene (imprimir saca de la cola); no se inventó backend.
- «Imprimir lista de ofertas» fija 1 copia y sin «1 de N».
- «Quitar de la lista» en carteles suelta la selección; los pendientes reusan `ColaCarteles` (Reintentar/Descartar) y no filas con casilla. La cola se ve solo con pendientes o con error.
- «Imprimir etiqueta» de la ficha de producto (`FormProducto.svelte`, fuera de alcance) sigue imprimiendo directo: falta cambiar `imprimirEtiqueta` por `pedirEtiquetasDeProductos([id])`.
- La capa de caracterización de la caja (`lib/modalesCaja.ts`, `lib/lecturaCaja.ts`, JSON de referencia de T-DIS-01) queda intacta; el store pone `etiquetas: false`. Quitarla exige rehacer esos archivos congelados: seguimiento aparte.
- Lote de carteles: el modelo elegido se aplica a las ofertas que sirve; las demás usan el último usado.
- Los modelos de cartel de «Mis modelos» se previsualizan con la primera oferta vigente (sin ofertas, sin miniatura ni prueba).

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | `make test-frontend` verde; e2e sin correr |
