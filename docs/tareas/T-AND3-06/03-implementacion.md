# Implementación — T-AND3-06

- **Backend:** migración 0145 (`pedido_recepcion`, `pedido_recepcion_item`, `pedido_recepcion_foto`), `catalogo/{dominio,servicio,adaptadores/sqlite,adaptadores/http}/recepcion.go`. En el celular: `/api/celular/pedidos/enviados` y `/api/celular/pedidos/{id}/recepcion` (y `/fotos`). En la PC: `/api/pedidos/{id}/recepcion` y `/fotos/{foto}`.
- **Celular:** `RecibirPedido.svelte`, `HojaRecibir.svelte`, `lib/recepcion.ts` y la sección «Para recibir» en `ListaPedidos.svelte`, solo para el Dueño.
- **PC:** `lib/recepcion.ts`, `stores/recepcion.svelte.ts`, `FotosRemito.svelte`; la columna «Llegó» y el aviso en `PedidoEnviado.svelte`, el estado en `PedidosLista.svelte`, y `compraDesdeRecepcion` para «Llegó: cargar la compra».
- **Pruebas primero, a medias:** la del servicio falló antes de implementar, porque no compilaba. La de la migración pasó de entrada. Las de Vitest se escribieron junto con el código, sin una corrida en rojo antes. La e2e se escribió después.
- **Cómo se escribieron los archivos:** `celular/lib/recepcion.ts` y su prueba, `HojaRecibir.svelte` y `RecibirPedido.svelte` se crearon con la terminal y no con Write, contra lo que pide `CLAUDE.md`. Después se leyó `.claude/rules/pantalla.md` y se revisaron contra esa regla. Varios archivos nuevos del backend y su prueba también se crearon así: leer `base-de-datos.md`, `seguridad.md` y `pruebas.md` contra el diff en F4.
- **«Llegó» no adivina:** si no se puede leer lo recibido, muestra el error y no abre la compra con todo lo pedido.
- **Encontrado con las capturas:** el cartel «Foto guardada» tapaba el texto de «¿Terminar?». Se sacó; «1 foto sacada» ya lo dice.
- **Distinto de la lámina de la PC:** «Pediste» sigue diciendo «2 packs · 16 u.», como hoy, y queda el botón «Copiar el texto».
- **También distinto de esa lámina:** no se muestra el nombre del archivo bajo la foto; el servidor no lo guarda.
- **Corregido en F4:** ver `04-revision.md`.
