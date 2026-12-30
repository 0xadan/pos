# Revisión — T-AND2-05 (2026-12-30)

Revisores: alcance, datos, seguridad, caja, pruebas y disenador. Sin fallas bloqueantes en el código; uno bloqueante en las pruebas.

## Corregido
| Hallazgo | Cambio |
| :--- | :--- |
| La PC contesta la sesión pero el envío se corta: insistía en bucle | Espera creciente, con prueba |
| Un Cajero podía dejar una nota firmada por el Dueño | Queda a nombre de quien la sube, con prueba |
| El texto de una nota se leía con la app bloqueada | Dice «Nota del turno» |
| Doble toque tras un corte dejaba dos anotaciones | El botón queda apagado hasta terminar |
| Deshacer con más de 50 pendientes se mandaba igual | Se filtra antes de cada envío, con prueba |
| Un reloj en 1970 fechaba mal | Más de 180 días se toma como ahora, con prueba |
| Textos: «Sube cuando entre el Dueño» de más, avisos con conexión, franja sin la hora al subir, rechazos ocultos con datos viejos | Corregidos |
| Una nota que subía sola no aparecía en Inicio | Inicio se recarga |
| Nueve cambios a propósito en el código no hacían fallar ninguna prueba | Pruebas de huella completa, faltante de dos celulares, turno de la nota, hora de la nota, cambio de persona, lectura demorada, reconexión y sin red |

## Aceptado
- El costo visto en cola guarda su importe en el celular (ADR 0151).
- Reloj corrido una hora, una etiqueta de más y nota de otro turno sin turno de origen (ADR 0151).
- Dos pestañas a la vez: «Reintentar» en una puede volver a mandar algo descartado en la otra. La app se usa instalada, en una sola.
- Detalles de tamaño de letra en la vista simple contra la lámina.
