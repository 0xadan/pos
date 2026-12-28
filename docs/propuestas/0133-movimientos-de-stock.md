# Propuesta 0133 — Ver los movimientos de stock de un producto

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto D37 (anotado en `docs/ideas.md` desde T-PC6-04)
- Sección del documento maestro: RF-19, RN-21, HU-14, sección 11 (Productos) y un CP nuevo
- Decisión técnica: alcanza con ampliar el ADR 0071 (hoy dice que el ajuste no va a Auditoría)

## Motivo
El sistema dice que quedan 12 yerbas y en el estante hay 9. ¿Se vendieron y no se contaron? ¿Se cargó dos veces una compra? ¿Alguien corrigió el número? Hoy no hay forma de saberlo: la ficha muestra **cuánto hay**, pero no **cómo se llegó** a ese número.

Y el dato está. Con el control de stock prendido, el sistema guarda cada venta, devolución, compra y ajuste, con la fecha, quién fue, cuánto había y cuánto quedó. Falta la pantalla que lo muestre.

Queda además una decisión que se dejó para después: si corregir el stock a mano pide el PIN y si queda en Auditoría. Hoy solo lo puede hacer el Dueño y hay que escribir un motivo, pero no pide PIN de nuevo ni aparece en Auditoría.

El control de stock viene apagado, así que no es urgente. Conviene tenerlo **antes de prenderlo**: los primeros días es cuando más diferencias aparecen.

Comprobado en el código (4ef0dce7): la tabla `movimiento_stock` (migración 0054) guarda todo eso y no se puede editar ni borrar. Ninguna ruta de la API la devuelve como lista. `AjustarStock` (`catalogo/servicio/stock.go`) exige que el Dueño haya entrado con su PIN y no escribe en `LOG_AUDITORIA`.

## Cómo funciona
1. En la ficha de un producto que controla stock, al lado de «Ajustar», hay un botón «Movimientos».
2. Se abre la lista, de lo más nuevo a lo más viejo. Cada renglón dice cuándo, qué pasó, cuánto entró o salió, cuánto quedó y quién fue.
3. Un producto que se vende mucho llena la lista de ventas. Con «Sin las ventas» quedan solo las compras, las devoluciones, las bajas y los ajustes.
4. Es solo para mirar. Para corregir se usa «Ajustar», como hoy, y la corrección aparece como un renglón más.

Ejemplo:

| Cuándo | Qué pasó | Cantidad | Quedó | Quién |
| :--- | :--- | ---: | ---: | :--- |
| 24/12 20:15 | Ajuste: «Conté el estante» | −2 u. | 28 u. | Dueño |
| 24/12 11:40 | Venta, ticket 1532 | −2 u. | 30 u. | Marta |
| 23/12 09:05 | Compra 48, Distribuidora Sur | +12 u. | 32 u. | Dueño |
| 20/12 08:30 | Stock inicial | +20 u. | 20 u. | Dueño |

**Quién lo ve:** el Dueño, igual que el historial de costos.

**Ajuste a mano:** sigue sin pedir el PIN otra vez y pasa a quedar en Auditoría. El motivo está en «Recomendación».

## Cambio en RF-19
**Texto actual:** «Control de stock opcional (global/categoría/producto). Cada producto sigue a su categoría, se controla siempre o no se controla (ni descuenta ni avisa faltantes). Hasta la PC-6 queda apagado. Al crear un producto, el Dueño puede cargar el stock inicial, una sola vez y solo si el producto no tuvo movimientos.»

**Se agrega al final:**

> En la ficha de un producto que controla stock, el Dueño puede ver sus **movimientos**, del más nuevo al más viejo: fecha y hora, qué pasó (venta, devolución, compra, compra anulada, baja, ajuste a mano o stock inicial) con su número o su motivo, cuánto entró o salió, cuánto quedó y quién fue. Se pueden ver todos o sin las ventas. Es solo de lectura: el stock se corrige con un ajuste, que pide motivo y lo hace solo el Dueño (RN-21).

## Cambio en RN-21
**Texto actual:** la tabla no nombra el ajuste de stock. La fila que queda justo antes es:

> | Dar de baja un producto (`PRODUCTO_DADO_DE_BAJA`) | No | Sí |

**Se agrega debajo:**

> | Ajustar a mano el stock de un producto, con motivo (`AJUSTE_STOCK`; solo el Dueño) | No | Sí |

El stock inicial, la baja y la anulación de una compra no suman una fila: ya quedan en los movimientos, y la anulación además tiene la suya (`COMPRA_ANULADA`).

## Cambio en HU-14
**Texto actual:** ninguno de sus tres escenarios (rotación, pedido y faltantes al recibir) mira los movimientos. **Se agrega al final:**

```gherkin
  @PC-6
  Escenario: Ver por qué cambió el stock de un producto
    Dado que "Yerba 1kg" controla stock y arrancó con 20 unidades
    Y que cargué una compra de 12, se vendieron 2 y ajusté el stock a 28 con el motivo "Conté el estante"
    Cuando abro "Movimientos" en su ficha
    Entonces veo, del más nuevo al más viejo, el ajuste (−2, quedaron 28), la venta (−2, quedaron 30), la compra (+12, quedaron 32) y el stock inicial (+20, quedaron 20), con quién hizo cada uno
    Y el ajuste también está en Auditoría con su motivo
```

## Cambio en la sección 11 (pantallas)
**Texto actual:**

> | Productos | ABM, códigos, pesables/PLU, categorías y rubros, historial, aumento masivo, etiquetas, **sinónimos de búsqueda (PC-5)** | PC-1 |

**Texto propuesto:**

