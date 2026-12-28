# Datos: facturación

Las facturas, las notas de crédito y los datos de cada CUIT. Leelo si vas a consultar comprobantes o agregar una
columna a ellos. Las reglas de ARCA (el organismo que autoriza las facturas) están en `.claude/rules/arca.md`, y
la plata que entró sin ticket en [Cobros recibidos](cobros-recibidos.md).

```mermaid
erDiagram
  cuit_monotributo ||--o{ comprobante_fiscal : emite
  venta |o--o{ comprobante_fiscal : "pago digital o C"
  pago |o--o{ comprobante_fiscal : "pago digital o cobro de cuenta"
  cobro_recibido |o--o{ comprobante_fiscal : "cobro sin venta"
  comprobante_fiscal |o--o{ comprobante_fiscal : "nota de crédito de"
  devolucion ||--o{ devolucion_nc : "pide"
  devolucion_nc |o--|| comprobante_fiscal : "es la nota"
  cuit_monotributo ||--o{ cuit_rubro : "puede facturar"
```

## Qué es cada tabla

- **`comprobante_fiscal`** es una factura (`tipo_cbte` 11) o una nota de crédito (13). **Nace antes de hablar
  con ARCA**, siempre en `PendienteCAE`. El CAE es el número con que ARCA la autoriza.
- **`cuit_monotributo`** es quien factura. Guarda el certificado, su clave y el permiso temporal de ARCA
  (`ta_cifrado`), los tres cifrados. La clave de la tabla es el CUIT: no se corrige, se da de alta otro.
- **`cuit_rubro`** dice qué rubros puede facturar un CUIT. **Sin filas quiere decir todos**, no ninguno.
- **`devolucion_nc`** une una devolución con la nota de crédito que pidió. **`nota_credito_venta`** y
  **`nota_credito_cc`** son las notas pedidas sin devolución, que corrigen solo la factura: guardan motivo y
  quién autorizó.
- **`tope_monotributo`** y **`facturado_externo`** (lo facturado por afuera del POS, por CUIT y mes) sirven para
  el aviso del tope anual. Se editan.
- **`arca_condicion_iva`** es una copia local de una lista de ARCA. Se reemplaza entera.
- **`entorno_arca`** es una fila que dice con qué entorno trabaja la base: `homologacion`, `produccion` o
  `falso`. Si no coincide con `POS_ARCA`, el programa no arranca. Toma el nuevo solo si la base no tiene
  comprobantes, pedidos de factura sin procesar, cobros recibidos sin resolver, cobros electrónicos abiertos ni
  pagos tardíos de una deuda sin decidir. Las ventas ya cobradas no lo traban.

## De dónde sale una factura

| Origen | `venta_id` | `pago_id` | `cobro_recibido_id` |
| :--- | :--- | :--- | :--- |
| Pago digital de una venta | sí | sí | |
| Factura «C»: efectivo y fiado de una venta | sí | vacío | |
| Cobro de cuenta | vacío | sí | |
| Cobro recibido sin venta | | | sí |

La tabla vale solo para facturas. Una **nota de crédito** copia el CUIT, el punto de venta, el receptor y
`venta_id` o `cobro_recibido_id`, pero `pago_id` solo si es de un cobro de cuenta. La de un pago de venta tiene
`pago_id` vacío, igual que una «C». Qué factura corrige lo dice `cbte_asociado_id`.

**La factura de un pago se busca por dos caminos**: la que tiene su `pago_id`, y la del `cobro_recibido` cuyo
`pago_id` es ese pago. La segunda existe cuando la plata se facturó antes de saber de qué ticket era. Buscar por
uno solo lleva a facturar dos veces. `LeerNC` (`nota_credito.go`) es el ejemplo.

Una venta puede tener varios comprobantes, así que unir `venta` con `comprobante_fiscal` **repite la venta**.

## Los estados

```mermaid
stateDiagram-v2
  [*] --> PendienteCAE
  PendienteCAE --> FacturadaCAE: ARCA la autorizó
  PendienteCAE --> RechazadaARCA: ARCA la rechazó, o se liberó el número al destrabar
  RechazadaARCA --> PendienteCAE: se corrige y se reenvía
  RechazadaARCA --> Descartado: se descarta (solo facturas)
  FacturadaCAE --> ConNCParcial: nota de crédito con CAE
  FacturadaCAE --> AnuladaConNC: nota de crédito por todo
  ConNCParcial --> AnuladaConNC: se completó
```

El estado de la factura cambia **cuando la nota de crédito obtiene su CAE**, no cuando se pide. El monto, en
cambio, se reserva al crearla: la base suma las notas vigentes y no deja pasarse.

## Cómo se corrige

