# Revisión — T-AND3-01

Ronda 1, con dos revisores: uno miró seguridad, datos y alcance; el otro, la pantalla contra la lámina. Ronda 2, sobre las correcciones y solo leyendo el código: sin hallazgos.

| Gravedad | Hallazgo | Qué se hizo |
| :--- | :--- | :--- |
| Bloqueante | La linterna y la nitidez iban en el mismo pedido y Chrome lo rechaza | Van por separado. **Sin prueba automática:** la cámara falsa no tiene linterna (`PARA-EL-DUENO.md`) |
| Bloqueante | Al volver la conexión, la hoja de la ficha mandaba otra vez la foto a Google | La hoja guarda lo que muestra al abrirla; prueba e2e |
| Importante | Con el PIN vencido la foto se descartaba | Queda pendiente; prueba en Vitest |
| Importante | Al ocultar la app con la hoja abierta, «Atrás» cerraba aun guardando | Con la foto sacada, «Atrás» es solo de la hoja. Sin prueba automática |
| Importante | La cruz no cerraba la cámara al encuadrar | Corregido; prueba e2e |
| Menor | Una foto vieja podía pisar a una más nueva si la primera fallaba | Las nuevas esperan; prueba en Vitest |
| Menor | Textos: «sube sola», fondo que no se quitó, «La foto va a Google» | Corregidos |
| Menor | Se podía quitar el fondo con otra foto por subir | El botón no aparece |
| Menor | Cambiar de modo antes de que conteste dejaba el encuadre | Se vuelve a mirar el modo |
| Menor | Mientras quita el fondo la cruz no hace nada | Queda: es como en las demás hojas, y el texto dice cuánto puede tardar |

## Comparación con la lámina
Se miraron las capturas de encuadrar, foto sacada, antes y después, sin conexión y ficha: coinciden con `04o`.
