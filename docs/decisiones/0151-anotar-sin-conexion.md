# 0151 — Anotar sin conexión: una cola en el celular y una clave por anotación en la PC

- Estado: aceptada (2026-12-30, por delegación del Dueño, `docs/tareas/DELEGADO-20261230.md`)
- Tarea: T-AND2-05
- Requisitos: RN-29, RF-24, CP-114, CP-115

## Contexto

Sin conexión con el local, el celular guarda anotaciones que no mueven plata ni precios y las sube después. Puede cortarse
en cualquier momento: antes de mandar, con el pedido en camino o con la respuesta perdida.

## Decisión

1. **Una ruta para todas**, `POST /api/celular/anotaciones`, hasta 50 por envío: `FALTANTE`, `ETIQUETA`, `COSTO_VISTO` y
   `NOTA`. No reinicia los 15 minutos del Dueño.
2. **Cada anotación en su transacción**, con su efecto y su clave (tabla `anotacion_celular`, solo agregado). Una mala no frena a
   las demás. La misma clave con los mismos datos da `REPETIDA`; con otros datos, `RECHAZADA`.
3. **`RECHAZADA` y `FALLO` son distintos.** Rechazada trae el motivo y espera a una persona (reintentar o descartar); fallo es un
   error de la PC y se manda de nuevo solo. Ninguna de las dos gasta la clave.
4. **El celular guarda antes de mandar** (base `pos-anotaciones`) y saca recién cuando la PC contestó. Si se corta, espera cada
   vez más antes de insistir.
5. **Sube con alguien adentro que pueda hacerlo:** el costo visto, solo el Dueño (RN-24); la nota, el Dueño o un Cajero (RN-30);
   faltantes y etiquetas, cualquiera.
6. **Queda a nombre de quien la anotó**, según el celular, que la PC no puede comprobar; por eso también guarda quién la subió. Una nota
   no queda como del Dueño si la sube otro, ni a nombre de un Encargado: queda a nombre de quien la sube.
7. **La hora es la del celular.** Una adelantada, o de más de 180 días, se toma como ahora. Un faltante anterior a una compra
   o a un «Ya hay» no vuelve a aparecer.
8. **El costo visto usa la misma clave** en el envío directo y en la cola: si el primero había entrado, no se repite.

## Alternativas

- Repetir los pedidos comunes desde el celular: una etiqueta o una nota no tienen clave y podrían entrar dos veces.
- Usar `solicitud_celular`: su lista de tipos está cerrada y guarda precios.
- Un lote entero en una transacción: una anotación mala frenaría a todas.

## Consecuencias

- **El costo visto en cola guarda su importe en el celular aunque entre otra persona o se dé de baja el celular.** La pantalla nunca lo muestra. Borrarlo sería perder lo que el Dueño anotó.
- Un celular con el reloj corrido puede ordenar mal un faltante contra un «Ya hay». Se corrige con un toque.
- Una etiqueta pedida sin conexión que alguien ya imprimió en el medio se pide otra vez: sobra una etiqueta.
- La compra encargada (T-AND2-03) y las fotos (T-AND3-01) suman sus tipos a esta cola.
