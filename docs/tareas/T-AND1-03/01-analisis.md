# Análisis — T-AND1-03 Asistente desde el celular

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| RF-82 (AND-1) | Preguntar desde el celular del Dueño, con los datos usados a la vista. Todo se procesa en la PC |
| RF-83 (AND-1) | Lo que la misma API ya deja: borradores y foto de boleta. En el celular se avisa y se dice dónde se revisa |
| RN-24 | Solo el Dueño, funciones del catálogo, cupo, 6 pasos y 90 s. Ya está en el backend |

- Escenario `@AND-1` de HU-23: «¿cuánto se vendió hoy por medio de pago?» coincide con el informe del día en la PC.
- CP-55 (sin internet), CP-56 (Cajero y Encargado: 403 sin consultar a la IA).

## Lo que ya está
- La API entera (T-PC5-10, T-PC6-09). Está cerrada para celulares en `permisos.Celular`.
- `Exento` ya vale en un celular mientras la llave del Dueño está vigente: no hace falta tocar el servicio.
- Láminas: `docs/diseno/android/04b-pantallas.html`, «Asistente · consulta» y «Asistente · cargala».

## Huecos y cómo se resuelven
- El plan dice «sin funciones nuevas (RF-82)», pero RF-83 también es AND-1 y la lámina aprobada tiene la cámara: se incluye la foto, sin backend nuevo.
- Revisar la compra en el celular no existe ni tiene tarea: la tarjeta dice que se revisa en la PC.
- Falta dibujar historial, datos usados, borradores, foto por mandar y los casos sin respuesta: lámina `04j`.
- Fiado y señas no salen por medio de pago en el asistente (RN-24, ya decidido): coinciden los demás medios.

## Fuera de alcance
- «Armar una oferta con estos», «Proponer con IA», configurar la IA y revisar o cargar compras desde el celular.
