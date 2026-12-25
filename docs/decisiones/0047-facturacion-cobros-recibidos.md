# 0047 — Facturación automática de cobros recibidos (RN-23)

- Estado: aceptada (2026-12-12)
- Tarea: T-PC3-11
- Requisitos: RF-81, RN-23 (23.1 a 23.6), RN-16, RN-19, RN-21, RN-09, RF-54; CP-48, CP-49, CP-50; arrastre de T-PC2-09 (cobros recibidos), T-PC2-07 (vínculo), T-PC3-04 (política), ADR 0035 (vínculo manual), ADR 0040 (eventos de facturación), ADR 0041 (receptor y rubro), ADR 0045 (contingencia)

## Contexto
Un cobro recibido por la cuenta de Mercado Pago (transferencia al CVU o envío a la cuenta) sin venta de caja tiene que poder facturarse. El Dueño decide por cuenta si se factura solo (con su rubro), y puede pausarlo. Quedan varios huecos del documento maestro: qué evento dispara la factura, qué pasa con un cobro ya facturado que se vincula a una venta, cómo se congela el tope de RN-09 y qué pasa al pausar lo que ya está encolado. ADR 0040 define dos eventos de facturación (`VentaFacturacionPedida`, `CobroCCFacturacionPedida`) y un `VentaConfirmada` sin política no factura nunca. Un cobro recibido no es una venta ni un cobro de cuenta corriente, así que necesita su propio evento.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Reusar `CobroCCFacturacionPedida` | Un evento menos | Su payload es de imputación FIFO de cuenta corriente; mezcla dos reglas (RN-23 y ADR 0040) |
| B. Tercer evento `CobroRecibidoFacturacionPedida` por el outbox | Payload propio (cobro, manual, tope congelado); el manejador decide todo dentro de la tx | Excepción a los dos eventos de ADR 0040 (se documenta acá) |
| C. Facturar desde el poller sin evento | Menos piezas | Llama a la lógica fiscal desde `pagos` (rompe la regla de módulos); no es idempotente ante reinicios |

## Decisión
**Evento propio (opción B).** `CobroRecibidoFacturacionPedida {cobro_recibido_id, manual, tope_centavos}` se publica por el puerto `PublicadorEventos` en la misma transacción que la acción que lo pide: (a) el poller, al guardar un cobro nuevo que cumple la elegibilidad; (b) «Facturar a mano» (`manual = true`). `pagos` no importa `fiscal`. Es una excepción a los dos eventos de ADR 0040, no los reemplaza.

**`AFacturar` es estado final del cobro facturado.** El cobro pasa de `Recibido` (o `ARevisar`) a `AFacturar` en la misma transacción que crea el comprobante tipo 11 (dentro de `Resultado.Aplicar` del worker), nunca al encolar. Así una pausa o una vinculación previa no deja un `AFacturar` sin factura. Sin salida: si la factura se rechaza, se descarta o se anula con NC, lo dice el comprobante (ADR 0039, 0045, 0048), no el cobro. El cobro en `AFacturar` con comprobante `Descartado` se muestra como «Factura descartada: revisar a mano» (sin estado nuevo) y es lo que lista la conciliación de T-PC5-08. No hay estados nuevos (maestro 7.4).

**Pausa = no sale nada (decisión del Dueño delegado, hueco 11).** Si la cuenta está pausada al procesar el evento, el evento se cierra sin emitir con `CierreOmitidoPausa` (`omitido_pausa`). Lo que ya estaba encolado tampoco sale. El cobro queda `Recibido` y se puede facturar a mano. Reanudar no recoge cobros anteriores (RN-23.2). Si el Dueño quiere que lo encolado salga igual, cambia solo el cierre del evento.

**Evento viejo (AD-1).** Un evento con `manual = false` solo factura si el cobro está en `Recibido`, sin `pago_id`, con `fecha_pago >= facturar_desde` vigente y la cuenta activa y no pausada. En otro caso se cierra con `CierreOmitidoCobro` (`omitido_cobro`) o `CierreOmitidoPausa`. Por eso «No es venta» seguido de «Volver a revisar» con un evento pendiente no factura.

