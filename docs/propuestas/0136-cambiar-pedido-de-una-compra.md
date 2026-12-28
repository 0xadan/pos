# Propuesta 0136 — Cambiar el pedido al que quedó unida una compra

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto D41 (anotado en `docs/ideas.md` desde T-PC6-03)
- Sección del documento maestro: RF-90, RN-21, sección 7.2, HU-14 y un CP nuevo
- Decisión técnica: necesita ampliar el ADR 0069 (punto 9, «el vínculo no se cambia después», y punto 10, cierre del pedido)

## Motivo
Le hiciste dos pedidos a Distribuidora Sur, uno el 10/12 y otro el 17/12. Llega la mercadería del 17, cargás la compra y, sin querer, elegís el pedido del 10. O te olvidás y la dejás «Sin pedido». La compra está bien: lo único mal es a qué pedido quedó unida.

Desde ahí el sistema te informa mal: dice que lo del 10 llegó, que lo del 17 falta entero y, si las cantidades coinciden, cierra solo el pedido equivocado.

Hoy la única salida es «Corregir», que **anula la compra entera y abre otra**. Para un error tan chico es mucho:

- mueve costos y stock para atrás y otra vez para adelante, y anula el pago pendiente;
- hay que volver a poner el IVA, las percepciones y el descuento, y la compra nueva no conserva la foto de la boleta;
- si el pedido equivocado ya figura «Recibido», sigue así: ya no se puede unir a la compra que le corresponde.

La propuesta agrega una sola acción, **«Cambiar pedido»**. La compra no se toca: el sistema anota aparte a qué pedido corresponde ahora.

Comprobado en el código (4ef0dce7): el pedido se guarda al crear la compra (`compra.pedido_id`, migración 0051), la base rechaza cualquier cambio posterior (`compra_sin_update`, migración 0011) y un pedido «Recibido» no puede volver atrás (`pedido_proveedor_transiciones`, migración 0047).

## Cómo funciona
1. En el detalle de la compra tocás «Cambiar pedido».
2. Elegís otro pedido **enviado** del mismo proveedor, o «Sin pedido». También sirve para una compra que se guardó sin pedido.
3. Al guardar se rehacen las dos comparaciones: la del pedido que dejó y la del nuevo.

Qué pasa con cada pedido:

| Pedido | Qué pasa |
| :--- | :--- |
| El que deja | Si estaba «Recibido» y sin esta compra le falta algo, vuelve a «Enviado». Si no le falta nada, queda como está. |
| El nuevo | Si con esta compra (y las otras que ya tenga) no le falta nada, queda «Recibido», igual que al cargar una compra completa. Si le falta algo, sigue «Enviado». |

No cambian los productos, las cantidades, los costos, los precios, el stock, el total ni el pago. No pide PIN, lo hace solo el Dueño y queda en Auditoría. Una compra anulada no se puede cambiar. Funciona sin internet.

## Cambio en RF-90
**Texto actual:** «Al cargar la compra de ese proveedor (RF-65 o RF-41) se puede elegir el pedido y ver pedido contra recibido: faltantes, cantidades de menos o de más, y productos que llegaron sin pedirse. La comparación solo informa: no cambia costos, precios ni stock.»

**Se agrega a continuación:**

> Si la compra quedó unida a un pedido equivocado, o a ninguno, el Dueño puede **cambiar el pedido** después de guardarla: elige otro pedido enviado del mismo proveedor, o «Sin pedido». La compra no se modifica: el cambio se anota aparte y vale el último. No cambia costos, precios, stock, total ni pagos. Si el pedido que deja estaba recibido y sin esa compra le faltan productos, vuelve a «Enviado»; si al nuevo ya no le falta nada, queda «Recibido». Una compra anulada no cambia de pedido. No pide PIN y queda auditado (`COMPRA_PEDIDO_CAMBIADO`, RN-21).

## Cambio en RN-21
**Texto actual:** la tabla no nombra este cambio. Las filas de compras son:

> | Anular una compra (`COMPRA_ANULADA`; solo el Dueño) | No | Sí |
> | Cargar una compra (`COMPRA_CARGADA`) | No | Sí |

**Se agrega debajo:**

> | Cambiar el pedido al que está unida una compra (`COMPRA_PEDIDO_CAMBIADO`; solo el Dueño) | No | Sí |

## Cambio en la sección 7.2 (modelo de datos)
**1. En `COMPRA`. Texto actual:**

> `int pedido_id FK "NULL si la compra no viene de un pedido"`

**Texto propuesto:**

> `int pedido_id FK "el elegido al cargarla; NULL si ninguno. Si hay COMPRA_PEDIDO_CAMBIO, vale el último"`

