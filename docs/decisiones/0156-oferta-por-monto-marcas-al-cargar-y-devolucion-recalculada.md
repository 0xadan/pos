# 0156 — Oferta por monto: marcas al cargar, un ajuste por renglón, descuento a mano en pausa y devolución recalculada

- Estado: aceptada (2027-01-01, por delegación del Dueño, `docs/tareas/DELEGADO-20261231.md` filas 31 a 37, 63, 64, 73 a 76)
- Tarea: T-NUE-160
- Requisitos: RF-14, RF-84, RF-95, RN-06, RN-08, RN-18, RN-21, RN-25, RN-30, RN-31; CP-136, CP-137, CP-144 y CP-145

## Contexto
La oferta por monto es un porcentaje que vale cuando la compra llega a un importe (RF-14). El descuento se calcula al
final del ticket (RN-18), sobre los renglones que no tienen otra oferta, y nunca baja a un producto por debajo de su
piso (RN-31). Hay que decidir cinco cosas que el maestro no dice o dice de forma ambigua: cómo se sabe qué renglón
participa cuando el catálogo cambia, cómo se guarda el descuento en la venta para que una oferta que cambia después no
altere una venta ya hecha, qué pasa con un descuento a mano al total que compite con este, cómo se devuelve una parte
de la venta cuando lo que se queda ya no llega al monto, y de dónde sale el número de «Cómo le fue» sin leer cada
ticket.

Restricciones: la caja no puede leer 1.300 productos en cada escaneo (RNF-01, caja offline primero); las tablas de
registro son de solo agregado (CLAUDE.md); la devolución no puede devolver de más ni dos veces el mismo descuento (RN-08,
RN-21); el cobro de una venta ya abierto no cambia; la migración no edita una ya aplicada (0150 es nueva).

Las «decisiones» 31 a 37 que se citan abajo son las filas del registro delegado, `docs/tareas/DELEGADO-20261231.md`.

## Opciones
| Tema | Opción | A favor | En contra |
| :--- | :--- | :--- | :--- |
| Qué renglones participan | A. La caja recibe los productos de la oferta en cada carga | Cálculo completo en la caja, sin marcas | Un escaneo leería 1.300 productos; lento y contra la caja offline primero |
| Qué renglones participan | B. Marca por renglón al cargar, en `item_venta_monto` | La caja lee un producto; la marca queda como registro | Hay que marcar en cada camino de carga (escaneo, botón, búsqueda, pesable, `+`, alta rápida) |
| Qué renglones participan | C. Recalcular al cobrar con la regla vigente de la oferta | Sin marcas | Una oferta editada o terminada cambia ventas ya hechas |
| Forma del descuento | A. Un `AJUSTE` global por el total | Una sola fila | Se prorratearía sobre renglones que no participan; la devolución por renglón no cuadra |
| Forma del descuento | B. Un `AJUSTE` por renglón participante, con la regla de la venta | La devolución lee cada renglón; la regla queda en la venta | Varias filas por venta |
| Descuento a mano que compite | A. Borrarlo si pierde contra el de monto | Simple | No podría volver si el de monto cae |
| Descuento a mano que compite | B. Guardarlo en pausa (`en_pausa`), en 0, con su valor en `precio_unitario_centavos` | Vuelve solo si el de monto cae; el cliente lo ve | Una fila más en el ticket |
| Devolución | A. Leer la regla de la oferta al devolver | Sin datos extra | La oferta puede haber cambiado o terminado: devolvería de más o de menos |
| Devolución | B. Recalcular desde la regla guardada en la venta, por diferencia contra lo ya devuelto | Una sola cuenta, en el servidor, idempotente | Fórmula más compleja (propiedad probada con 481.836 devoluciones al azar) |
| «Cómo le fue» | A. Una lectura por ticket | Reusa el historial | 4,2 s con 50.000 ventas; con tope de 200 por día cuenta de menos |
| «Cómo le fue» | B. Consulta agregada sin tope | 0,6 s con 50.000 ventas y cuenta todo | Una consulta nueva en el adaptador de `pos` |

## Decisión
- **Marcas al cargar (decisión 34).** Un producto que participa se marca al entrar al ticket en `item_venta_monto`
  (`MarcarMonto`, `ParticipaEnMonto` en `ofertas/servicio/monto.go`). La caja lee una sola fila del producto, no el
  catálogo. Un producto que sale de la oferta antes de cerrar la venta conserva su marca. Pack, importe libre, sin costo
  real, etiqueta con importe impreso e importe tecleado no se marcan (D1 de la tarea: el pesable por importe tecleado
  suma para llegar al monto y no recibe el descuento). La marca no cambia después: si el producto sale de la oferta, el
  renglón ya cargado la conserva. Un producto nuevo de alta rápida no entra hasta que el Dueño lo acepte (decisión 74,
  igual que categoría).
- **La regla de la venta (decisión 33).** Cada `AJUSTE` del descuento guarda `item_venta.monto_minimo_centavos` y
  `monto_descuento_pb`. El trigger `item_venta_regla_monto_fija` impide cambiarlas. La devolución y «Cómo le fue» leen
  la regla de la venta, no la oferta: una oferta editada o terminada no altera una venta hecha.