**Elegibilidad (RN-23).** Tipo `TRANSFERENCIA_CVU` o `ENVIO_MP` (otro ingreso no); `fecha_pago` desde `facturar_desde`; plazo de 5 días corridos desde `fecha_pago` (RN-19), que se aplica también en el worker; monto menor que el tope (RN-09: con monto `>=` tope no se factura solo); rubro habilitado en `CUIT_RUBRO` (RF-54). Si algo no cumple, el cobro pasa a `ARevisar`. **Manual** ignora pausa, `facturar_desde`, plazo y tipo, pero no el vínculo, el tope, el rubro ni un comprobante previo.

**Tope RN-09 congelado en el evento.** El tope se lee de `features` (`ArcaTopeConsumidorFinalCentavos`) al arrancar el servidor (`cmd/server/main.go`), y el publicador lo copia en `tope_centavos` al encolar. Así el worker no depende de una lectura posterior. Un tope ilegible o un error al leerlo **falla cerrado**: `tope_centavos` nulo, `ARevisar`, no emite. `0` significa «sin tope». Consecuencia: un cambio del tope en la configuración vale desde el próximo arranque (ADR 0025 aplica el cambio al reiniciar). La pantalla lee el tope de `GET /api/configuracion` (el archivo vigente) para habilitar «Facturar a mano»: si el Dueño cambió el tope y no reinició, pantalla y backend pueden no coincidir; decide el backend, que rechaza con mensaje claro.

**Pedir a mano sobre el tope (F2, ronda 1).** «Facturar a mano» se rechaza al pedir (`ErrCobroSobreTope`) cuando `tope > 0 && monto >= tope`, o cuando el tope es ilegible. El botón queda deshabilitado en la pantalla. Mismo criterio que ADR 0041 (receptor identificado desde el tope).

**Motivo de «A revisar».** El motivo (`tope`, `vencido`, `tipo`, `cuenta_apagada`, `antes_de_activar`, `vinculado`, `rubro_no_habilitado`) no se guarda: se recalcula en la lectura con la configuración de hoy. Es lo que decidiría el worker hoy, no lo que pasó cuando se encoló. Si el Dueño cambia la configuración, el motivo cambia con ella.

**Vínculo de un cobro `AFacturar` sin `pago_id` (Dueño delegado).** Un cobro `AFacturar` (o con comprobante) sin `pago_id` sí es candidato de vínculo 1:1 con un pago de venta. Se escribe `pago.id_externo` y `cobro_recibido.pago_id` **sin cambiar el estado** (el trigger `cobro_recibido_inmutable` permite `pago_id` NULL→valor en cualquier estado). `planVenta` salta ese pago, así que la venta no emite otra factura. Esto ajusta la decisión 6 de ADR 0035 (que hablaba solo de `Recibido`/`ARevisar`). La vinculación de un cobro con `pago_id` ya no pasa a `ARevisar` si ya está en `AFacturar`: el trigger lo rechazaría.

La venta unida muestra esa factura y sus notas de crédito como propias: en Ventas, en el listado, al devolver y al corregir la factura. Se imprime al reimprimir el ticket (`Alt+P`) y con «Imprimir factura». El ticket automático no la espera ni la imprime, porque no la pidió esa venta (T-NUE-110, I30).

**Cuenta dada de baja o desconectada.** `CambiarEstadoCuenta` (baja) y `QuitarMP` apagan `facturar_automatico`, igual que la desconexión. Así, al reactivar, no vuelve sola con el `facturar_desde` viejo (RN-23.2).

**«Facturarlos solos» exige «Ver los cobros» (T-NUE-109, 2026-12-25).** El lector solo recorre las cuentas con `ver_cobros`; con esa llave apagada, los cobros nuevos no se guardan ni se facturan. Por eso prender la facturación sin `ver_cobros` da 400, y apagar `ver_cobros` apaga también `facturar_automatico` en la misma transacción (con su `FACTURACION_COBROS_CAMBIADA`). Volver a prender «Ver» no prende la facturación, y al prenderla vale desde ese momento (RN-23.2). La ficha ata las dos llaves y lo avisa antes de guardar.

