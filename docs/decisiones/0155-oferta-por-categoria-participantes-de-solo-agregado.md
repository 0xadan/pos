# 0155 — Oferta por categoría: participantes en una tabla de solo agregado, piso por producto y revisión cada minuto

- Estado: aceptada (2027-01-01, por delegación del Dueño, `docs/tareas/DELEGADO-20261231.md` filas 26 a 30, 42 a 44, 51, 52 y 54 a 60)
- Tarea: T-NUE-159
- Requisitos: RF-14, RF-16, RF-30, RF-84, RF-95, RN-18, RN-21, RN-25, RN-30, RN-31; CP-134, CP-135, CP-146 y CP-147

## Contexto
La oferta por categoría es un porcentaje para todos los productos de una categoría (RF-14). Participa solo el que
conserva el margen mínimo y no queda bajo el costo después de la comisión más alta cargada (RN-31). Los que no
cumplen quedan afuera con su motivo, y un producto que deja de cumplir tiene que salir solo, sin esperar a que nadie
mire la pantalla. Hay que decidir cinco cosas: dónde se guarda quién participa, cuándo se evalúa, cómo se descuenta
en el ticket, qué pasa con el PIN y cómo se enteran los cambios de comisión, que no pasan por un guardado de oferta.

Restricciones: las tablas de registro son de solo agregado (CLAUDE.md); nada se vende bajo el margen ni un rato
(RN-31); la caja no puede esperar a un proceso aparte para sacar un producto; el cobro de una venta no cambia con
una oferta ya cargada (RN-08); la migración no edita una ya aplicada.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Guardar los productos en `oferta_item` | Reusa una tabla que ya existe | No dice por qué queda afuera ni cuándo; mezcla lo que participa con lo que no |
| B. Tabla `oferta_participante` de solo agregado: cada fila es un cambio de un producto, manda la última, y una vista da la vigente | Conserva la historia (motivo, costo, comisión, quién aceptó); la caja lee una sola fila por producto | Crece con el tiempo; hay que mirar la vista |
| C. Tabla que se actualiza en el lugar | Una fila por producto | Pierde la historia de salidas y de aceptaciones |
| D. Recalcular todo al leer, sin guardar nada | Sin tabla nueva | El producto que sale vuelve solo al bajar el costo, sin «Sumarlo» ni auditoría |
| E. Sacar el producto en un outbox y aplicarlo después | Desacopla el cambio | La caja vende un rato bajo el margen |
| F. Piso producto por producto, con costo real y comisión más alta | Cada producto se controla solo; el motivo es claro | Una consulta más por categoría (se mide: 10,6 ms con 507 productos) |

## Decisión
- **Participantes: opción B.** Migración 0149: `oferta_participante` (`id`, `oferta_id`, `producto_id`, `participa`,
  `motivo`, `subio_costo`, `precio_centavos`, `costo_centavos`, `comision_pb`, `usuario_id` solo en lo aceptado,
  `creado_en`) es de solo agregado: triggers contra `UPDATE`, `DELETE` y reemplazo, y otro que exige una oferta
  `CATEGORIA` o `MONTO`. La vista `oferta_participante_vigente` da la última fila de cada producto y si alguna vez
  entró (`participo`). `oferta.categoria_id` tiene un `CHECK` que lo exige solo en `CATEGORIA`, y
  `oferta.salidas_vistas_id` guarda la última salida que el Dueño vio (apaga la franja).
- **Piso: opción F, en `ofertas/dominio` (`EvaluarProducto`).** Sobre una unidad, o un kilo en un pesable. Sin costo
  real el producto no participa (`SIN_COSTO`; el costo estimado se muestra, pero no habilita). Después se mira si
  no llega al margen (`NO_LLEGA_AL_MARGEN`) y, por último, si el precio con oferta menos la comisión más alta queda
  bajo el costo (`NO_CUBRE_COMISION`). Un producto participa si pasa los tres. La comisión más alta sale de
  `pagos/dominio.ComisionMasAlta`: la mayor tarifa vigente entre las cuentas activas (transferencia, QR y tarjeta
  en un pago); sin filas, 0. Las cuotas se muestran aparte y no entran en el piso.
- **Descuento: truncado por unidad.** `dinero.DescuentoTruncado(precio unitario, pb)` por unidad, multiplicado por
  las unidades de la línea. Truncar sobre el importe de la línea dejaba hasta q−1 centavos de más bajo el piso, que
  se mira por unidad. Por peso se trunca sobre el importe.
- **PIN: no se fuerza.** Ningún camino mete un producto que no cumple; `forzar_bajo_piso` no tiene efecto y el PIN
  no aparece. Es lo que dice RN-31 («no se pueden forzar por debajo del piso»). Para liquidar un producto se usa una
  oferta de precio, con PIN (RN-25), como hoy.
- **Revisión de costos y comisiones.** Los costos y precios pasan por `PreciosCambiados` y las categorías y bajas
  por `anotarCambio`, en la misma transacción. Las comisiones pasan por el puerto `AlCambiarComisiones` (`pagos`
  avisa a `ofertas` dentro de la transacción de `CargarComision` y `cambiarEstadoCuenta`). Además, una comisión con
  fecha futura no avisa a nadie cuando empieza a regir: `RevisarComisiones` corre cada minuto (`tickOfertas` en
  `cmd/server/main.go`), compara con la última comisión vista y solo escribe si cambió. La caja ya evalúa con la
  comisión de hoy, así que el producto queda afuera aunque la revisión todavía no corrió.
- **Búsqueda del ticket.** La categoría no une grupos en disputa: se suma a cada grupo que ya arman las otras
  ofertas. Además, el ticket nunca sale más caro que sin categorías: el reparto sin categorías es un candidato más.
  Queda como límite conocido que, con ofertas de grupo y categorías mezcladas, la búsqueda puede no llegar al reparto
  óptimo (19 de 120.000 tickets en la prueba de la revisión), porque el tope de intentos protege la velocidad de la
  caja (RNF-01). No se cambió el tope para no alterar las ofertas que ya existían (fila 60 de `docs/tareas/DELEGADO-20261231.md`).

## Consecuencias
- Una salida queda anotada como fila nueva; el historial se lee de la tabla y no se edita nada.
- Aceptar («Sumarlo») vuelve a evaluar dentro de la transacción y audita `OFERTA_PRODUCTO_ACEPTADO` en la misma
  transacción. Repetirlo responde igual y no audita de nuevo.
- La caja no recibe motivos, costos ni márgenes. El Cajero no ve la lista de afuera.
- La comisión más alta es un dato de una sola fuente (`pagos/dominio`); T-NUE-160 la va a reutilizar.
- Cambios en `CLAUDE.md`: ninguno. Cambios en `.claude/rules/dinero.md`: ninguno en esta tarea; la propuesta 0195 y
  el cierre de T-NUE-159 lo piden al Dueño.
- Dependencias nuevas: ninguna.

## Cómo se revierte
Una oferta por categoría sin ventas se edita o se borra como cualquier oferta sin ventas. Con ventas se termina
(`FINALIZADA` es final). Las filas de `oferta_participante` no se borran: son registro. Volver atrás la 0149 exige
una migración nueva que rehaga `oferta` sin `categoria_id` (con `PRAGMA defer_foreign_keys`), sin editar la 0149 ya
aplicada.