**2. Tabla nueva.** Texto actual: no existe. **Se agrega** después de `COMPRA_ANULACION`:

```
    COMPRA_PEDIDO_CAMBIO {
        int id PK
        int compra_id FK
        int pedido_id FK "el nuevo; NULL = sin pedido"
        int usuario_id FK
        datetime created_at "UTC; solo agregado, vale el último"
    }
```

y en las relaciones: `COMPRA ||--o{ COMPRA_PEDIDO_CAMBIO : cambia_de_pedido` y `PEDIDO_PROVEEDOR |o--o{ COMPRA_PEDIDO_CAMBIO : pasa_a`.

**3. En la lista de registros. Texto actual:** «`COMISION_COBRO`, `COMPRA_ANULACION`, `FOTO_QUITAR_FONDO_USO`»

**Texto propuesto:** «`COMISION_COBRO`, `COMPRA_ANULACION`, `COMPRA_PEDIDO_CAMBIO`, `FOTO_QUITAR_FONDO_USO`»

**4. En la nota de los estados. Texto actual:** «Los estados de `PEDIDO_PROVEEDOR`, `PAGO_PENDIENTE_PROVEEDOR` y `NOTA_TURNO` son una columna simple, como los de `CAJA_TURNO`: 7.4 no cambia y no se suma una quinta máquina de estados.»

**Se agrega a continuación:**

> Un `PEDIDO_PROVEEDOR` en `RECIBIDO` vuelve a `ENVIADO` solo cuando se le saca una compra (RF-90) y le quedan faltantes; `ANULADO` es final.

No hay estados nuevos: las cuatro máquinas de 7.4 no cambian.

## Cambio en HU-14
**Texto actual:** el escenario «Faltantes al recibir la compra» solo elige el pedido al cargar. **Se agrega al final:**

```gherkin
  @PC-6
  Escenario: Cambiar el pedido de una compra ya guardada
    Dado que "Distribuidora Sur" tiene un pedido del 10/12 y otro del 17/12, los dos de 12 "Yerba 1kg"
    Y que cargué una compra de 12 "Yerba 1kg" con el pedido del 10/12, que quedó "Recibido"
    Cuando cambio el pedido de esa compra al del 17/12
    Entonces el pedido del 17/12 queda "Recibido" y el del 10/12 vuelve a "Enviado", con 12 "Yerba 1kg" faltantes
    Y no cambian los costos, el stock, el total ni el pago de la compra
    Y el cambio queda en Auditoría con el pedido anterior y el nuevo
```

## Prueba nueva en la sección 8.1
**Texto actual:** CP-71 cubre la comparación con las compras vinculadas al cargarlas, y no cambia. **Se agrega** con el siguiente número libre (otras propuestas pendientes también suman casos) y se suma a la fila OBJ-05 de 8.2:

> | **CP-NN** | Cambiar el pedido de una compra (RF-90) | Dos pedidos enviados del mismo proveedor, uno de otro proveedor y uno anulado; una compra con pedido, una sin pedido y una anulada | Las dos comparaciones se rehacen; el pedido que se queda con faltantes vuelve a «Enviado» y el que se completa queda «Recibido». Se puede pasar a «Sin pedido» y volver. Se rechazan el pedido de otro proveedor, el que no está enviado y la compra anulada, sin cambiar nada. Repetir el mismo cambio no lo anota dos veces. Costos, precios, stock, total y pago quedan iguales. Un Cajero no puede hacerlo. | Positivo / Negativo |

## Qué se ve y dónde
El dibujo se hace después de la aprobación.

- **Detalle de la compra, con pedido:** un botón «Cambiar pedido» en el renglón «Lo que llegó, contra el pedido del 10/12», al lado del estado del pedido.
- **Detalle de la compra, sin pedido:** en ese mismo lugar, «Sin pedido» y el botón «Elegir pedido».
- **La ventana:** arriba, el pedido de ahora. Abajo, los pedidos enviados del proveedor, con fecha y cantidad de productos, y «Sin pedido». Botones «Guardar» y «Cancelar». Un texto corto: «Solo cambia a qué pedido corresponde. La compra queda igual.»
- **Si no hay otro pedido enviado:** «No hay otros pedidos enviados de este proveedor.», y queda disponible solo «Sin pedido» si hoy tiene uno.
- **Después de guardar:** un aviso que dice qué pasó, por ejemplo «Listo. El pedido del 17/12 quedó recibido y el del 10/12 volvió a enviado.»
- **Auditoría:** «Pedido de la compra cambiado», con la compra, el pedido anterior y el nuevo.

