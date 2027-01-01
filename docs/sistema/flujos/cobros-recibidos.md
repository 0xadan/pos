# Cobros recibidos

Qué pasa con la plata que entra a Mercado Pago sin pasar por la caja, desde que aparece hasta que tiene factura. Leelo
si vas a tocar la pantalla Cobros recibidos o la factura automática. Cómo se leen y cómo se unen con una venta está en
[pagos: cobros recibidos](../modulos/pagos-cobros-recibidos.md); las tablas y estados, en
[Datos](../datos/cobros-recibidos.md).

## Qué hace

Alguien transfiere al alias del negocio y nadie lo cargó en la caja. El sistema lo ve, avisa y lo factura con el Cierre
Z, **si está seguro de que no tiene ya otra factura**. Ante cualquier duda no factura: lo deja «A revisar» y decide el
Dueño.

El riesgo es siempre el mismo: que esa plata ya esté en una venta que el cajero anotó a mano. Por eso se controla en
tres momentos distintos.

## Diagrama

```mermaid
flowchart TD
  MP[Mercado Pago informa un pago sin dueño] --> R[Recibido]
  MP --> AR[A revisar]
  R --> Z{Cierre Z: ¿hay alguna duda?}
  Z -- la cuenta no factura sola --> R
  Z -- sí --> AR
  Z -- no --> E[Pedido de factura en la cola]
  E --> D{Al crearla: ¿se devolvió o apareció una duda?}
  D -- sí --> AR
  D -- no --> F[A facturar, con su comprobante en PendienteCAE]
  R -- Facturar, con el PIN --> M{¿Hay dudas?}
  AR -- Facturar, con el PIN --> M
  M -- sí, y elige Facturar igual --> EM[Pedido a mano]
  M -- no --> EM
  EM --> F
  AR -- No es venta --> N[No es venta]
  R -- No es venta --> N
  N -- Volver a revisar --> AR
  F --> A[ARCA la autoriza]
```

## Paso a paso

**1. Aparece el cobro.** El servidor consulta cada cuenta con «Ver los cobros» prendido y guarda lo nuevo. Avisa por
WebSocket con `cobros_recibidos_nuevos`, sin el nombre de quien pagó. `frontend/src/stores/cobrosRecibidos.svelte.ts`
lo suma a la lista, y suena si la cuenta tiene el sonido prendido y no hay un cobro abierto. Al reconectar se vuelve a
leer todo, por si se perdió un aviso.

**2. Se mira en la pantalla.** `frontend/src/views/CobrosRecibidos.svelte`, o la columna al costado de la caja
(`frontend/src/components/caja/VentanaCobrosRecibidos.svelte`). Cada cobro dice en qué está y, si quedó a revisar, por
qué. Qué botones se ven lo decide `accionesCobro` (`frontend/src/lib/cobrosFacturacion.ts`); el servidor controla
igual.

**3. El Cierre Z muestra qué va a facturar.** `frontend/src/components/cierre/FacturasDeCobros.svelte` lista tres
grupos: los que se facturan, los que quedan a revisar y los que no se facturan porque la cuenta tiene la automática
apagada o entraron antes de prenderla. Es una vista previa (`VistaPreviaCierre`): no escribe nada.
Para avisar del tope suma lo que va a salir en cada factura: el monto menos lo devuelto.

**4. Al cerrar se piden.** `PedirFacturasDelCierre` (`backend/internal/pagos/servicio/facturas_cierre.go`) corre dentro
de la transacción del cierre. Repite los controles, publica `CobroRecibidoFacturacionPedida` por cada cobro sin dudas y
pasa a «A revisar», con su motivo, los que tienen alguna duda o no cumplen las reglas. Los de una cuenta con la
automática apagada, o anteriores a prenderla, no se tocan. La pantalla manda qué cobros mostró, y uno sin dudas que
entró en el medio queda para el cierre siguiente. El orden dentro de la transacción está en [Cierre Z](cierre-z.md).

**5. Se controla otra vez y se crea.** `manejarCobroRecibido`
(`backend/internal/fiscal/servicio/facturacion_cobro.go`), en el carril fiscal:

- vuelve a mirar si corresponde: la cuenta pudo pausarse, o el cobro unirse a una venta;
- **solo si el pedido salió del cierre**, le pregunta a Mercado Pago si se devolvió (`ComprobarDevolucion`). Si no
  contesta, espera. Si se devolvió, aunque sea una parte, o si Mercado Pago ya no lo muestra como acreditado, queda «A
  revisar»;
- también solo en ese caso, dentro de la transacción busca dudas nuevas (`FrenarSiDuplica`);
- crea la factura, a Consumidor Final y con el CUIT de la cuenta. **Ahí** el cobro pasa a `AFacturar`, no antes. Si se
  pidió a mano y había una parte devuelta, sale por lo que quedó.

**6. ARCA la autoriza**, como cualquier [factura](factura.md).

### Facturar a mano

Desde «A revisar», o sin esperar al cierre. `frontend/src/components/cobros/FacturarCobro.svelte` pide el PIN del
Dueño; un Cajero no puede, ni con ese PIN. `FacturarCobroAMano`
(`backend/internal/pagos/servicio/facturacion_cobros.go`) le pregunta antes a Mercado Pago por devoluciones y junta
**todas** las dudas. Si hay alguna responde `pago_anotado` con los motivos y los pagos parecidos, y la ventana los
muestra. «Facturar igual» repite el pedido con `confirmar`.

