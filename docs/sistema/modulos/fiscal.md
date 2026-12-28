# Módulo fiscal

Facturas y notas de crédito: qué se factura, cómo se le pide a ARCA que lo autorice y qué se hace cuando algo sale mal.
Este archivo es el índice: de acá se pasa a una de las partes. No cubre cómo se cobra ([pos](pos.md),
[pagos](pagos.md)) ni qué guarda cada tabla ([Datos: facturación](../datos/facturacion.md)).

**Antes de cambiar algo acá:** una factura autorizada no se borra. Si sale dos veces, hay que anularla con una nota de
crédito. Por eso el código prefiere siempre frenar y avisar antes que volver a intentar a ciegas.

## Para qué está

| Quiero cambiar | Documento |
| :--- | :--- |
| Qué pago lleva factura, a nombre de quién, con qué CUIT, los topes, la conciliación | [Qué se factura](fiscal-politica.md) |
| El permiso de ARCA, el pedido de autorización, el número, los reintentos | [Emisión](fiscal-emision.md) |
| Facturas pendientes: reenviar, descartar, destrabar, reintentar | [Contingencia](fiscal-contingencia.md) |
| Notas de crédito y «Facturar de nuevo» | [Notas de crédito](fiscal-notas-de-credito.md) |

De punta a punta, con la pantalla: [factura](../flujos/factura.md), [nota de crédito](../flujos/nota-de-credito.md) y
[cobros recibidos](../flujos/cobros-recibidos.md).

Palabras que se repiten. **ARCA**: el organismo que autoriza las facturas. **CAE**: el código con que autoriza cada
una. **Comprobante**: una factura o una nota de crédito. **Punto de venta (PV)**: el número de sucursal que ARCA le da
al negocio. **Serie**: la combinación de CUIT, punto de venta y tipo de comprobante; cada serie lleva su propia
numeración, sin saltos. **Receptor**: a nombre de quién sale.

## La idea central

Facturar son **dos trabajos separados**, cada uno con su evento en la cola (el outbox):

1. **Decidir** (`ManejadorFacturacion`). Mira qué se cobró y crea los comprobantes en la base, en `PendienteCAE`. Nunca
   llama a ARCA; para un cobro recibido que pidió el Cierre Z, sí le pregunta a Mercado Pago si se devolvió.
2. **Emitir** (`ManejadorEmision`). Toma un comprobante ya creado, le reserva un número y le pide el CAE a ARCA.

Así una falla de internet no puede hacer que se decida dos veces, y un cambio en qué se factura no toca la parte que
habla con ARCA.

Las notas de crédito y «Facturar de nuevo» se saltean el primer trabajo: el pedido de la persona ya crea el
comprobante.

## Servicios principales

Las rutas cortas (`fiscal/servicio/…`) cuelgan de `backend/internal/`.

Hay un `Servicio` (`fiscal/servicio/servicio.go`) con lo que piden las pantallas. Se completa en `run`
(`backend/cmd/server/main.go`) con métodos `Con…`. Aparte están las piezas que trabajan solas:

| Pieza | Archivo | Qué hace |
| :--- | :--- | :--- |
| `ManejadorFacturacion` | `fiscal/servicio/facturacion.go`, `facturacion_cobro.go` | Decide y crea los comprobantes |
| `ManejadorEmision` y `Emisor` | `fiscal/servicio/manejador.go`, `emision.go` | Pide el CAE, de a uno por serie |
| `ClienteWSFE` | `fiscal/servicio/wsfe.go` | Junta CUIT, punto de venta y permiso para cada llamada a ARCA |
| `ProveedorTA` | `fiscal/servicio/ta.go` | Consigue, guarda y renueva el permiso de ARCA |
| `Condiciones` | `fiscal/servicio/condiciones.go` | Refresca la lista de condiciones frente al IVA, después de emitir |
| `Conciliador` | `fiscal/servicio/conciliacion.go` | Cruza lo cobrado con lo facturado del mes. Solo lee |

Las reglas puras (qué se factura, qué hacer después de consultar, cuándo se puede liberar un número) están en
`dominio/`, sin base ni red. Conviene empezar por ahí.

## Puertos y adaptadores

| Puerto | Para qué | Real | Falso |
| :--- | :--- | :--- | :--- |
| `WSAA` (`fiscal/dominio/puertos.go`) | Pedir el permiso temporal | `adaptadores/wsaa` | `adaptadores/falso` |
| `WSFE` (`fiscal/dominio/wsfe.go`) | Pedir el CAE y consultar | `adaptadores/wsfe` | `adaptadores/falso` |
| `VerificadorPIN` | Comprobar el PIN del Dueño | `adaptadores/usuarios` | |
| `RevisorCobros` | Saber si un cobro recibido ya se facturó o se devolvió | el servicio de `pagos` | |
| `RevisorPagos` | Saber si la plata de un pago puede estar ya facturada | el servicio de `pagos` | |

Cuál se usa lo decide `POS_ARCA`: `homologacion` (el ARCA de prueba, por defecto), `produccion` o `falso`. La base
recuerda con cuál se usó y el programa no arranca si no coincide; solo deja cambiarlo si no hay ningún comprobante ni
nada pendiente de facturar. `adaptadores/cortes` simula cortes de red en el subcomando `homologacion`. Además están
`adaptadores/sqlite` y `adaptadores/http`.