En una compra anulada los botones no aparecen. Todo se maneja con el mouse o con Tab y Enter; no se suma una tecla.

## Impacto
- **Requisitos / CP:** RF-90, RN-21, 7.2, HU-14 y un CP nuevo. RF-18, RF-65 y CP-71 no cambian de texto.
- **Tareas del plan:** una tarea nueva. Primero Go y la API; después la pantalla, con el dibujo aprobado.
- **Migración:** una, con el siguiente número libre. Crea `compra_pedido_cambio` (sin edición ni borrado, y con el control de que el pedido sea del mismo proveedor y esté enviado) y rehace dos controles de `pedido_proveedor`: el que impide volver de «Recibido» y el que impide anular un pedido con compras, que tiene que mirar el pedido vigente. No modifica las compras ya guardadas.
- **Código (backend, `catalogo`):** una ruta nueva, `POST /api/compras/{id}/pedido`, solo para el Dueño, que hace todo en una sola operación. Las cuatro lecturas que hoy usan `compra.pedido_id` (la compra, el listado de compras de un pedido, lo recibido y el conteo para anular) pasan a usar el pedido vigente.
- **Cuidado al programar:** al repetir el alta de una compra (por ejemplo, tras un corte), el sistema compara el pedido enviado con el guardado. Tiene que comparar con el **original**, no con el cambiado; si no, rechazaría la repetición.
- **Pantallas:** `DetalleCompra`, una ventana que reusa `SelectorPedido` y el nombre de la acción en Auditoría. El detalle del pedido no cambia de diseño: muestra solo la comparación nueva.
- **Pruebas:** de la migración, de integración para la tabla de «Cómo funciona», los rechazos, la repetición y la auditoría; Vitest para la ventana, y una prueba de pantalla que cambia el pedido y ve las dos comparaciones.
- **Esfuerzo:** chico a medio. Casi todo está en la base y sus pruebas; la pantalla es una ventana.

## Riesgos
- **Una lectura que siga mirando el pedido viejo** mostraría la compra en dos pedidos. Se evita con una sola definición de «pedido vigente» y una prueba que revise los dos pedidos después del cambio.
- **Reabrir un pedido que habías cerrado a mano con faltantes.** Si le sacás la compra, vuelve a «Enviado» aunque lo hubieras dado por terminado. El aviso lo dice y se cierra de nuevo con «Recibido».
- **Volver a elegir mal.** No pasa nada: se cambia otra vez y queda el rastro de cada cambio.
- **Plata y facturas:** no intervienen.

## Alternativas
- **Dejarlo como está y usar «Corregir».** No hay que programar nada, y sirve si pasa una vez por año. Tiene los problemas del Motivo.
- **Permitir editar la compra guardada.** Es menos código, pero rompe la regla de que las compras no se modifican y no queda registro de lo anterior.
- **No reabrir el pedido que se deja.** Es más simple, pero el caso más común (el pedido equivocado se cerró solo) quedaría a medio arreglar.
- **Permitir elegir también pedidos ya recibidos.** Resolvería de una vez dos compras cruzadas, pero haría fácil equivocarse con un pedido viejo. Con la propuesta las compras cruzadas se arreglan igual: una pasa a «Sin pedido», su pedido se reabre y después se acomodan las dos.

## Queda afuera
- Cambiar el proveedor, los productos, las cantidades o los costos: para eso está «Corregir».
- Repartir una misma compra entre dos pedidos.
- Reabrir un pedido al **anular** una compra. Hoy, si el pedido estaba «Recibido», sigue así aunque la compra ya no cuente. Es otro caso; si querés, se propone aparte.
- Los otros detalles del punto D41.

## Recomendación
Aprobarla con prioridad baja: es un arreglo cómodo y seguro, pero no frena la venta ni cambia plata. Conviene hacerla cuando se toque la pantalla de Compras por otro motivo. Si casi nunca tenés dos pedidos abiertos con el mismo proveedor, también está bien dejarla para más adelante.

**Para decidir:**
1. Si el pedido equivocado ya figuraba «Recibido» y se queda con faltantes, ¿vuelve solo a «Enviado»? Recomendado: sí. Si no, no se le puede unir la compra que le corresponde.
2. Si el pedido nuevo queda completo, ¿pasa solo a «Recibido»? Recomendado: sí, igual que al cargar la compra.
3. ¿Se hace sin PIN, solo el Dueño y con registro en Auditoría? Recomendado: sí, igual que anular una compra.

## Respuesta del Dueño (2026-12-25)

Se aprobaron las tres opciones recomendadas: el pedido viejo vuelve a «Enviado», el nuevo pasa a «Recibido», y sin PIN con Auditoría (2026-12-25).
