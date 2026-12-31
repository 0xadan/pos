# Revisión — T-AND3-03

Dos revisores sobre el código, en una ronda: uno de dinero, que miró también datos, alcance y seguridad, y otro de caja. No se lanzaron por separado los cinco previstos en el plan. La comparación con la lámina la hizo el orquestador con capturas. Sin bloqueantes.

| Gravedad | Hallazgo | Qué se hizo |
| :--- | :--- | :--- |
| Importante | Sin conexión se borraba la ganancia ya vista | Queda con el día que se leyó; prueba en rojo primero |
| Menor | Lo visto ayer, mirado hoy sin conexión, decía «Vendido hoy» (los dos revisores) | Dice «Vendido el 30/12»; prueba en rojo primero |
| Menor | Si fallaba la consulta de vencimientos, el Cajero tampoco veía notas ni etiquetas | Falla aparte; prueba en rojo primero |
| Menor | «Por vencer» no se leía de nuevo al volver la conexión ni al volver a la app | Se lee de nuevo. Sin prueba automática |
| Menor | El Inicio del Cajero no se actualizaba al volver a la app | Se actualiza. Sin prueba automática propia: la e2e lo mira con el Dueño |
| Menor | Nada probaba la relectura sola ni el olvido al cambiar de persona | Agregado a la e2e. No se comprobó que falle rompiendo el código |
| Menor | «No queda guardado» no miraba IndexedDB | La e2e ahora la recorre |
| Menor | La ganancia no está en RF-79 | Está en la lámina `04b`; anotada en `DELEGADO-20261230.md` |

## Comparación con la lámina
Se miraron el Inicio del Dueño (con y sin conexión), el día, el Inicio del Cajero y «Por vencer». Coinciden con `04q`. No se capturaron «Este turno», «Nada pendiente», «Nada por vencer» ni el tema oscuro.
