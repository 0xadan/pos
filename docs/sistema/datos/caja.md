# Datos: caja y turnos

El turno, el conteo del cierre, los movimientos de efectivo y el control de lotes de tarjeta. Leelo si vas a
tocar el Cierre Z o a sumar plata por turno. Los pagos están en [Cobros](cobros.md) y las deudas en
[Cuenta corriente](cuenta-corriente.md).

```mermaid
erDiagram
  caja_turno ||--o{ pago : "plata del turno"
  caja_turno ||--o{ movimiento_caja : "efectivo que entra o sale"
  caja_turno ||--o{ anulacion_cobro_cc : "cobros anulados"
  caja_turno ||--o| arqueo_detalle : "billetes contados"
  caja_turno ||--o{ conciliacion_lote : "lotes de tarjeta"
  conciliacion_lote ||--o{ control_lote_cierre : "se controla en"
  control_lote ||--o{ control_lote_cierre : abarca
```

## Qué es cada tabla

- **`caja_turno`** nace al abrir la caja y hay **uno solo abierto en todo el local**, no uno por usuario. Al
  cerrar guarda el efectivo esperado, el contado y la diferencia. Después no cambia nunca más.
- **`movimiento_caja`** es efectivo que entra o sale sin una venta: retiro, pago a proveedor, ingreso. **El
  monto es siempre positivo**; el signo lo da el tipo. `GASTO` está permitido en la base, pero ninguna ruta lo
  crea.
- **`arqueo_detalle`** es el conteo billete por billete del cierre, en JSON.
- **`conciliacion_lote`** nace en el cierre: cuánto se cobró en cada lote de una terminal a mano y, si se cargó,
  lo que dijo la terminal. Solo entran pagos `TARJETA` con lote, y solo con la llave `controlar_lotes` prendida,
  que viene apagada: **que no haya filas no quiere decir que no hubo tarjeta**.
- **`control_lote`** es el control que se hace después, con la liquidación en la mano. No toca el cierre. Puede
  juntar varios cierres del mismo lote (`control_lote_cierre`) y vale el último.
- **`caja_turno_mas_usado`** es la lista de botones «más vendidos», calculada al abrir. Queda fija para que los
  botones no se muevan durante el turno.
- **`nota_turno`** es un aviso para el turno que sigue. Se marca hecha una sola vez.
  Escrita sin conexión antes de abrir el turno actual, queda sin turno de origen.
- **`merma_consumo`** es mercadería tirada o usada en el local, con el costo de ese momento. `clave_solicitud` (migración
  0152) es única y evita anotar dos veces la misma baja; queda en NULL en las viejas y en los premios de sorteo.

## Cuánto efectivo tiene que haber

No se guarda mientras el turno está abierto: se calcula en `componentes`
(`backend/internal/contabilidad/adaptadores/sqlite/movimientos.go`).

```mermaid
flowchart LR
  F[Fondo inicial] --> E[Efectivo esperado]
  V[Pagos en efectivo de ventas] --> E
  C[Cobros de cuenta en efectivo] --> E
  I[Ingresos] --> E
  E --> R[Se restan retiros, pagos a proveedor,<br/>devoluciones y cobros anulados]
```

Recién al cerrar se congela en `esperado_efectivo_centavos`. Un informe de un turno cerrado usa ese esperado, no
uno recalculado; el desglose sí se vuelve a sumar desde los pagos y movimientos.

## Cómo se corrige

- Un retiro o ingreso mal cargado se compensa con otro movimiento en contra. No se puede editar.
- Un turno mal contado no se reabre. La diferencia queda guardada, con la nota del cierre.
- Un control de lote mal hecho se corrige con otro control: vale el último.
- Una merma mal cargada no se anula. El stock se arregla con un ajuste; el costo de esa merma queda en los
  informes.

## Índices únicos que son reglas

- Un turno `ABIERTO` como máximo (`caja_turno_un_abierto`).
- `movimiento_caja.clave_solicitud`: apretar dos veces no retira dos veces.
- Una conciliación por turno, cuenta y lote. El mismo número de lote en dos cuentas son dos lotes.

## Trampas

- **La plata se agrupa por el turno del pago**, no por el de la venta. Ver [Ventas](ventas.md).
- **Una anulación resta en el turno en que se hizo.** Quien sume por turno tiene que leer también
  `anulacion_cobro_cc`; `componentes` y `ResumenTurno` lo hacen.
- **Un lote puede quedar en cero o en negativo** en un turno, si se anuló tanto o más de lo que se cobró. Ese
  turno no genera `conciliacion_lote`, y `CierresDeLotes` (`control_lote.go`) lo agrega con identificador 0.
- **El orden del cierre importa.** La base rechaza movimientos, lotes y anulaciones sobre un turno cerrado. Por
  eso el Cierre Z inserta `conciliacion_lote` antes de cerrar el turno, en la misma transacción. Un `pago`, en
  cambio, **no lo rechaza**: ahí el turno abierto lo exige solo el servicio (`ExigirTurnoAbierto`).
- La merma mueve stock solo si el producto lo controla. Lo hace catálogo, en la misma transacción
  (`DescontarMermaTx`, [Stock y compras](stock-y-compras.md)).

## Dónde se escribe

`backend/internal/contabilidad/adaptadores/sqlite/`: `repositorio.go` (apertura), `cierres.go`,
`movimientos.go`, `control_lote.go`, `notas_turno.go`, `mermas.go`.
