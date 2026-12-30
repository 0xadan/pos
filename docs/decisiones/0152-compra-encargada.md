# 0152 — Compra encargada: un pedido enviado, respuestas de solo agregado y nada de plata

- Estado: aceptada (2026-12-30, por delegación del Dueño, `docs/tareas/DELEGADO-20261230.md`)
- Tarea: T-AND2-03
- Requisitos: RF-78, RF-94, RN-27, RF-18, CP-106, CP-107, CP-108

## Contexto

El Dueño manda un pedido al celular de quien va al mayorista. Esa persona responde cada producto, muchas veces sin señal, y
rinde el vuelto. RN-27 dice que nada de eso cambia costos, precios, stock ni caja: eso pasa al cargar la compra.

## Decisión

1. **El pedido pasa a `ENVIADO`** como cualquier otro, sin medio, contacto ni fecha. No hay estados nuevos: el encargo es una
   tabla aparte (`pedido_encargo`), una fila por pedido, con clave y huella.
2. **Las respuestas suben por la cola de anotaciones** (ADR 0151), con dos tipos más: `COMPRA_RESPUESTA` y `COMPRA_TERMINADA`.
   Un producto por kilo se anota con el
   peso real, que puede ser más que lo pedido. Corregir es agregar otra fila; vale la última por la hora del celular. Una anterior al cierre entra aunque llegue después.
3. **Las cuatro tablas son de solo agregado**, con triggers.
4. **El permiso se mira en el servicio en cada pedido**: hay que ser el Dueño o un Cajero con «Hace las compras», y que esa
   compra sea la suya.
5. **«Sin costos» se aplica en la PC:** el último costo no sale hacia ese celular. El precio de venta nunca sale.
6. **La foto de la boleta** viaja cruda y se guarda en `<datos>/boletas-encargadas/<sha256>`; repetirla no la duplica. No la
   lee la IA hasta que el Dueño lo pide en la PC.
7. **Las cuentas** (importe, aumento, unidades por bulto) usan los mismos casos en Go y en el celular
   (`testdata/compras/encargo.json`).

## Alternativas

- Estados nuevos del pedido: cambian la máquina de estados y las pantallas que ya la usan.
- Registrar el efectivo entregado en la caja: RN-27 lo excluye.
- Una ruta propia para responder: repetiría la cola que ya resuelve los cortes.

## Consecuencias

- Un pedido encargado no se edita: se anula y se manda otro. Lo que llega después de anular se rechaza con su motivo.
- Si se saca el permiso con una compra en curso, lo que falta subir queda rechazado en el celular y se puede reintentar.
- El gastado que mostró el celular se guarda junto al que calcula la PC: si no coinciden, se nota.
- Las fotos no entran en la copia de seguridad, igual que las demás boletas.
