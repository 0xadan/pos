# Datos: ventas y devoluciones

El ticket, sus renglones y lo que se devuelve. Leelo si vas a consultar ventas, tocar el ticket o agregar una
clase de renglón. Cómo se pagó está en [Cobros](cobros.md) y la factura en [Facturación](facturacion.md): la
venta no guarda ni el medio de pago ni el estado de la factura.

```mermaid
erDiagram
  caja_turno ||--o{ venta : "se abrió en"
  venta ||--o{ item_venta : tiene
  item_venta |o--o{ item_venta : "ajuste de"
  venta |o--o{ pago : "se cobró con"
  venta |o--o{ devolucion : "se devolvió en"
  devolucion ||--o{ devolucion_item : detalla
  devolucion |o--o{ pago : "devuelve con"
  venta ||--o{ devolucion_tramo : "partes devueltas"
```

## Qué es cada tabla

- **`venta`** nace con lo primero que se carga, no al cobrar. Una fila puede no ser una venta todavía, así que
  **toda consulta de ventas filtra por estado**:

  | Estado | Qué es |
  | :--- | :--- |
  | `EnCurso` | El ticket abierto. Hay uno solo por dispositivo |
  | `Pausada` | En espera |
  | `EsperandoPago` | Con el cobro abierto; puede tener ya una parte cobrada |
  | `Confirmada`, `DevueltaParcial` | Cerrada: cobrada, o fiada en todo o en parte |
  | `Anulada` | Cerrada y después devuelta entera |
  | `Cancelada` | No se cerró. Si hubo una parte cobrada, se devolvió o quedó por devolver (`devolucion_tramo`) |

- **`item_venta`** es un renglón. Además de productos (`PRODUCTO`, `PESABLE`, `GENERICO`) hay renglones de
  plata: `AJUSTE` (descuento, oferta o recargo, a mano o por cuotas), `SENA` y `ENVASE`.
- **`devolucion`** es una devolución ya hecha, y `devolucion_item` dice de qué renglones. También se usa para
  devolver una seña o un envase sin ticket: ahí `venta_id` está vacío.
- **`devolucion_tramo`** es otra cosa, aunque el nombre confunda: devuelve una parte ya cobrada de un cobro
  mixto que no se terminó. La venta puede confirmarse después, así que hay ventas confirmadas con filas acá.
  Guarda si Mercado Pago devolvió la plata o si hay que hacerlo a mano.

### Descuento por monto (T-NUE-160, ADR 0156)

| Dato | Dónde | Qué guarda |
| :--- | :--- | :--- |
| Importe mínimo y porcentaje de la regla | `item_venta.monto_minimo_centavos` y `monto_descuento_pb` | En cada `AJUSTE` del descuento por monto. Las dos `NULL` o las dos con valor. No cambian nunca (trigger `item_venta_regla_monto_fija`) |
| Descuento a mano en pausa | `item_venta.en_pausa` | 1 en un descuento a mano que no suma porque el de monto descuenta más. Cambia solo con la venta `EnCurso` |
| Marca de participación | `item_venta_monto` (`item_venta_id`, `oferta_id`, `created_at`) | Que el renglón participaba al cargarlo. De solo agregado |

Las ventas anteriores a la 0150 no tienen nada de esto y siguen como antes. Ver [oferta por monto](../modulos/ofertas-monto.md).

## Cómo se corrige

- **Quitar un renglón no lo borra**: queda con cantidad e importe en 0. «Deshacer» restaura esa fila; volver a
  escanear el producto crea otra. Las ofertas que dejan de aplicar también quedan en 0. Una consulta de
  renglones tiene que saltearse esos.
- **Una venta confirmada no se edita**: se devuelve. La devolución crea sus filas y un `pago` negativo por cada
  medio y cuenta que devuelve plata. La parte fiada no lleva `pago`: es un `AJUSTE` en `movimiento_cc`, así que
  sumar los pagos `FIADO` no descuenta devoluciones. En `item_venta` solo sube `devuelto_milesimas`. Si la venta
  está facturada, esa misma transacción reserva la nota de crédito ([Facturación](facturacion.md)): no escribir
  devoluciones por otro camino.