- **Un ajuste por renglón (decisión 34, RN-18).** `AplicarMonto` es el paso final de `AplicarOfertas`; las ofertas
  `MONTO` se separan al entrar y las demás corren igual que antes. Un renglón recibe solo si está marcado y no tiene otra
  oferta ni descuento propio (va por renglón entero). El importe es `DescuentoTruncado` por unidad, como en categoría. Si
  hay dos montos gana el que más descuenta; empate, el más reciente. Sin una `MONTO` en la lista, el resultado es idéntico
  al de antes (regla de no cambio).
- **Descuento a mano al total en pausa (decisión 35, CP-137).** Se aplica uno solo, el que más le conviene al cliente;
  empate, el de monto. El de mano que pierde queda `en_pausa = 1` (CHECK: solo un `AJUSTE` sin oferta, en 0) y vuelve con
  su importe cuando el de monto cae. Un descuento a mano que le haría pagar más al cliente se rechaza con texto (D2).
  Fuera de `EnCurso` la pausa no cambia (trigger `item_venta_pausa_solo_curso`).
- **Devolución recalculada (decisiones 31 a 33, CP-144).** Si la venta tiene un `AJUSTE` con regla, el importe lo calcula
  el servidor en `pos/dominio/devolucion_monto.go`. Lo que se queda vale su precio menos el descuento ya no aplicado; la
  devolución que no llega al monto devuelve `total − conservado − ya devuelto`, así el descuento se descuenta una sola
  vez. Si da $0 o menos: `409 sin_plata_para_devolver`, sin escribir nada. Lo que se devuelve por renglón suma exacto
  (`dinero.Prorratear`). Sin la regla, corre el código de antes.
- **Previa de devolución que no falla por elegir factura (hallazgo 1 de la revisión).** `POST
  /api/ventas/{id}/devoluciones/previa` responde el importe, lo pagado, el descuento que se pierde, el reparto por medio
  y `nota_credito`; acepta `tramos`. Sale `nota_credito_previa.go` en `fiscal`, para que la previa no pida elegir una
  factura cuando la venta tiene varias. No escribe ni audita.
- **El tope de PIN de la devolución mide lo mayor (decisión 76).** Lo que se mide contra la mitad de la venta es el
  mayor entre lo que sale y lo pagado por lo que se trae (`medidaPermiso`). Así una devolución que pierde el descuento
  no pasa sin PIN por salir menos plata.
- **«Cómo le fue» con una consulta agregada (hallazgo 4).** `ResumenPorMonto` cuenta, por día, los tickets que llegan al
  monto y cuánto descontó, en una sola consulta sobre `item_venta` y `item_venta_monto`, sin tope. El ejemplo de «Ganás
  con este ticket» usa `UltimaVentaDeMonto`, el último ticket real que llega al monto; sin datos, no se muestra (decisión
  37).
- **Aviso «Le faltan…» (RF-84, decisión 74).** Sale desde el `oferta_monto_aviso_pb` (9000 = 90 %, en el archivo de
  configuración, sin pantalla: D6), si el descuento que daría el ticket es mayor que 0 y le gana al descuento a mano. Usa
  el ahorro neto. «No, gracias» lo calla en ese ticket; «aceptado» se marca al aplicar.

## Consecuencias
- La migración `0150_oferta_monto.sql` agrega `oferta.monto_minimo_centavos`, tres columnas a `item_venta` y la tabla
  `item_venta_monto` (de solo agregado: triggers contra `UPDATE`, `DELETE` y reemplazo). Ventas anteriores: NULL, 0 y sin
  marcas; siguen por el código de antes.
- La ruta de la previa de devolución ya existía; cambió su contrato (suma campos). Permisos: Cajero y Dueño.
- El Cajero no ve costos, márgenes ni motivos. Encargado, celular y asistente no arman ni crean esta oferta (RN-30): el
  celular con sistema ve el renglón, y sin sistema la oferta va en `no_aplican` (RF-95).
- Cambios en `CLAUDE.md`: ninguno. Cambios en `.claude/rules/`: ninguno en esta tarea. Lo que las reglas de `dinero.md`
  y `cobros.md` deberían decir se pide al Dueño en el cierre (no se editan acá).
- Dependencias nuevas: ninguna.
- Límite conocido: «aceptado» del aviso «Le faltan…» no se recuerda si se recarga la pantalla antes de aplicarlo (va a
  `docs/ideas.md`).

## Cómo se revierte
Una oferta por monto sin ventas se edita o se borra como cualquier oferta sin ventas; con ventas se termina (`FINALIZADA`
es final). Las filas de `item_venta_monto` no se borran: son registro. Volver atrás la 0150 exige una migración nueva que
rehaga `oferta` y `item_venta` sin las columnas (con `PRAGMA defer_foreign_keys`), sin editar la 0150 ya aplicada. Las
devoluciones ya hechas con descuento por monto quedan como están.