Un cobro «A revisar» abre directo la ventana de las dudas: las lee antes con `GET /api/cobros-recibidos/{id}/dudas`
(`DudasDeCobro`), que no pide PIN ni sale a Mercado Pago, y es solo del Dueño. Como la devolución se pregunta recién
después del PIN, **la pantalla no manda `confirmar` de entrada**: pide sin confirmar y solo confirma sola si el rechazo no
trae nada que no haya mostrado (`facturarConDudasVistas`, en `frontend/src/lib/cobrosFacturacion.ts`). Si trae algo nuevo,
la ventana se abre otra vez con todo. Si la lectura falla o tarda más de 1,5 s, sale la confirmación de siempre.

Con una parte devuelta, la lista trae `monto_a_facturar_centavos` y la ventana dice ese importe; con 0 avisa que se
devolvió entera y no pide nada.

Hay cosas que no se pueden confirmar: el cobro ya es de una venta o de un cobro de cuenta, se devolvió entero, lo que
quedó alcanza el tope que exige documento o la cuenta no tiene un rubro habilitado. La pantalla (`accionesCobro`) compara
con el tope ese mismo importe: `monto_a_facturar_centavos` si hubo devolución; si no, el monto.

### No es venta

Saca el cobro de la lista para facturar; se puede volver atrás. No pide PIN, **salvo** que un pago esté esperando que
se elija si es este cobro: marcarlo puede soltar la factura de ese pago, así que lo decide el Dueño.

### El caso inverso

Cuando es el pago anotado a mano el que espera, se resuelve en la pantalla Facturas
(`frontend/src/components/pendientes/ElegirTransferencia.svelte`). El Dueño dice qué cobro es, o que ninguno
(`ElegirTransferencia`, `backend/internal/pagos/servicio/transferencia_a_elegir.go`), y la factura del pago sigue sola
en menos de un minuto: si el cobro elegido ya tenía factura, aunque esté rechazada o descartada, no sale otra, salvo
que esté anulada entera. También sigue sola, sin que nadie elija, si ya no queda ningún cobro que obligue a esperar
(`resolverSinOpciones`): por ejemplo, el que había se marcó «No es venta» o se eligió para otro pago.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué se ve |
| :--- | :--- | :--- |
| **Sin internet al leer** | No aparece nada nuevo. Al volver lee desde donde quedó | «Sin conexión con Mercado Pago», con la hora de lo último |
| **Sin internet en el Cierre Z** | Cierra igual: solo deja los pedidos. Esperan hasta poder preguntar por devoluciones; pasados 5 días desde el pago quedan «A revisar» | El cierre, normal |
| **Sin internet al facturar a mano** | No se pudo comprobar la devolución: es una duda más (`sin_comprobar`) | El aviso y «Facturar igual» |
| **La respuesta de «Facturar» no llega** | El pedido pudo quedar. Repetirlo no hace otra factura: el segundo pedido se rechaza, o se cierra al ver que ya hay una | Un error. La lista no se relee en ese momento: conviene volver a entrar antes de insistir |
| **La cola entrega el pedido dos veces** | El segundo ve que ya tiene factura y se cierra | Nada |
| **Se corta la luz durante el cierre** | O quedó el cierre con todos los pedidos, o no quedó nada | Se cierra de nuevo |
| **Se corta la luz al crear la factura** | El estado del cobro y el comprobante van en la misma transacción: quedan los dos o ninguno | La cola sigue al volver |
| **Falla antes o después de guardar el número** | Lo mismo que en una [factura](factura.md), caso por caso | «Factura en trámite» |
| **ARCA la rechaza** | El cobro sigue en `AFacturar` | «Factura rechazada por ARCA» y «Resolver», que lleva a Facturas |
| **Se devuelve la plata después de facturar** | La factura no cambia sola | Hay que hacer la [nota de crédito](nota-de-credito.md) a mano |
| **Pasan más de 5 días sin cerrar la caja** | Ya no se factura solo | A revisar, por vencido. A mano se puede |

**Después de restaurar una copia** la factura automática queda apagada en todas las cuentas. Un cobro anterior a la
restauración no sale solo, y al tocar «Facturar» es una duda (`restaurado`). **Un «Facturar» a mano que en la copia
seguía en la cola sí sale**, aunque ya se haya emitido después de hacer la copia. El resto está en
[Datos: copias y ajustes](../datos/copias-y-ajustes.md).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una duda nueva | `dudasDe` (`facturas_cierre.go`): la usan el cierre, el control final y «Facturar». Más sus textos en `cobrosFacturacion.ts` y `cobrosRecibidosVista.ts` (`frontend/src/lib/`) |
| Qué se puede facturar a mano | `FacturarCobroAMano` **y** `EvaluarCobroRecibido` (`backend/internal/fiscal/dominio/cobro_recibido.go`): los dos tienen que decir lo mismo |
| Qué botones se ven | `accionesCobro` |
| Prender, pausar o cambiar el rubro | `ConfigurarFacturacionCobros`. Reanudar vale desde ese momento, no para atrás |
| Lo que muestra el Cierre Z | `VistaPreviaCierre` y `frontend/src/lib/cierreCobros.ts` |

## Pruebas que lo cuidan

- `backend/internal/pagos/servicio/facturas_cierre_test.go`, `facturacion_cobros_test.go`,
  `facturar_a_mano_devolucion_test.go` y `transferencia_a_elegir_test.go`.
- `backend/internal/fiscal/servicio/facturacion_cobro_test.go` y `rn23_contrato_test.go`.
- `backend/cmd/server/cierre_cobros_test.go`: el cierre y la factura, con el programa armado.
- `frontend/src/stores/cobrosRecibidos.svelte.test.ts` y `frontend/src/lib/cobrosFacturacion.test.ts`.
- `frontend/e2e/cobros-recibidos.spec.ts`, `cobros-recibidos-facturacion.spec.ts`, `cierre-cobros.spec.ts`,
  `cobros-caja-facturar.spec.ts` y `elegir-transferencia.spec.ts`.
