# Propuesta 0192 — Sorteo con cupones y tres ofertas nuevas, todas con control de costo

- Estado: aprobada (2026-12-31, Dueño); pendiente de aplicar al maestro (v3.65): el guardarraíl del documento maestro pide la orden explícita del Dueño en el momento (segunda versión de la propuesta, 2026-12-31: corrige lo que encontraron las revisiones de reglas, de dinero y de pantalla)
- Detectada en: pedido del Dueño del 2026-12-31 («capaz un vale para un sorteo», «compra mínima para participar o sumar chances», «acordate de tener en cuenta el costo para no perder plata con las ofertas»)
- Sección del documento maestro: RF-14, RF-84, RF-95, RN-18, RN-21, RN-25, RN-30, 7.2 y 10.5; nuevos RF-100, RN-31, RN-32 y CP-133 a CP-150

El alcance está congelado desde el 2026-12-11 hasta que el sistema venda en el local. El Dueño pidió expresamente esta propuesta ahora. **Aprobarla no adelanta la programación:** se hace después de la puesta en marcha, salvo que el Dueño diga otra cosa.

## Motivo
El Dueño quiere atraer gente a su grupo de WhatsApp con un sorteo que premie las compras, y sumar en el mismo trabajo otras ofertas que hoy no se pueden cargar:

- una oferta tiene un solo escalón de cantidad;
- una rebaja a toda una categoría se carga producto por producto;
- no hay descuento por el total de la compra.

La condición es no perder plata. RN-25 controla hoy el conjunto mínimo de una oferta con productos fijos. No alcanza para una oferta que abarca muchos productos con márgenes distintos, ni dice qué pasa con las comisiones, las devoluciones o dos ofertas que se tocan.

## Decisiones tomadas
Por delegación del Dueño (2026-12-31, «Si apruebo, ahora hasta que termines tomas vos las decisiones») se tomó la opción recomendada en cada una.

1. **Fiado y sorteo.** Recomendado: para los números cuenta solo lo que se paga en el momento. Lo fiado no suma.
2. **Oferta de precio fijo que queda por debajo del costo** porque subió el costo. Recomendado: deja de aplicarse sola y avisa «Sacá el cartel», también en las ofertas que ya existen. Entre el costo y el margen mínimo solo avisa, como hoy. Una oferta forzada con PIN para liquidar no se apaga.
3. **Devolver parte de una compra con descuento por monto.** Recomendado: se recalcula el descuento sobre lo que el cliente se queda y se le devuelve lo pagado menos lo que pierde.

## Texto actual
RF-14:
> Ofertas como entidad: productos, precio o combo, precio por cantidad, **venta cruzada** (…), vigencia (con la opción de limitarla a algunos días de la semana) y **margen mínimo**; la caja aplica el precio al escanear; si dos ofertas se pisan, aplica la más conveniente (RN-18).

RN-25, el final:
> Si el costo de un producto sube (RF-41, RF-65) y una oferta vigente queda por debajo del piso, el sistema avisa al Dueño; la oferta no se desactiva sola.

RF-95, sobre vender sin sistema:
> … «Vender» usa los precios y ofertas de la copia guardada (RF-24) …

No hay texto sobre sorteos.

## Texto propuesto

### RF-14, agregar al final
> Hay tres tipos más, que arma solo el Dueño y solo en la PC. **Escalera:** de 1 a 3 escalones desde 2 unidades para un producto o un grupo de precio, cada uno con su precio por unidad más bajo que el anterior; todas las unidades llevan el precio del escalón alcanzado y una sola unidad paga el precio normal. No admite pesables, productos de precio libre ni packs. **Por categoría:** un porcentaje de descuento para los productos de una categoría. **Por monto:** un porcentaje de descuento cuando la compra llega a un importe. Las tres tienen vigencia y días de la semana, y cumplen RN-31.

### RF-84, agregar al final
> La misma tarjeta avisa cuando a la compra le falta poco para un descuento por monto («Le faltan $2.400 para el 5 % de descuento»). Se sigue mostrando un solo aviso: el que más le ahorra al cliente. El ahorro del aviso por monto es el descuento que tendría el ticket actual.

### RF-95, agregar
> Sin sistema no se aplican la escalera, la oferta por categoría ni el descuento por monto: la copia del celular no los lleva. «Vender» lo dice en pantalla con la lista de las que están vigentes. Una versión anterior de la app ignora los tipos que no conoce.