## Tablas propias

La lista sale con `grep '| fiscal |' docs/sistema/generado/tablas.md`. La principal es `comprobante_fiscal`. Qué guarda
cada una, los estados y los índices están en [Datos: facturación](../datos/facturacion.md).

`cuit_monotributo` también la escribe `pagos`, al crear una cuenta de cobro.

## Rutas

La lista sale con `grep '| fiscal |' docs/sistema/generado/rutas.md`. Las de una venta cuelgan de `/api/ventas/`, el
resto de `/api/fiscal/`.

**Que una ruta diga «Cajero y Dueño» no quiere decir que el Cajero pueda.** Reenviar, descartar, destrabar, las notas
de crédito y «Facturar de nuevo» piden además el PIN del Dueño, y reenviar una **factura** el Cajero no puede ni con el
PIN. Donde estos documentos dicen «pide PIN», no hace falta escribirlo si está operando el Dueño ya verificado.

Los datos mal escritos salen como 400, un PIN incorrecto o la falta de permiso como 403, lo que no existe como 404 y
los demás errores de dominio como 409 (`estadoDe`, en `fiscal/adaptadores/http/rutas.go`). Demasiados PIN mal, 429. El
código de error sale siempre en minúscula, aunque en el dominio esté en mayúscula.

## Eventos

| Evento | Quién lo publica | Carril | Qué hace acá |
| :--- | :--- | :--- | :--- |
| `VentaFacturacionPedida` | `pos`, después de cobrar | caja | Crea las facturas de la venta |
| `CobroCCFacturacionPedida` | `contabilidad`, al cobrar una deuda | caja | Crea la factura del cobro de cuenta |
| `CobroRecibidoFacturacionPedida` | `pagos`, en el Cierre Z o a mano | fiscal | Crea la factura de un cobro sin venta |
| `ComprobanteEmisionPedida` | este módulo | fiscal | Le pide el CAE a ARCA |

Los cuatro se reintentan **sin tope**: nunca terminan en `ERROR`. El que sí puede es `VentaConfirmada`, de `pos`, que
viene antes: está en [Trabajo en segundo plano](../arquitectura/segundo-plano.md).

## Quién depende de él

- **`pos`**, por `pos/adaptadores/fiscal`: qué CUIT pueden facturar, sus rubros, los comprobantes de una venta y las
  notas de crédito de una devolución, que se crean dentro de su transacción.
- **`contabilidad`** recibe reglas por funciones que conecta `run`: validar el receptor, cuándo hace falta y qué CUIT
  puede facturar. **`pagos`**, la misma regla del tope y cuánto falta para el del Monotributo.
- **`hardware`**, por `hardware/adaptadores/fiscal`: los datos de la factura impresa y si ya tiene CAE.
- **La restauración de una copia** usa `EmisionDetenida` para frenar facturas.

## Reglas que no se rompen

`.claude/rules/arca.md` es la principal. También `.claude/rules/base-de-datos.md` (cola y estados) y
`.claude/rules/seguridad.md` (PIN, auditoría y secretos).

## Trampas

- **Un evento `PROCESADO` no quiere decir facturado.** La emisión cierra su evento también cuando ARCA rechaza o cuando
  la serie queda trabada. Lo que vale es el estado del comprobante.
- **Los errores de ARCA no se guardan en la cola.** `ultimo_error` lleva un código fijo; el texto del rechazo se lee de
  `response_xml`.
- **Descartar una factura es definitivo para el sistema.** `yaTieneComprobante` cuenta también las descartadas, así que
  ese pago no se vuelve a facturar desde el POS. La excepción es una hecha con «Facturar de nuevo»: si se descarta, esa
  acción la vuelve a ofrecer.
- **Un método `Con…` sin conectar no frena el arranque.** En un `Servicio` sale la advertencia «dependencias sin
  conectar». `ManejadorFacturacion.ConRevisorCobros` **no avisa nada**: sin él, los cobros recibidos se facturarían
  solos sin mirar devoluciones ni duplicados.

## Pruebas que lo cuidan

- `fiscal/dominio/*_test.go`: reglas puras, con tablas de casos.
- `fiscal/servicio/*_test.go`: con SQLite en un archivo temporal y ARCA falso. `fallas_corte_test.go` corta la emisión
  con el número ya guardado y al guardar el CAE.
- `adaptadores/wsaa` y `adaptadores/wsfe`: contra un servidor local que imita a ARCA. `adaptadores/http`: las rutas.
- `backend/cmd/server/sin_arca_real_test.go`: que ninguna prueba salga a ARCA.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Los datos de un CUIT, su certificado o su punto de venta | `fiscal/servicio/cuits.go` y `frontend/src/components/configuracion/CuitFicha.svelte` |
| Un origen nuevo de facturas | La lista completa está en las trampas de [Datos: facturación](../datos/facturacion.md) |
| Un error nuevo | El dominio, `estadoDe` si no es 409, y el texto o el código en la pantalla |
| Las pruebas contra el ARCA de prueba | `fiscal/servicio/homologacion.go`; cómo se corre, en [Subcomandos](../arquitectura/subcomandos.md) |
