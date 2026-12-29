# Estado — ocho errores de la simulación (SIM-20261228)

Fase actual: cerrada, con el OK del Dueño (2026-12-28) · rama `agentes/auditar` · motor claude.
Origen: `docs/tareas/SIM-20261228/ERRORES.md` (G1, G2, M1 a M6). Pedido por el Dueño (2026-12-28).

## Qué pasaba y qué se hizo
- **G1** (RN-21, ADR 0062): el pedido se anotaba en la PC antes de saber si pedía PIN, y al reabrir se mandaba solo. Si el
  servidor pide el PIN se borra, y se vuelve a anotar al mandarlo con el PIN (`flujoCobroCC.svelte.ts`).
- **G2** (RN-09): la ventana exigía documento. El anónimo sin cambios va con `receptor: null` (`receptorDelReenvio`).
- **M1** (RF-21, ADR 0102): `reanudar` no devolvía la espera, así que la ventana quedaba con los datos de fábrica.
- **M2** (RF-65, RF-92): los porcentajes no se guardan; se deducen de los importes y el backend los comprueba
  (`compraPrecargada.ts`). Los costos guardados no cambian. Sin migración.
- **M3**: `destrabar` leía un dato (`receptor`) que la respuesta no trae.
- **M4**: con el Dueño verificado no se mostraba el campo del PIN, y el error iba adentro de ese campo.
- **M5**: decisión del Dueño (2026-12-28): no dejar guardar, como en Proveedores. Cobrar no se frena (ADR 0104).
- **M6** (RN-22, ADR 0024): `anuladoDeLote` suma las ventas anuladas a los cobros de cuenta anulados.

## Queda anotado, sin corregir
- G1: si se corta en el instante entre mandar el primer pedido y la respuesta que pide el PIN, el pedido sigue anotado.
- M2: con costos de pocos pesos, el porcentaje de «otros» puede salir 5,3 % en vez de 5,25 %. Los importes no cambian.
- M2: en un pack, el precio sin impuestos se rearma por unidad ($1.000,02 por $1.000). Si después se cambia el IVA de la
  boleta, el costo de ese pack se puede mover un centavo.
- M2: al saltear un producto dado de baja, el descuento queda entero sobre los demás (ya pasaba).
- M6: una devolución de una parte no se resta del lote. No hay regla escrita: lo decide el Dueño.
- M5: un CUIT con guiones (27-12345678-0) no se acepta en la ficha: hay que escribirlo sin guiones (ya pasaba).
- Corregir y reenviar: con condición IVA 1, 4 o 6 y un DNI, lo rechaza recién el servidor y se pierde lo escrito (ya pasaba).

## Revisión
- `revisor-pagos`: un caso de M6 (tarjeta más fiado, devueltos en turnos distintos), corregido con su prueba.
- `revisor-dinero`: un renglón bonificado hacía perder los impuestos en M2, corregido con su prueba.
- `revisor-fiscal`: dos leves (mensaje con el número vacío, error viejo a la vista), corregidos.

## Verificación (2026-12-28)
- Cada arreglo tuvo antes una prueba en rojo. `make test` (7.459 de Vitest y todo Go), `make lint` y la suite e2e entera
  (1.096), en verde.
