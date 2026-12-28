# Factura

El recorrido de una factura desde que se abre el cobro hasta que ARCA la autoriza y sale impresa. Leelo si una factura
no salió, salió dos veces o salió con datos mal. Sigue una venta; un cobro de cuenta hace lo mismo con otro evento.
Para la plata que entró sin venta, ver [cobros recibidos](cobros-recibidos.md); para anular,
[nota de crédito](nota-de-credito.md). El detalle de cada pieza está en el módulo [fiscal](../modulos/fiscal.md).

## Qué hace

Cada pago con transferencia, QR o tarjeta genera su Factura C. El efectivo y el fiado, solo si el cajero toca «Pedir
factura» (tecla `C`). La venta nunca espera a ARCA: se cobra, y la factura se resuelve atrás, sola. **CAE** es el
código con que ARCA autoriza una factura; sin él no vale.

La idea que lo ordena todo: **el número se guarda antes de enviar, y antes de volver a enviar se pregunta**. Es lo que
evita dos facturas por la misma plata.

## Diagrama

```mermaid
sequenceDiagram
    actor Cajero
    participant P as Pantalla
    participant S as Servidor (pos)
    participant B as Base
    participant C as Cola (fiscal)
    participant A as ARCA

    Cajero->>P: elige el medio y confirma
    P->>S: abre el cobro, con los datos del cliente si hacen falta
    S->>S: revisa rubros, tope y documento
    S->>B: en una transacción: venta, pago y VentaConfirmada
    S-->>P: venta cobrada
    C->>B: crea una factura por pago, en PendienteCAE
    C->>A: cuál fue el último número
    A-->>C: el 41
    C->>B: guarda el 42 y la fecha
    C->>A: autorizar la 42
    alt responde con CAE
        A-->>C: CAE
        C->>B: FacturadaCAE
    else rechaza
        A-->>C: rechazo
        C->>B: RechazadaARCA, sin número
    else no hay respuesta
        C->>C: espera
        C->>A: qué hay en el 42
    end
    P->>S: cómo va la factura
```

## Paso a paso

**1. La pantalla avisa antes.** `ModalCobro.svelte` pide `GET /api/caja/ticket/aptitud-cobro` y muestra qué va a pasar
con la factura (`frontend/src/components/cobro/FacturaCobro.svelte`). Si el monto alcanza el tope o el cliente la
quiere a su nombre, abre el paso de documento (`CobroReceptor.svelte`, en la misma carpeta). Las cuentas de la pantalla
están en `frontend/src/lib/fiscalCobro.ts` y son solo para avisar.

**2. El servidor controla al abrir el cobro** (`evaluarApertura`,
`backend/internal/pos/servicio/validacion_fiscal.go`). Se hace acá, y no después, porque el cliente todavía está
adelante:

- que el CUIT que va a facturar tenga los rubros del ticket, o que el cajero lo haya confirmado;
- que haya documento si el comprobante alcanza el tope;
- que el documento y la condición frente al IVA sean válidos.

Guarda en la venta el receptor y el tope de ese momento. No consulta a ARCA. Con el cobro ya empezado (venta en
`EsperandoPago`), un receptor guardado no se cambia; si no había, todavía se puede cargar.

**3. Se cobra.** En la transacción de la venta queda el evento `VentaConfirmada`, con la política, el CUIT elegido para
el efectivo y el tope. El repartidor (`backend/internal/pos/servicio/repartidor.go`) publica después
`VentaFacturacionPedida`, entre el cajón y el ticket.

**4. Se crean los comprobantes.** `ManejadorFacturacion` (`backend/internal/fiscal/servicio/facturacion.go`) decide qué
facturas corresponden, saltea las que ya existen y las inserta en `PendienteCAE`, junto con un evento de emisión por
cada una. Las esperas posibles están en [Qué se factura](../modulos/fiscal-politica.md).

**5. Se reserva el número.** `Emisor.Emitir` (`fiscal/servicio/emision.go`) le pregunta a ARCA el último número de la
serie (CUIT, punto de venta y tipo de comprobante) y guarda el siguiente. Desde acá, ningún otro comprobante de esa
serie puede salir hasta que este se resuelva.

**6. Se pide el CAE** y se guarda el resultado. Con CAE, `FacturadaCAE`.

**7. Sale impresa.** Si se pidió ticket, `backend/internal/hardware/servicio/manejadores.go` lo demora hasta 10
segundos desde el cobro (`EsperaCAE`), esperando el CAE. Si llega, imprime el ticket y cada factura detrás. Si no, el
ticket sale con «Comprobante en trámite» y la factura se imprime después desde `Alt+T`. El cajón no espera nada de
esto.

**8. La pantalla se entera preguntando.** No hay aviso al instante. Después de cobrar, `seguirFactura`
(`frontend/src/lib/seguirFactura.ts`) pregunta hasta 8 veces, cada segundo y medio. Si la venta se pagó con varios
medios digitales, hay un renglón «Factura» por cada uno (`seguirFacturas`, `filasFactura` en `lib/ultimaVenta.ts`). Si
alguna no salió, aparece «Ir a Facturas». Y la caja consulta las facturas
pendientes cada minuto (`frontend/src/stores/facturacionPendiente.svelte.ts`): si hay algo que mirar, muestra «facturas
trabadas» y lleva a la pantalla Facturas.

