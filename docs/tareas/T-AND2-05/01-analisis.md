# Análisis — T-AND2-05

## En alcance
| ID | Qué |
| :--- | :--- |
| RN-29 | Cola de anotaciones en el celular con clave única, subida en lote al volver la conexión, y rechazos con motivo para reintentar o descartar |
| RF-24 | La franja y «Datos en el celular» suman lo que falta subir, sin dejar de decir de cuándo son los datos |
| RF-15, RF-18, RF-42, RF-91 | Etiqueta, «Se acabó», costo visto y nota del turno: lo que hoy se anota desde el celular |
| RF-95, RN-24, RN-30 | Sin conexión, los costos los ve solo el Dueño; el Encargado no toca notas |
| CP-114, CP-115 | Criterio de aceptación |

## Fuera de alcance
- Respuestas de la compra encargada y foto de la boleta: T-AND2-03, que usa esta misma cola.
- Foto de producto: T-AND3-01. El celular todavía no saca fotos de productos.
- Vencimientos: RN-29 los nombra, pero el celular no tiene dónde cargarlos y ninguna tarea del plan lo pide. Queda para el Dueño.
- Cambiar un precio, cobrar una deuda o aplicar un conteo: piden conexión (RN-29).

## Reglas
Clave única por anotación, guardada antes de mandarla; el efecto y el registro de la clave van en la misma transacción. Nada de plata ni precios. Tablas de registro de solo agregado. Una anotación rechazada no frena a las demás.

## Huecos y cómo se resolvieron
1. **Quién anotó.** La anotación guarda quién estaba adentro. Con la app bloqueada, el Dueño que entró último. Si no hay nadie, queda a nombre de quien entra cuando sube.
2. **Quién la sube.** Sube con alguien adentro que pueda hacer eso: un costo visto espera al Dueño; una nota, al Dueño o a un Cajero.
3. **La hora** es la del momento en que se anotó. Una adelantada se toma como la de ahora. Un faltante anotado antes de una compra ya cargada, o de que alguien marcara «Ya hay», no vuelve a aparecer.
4. **La etiqueta** pedida sin conexión queda en la lista para imprimir; no sale sola.
5. **Celular dado de baja:** las anotaciones quedan guardadas y suben si se vincula de nuevo.
