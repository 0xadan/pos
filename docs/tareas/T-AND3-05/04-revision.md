# Revisión — T-AND3-05

Revisores: datos (miró también seguridad y pruebas), caja y alcance. No se lanzaron aparte seguridad, pruebas ni diseñador, previstos en el plan; la comparación con la lámina la hicieron el revisor de caja y el orquestador. Una ronda, sin bloqueantes. Los arreglos no pasaron por una segunda ronda: los cubren las pruebas.

| Gravedad | Hallazgo | Qué se hizo |
| :--- | :--- | :--- |
| Alta | Si «Sumar» entraba y se perdía la respuesta, repetirlo sumaba dos veces | La clave se olvida solo al volver a leer el producto o sin la hoja abierta; e2e y Vitest |
| Media | Si otro celular cerraba el conteo, guardar fallaba siempre hasta salir | Se relee y se puede guardar; e2e |
| Media | Aplicar y descartar usaban el conteo del momento, no el que se vio | Se guarda lo visto al abrir la hoja. Sin prueba automática en pantalla |
| Media | Un corte después de aplicar dejaba la hoja trabada | Lo resuelve lo anterior: repetir contesta lo mismo. Sin prueba automática en pantalla |
| Media | «Atrás» mientras se guardaba escondía el error | No hace nada hasta terminar. Sin prueba automática |
| Baja | Al salir antes de la respuesta, la hoja aparecía igual | Se descarta. Sin prueba automática |
| Baja | Descartar borraba sin aviso lo contado en otro celular | `Descartar` también recibe `hasta`; prueba del servicio |
| Baja | Faltaba probar varios «Aplicar» a la vez | Agregada |
| Baja | Descartar no queda en la auditoría | Se deja: RN-21 no lo pide y `conteo_stock.cerrado_por` dice quién |
| Baja | Dos «Contar» del mismo producto a la vez: vale el último | Se deja; está en `PARA-EL-DUENO.md` |
| Baja | Una venta entre contar y guardar, o sin pasar a la caja, sale como diferencia | Se deja; está en `PARA-EL-DUENO.md` |

## Comparación con la lámina
Se miraron la lista, la hoja con la cámara, «ya contado», Más, sin conexión, el PIN, aplicado, «Contalo de nuevo» y descartar. Coinciden con `04b` y `04s`, salvo lo anotado en `03-implementacion.md`. No se capturaron los kilos, «No controla stock», el control apagado, la vista simple ni el tema oscuro.
