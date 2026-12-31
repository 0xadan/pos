# Revisión — T-AND3-06

Revisores: alcance, datos (miró también seguridad y pruebas) y caja (comparó con las láminas).

| Gravedad | Hallazgo | Qué se hizo |
| :--- | :--- | :--- |
| BLOQUEANTE | Una compra cargada antes y unida al pedido después de recibir no consumía la recepción: «Llegó» podía cargar lo mismo dos veces | `sinCompraPosterior` mira también cuándo se unió; prueba que fallaba antes del arreglo |
| IMPORTANTE | Con una compra parcial ya cargada, la PC no decía qué faltó de la segunda entrega | Columna «Con el celular» en la comparación, con lámina y e2e |
| IMPORTANTE | Ninguna prueba HTTP comprobaba que una recepción ya cargada no se ofrece, ni que un pedido cerrado sale sin ella en la lista | Agregadas; las mutaciones ahora fallan |
| IMPORTANTE | RF-98 dice que al terminar abre la compra, y se abre en la PC | Va en la propuesta 0186 |
| MENOR | Faltaban pruebas de la clave (vacía, larga, de otro pedido), de las piezas en una entrega parcial y de la foto por HTTP | Agregadas |
| MENOR | Marcado recibido sin cargar la compra, no se veía lo anotado | La comparación lo muestra. Sin prueba en pantalla; la respuesta del servidor sí está probada |
| MENOR | `PedidoEnviado` del celular se llamaba igual que la pantalla de la PC; `kilos()` repetía `formatearKgCorto` | Renombrado a `PedidoPorRecibir`; se usa la que ya había |
| MENOR | `FotosRemito` y `PanelEncargo` repiten la miniatura | Se deja: una elige la hoja a leer y la otra solo la abre |
| MENOR | Las capturas de la PC son a 1366 y la lámina a 1920 | Se deja: se compararon igual |

Segunda ronda, solo sobre las correcciones: datos y caja las dieron por resueltas. Queda un caso raro que se acepta: si una compra unida antes de recibir se saca del pedido y se vuelve a unir después, la recepción deja de ofrecerse y hay que recibir de nuevo.
