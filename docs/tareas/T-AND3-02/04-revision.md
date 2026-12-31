# Revisión — T-AND3-02

Revisores: alcance (con seguridad) y caja, sobre el código. La comparación con la lámina la hizo el orquestador con capturas. Una ronda; las correcciones quedaron cubiertas por la e2e, salvo donde se dice.

| Gravedad | Hallazgo | Qué se hizo |
| :--- | :--- | :--- |
| Importante | El texto sin tocar quedaba guardado: con otro precio, la imagen decía uno y el texto otro | Solo se guarda lo que cambió la persona; prueba e2e |
| Importante | Después de publicar, «Atrás» volvía a abrir la oferta | Se vuelve de verdad en el historial; prueba e2e |
| Menor | Sin permiso de cámara, «Escribir el código» dejaba la foto trabada | El botón no aparece en ese caso. Sin prueba automática |
| Menor | Al salir mientras la IA pensaba, se perdía el texto y el cupo | Queda para cuando se vuelve. Sin prueba automática |
| Menor | Entrada por «Más › Ofertas» y medidas de los diseños, sin anotar | Anotadas en `DELEGADO-20261230.md` |

## Comparación con la lámina
Se miraron los cuatro diseños, varias ofertas, sin foto, texto nuevo, la pregunta, sin Compartir y la lista. Se corrigieron tres diferencias: franjas en la lista, los dos botones de abajo que se pasaban del margen y «hoy» solo en un renglón.
