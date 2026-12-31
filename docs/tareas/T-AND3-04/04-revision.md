# Revisión — T-AND3-04

Revisores: datos (miró también seguridad, alcance y pruebas del backend) y caja. No se lanzaron aparte los seis previstos en el plan. La comparación con la lámina la hizo el orquestador con capturas. Una ronda, sin bloqueantes.

| Gravedad | Hallazgo | Qué se hizo |
| :--- | :--- | :--- |
| Alta | Tocar el rubro ya elegido dejaba la lista cargando para siempre | Corregido; está en la e2e |
| Alta | En la lista, lo que tardaba en imprimir cerraba la pregunta de otro producto | Se compara el producto, y mientras imprime no se cierra |
| Media | En la cámara, la misma protección no funcionaba en el build | El producto viaja en la respuesta; la e2e cubre que no se cierre |
| Media | Una lectura tardía de «Consultar» aparecía como pregunta de control | Se descarta si cambió el modo. Sin prueba automática |
| Baja | Al cortarse la conexión, la lista ya cargada se tapaba con el error | Queda a la vista; está en las capturas |
| Baja | Se podía contestar dos veces mientras imprimía | No se cierra mientras imprime |
| Baja | La cuenta se borraba al volver a entrar la misma persona | Se borra solo si entra otra. Sin prueba automática |
| Baja | Un control de un producto sin precio fijo se guarda igual | Se deja: la app no lo permite y la lista lo excluye |
| Baja | Sin prueba: el tope de 100 y la firma con otro usuario | Se deja: la firma es la de todas las anotaciones (ADR 0151) |

La lista tarda 4,1 ms con 4.000 productos y 100.000 controles, en una base sintética.

## Comparación con la lámina
Se miraron Imprimir, la lista, la pregunta (con y sin conexión), la etiqueta impresa, los cinco modos y la vista simple. Coinciden con `04b` y `04r`. No se capturaron la oferta, «No queda nada por mirar acá», «Cambió el…» ni el tema oscuro.