## Qué pasa si falla acá

Lo primero que hay que saber es **en qué momento falló respecto del número**. Se ve en `comprobante_fiscal.numero`.

| Momento | Qué quedó | Qué hace el sistema |
| :--- | :--- | :--- |
| **Antes de guardar el número** (sin internet, sin permiso, ARCA no dice el último) | `PendienteCAE` sin número. En ARCA no hay nada | Reintenta desde cero, solo. No hay riesgo de repetir |
| **Después de guardarlo y antes de enviar** (se cortó la luz) | `PendienteCAE` con número. ARCA no lo tiene | Al volver pregunta por ese número. Como no está y es el que sigue, lo envía **con el mismo número** |
| **Enviado sin respuesta** (se cortó internet, venció el plazo) | `PendienteCAE` con número. No se sabe si ARCA lo autorizó | Igual: pregunta. Si ARCA lo tiene con los mismos datos, guarda ese CAE y no envía nada. Si no lo tiene, es el que sigue y no pasaron más de 5 días, reenvía el mismo número. Si no, no envía nada: vuelve a preguntar o queda trabada |
| **Con CAE, pero se cortó antes de guardarlo** | Igual que el anterior | Igual que el anterior: recupera el CAE |
| **Rechazado en el primer envío** | `RechazadaARCA`, sin número ni fecha | No reintenta. Queda en Facturas para corregir y reenviar, o descartar |
| **Rechazado en un reenvío** | No se sabe si el primer envío había entrado | Pregunta antes de soltar el número. Con los mismos datos, guarda ese CAE; con otros, queda trabada. Si no está y es el que sigue, queda rechazada, como en la fila de arriba. Si no se puede saber, conserva el número y vuelve a preguntar |

El segundo y el tercer caso **no se distinguen desde afuera**, y el sistema no lo intenta: los trata igual, como si se
hubiera enviado. Es lo seguro.

### Cuando deja de intentar solo

En estos casos el comprobante sigue en `PendienteCAE`, pero nada lo mueve hasta que alguien toca «Destrabar», con el
PIN del Dueño:

| Qué pasó | Por qué se frena |
| :--- | :--- |
| ARCA tiene ese número con otros datos | Por ejemplo, se facturó por afuera con el mismo punto de venta. Guardar ese CAE sería mentir |
| Pasaron más de 5 días | ARCA ya no acepta esa fecha |
| Cambió el punto de venta del CUIT | El comprobante es de la serie anterior |
| Se restauró una copia y la factura no tenía número | Pudo haber salido después de hacer la copia: hay que mirar en ARCA |

Mientras tanto, si tiene número, las siguientes de su serie esperan. **Se puede seguir vendiendo.** Las acciones están
en [Contingencia](../modulos/fiscal-contingencia.md).

### Otras fallas

| Dónde | Qué pasa |
| :--- | :--- |
| **Sin internet al cobrar** | La venta se cierra igual si el medio lo permite. Las facturas salen al volver la conexión |
| **Se repite el pedido de cobrar** | La venta ya está cerrada: no se publica otro evento |
| **La cola entrega el evento dos veces** | No se crea otra factura: `yaTieneComprobante` la encuentra. Si ya tiene CAE, `Emitir` no hace nada |
| **Falta el punto de venta del CUIT** | La factura espera. Se ve en Facturas y, al cargarlo, pide confirmar lo que va a salir |
| **El pago puede ser un cobro ya facturado** | Espera a que el Dueño elija cuál es, en Facturas |

**Dos límites conocidos.** Si `VentaConfirmada` agota sus intentos, esa venta queda sin factura y no hay pantalla que
lo muestre como pendiente: está en [Trabajo en segundo plano](../arquitectura/segundo-plano.md). Y después de restaurar
una copia, algunas facturas pueden salir otra vez: está en [Datos: copias y ajustes](../datos/copias-y-ajustes.md).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué pago lleva factura | `backend/internal/fiscal/dominio/politica.go` |
| Qué se controla al abrir el cobro | `evaluarApertura` y `frontend/src/lib/fiscalCobro.ts` |
| Un dato más en la factura | La venta lo guarda, `insertar` lo copia al comprobante y `adaptadores/wsfe/` lo envía |
| Qué se hace sin respuesta o con un rechazo | `backend/internal/fiscal/dominio/emision.go`. Leer antes [Emisión](../modulos/fiscal-emision.md) |
| Cuánto espera el ticket | `EsperaCAE` (`backend/internal/pos/servicio/eventos.go`) y `maxEsperaCAE` (`hardware/servicio/manejadores.go`): tienen que valer lo mismo |
| Cómo se ve impresa | `backend/internal/hardware/dominio/` |

## Pruebas que lo cuidan

- `backend/internal/fiscal/servicio/fallas_corte_test.go`: los cortes con el número ya guardado y al guardar el CAE.
- `backend/internal/fiscal/servicio/emision_test.go` (sin respuesta, rechazos y conflictos) y `facturacion_test.go`
  (qué facturas se crean).
- `backend/internal/pos/servicio/apertura_cobro_test.go`: los controles al abrir el cobro.
- `frontend/e2e/facturacion.spec.ts`, `facturacion-pendiente.spec.ts` y `consultar-ventas-factura.spec.ts`.