### RN-18, agregar al final
> La oferta por categoría y la escalera compiten con las demás: cada unidad entra en una sola, la que más le conviene al cliente. El disparador que habilita una venta cruzada cuenta como unidad en oferta. El descuento por monto se calcula al final. El importe que hay que alcanzar se mide sobre el total del ticket con las ofertas ya aplicadas y antes de este descuento, sin señas, envases ni recargos. El porcentaje baja solo sobre los renglones que participan (RN-31) y que no tienen otra oferta ni descuento propio, y se guarda como un `AJUSTE` por cada uno de esos renglones, con el ID de la oferta. La caja y el ticket impreso lo muestran en un solo renglón con la suma («Descuento 5 % sobre $22.950»). Con dos descuentos por monto alcanzados vale uno solo, el que más descuenta. Un descuento a mano al total no se suma al descuento por monto: vale el mayor de los dos. Un pesable por gramos o por importe tecleado recibe el descuento por categoría como una oferta por kilo (RN-06). Una etiqueta con importe impreso se cobra por lo impreso, sin descuento. Los porcentajes se truncan al centavo, nunca a favor del descuento, y el precio rebajado no se redondea al múltiplo.
>
> **Devoluciones.** Una escalera se devuelve con todas sus unidades juntas, como las demás ofertas con ajuste. Una línea con descuento por categoría se devuelve sola, por lo que se pagó. Con descuento por monto se recalcula el descuento sobre lo que el cliente conserva: si ya no llega al importe, lo pierde, y se le devuelve lo pagado por lo que trae menos el descuento que deja de corresponderle.

### RN-25, cambiar el final
> Si el costo de un producto sube (RF-41, RF-65) y una oferta vigente queda por debajo del piso, el sistema avisa al Dueño; la oferta no se desactiva sola, salvo en dos casos. Si queda **por debajo del costo**, deja de aplicarse sola a las unidades que se carguen desde ese momento y avisa «Sacá el cartel»; vuelve cuando el Dueño la corrige. Y la oferta por categoría y el descuento por monto siguen RN-31. Una oferta guardada con PIN por debajo del piso no se apaga sola.

### RN-31 (nueva): piso de margen en las ofertas nuevas
> - **Escalera:** el piso de RN-25 se controla en cada escalón. Un escalón por debajo del piso se guarda solo con el PIN del Dueño.
> - **Por categoría y por monto:** el piso se controla producto por producto. Participa solo el que, con el descuento, conserva el margen mínimo y además no queda por debajo del costo después de restar la comisión más alta cargada entre transferencia, QR y tarjeta en un pago. Los demás quedan afuera solos, y la pantalla los lista con el motivo. La comisión de las cuotas se muestra aparte: la cubre el recargo que el Dueño cargue. Con un margen mínimo del 10 % y comisiones de hasta el 9 %, el que cumple el margen ya cubre la comisión; este control actúa con márgenes mínimos más bajos o comisiones más altas.
> - Participan solo los productos con costo real cargado. Los de costo estimado (RN-17), los de precio libre y las líneas de pack quedan afuera.
> - El control se hace también al cargar cada línea en la caja, con el costo de ese momento. Si el costo o el precio cambian y un producto deja de cumplir, sale solo y el sistema avisa al Dueño. Las unidades ya cargadas en un ticket abierto o en espera conservan su precio; las que se sumen después, no. Si vuelve a cumplir, no entra solo.
> - Un producto que se suma a la categoría, o que vuelve a cumplir, participa cuando el Dueño lo acepta; queda en la auditoría. Uno que cambia de categoría sale.
> - Estas dos ofertas no se pueden forzar por debajo del piso. Para liquidar un producto se usa una oferta de precio, con PIN (RN-25).
> - Si un descuento a mano deja un renglón con oferta por debajo del margen mínimo, la caja lo dice antes de aplicarlo.
> - Los anuncios y carteles de estas dos ofertas dicen «en productos participantes».

### RN-30, agregar
> El encargado no arma escaleras, ofertas por categoría, descuentos por monto ni sorteos.

### RF-100 (nuevo): sorteos
> **Sorteo con cupones.** El Dueño crea un sorteo con nombre, premio (productos del catálogo con su cantidad), desde y hasta, fecha del sorteo, un número cada cierto monto, tope de números por compra, plazo para retirar y, opcional, el enlace del grupo de WhatsApp. Hay un solo sorteo en marcha por vez. Al confirmar una venta que alcanza el monto, en la caja o desde un celular con sistema, la impresora del local saca **un cupón** con todos sus números, aparte del ticket. Se puede imprimir un cupón gratis, sin compra. El Dueño elige el ganador con un botón y marca cuándo se retira el premio. La pantalla muestra el costo del premio y cuánto hay que vender de más para cubrirlo con la ganancia neta de comisiones, redondeado hacia arriba. | Should | después de la puesta en marcha | OBJ-06