**CUIT emisor.** El CUIT de la factura se lee de la cuenta al emitir, no al recibir el cobro. Queda abierto (menor F8): si el Dueño cambia el CUIT de una cuenta con facturación activa, la factura sale con el CUIT nuevo. Se decide antes de habilitar la facturación en producción (propuesta, no bloquea esta tarea).

**Migraciones.** `0031_facturacion_cobros_recibidos.sql`: columnas `cuenta_cobro.facturar_automatico`, `facturar_desde` (UTC) y `rubro_id`, CHECK (activo exige `facturar_desde` y `rubro_id`), índice único parcial de una factura vigente por cobro, y trigger de NC por `cobro_recibido_id` (ADR 0048). `0032_indice_cobro_comprobante.sql`: índice `comprobante_fiscal_cobro (cobro_recibido_id) WHERE cobro_recibido_id IS NOT NULL` para las lecturas (el índice único excluye `Descartado`, así que no sirve a esas consultas).

**Auditoría (RN-21).** Las tres acciones ya figuran en el maestro. Mapeo: activar, pausar, reanudar y cambiar rubro → `FACTURACION_COBROS_CAMBIADA` (PIN); «Facturar a mano» → `COBRO_FACTURADO_MANUAL` (sin PIN, con `pedido: true`: se audita el pedido, y el worker puede omitirlo); «No es venta» y «Volver a revisar» → `COBRO_NO_ES_VENTA` (sin PIN). La NC de un cobro es `NOTA_CREDITO_COBRO` (ADR 0048).

**Sin atajos nuevos.** Todo se opera con botones (ADR 0028, como ADR 0033). `config/atajos.json` y la ayuda `H` no cambian.

## Consecuencias
- `pagos` publica el evento por el outbox y no importa `fiscal`; `fiscal` emite con la política de cobro recibido (`DecidirCobroRecibido`: Factura C a Consumidor Final 99/0/5 por el monto exacto y con el CUIT de la cuenta, RN-16, RN-23.5).
- Las facturas de cobros recibidos (sin `venta_id`) suman al tope anual del CUIT (RN-02, ADR 0046) y su NC resta.
- El manejador es idempotente: `yaTieneComprobante` por `cobro_recibido_id` (cualquier estado; un `Descartado` no se refactura) y el índice único. Un choque del índice único no es un éxito: el adaptador lo devuelve como `ErrSerieOcupada` (revisión D5, cubierta: la prueba `DobleClic409` y `yaTieneComprobante` confirman que el segundo evento cierra sin emitir y no bloquea la serie).
- Nunca se llama a ARCA dentro de la transacción (ADR 0039). El número se guarda antes de `FECAESolicitar`.
- Sin dependencias nuevas. Sin puertos externos nuevos.
- Cambios en `CLAUDE.md`: una línea en «Reglas que no se rompen», junto a «Facturación por pago», que cita este ADR y el 0048.
- Propuesta al maestro: ninguna (las acciones de RN-21 ya figuran).
- Pendientes (no bloquean): CUIT emisor (menor F8); marca visible si falta punto de venta o certificado (F9, hueco 14); plazo de 5 días repetido en dos dominios (F9); doble clic en «Facturar» (D5, cubierta; revisado en T-PC6-13); el worker no mira `rubro.deleted_at` (P6). Los que siguen abiertos están en `03-implementacion.md`.

## Cómo se revierte
- Código: revertir el commit de la tarea. Los cobros ya facturados conservan su comprobante (son registro, RN-19).
- Base: las columnas y los índices se quitan con una migración hacia adelante (`DROP INDEX`, `ALTER TABLE ... DROP COLUMN` o recreación de la tabla). No se editan `0031` ni `0032` una vez aplicadas (el runner rechaza el cambio por checksum).
- Datos: `facturar_automatico` vuelve a 0 por cuenta con un `PUT` (PIN y auditoría). No se borran cobros ni comprobantes.