- Una factura con CAE no se toca: se hace una nota de crédito y, si corresponde, otra factura.
- Una factura rechazada se corrige en el mismo comprobante. El receptor de la venta queda como estaba. Una nota
  de crédito rechazada se reenvía igual: ni se corrige ni se descarta.
- **Un número guardado no se reemplaza por otro.** Se libera (el comprobante pasa a `RechazadaARCA`) y el nuevo
  se toma al reenviarlo. Solo cuando ARCA ya tiene esa factura con otro número se libera y se guarda el de ARCA
  en una misma transacción (`recuperarConNumero`, `backend/internal/fiscal/servicio/contingencia.go`).

## Índices únicos que son reglas

- CUIT, punto de venta, tipo y número: ARCA no admite repetidos.
- `comprobante_fiscal_en_vuelo`: **uno solo con número y sin respuesta** por CUIT, punto de venta y tipo. Si uno
  se traba, frena a los demás de su serie hasta que se resuelve.
- Una factura vigente por pago, una «C» vigente por venta y una por cobro recibido. Las descartadas no cuentan.
  En las dos primeras tampoco las anuladas, y en la «C» ni las anuladas en parte: por eso se pueden emitir de
  nuevo. Eso es lo que permite la base. El programa es más estricto: una primera factura descartada no se vuelve
  a crear, ni sola ni con «Facturar de nuevo», que sirve para lo anulado con nota de crédito.

## Copias y cuál manda

- **Receptor:** en la primera factura se copia de la venta, o del movimiento del cobro de cuenta; sin receptor
  cargado es Consumidor Final. La de un cobro recibido es siempre a Consumidor Final. La nota de crédito copia
  el de su factura, y una factura hecha de nuevo, el de la anterior o el corregido. Desde ahí manda el
  comprobante.
- **CUIT:** en un pago digital es el de la cuenta donde entró la plata: si el pago está unido a un cobro
  recibido, la cuenta del cobro y no la del pago. En la «C» y en un cobro de cuenta en efectivo, es el que se
  eligió al cobrar. **Punto de venta:** el que tiene ese CUIT al crear la factura. Cambiar la cuenta no mueve
  facturas hechas.
- **`cae`, número y fecha:** manda ARCA. Ante la duda se consulta, no se inventa.

## Trampas

- **Facturado no es «existe un comprobante», y las notas se guardan en positivo.** El neto es la suma de los
  tipo 11 con CAE (`FacturadaCAE`, `ConNCParcial`, `AnuladaConNC`) menos la de los tipo 13 en `FacturadaCAE`,
  como hace `ConsultaFacturadoPorCuit` (`tope.go`). Esa consulta es la del tope: resta una nota solo si la
  factura que corrige también cae en el período. Sumar sin mirar `tipo_cbte` suma las notas.
- Una nota pedida desde Cobros recibidos no deja fila en `nota_credito_venta` ni en `nota_credito_cc`: su
  motivo, que es opcional, está solo en `log_auditoria`.
- `fecha_cbte` es el día de Buenos Aires; `created_at` está en UTC. Una factura de las 22 tiene distinto día en
  cada una.
- **`updated_at` no es decorativo**: también marca cuándo se envió a ARCA, y de ahí sale cuánto esperar antes de
  destrabar.
- `entrega` (impresa, digital, rechazada) solo existe con CAE y no vuelve a vacía.
- `request_xml` y `response_xml` guardan lo conversado con ARCA. No se muestran crudos, pero el motivo de un
  rechazo se lee de `response_xml`: no vaciarlo.
- Sumar un origen nuevo obliga a rehacer la tabla (un `CHECK` exige venta, pago o cobro recibido) y a tocar
  `comprobante_fiscal_inmutable`, `comprobante_fiscal_nc_alta`, un índice de vigencia, `InsertarNC`,
  `yaTieneComprobante` y `TopeDeComprobante` (`contingencia.go`). El tope anual (`tope.go`) no mira el origen.

## Dónde se escribe

Las facturas nacen en `backend/internal/fiscal/servicio/facturacion.go` (`insertar`). Las notas de crédito y las
facturas hechas de nuevo, en `backend/internal/fiscal/adaptadores/sqlite/nota_credito.go`. En esa carpeta están
también los cambios de estado (`comprobantes.go`, `contingencia.go`), los topes (`tope.go`,
`facturado_externo.go`), los datos del CUIT (`repositorio.go`, `ta.go`) y `entorno.go`. `cuit_rubro` y
`arca_condicion_iva` se escriben en `rubros.go` y `condiciones.go`, en `backend/internal/fiscal/servicio/`.
`cuit_monotributo` lo escriben también las cuentas de cobro, desde pagos.