### RN-32 (nueva): reglas del sorteo
> - Los números de una venta son lo pagado en el momento dividido el monto por número, sin redondear hacia arriba y hasta el tope. Se cuenta el total después de ofertas y descuentos, sin señas, envases ni recargos, y sin la parte fiada.
> - Los números son correlativos y únicos en cada sorteo. Se asignan en la misma transacción de la venta; el cupón se imprime por el outbox. Si la impresora falla, los números valen igual.
> - El cupón se reimprime con los mismos números y la palabra «REIMPRESIÓN». Después de elegido el ganador, solo con el PIN del Dueño.
> - El cupón no es dinero ni medio de pago: no cambia el cobro, la factura ni el Cierre Z.
> - No se piden ni se guardan datos del participante. Gana quien presenta el cupón. Partir una compra en varios tickets puede dar más números que el tope; no se controla.
> - Una devolución recalcula los números de esa venta y anula los que sobran, del último al primero. Una venta anulada pierde todos. Vale también después del sorteo: el premio se entrega solo si el número ganador sigue válido.
> - Una venta hecha sin sistema (RF-95) no entrega números.
> - Todo cupón dice «Sin obligación de compra». Cada cupón gratis tiene un solo número y se imprime solo mientras dura el sorteo. Hay un tope de cupones gratis por día (`sorteo_gratis_por_dia`); pasado el tope pide el PIN del Dueño. El total de cupones gratis se muestra al elegir el ganador.
> - El ganador se elige al azar entre los números entregados y no anulados, desde la fecha del sorteo y una vez terminadas las compras que participan. Queda guardado y no se puede repetir para cambiar el resultado. Solo si vence el plazo sin que se retire, o si el número ganador queda anulado, se puede elegir otro; el anterior queda registrado.
> - Al marcar el premio como retirado, los productos salen del stock como consumo interno (RF-51), con el motivo «Premio de sorteo».
> - Un sorteo no se borra. Se puede suspender, con motivo y PIN; los números entregados se conservan y mientras está suspendido no entrega números. El Dueño lo puede reanudar, con PIN, si todavía no pasó el último día de compras.
> - El enlace del grupo se valida (solo `https://chat.whatsapp.com/` y `https://whatsapp.com/channel/`) y se imprime como QR. El sistema no se conecta a WhatsApp.

### RN-21, agregar a la tabla
| Acción | Pide PIN | Se audita |
| :--- | :--- | :--- |
| Crear, cambiar o suspender un sorteo (`SORTEO_CAMBIADO`; solo el Dueño) | Sí | Sí |
| Elegir el ganador (`SORTEO_GANADOR`; solo el Dueño) | Sí | Sí |
| Marcar el premio retirado (`SORTEO_PREMIO_RETIRADO`) | No | Sí |
| Imprimir un cupón gratis (`SORTEO_CUPON_GRATIS`) | Solo pasado el tope del día | Sí |
| Reimprimir un cupón después del sorteo (`SORTEO_CUPON_REIMPRESO`) | Sí | Sí |
| Aceptar un producto en una oferta por categoría o por monto (`OFERTA_PRODUCTO_ACEPTADO`; solo el Dueño) | No | Sí |

### 7.2, tablas
> `OFERTA.tipo` suma `ESCALERA`, `CATEGORIA` y `MONTO`, y la tabla suma `categoria_id` y `monto_minimo_centavos`. Tablas nuevas: `OFERTA_ESCALON` (oferta, cantidad desde, precio), `OFERTA_PARTICIPANTE` (oferta, producto, participa, motivo), `SORTEO`, `SORTEO_PREMIO` (sorteo, producto, cantidad, costo al crearlo), `SORTEO_NUMERO` (sorteo, número, venta o gratis; `UNIQUE` por sorteo y número), `SORTEO_ANULACION` (número, motivo), `SORTEO_RESULTADO` (sorteo, número, elegido) y `SORTEO_RETIRO` (resultado, cuándo, quién). Las cuatro últimas son registros de solo agregado: anular y retirar suman una fila, no cambian otra.

### 10.5, configuración
> `sorteos` (prendido o apagado), `sorteo_gratis_por_dia` (inicial 10) y `oferta_monto_aviso_pb` (con qué parte del monto alcanzada avisa la caja; inicial 9.000, el 90 %).

