# Análisis — T-AND3-06

## En alcance
- **RF-98:** en un pedido enviado, «Recibir» en el celular lista lo pedido para tildar lo que llegó y corregir la cantidad; «Llegó todo» tilda el resto; admite la foto del remito. Al terminar abre la compra con lo recibido y el último costo, como «Llegó» de RF-18, y deja anotado lo que faltó.
- **CP-117:** pedido de 2 packs, llegó 1: la compra se abre con 1 y el pedido anota que faltó 1.
- Lámina: `04b-pantallas.html`, «Recibir mercadería».

## Ya existe
- El pedido enviado, «Llegó: cargar la compra» y la comparación con lo comprado, en la PC.
- Las fotos de la boleta de la compra encargada, con su carpeta y su control de repetidas.

## Huecos, decididos por delegación
1. **La compra se abre en la PC,** con «Llegó». El celular no tiene pantalla de compras ni lámina, y la compra cambia costos y stock: se revisa con la boleta. El celular solo guarda lo recibido.
2. **Solo el Dueño.** Cargar compras y ver los pedidos enviados es suyo; `01-alcance.md` §6 lo pone así.
3. **Una compra encargada no se recibe:** ya tiene sus respuestas (RF-78).
4. **Entregas en partes:** se lista lo pedido menos lo que ya entró en compras del pedido.
5. **Corregir:** hasta que se carga la compra se puede volver a entrar; vale la última recepción. Las anteriores no se borran.
6. **Lo que queda sin tildar no llegó.** Antes de terminar se avisa cuántos son.
7. **Puede llegar más que lo pedido,** o packs sueltos: se anota lo que llegó.
8. **Pide conexión:** RN-29 no nombra la recepción. Lo tildado sigue en pantalla si se corta y se reintenta con la misma clave.
9. **Dónde se guarda:** tres tablas nuevas (7.2, propuesta 0186). La foto va con las de las boletas, fuera de la copia de seguridad.
10. **El pedido sigue «enviado»** después de recibir: lo cierra la compra, como hoy. No hay estados nuevos.

## Reglas
Base de datos (solo agregado, clave única), seguridad (nada nuevo sin permiso; no está en RN-21), pantalla (lámina antes).