- **Recuperar un ticket descartado de la espera crea otra venta**, con otro número, que copia los renglones
  (`copiarEnEsperaTx`, `backend/internal/pos/servicio/recuperar.go`). Se puede solo en el mismo dispositivo y
  turno, y dentro de `PlazoRecuperar`. La cancelada queda como estaba.

## Copias y cuál manda

| Dato | De dónde sale | Cuál manda después |
| :--- | :--- | :--- |
| Precio, costo y descripción del renglón | Del producto, al agregarlo | El renglón. Cambiar el producto no toca tickets ya abiertos ni ventas viejas |
| `costo_estimado` | De si el producto tenía costo real | El renglón: dice si la ganancia de ese renglón es una estimación |
| Totales de la venta | Suma de los renglones | Los dos tienen que coincidir; la base exige total final = bruto + ajustes |
| Receptor (a nombre de quién va la factura) | Lo que cargó el cajero o la ficha del cliente | Antes de facturar, la venta. Después, el [comprobante](facturacion.md) |
| `receptor_tope_centavos` | La configuración, al abrir el primer cobro que factura | La venta: queda congelado. 0 quiere decir «sin tope»; vacío, que todavía no se congeló |

## Índices únicos que son reglas

- `numero_ticket`: no se repite nunca, ni entre cancelados.
- Un ticket `EnCurso` por dispositivo.
- `devolucion.clave_solicitud`: apretar dos veces «Devolver» devuelve una vez.
- Una fila de `devolucion_tramo` por intento de cobro.

## Trampas

- **`fecha_hora` no es la de apertura.** Se reescribe al poner en espera, retomar, cancelar y confirmar. En una
  venta cobrada es la hora del cobro, y una devolución no la cambia. La apertura es `created_at`; en un ticket
  recuperado, es la hora en que se recuperó.
- **`usuario_id` es quien empezó el ticket**, y no cambia. Quién lo cobró no está en `venta` ni en `pago`: solo se puede
  deducir del movimiento de un fiado o de la auditoría de un cobro digital a mano. En efectivo no queda.
- **El turno de la venta no es el de la plata.** Un ticket puede abrirse en un turno y cobrarse en otro. Los
  totales de caja salen de `pago.turno_id`.
- **La suma de `total_final_centavos` no es lo vendido.** No descuenta las devoluciones, y las señas y envases
  no son ganancia. Para un informe nuevo, partir de `backend/internal/pos/adaptadores/sqlite/informe.go` y
  `backend/internal/pos/dominio/informe.go`.
- Las devoluciones anteriores a la migración 0012 no tienen renglones en `devolucion_item`.
- `venta.cliente_id` e `item_venta.oferta_id` no declaran la referencia: la controla un trigger.
- `facturar_manual` y la nota se cambian solo con el ticket `EnCurso`; la seña, también en espera. La nota y la
  seña las cuida un trigger. A `facturar_manual` lo limita a `EnCurso` el código; la base solo lo congela con la
  venta cobrada o cancelada.

- Una venta sin sistema (`origen = 'CONTINGENCIA'`) nace `Confirmada`, sin pasar por `EnCurso`: `fecha_hora` es cuando se cobró y
  `created_at` cuando se pasó a la caja. `venta_contingencia` guarda quién la pasó y su huella (solo agregado). `ventas_en_celular`
  no es un registro: es lo último que avisó cada celular y se pisa. `venta_contingencia_anulada` guarda las marcadas por error, que no
  son ventas (solo agregado).

## Dónde se escribe

`backend/internal/pos/adaptadores/sqlite/` (`repositorio.go`, `devoluciones.go`, `devoluciones_tramo.go`). Los
estados y sus pasos permitidos están en `backend/internal/pos/dominio/estados.go`. A diferencia de las otras
máquinas de estados, la base **no** controla todos los pasos: solo que `Cancelada` y `Anulada` no cambien, que
una venta cobrada no vuelva atrás ni cambie fecha, cliente, totales, marca de factura o motivo, y que haya un
`EnCurso` por dispositivo. Un estado nuevo pide además rehacer la tabla, por su `CHECK`, y cambiar el documento
maestro.
