# fiscal: contingencia

Lo que resuelve una persona cuando una factura no sale: la pantalla Facturas y sus cuatro acciones. Leelo si vas a
tocar esa pantalla o qué se puede hacer con un comprobante trabado. Cómo se emite normalmente está en
[Emisión](fiscal-emision.md); el índice es [fiscal](fiscal.md).

## Para qué está

La emisión se arregla sola mientras sepa qué pasó. Cuando ARCA rechaza, o cuando el sistema no puede saber si la
factura salió, para y espera. La contingencia muestra esos casos, dice por qué están ahí y ofrece solo lo que es seguro
hacer.

## Servicios principales

En `backend/internal/fiscal/servicio/`: `contingencia.go` (la lista, reenviar, descartar y destrabar), `reintentar.go`
(«Reintentar ahora») y `atrasadas.go`. La decisión de destrabar está en `DecidirDestrabe`
(`fiscal/dominio/contingencia.go`).

## Qué se ve en la lista

`Pendientes` junta cuatro cosas. Los motivos **se calculan en el momento**: no son estados ni están guardados.

**Comprobantes sin terminar:**

| Motivo | Qué quiere decir | Qué se puede hacer |
| :--- | :--- | :--- |
| `EN_TRAMITE` | Está en la cola | Reintentar ahora |
| `MAS_DE_24H` | Lo mismo, pero lleva más de un día, o su fecha de creación está más de un día en el futuro (hora de la PC mal puesta) | Reintentar ahora, destrabar |
| `RECHAZADO` | ARCA lo rechazó, o se liberó su número | Reenviar; si es factura, descartar |
| `SERIE_TRABADA` | Espera a ARCA y ningún evento lo mueve | Destrabar |
| `VENCIDO` | Pasaron más de 5 días desde su fecha: ARCA ya no lo acepta | Destrabar |
| `ESPERA_ANTERIOR` | No tiene número porque otro de su serie está trabado | Nada: hay que resolver al otro |
| `DETENIDA` | Se restauró una copia y puede haber salido después | Destrabar, mirando antes en ARCA |

**Pedidos de factura que todavía no crearon el comprobante:** falta el punto de venta del CUIT, hay que elegir a qué
transferencia corresponde un pago o está en espera. (También contempla un evento en `ERROR`, que hoy no debería pasar.)

**Omitidas:** ventas o cobros de cuenta que quedaron sin factura por no tener los datos del cliente. Se ven 30 días.

**Descartadas:** las facturas descartadas en los últimos 30 días, con su motivo.

El número «N facturas trabadas» de la caja cuenta lo marcado como alerta (`Alerta`): lo que depende de una persona
avisa enseguida; lo que está en camino, recién a las 24 horas. Las omitidas cuentan solo el primer día y las
descartadas, nunca.

## Las cuatro acciones

### Reintentar ahora

Adelanta el próximo intento automático. No pide PIN porque no decide nada: es el mismo camino que iba a correr solo. Si
se probó hace menos de 30 segundos, o se está probando, responde `EN_CURSO` y no hace nada.

### Reenviar

Una rechazada vuelve a `PendienteCAE` y a la cola. En una factura se puede corregir el receptor; el monto, el CUIT, el
punto de venta y el tipo no cambian. Sale con número y fecha nuevos, porque el rechazo los había liberado.

- Pide PIN. Una factura solo la reenvía el Dueño: con un Cajero operando se rechaza antes de mirar el PIN. Una nota de
  crédito sí la reenvía un Cajero con el PIN del Dueño, y sin corregir nada.
- No se puede si el punto de venta del CUIT cambió. Primero hay que volver a poner el anterior.
- Una factura sin datos del cliente no se reenvía si su monto alcanza el tope que rige para ella, ni si ese tope no se
  encuentra.
- La que salió sin documento abre con el número vacío y se reenvía así (`receptorDelReenvio`,
  `frontend/src/lib/pendientes.ts`).

### Descartar

Solo facturas rechazadas, con motivo y PIN (también con un Cajero operando). Es una decisión: esa plata queda sin
factura del sistema y no se vuelve a pedir. Una nota de crédito no se descarta, porque la factura que corrige sigue
viva en ARCA.

### Destrabar

Para lo que no se puede resolver solo. Pide motivo y PIN (también con un Cajero operando), toma el mismo candado que la
emisión y **le pregunta a ARCA antes de decidir**. Solo acepta comprobantes trabados, con más de 24 horas o vencidos.

| Situación | Resultado |
| :--- | :--- |
| No tiene número | Vuelve a la cola. Si cambió el punto de venta, pasa a rechazada |
| ARCA ya lo tiene igual | `FACTURADO`: se guarda el CAE |
| ARCA no lo tiene y sigue siendo el próximo número | `REENCOLADO`: se reenvía con el mismo número |
| Lo mismo, pero venció o cambió el punto de venta | `LIBERADO`: se suelta el número |
| ARCA tiene ese número con otros datos | Muestra los dos lados. Con confirmación, `LIBERADO` |
| No se pudo consultar o la respuesta no alcanza | No cambia nada. Hay que probar después |