> | Productos | ABM, códigos, pesables/PLU, categorías y rubros, historial, aumento masivo, etiquetas, **sinónimos de búsqueda (PC-5)**, **movimientos de stock (PC-6)** | PC-1 |

## Prueba nueva en la sección 8.1
**Texto actual:** no existe. **Se agrega** con el siguiente número libre (otras propuestas pendientes también suman casos) y se suma a la fila OBJ-05 de 8.2:

> | **CP-NN** | Movimientos de stock de un producto (RF-19) | Control prendido; un producto por unidad y un pesable, con stock inicial, compra, venta, devolución, compra anulada, baja y ajuste | Cada renglón dice qué pasó, cuánto y cuánto quedó; lo que quedó en uno es lo que había en el siguiente, y el más nuevo coincide con el stock de la ficha. El pesable se ve en kilos. «Sin las ventas» no cambia los números de los demás. El ajuste queda en Auditoría una sola vez aunque se repita el pedido. Un Cajero no puede ver la lista. | Positivo / Negativo |

## Qué se ve y dónde
El dibujo se hace después de la aprobación.

- **Ficha del producto, bloque «Stock y vencimiento»:** un botón «Movimientos» al lado de «Ajustar». No aparece si el producto no controla stock ni en los de precio libre.
- **La lista:** una pantalla propia, como «Ver todo el historial» de precios, con el nombre del producto y el stock de ahora arriba. Columnas: Cuándo, Qué pasó, Cantidad (con + o −), Quedó y Quién. Arriba, «Todo» y «Sin las ventas». Abajo, «Ver más» de a 50.
- **Kilos:** los pesables se ven en kg con tres decimales, como en la ficha.
- **Aviso fijo:** «Se anota solo lo que pasa con el control de stock prendido.» Sin eso, un hueco en las fechas confundiría.
- **Lista vacía:** «Todavía no hay movimientos.»
- **Auditoría:** el ajuste aparece como «Stock ajustado», con el producto, el antes, el después y el motivo.

No se suma una tecla.

## Impacto
- **Requisitos / CP:** RF-19, RN-21, HU-14 y un CP nuevo. RN-05 (con el stock apagado no se descuenta ni se bloquea el cobro) y el modelo 7.2 no cambian.
- **Tareas del plan:** una tarea nueva. Primero Go y la API; después la pantalla, con el dibujo aprobado.
- **Migración:** ninguna. La tabla y su índice por producto ya existen.
- **Código (backend, `catalogo`):** una ruta de lectura nueva, `GET /api/productos/{id}/stock/movimientos`, de a 50 y solo para el Dueño, que busca el número de ticket y el proveedor. Y una línea de auditoría en `AjustarStock`, en la misma transacción.
- **Pantallas:** el botón en `CamposPanelProducto`, la lista nueva, su ruta en Productos y el nombre de la acción en Auditoría.
- **Pruebas:** de integración para el orden, los saldos, el filtro, «Ver más», el permiso y la auditoría única; Vitest para los textos y el signo; y una prueba de pantalla que ajusta y ve el renglón.
- **Esfuerzo:** medio.
- **Va junto con I51** (ya aprobado): hoy dar de baja mercadería en Mermas no descuenta el stock, aunque la pantalla dice que sí. Con ese arreglo la baja queda como un movimiento y se ve acá. Sin él, la lista no explicaría las bajas.

## Riesgos
- **No explica todo.** Muestra lo que pasó por el sistema. Un robo, una venta sin marcar o una boleta sin cargar no dejan renglón: se ven recién como diferencia al contar.
- **Huecos si se apaga el control.** Lo vendido en ese tiempo no se anota y el stock queda viejo. El aviso de la pantalla lo dice; al volver a prenderlo hay que contar.
- **Un ajuste se puede hacer si el Dueño dejó su sesión abierta.** Ya pasa hoy. Desde esta propuesta, al menos, queda en Auditoría.
- **Auditoría más larga** después de un recuento grande: un renglón por producto corregido.
- **Ajustes anteriores.** Los que se hayan hecho antes de este cambio se ven en Movimientos, pero no en Auditoría.

## Alternativas
- **Dejarlo como está.** Alcanza mientras el control de stock siga apagado.
- **Pedir el PIN en cada ajuste.** Protege si el Dueño deja su sesión abierta, pero en un recuento de 200 productos son 200 veces el PIN. Además sería una excepción: RN-21 dice que el PIN no se pide de nuevo si el operador ya es el Dueño.
- **Ni PIN ni Auditoría,** solo la lista. Es menos trabajo, pero para encontrar una corrección hay que saber en qué producto buscar.
- **Que lo vea también el Cajero.** No hay costos en la lista, pero muestra quién ajustó y qué vendió cada uno. Se puede abrir más adelante.
- **Un informe con los movimientos de todos los productos.** Es otra pantalla y más trabajo; Auditoría ya junta los ajustes.

## Recomendación
Aprobarla, y programarla después de I51 y antes de prender el control de stock.

**Para decidir:**
1. ¿El ajuste a mano pide el PIN cada vez? Recomendado: no. Ya hay que haber entrado como Dueño con el PIN, y pedirlo de nuevo haría muy lento un recuento.
2. ¿El ajuste a mano queda en Auditoría? Recomendado: sí. No demora nada y junta en un solo lugar las correcciones de todos los productos.
3. ¿Los movimientos los ve solo el Dueño? Recomendado: sí, igual que el historial de costos.

## Respuesta del Dueño (2026-12-25)

Se aprobaron las tres opciones recomendadas: el ajuste sin PIN por cada vez y en Auditoría, y los movimientos solo para el Dueño (2026-12-25).