### Casos de prueba
| ID | Caso | Resultado |
| :--- | :--- | :--- |
| CP-133 | Escalera con costo $700,00, mínimo 10 %, precio normal $1.000,00, 2 a $900,00 y 3 o más a $760,00 | No se guarda sin el PIN del Dueño: el segundo escalón pide al menos $770,00 |
| CP-134 | Categoría al 10 %, mínimo 10 %: A cuesta $700,00 y vale $1.000,00; B cuesta $900,00 y vale $1.000,00 | A participa y queda en $900,00. B queda afuera: necesita $990,00 y quedaría en $900,00 |
| CP-135 | El costo de A sube a $850,00 con un ticket abierto que ya tiene una A | A sale sola y se avisa al Dueño. La A cargada conserva $900,00; otra que se sume paga $1.000,00 |
| CP-136 | 5 % desde $30.000,00; ticket de $32.000,00 con $12.000,00 en oferta y $5.000,00 de un producto que no participa | $750,00 de descuento, repartidos solo entre los renglones que suman $15.000,00. Total $31.250,00 |
| CP-137 | El mismo ticket, con un descuento a mano al total de $1.000,00, y otro de $500,00 | Con $1.000,00 queda solo el de $1.000,00. Con $500,00 queda el de $750,00 |
| CP-138 | Un número cada $10.000,00 y tope 5: ventas de $9.999,99, $35.000,00 y $80.000,00 pagadas en el momento | 0, 3 y 5 números |
| CP-139 | De la venta de $35.000,00 se devuelven $10.000,00 | Queda con 2 números; el tercero, anulado, no puede ganar |
| CP-140 | Impresora apagada al vender | La venta se confirma, los números existen y el cupón sale después, una sola vez |
| CP-141 | Elegir el ganador dos veces, o con el pedido repetido | Un solo ganador guardado |
| CP-142 | Vence el plazo sin retirar | Se puede elegir otro; el primero queda registrado |
| CP-143 | Escalera de 6 a $1.490,00: el cliente quiere devolver 5 | Se devuelven las 6 juntas o ninguna |
| CP-144 | CP-136 pagado: devuelve los $12.000,00 en oferta | Conserva $20.000,00 y ya no llega: se le devuelven $12.000,00 menos $750,00 |
| CP-145 | 5 % desde $30.000,00: $20.000,00 de mercadería y $10.000,00 de envases | No hay descuento |
| CP-146 | Pack de 6 a $5.000,00 en una categoría con 10 % | Se cobra $5.000,00 |
| CP-147 | Venta cruzada: el disparador está en una categoría con 10 % | El disparador no recibe el 10 % |
| CP-148 | Venta de $40.000,00: $25.000,00 en efectivo y $15.000,00 fiados | 2 números |
| CP-149 | Tope de 10 cupones gratis por día: el cajero pide el 11 | Pide el PIN del Dueño |
| CP-150 | Oferta de precio a $1.650,00 con costo $1.380,00; el costo sube a $1.700,00 | Deja de aplicarse sola y avisa «Sacá el cartel» |

## Impacto
- Requisitos / CP: los de arriba. RF-16 y RF-57 suman los anuncios de los tipos nuevos. RF-30 (consultor) y el visor del cliente muestran el precio con la oferta por categoría.
- Tareas del plan: cinco, en este orden: apagado de la oferta bajo el costo; escalera; por categoría; por monto, que usa la lista de participantes de la anterior; sorteo, independiente de las otras.
- Código ya hecho: `ofertas/dominio` (tipos, `Evaluar`, `Validar`), el cálculo del ticket y la competencia de ofertas en `pos`, devoluciones y notas de crédito (el recálculo del descuento por monto), `hardware` (cupón) y consumo interno. La decisión 2 cambia cómo se comportan las ofertas que ya existen.
- Celular: vender con sistema usa el mismo cálculo del servidor. Sin sistema, RF-95.
- Láminas: `docs/diseno/desde-cero/propuestas-2026-12-31-sorteo-ofertas/`. Las aprueba solo el Dueño.

## Falta confirmar afuera
Si la ley permite pedir una compra para participar, y si la provincia exige autorizar el sorteo. Por eso la propuesta incluye el cupón gratis y la frase «Sin obligación de compra», pero **eso no reemplaza la consulta**: la hace el Dueño con un abogado, su contador o la lotería provincial antes de anunciar un sorteo.

## Alternativas
- **Vale con plata** (gift card o premio en dinero): afuera. Toca el cobro, el Cierre Z y la factura.
- **Puntos por compra:** afuera. Obliga a identificar a cada cliente en la caja.
- **Incluir los productos de costo estimado** en categoría y monto: descartado. El estimado sale del propio precio, así que el control no prueba nada.
- **Descuento por monto parejo sobre todo el ticket:** más fácil de explicar al cliente, pero vende algunos productos bajo costo.
- **Que el fiado sume números** al vender, o recién al pagar la deuda (decisión 1).
- **Que una oferta bajo el costo solo avise**, como hoy (decisión 2): no hay que cambiar carteles de apuro, pero se pierde plata hasta que el Dueño lo vea.
- **Devolver una compra con descuento por monto toda junta**, como las demás ofertas con ajuste (decisión 3): más simple de programar, pero obliga a devolver casi todo el ticket.