`LIBERADO` deja el comprobante en `RechazadaARCA`, sin número. **No está facturado**: falta reenviarlo o, si es una
factura, descartarlo. Soltar un número con el que se habló con ARCA exige que hayan pasado 10 minutos desde el último
intento (`EsperaLiberar`), por si el pedido todavía está viajando. Si ese intento quedó con una hora futura (la PC estuvo
adelantada), el primer pedido de destrabar anota la hora actual y los 10 minutos corren desde ahí.

**Con el número que dio ARCA** (`recuperarConNumero`). Hay dos casos en que la factura ya existe en ARCA con un número
que el sistema no conoce: una detenida al restaurar y una en conflicto. Se escribe ese número y el sistema lo
comprueba en ARCA. Lo acepta solo si coinciden tipo, monto y documento (y la factura que corrige, en una nota de
crédito), ningún otro comprobante lo usa y no hay otro en vuelo en la serie. En un conflicto, además, ARCA tiene que
tener el número propio con otros datos. No pide los 10 minutos.

Ahí **la fecha no se compara**: se toma la de ARCA y solo se exige que no sea anterior a la creación. Otra factura a
Consumidor Final por el mismo monto pasaría el control, así que conviene mirar bien cuál es.

## Lo detenido al restaurar

Al restaurar una copia, las emisiones sin número quedan con el próximo intento en el año 9999 (`EmisionDetenida`). Nada
las suelta solo, y «Reintentar ahora» las rechaza. **No todo queda frenado**: los límites conocidos están en
[Datos: copias y ajustes](../datos/copias-y-ajustes.md), en «Qué cambia una restauración». Leerlo antes de tocar esto.

## Facturas atrasadas

Mientras a un CUIT le falta el punto de venta, sus pedidos esperan y vuelven a mirar cada 5 minutos. Si le falta el
certificado, los comprobantes ya creados reintentan. Al cargar lo que faltaba saldrían todas juntas. Por eso esa carga
responde `facturas_atrasadas` con la lista y no guarda nada hasta que el Dueño confirma (`confirmarAtrasadas`).

## Puertos y adaptadores

Los de [Emisión](fiscal-emision.md). La lista y los cambios de estado están en
`fiscal/adaptadores/sqlite/contingencia.go`.

## Tablas propias

Lee `comprobante_fiscal` y `outbox`. Es de los pocos lugares que cruzan las dos: un comprobante está trabado cuando
sigue en `PendienteCAE` y no tiene un evento de emisión abierto.

## Rutas

`/api/fiscal/pendientes`, `/api/fiscal/pendientes/{id}/reintentar` y `/api/fiscal/comprobantes/{id}/…`, en
`fiscal/adaptadores/http/contingencia.go`.

## Eventos

Reenviar y destrabar publican `ComprobanteEmisionPedida`. Reintentar no publica nada: adelanta el que ya está.

## Quién depende de él

La caja, por el aviso de facturas trabadas (`frontend/src/components/IndicadorFacturacion.svelte`), y la carga de datos
de un CUIT, por las facturas atrasadas.

## Reglas que no se rompen

`.claude/rules/arca.md`, en «Emisión». Los motivos: `docs/decisiones/0045-contingencia-fiscal.md`,
`0085-transferencias-anteriores-y-pendientes-auditoria.md` y `0099-destrabar-conflicto-con-otro-numero.md`. Reenviar,
descartar y destrabar dejan su renglón en la auditoría cuando cambian algo, sin el documento del cliente.

## Trampas

- **«Trabada» depende de la cola, no del comprobante.** Un evento abierto de más la hace parecer en trámite.
- **`updated_at` dice cuándo fue el último intento**, y de ahí salen los 10 minutos. Tocar esa columna por otro motivo
  alarga la espera; no actualizarla la acorta, que es peor.
- **El documento completo del cliente no viene en la lista.** Se pide aparte y con PIN (`ReceptorCompleto`).
- **Consultar a ARCA va fuera de la transacción**, y al guardar se vuelve a leer: en el medio pudo cambiar.

## Pruebas que lo cuidan

En `backend/internal/fiscal/servicio/`: `contingencia_test.go`, `contingencia_mutantes_test.go`, `reintentar_test.go`,
`recuperar_detenida_test.go`, `reenviar_solo_dueno_test.go` y `atrasadas_test.go`. La tabla de destrabar, en
`fiscal/dominio/contingencia_test.go`. La pantalla, en `frontend/e2e/facturacion-pendiente.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un motivo nuevo en la lista | `armarPendiente` o `armarEvento`, y sus textos en `frontend/src/lib/pendientes.ts` |
| Cuándo se puede soltar un número | `DecidirDestrabe`, con su caso de prueba |
| Quién puede hacer cada acción | El servicio, y `accionesVisibles` en `frontend/src/lib/pendientes.ts`, que solo esconde botones |
| La pantalla | `frontend/src/views/FacturacionPendiente.svelte` y `frontend/src/components/pendientes/` |
