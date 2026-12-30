# Análisis — T-AND2-03 Compra encargada

## En alcance
- **RF-78** completo · **RF-94** permiso «Hace las compras» · **RN-27** · **RF-18**: «Queda poco» y mirar desde la última compra al proveedor.
- **RN-21:** mandar un pedido a quien compra no pide PIN y se audita (`PEDIDO_ENCARGADO`). El permiso cambia con PIN, como los otros tres.
- **RN-29:** las respuestas van por la cola de T-AND2-05, con clave única.
- **Pruebas:** CP-106, CP-107, CP-108 y el escenario «Compra encargada con un precio que subió» de HU-10.

## Fuera de alcance
- Revisar y confirmar la compra desde el celular (RF-41 queda en la PC). Recepción por renglón (T-AND3-06). Tablero e Inicio nuevo del Dueño (T-AND3-03).
- Cambiar un pedido ya mandado: un pedido enviado no se edita (RF-90). Se anula y se manda otro.

## Huecos resueltos (delegados)
| Hueco | Decisión |
| :--- | :--- |
| Estado de un pedido mandado al celular | Pasa a `ENVIADO`, como cualquier otro. No hay estados nuevos: el encargo es una tabla aparte |
| «Sin costos» y el aviso de aumento | Al celular no baja el último costo, así que no hay comparación y el precio de hoy es obligatorio |
| Justo en el porcentaje | Consulta: el escenario dice «desde 10 %» |
| «Lo llevé» sin escribir precio | Cuenta el último costo; si no lo tiene, pide el precio |
| Renglón agregado a mano, sin motivo | Si está anotado toma ese motivo; si no, va sin sello |
| La foto y la IA | La PC guarda la foto; la lee el Dueño con un toque (RF-41). El celular de quien compra nunca llama a la IA |
| «Vi una oferta» | Arma el WhatsApp. No se guarda como costo visto: eso es del Dueño (RN-24) |
| WhatsApp a quién | `wa.me` sin número: elige el contacto. El sistema no tiene el teléfono del Dueño |
| Quién puede comprar | Un Cajero con el permiso o el Dueño («Voy yo») |
