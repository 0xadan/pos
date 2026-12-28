# Auditoría del backend, tema C: Mercado Pago (2026-12-26)

Base: `frontend/desde-cero`, árbol tal cual (con cambios sin commitear).

Método: lectura del cliente real, los falsos, el dominio, los pollers de caja, de cobros recibidos, de cobro de deuda con QR y de transferencia de cuenta. Una prueba mía en una copia temporal (ya borrada) para MP-1. Pruebas puntuales del repo que pasan: `go test ./internal/pagos/servicio -run 'Tramos|Cortada|Token|Fiado|Restaur'` y `go test ./internal/pagos/adaptadores/mercadopago`. No pude consultar la documentación de Mercado Pago (la herramienta no está disponible en esta sesión): lo que depende del contrato real va como sospecha.

## Veredicto

No encontré ningún camino claro de cobro duplicado ni de token expuesto. Hay 1 hallazgo medio y 3 bajos. Antes de usar Mercado Pago en el local faltan pruebas con plata real (sospechas S1 a S3).

## Seguimiento de la auditoría del 2026-12-22 (lo que tocaba a `pagos`)

| Id | Estado | Evidencia |
| :-- | :-- | :-- |
| C1 (cobro de deuda con dos facturas) | Corregido | `pagos/adaptadores/sqlite/cobros_recibidos.go:367` incluye los pagos de cuenta corriente; `fiscal/servicio/facturacion_cobro.go:56-63` excluye lo ya cobrado |
| A1 (al restaurar se vuelve a facturar), parte pagos | Corregido | `pagos/servicio/facturas_cierre.go:127-133` (`restaurado` frena la automática y pide confirmar) |
| A3 (PC apagada más de 24 h) | Corregido | `pagos/servicio/cobros_recibidos.go:322-335` (hasta 30 días) |
| M2 (más de 150 pagos) | Corregido, queda un resto (MP-2) | `pagos/adaptadores/mercadopago/pagos.go:98-100`, `servicio/cobros_recibidos.go:397-401` |
| M1 (Point sin red dice «venció») | Corregido | `pos/servicio/cobro_point.go` (`avanzarPoint` cierra con `cerrarSinSaber` y aviso) |
| M18 (dos transferencias iguales) | Corregido | `transferencia_a_elegir`, ADR 0084 |
| B5 (relee todo el historial) | Corregido | `cobrosSinVinculo` filtra por fecha y monto |
| B6 (token ilegible con cobro abierto) | Corregido | `pagos/servicio/intentos.go` `tokenLegible` |
| B7 (vencidos con token rechazado) | Corregido | `pos/servicio/poller_qr.go:466` `cerrarSinToken`, y su par en deudas |
| B8 (iniciar no respeta la espera) | Corregido | `exigirSinEspera` en QR y Point; `sinEsperaMP` en deudas |
| B12 (regla de rubros en SQL en dos módulos) | Sigue | `pagos` `RubroHabilitado` y `fiscal/servicio/facturacion_cobro.go:51-53` |
| Duda: pago pendiente aprobado más tarde | Sigue abierta | ver S4 |

M13, M14 (fiscal), M17 (asistente) y M4 (contabilidad) no son de este tema.

## Hallazgos

### MP-1 — «Facturar» a mano no pregunta si el cobro se devolvió: puede salir una factura por plata ya devuelta
- Gravedad: Medio
- Módulo y archivos: `backend/internal/pagos/servicio/facturacion_cobros.go:227` y `:260`; `backend/internal/fiscal/servicio/facturacion_cobro.go:101`; `backend/internal/pagos/adaptadores/mercadopago/pagos.go:156`
- Regla que rompe: CLAUDE.md, «con toda la plata devuelta no se factura (ADR 0114)»
- Qué pasa: entra una transferencia de $ 10.000 y queda «A revisar» (monto equivocado, ticket en espera). Días después el local la devuelve desde la app de Mercado Pago. El POS no se entera: la búsqueda pide solo pagos `approved` (una devolución total desaparece) y el poller solo relee los últimos 5 minutos. La lista sigue mostrando el cobro sano. Si el Dueño toca «Facturar», se emite la Factura C.
- Por qué no lo frena otra capa: `FacturarCobroAMano` mira solo `monto_devuelto_centavos` guardado; el worker llama a `ComprobarDevolucion` únicamente si `!p.Manual`. El ADR 0114 punto 6 pide ese control solo para la automática, pero el mismo ADR reconoce que una devolución posterior «no se vería nunca» sin preguntar.
- Cómo se comprobó: prueba propia en copia temporal. Con un cobro `ARevisar`, `FacturarCobroAMano` devolvió `nil`, publicó `CobroRecibidoFacturacionPedida` con `manual: true` y no hizo ninguna llamada a Mercado Pago. La segunda parte (el worker no comprueba con `manual`) por lectura de `facturacion_cobro.go:101-121`.
- Arreglo sugerido: que el pedido manual pase por la misma comprobación previa (devuelto o «no figura» piden confirmar de nuevo, o no dejan).
- Esfuerzo: S

### MP-2 — La puesta al día de cobros recibidos puede no avanzar nunca con conexión lenta
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/pagos/servicio/cobros_recibidos.go:302` y `:397-401`
- Regla que rompe: RF-80 (los cobros tienen que verse)
- Qué pasa: hay que leer un día con más de 150 pagos. La primera lectura se corta (5 páginas), se achica el tramo a la mitad y no se guarda nada. Si esas 5 páginas tardaron más de 5 s (más de 1 s cada una), el recorrido termina ahí. La vuelta siguiente arranca otra vez con 24 h (`t.tramo` no se conserva) y repite lo mismo, sin avisar: el estado de la cuenta queda como estaba.
- Cómo se comprobó: lectura (`ConsultarCobrosCuenta` crea un `recorridoCobros` nuevo por vuelta, `:295`; el corte devuelve `true` sin guardar y el tope de `:302` lo interrumpe). Caso poco probable.
- Arreglo sugerido: no aplicar el tope de 5 s hasta haber guardado al menos un tramo, o recordar el tamaño de tramo por cuenta.
- Esfuerzo: S

### MP-3 — Point: al reenviar el pedido, un rechazo cierra el cobro aunque pudo haber una orden viva
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/pos/servicio/cobro_point.go:233` y `:271`
- Regla que rompe: ADR 0030 H3 (un rechazo en un reenvío no prueba que no haya orden); RN-14
- Qué pasa: la PC se apaga justo después de mandar la orden a la terminal. Al prender, el intento está `Creado` y se reenvía (`enviarPoint(…, false)`). Si contesta «terminal ocupada», «rechazada» o «token rechazado», el intento pasa a `Rechazado` sin mirar `primero`, y la orden original puede seguir en la terminal. QR (`seguidor_qr.go:169`) y deudas sí miran `primero`.
- Cómo se comprobó: lectura. Solo pasa si Mercado Pago no respeta la clave de idempotencia en el reenvío, o si el token cambió justo en el medio.
- Arreglo sugerido: con `primero == false`, pasar a `Timeout` como en QR.
- Esfuerzo: S

### MP-4 — El QR falso toca un mapa sin candado al devolver
- Gravedad: Bajo
- Módulo y archivos: `backend/internal/pagos/adaptadores/falso/ordenes.go:145-149`
- Regla que rompe: el propio comentario de `entrar` («con f.mu tomado»)
- Qué pasa: `DevolverOrden` llama a `entrar` (que escribe `llamadas`) antes de `Lock`. Con `POS_MP=falso` o en pruebas en paralelo puede dar una carrera. No afecta producción.
- Cómo se comprobó: lectura.
- Arreglo sugerido: tomar el candado antes.
- Esfuerzo: S

## Los 11 puntos

| # | Punto | Resultado |
| :-: | :-- | :-- |
| 1 | Referencia y clave por intento | Bien. `venta-{id}-{n}` y UUID nuevo por intento (`intentos.go` `crearIntento`), `UNIQUE` en ambas (migración 0015); deudas `cuenta-{id}` con `CHECK` (0123). Nunca el id de venta. La clave de cancelación y de devolución se derivan del intento |
| 2 | Consultar antes de reintentar, cancelar o devolver | Bien en QR, deudas y devolución (`ReembolsarIntento` consulta antes y después de un rechazo). Point: MP-3. Siempre hay un GET después de cancelar |
| 3 | Un pago externo, una venta | Bien. `pago_id_externo`, `cobro_recibido.id_externo`, `pago_cupon_manual` únicos; `PagoExternoUsado` mira pagos e intentos aprobados de ventas y deudas dentro de la transacción; vincular pone también `pago.id_externo`. La separación entre órdenes y cobros recibidos depende de `external_reference` (S2) |
| 4 | Máquinas de estados | Bien. `UPDATE … WHERE estado = desde`; `Timeout` solo va a `Aprobado` o `Cancelado`; el cobro aprobado se decide releyendo dentro de la transacción. Coincide con la skill `maquinas-estados` |
| 5 | Poller, candado y 429 | Bien: 2 s solo con intento abierto, candado y espera compartidos (`main.go:478-515`, `:642-647`), acotado a 2–120 s y 4, 8, 16, 30. No marca como leída una ventana a medias (salvo tramo de 1 s, que avisa en el log). Resto: MP-2 y S4 |
| 6 | Transferencias | Bien: filtros defensivos, monto exacto, desde que se creó el ticket (tope 12 h), nunca confirma sola, las usadas se muestran aparte. Dos tickets iguales: elige el cajero y el segundo ya no puede usar la misma |
| 7 | Point con cuotas | Bien: `payment_method` solo con 2 o más, débito = 1, `CUOTAS_DISTINTAS` auditado. Un pago que llega después de pasar a mano se vincula sin ese aviso (observación) |
| 8 | Cobros recibidos y facturación | Bien el control de dudas único (`dudasDe`) en cierre, worker, lista y manual; el QR de deuda queda fuera. Problema: MP-1 |
| 9 | Token y nombre del pagador | Bien: AAD `pagos.mp_token:cuenta=<id>`, solo en `Authorization`, sin seguir redirecciones, la API devuelve `tiene_token`, logs sin cuerpo ni token, el nombre se borra del aviso por WebSocket y no se guarda en el intento |
| 10 | Montos sin `float` | Bien: `FormatearPunto`, `ParsearPuntoExacto`, `json.Number`; un devuelto ilegible cuenta como todo devuelto |
| 11 | Errores de red | Bien: 5 s de tope, 5xx, 409 desconocido y respuesta ilegible son inciertos; token rechazado frena la cuenta y cierra lo vencido con aviso. Depende del contrato: S1 y S3 |

## Sospechas sin comprobar

Conviene probar S1, S2 y S3 con plata chica antes de usarlo en el local ([Persona]).

- **S1. Reenvío con la misma clave.** Si Mercado Pago contesta `409 idempotency_key_already_used` en vez de devolver la orden original, una orden cuya respuesta se perdió no se recupera nunca: termina en «revisá en Mercado Pago» aunque se haya pagado. Los falsos (`falso/ordenes.go`, `falso/point.go`) devuelven la orden original, así que las pruebas no lo cubren.
- **S2. `external_reference` en `payments/search`.** El pago de una orden QR se reconoce como propio solo por ese campo (el id de la orden `PAY…` no coincide con el id numérico del pago, y `order.id` tampoco con `ORD…`). Si no viniera, cada venta con QR aparecería en Cobros recibidos, y una pagada desde un banco podría facturarse dos veces. El falso nunca devuelve el pago de una orden en la búsqueda.
- **S3. Respuesta del `refund`.** `enviarOrden` exige `total_amount`. Si la respuesta de devolución no lo trae, queda «pendiente» aunque se haya devuelto (seguro: después se consulta).
- **S4.** Un pago creado como pendiente y aprobado más de 5 minutos después no entra en Cobros recibidos (se busca por `date_created`). Lo mismo si Mercado Pago tarda más de 5 minutos en indexarlo.
- **S5.** Después de restaurar un backup se repiten los ids de venta y por lo tanto `venta-{id}-{n}`: Mercado Pago podría rechazar la primera orden, o un pago perdido quedar tapado por el intento nuevo.

## Observaciones

- Un cobro cerrado como «No pudimos confirmar» no se vuelve a consultar y su pago no aparece en Cobros recibidos (se excluye por referencia en cualquier estado). Si se pagó, no queda forma de anotarlo ni facturarlo desde el POS; solo el aviso.
- La búsqueda de transferencia en caja lee como máximo 150 pagos y corta en silencio (solo log).

## Para otros

- Pruebas: los falsos de Mercado Pago no paginan, no simulan devoluciones en la búsqueda ni el rechazo por clave repetida.

## No revisado

- Contrato vigente de Orders, Point y `payments/search` contra la documentación oficial.
- `-race` y la suite completa (corren al final).
- `pagos/servicio/servicio.go`, `conexion_mp.go` y `mercadopago.go` (alta de cuentas, PIN y auditoría): solo por partes; corresponde también a Seguridad.
- El detalle del control de lotes de tarjeta y de la facturación fiscal de cobros (temas F y D).

## Comparación de los dos motores

`V` = venta (`backend/internal/pos/servicio/`). `C` = cobro de cuenta (`backend/internal/contabilidad/servicio/cobro_integrado.go`). Solo QR contra QR, salvo donde se aclara.

Veredicto: no se encontró ninguna diferencia de gravedad media o más. En crear, consultar, cancelar, vencer, 429 y token rechazado los dos deciden lo mismo. Las diferencias de fondo son de pago tardío y devolución, y casi todas están decididas en ADR 0128.

| Caso | Ventas | Cobro de cuenta | ¿Igual? |
|---|---|---|---|
| Crear | Guarda el intento y después llama a MP. Toma el lock del intento dentro de la transacción y el de la cuenta después del commit (`cobro_qr.go:567`) | Toma candado y lock de cuenta antes de la transacción (`:310`, `:428`) | Mismo resultado. Orden de locks deliberado (ADR 0128 §4) |
| Repetir el pedido | Reconoce el intento abierto por cuenta y monto | `clave_solicitud` única (`:310`) | Deliberado (ADR 0062, 0128) |
| Idempotencia y referencia | UUID del intento; `venta-{id}-{n}` | UUID del intento; `cuenta-{id}`; mismo adaptador y mismo cuerpo | Igual (ADR 0128 §1) |
| Un cobro abierto por cuenta de cobro | Índice único y triggers cruzados | Ídem | Igual (ADR 0128 §2) |
| Consultar antes de reintentar | Sin orden reenvía el mismo pedido; con orden consulta (`seguidor_qr.go:64`) | Ídem (`:850`) | Igual |
| Respuesta perdida | 4 envíos y pasa a `Timeout` | Ídem, mismas constantes | Igual |
| Rechazo al reenviar (MP-3) | QR mira `primero` (`seguidor_qr.go:146`). Point no (`cobro_point.go:233`) | Mira `primero` (`:947`). Comprobado: queda `Timeout`, no `Rechazado` | Igual en QR. MP-3 es solo de Point |
| Cancelar | Cancela y siempre consulta (`cobro_qr.go:709`, `seguidor_qr.go:115`) | Ídem (`:593`, `:894`) | Igual |
| Pago justo al cancelar | La consulta lo confirma | Ídem, con prueba | Igual |
| Vencimiento | `vence_en` más 30 s, cancela y consulta; el ticket vuelve a `EnCurso` | Ídem, sin ticket que devolver | Igual |
| Monto distinto o pago ya usado | `Timeout` con «revisar» | Ídem (`:1017`) | Igual (ADR 0128 §4) |
| 429 y espera | `ControlLimiteMP` compartido; a los 60 s habilita Manual | El mismo control (`:808`, `:252`) | Igual (ADR 0031). La racha propia de `pos` solo corre en pruebas (ARQ-08) |
| Token rechazado | Frena la cuenta; vencido, cierra sin confirmar (`poller_qr.go:468`) | Ídem (`:1208`, `:1242`); mapa propio, `main.go` reconecta los dos | Igual |
| Candado por cuenta entre motores | `LockCuenta` | `LockCuenta` más candado propio | Igual |
| Poller | Una operación por cuenta; corre una vuelta al arrancar | Una por intento abierto (equivale: hay uno por cuenta); primera vuelta a los 2 s | Igual en la práctica |
| Reinicio con intento abierto | Retoma; contadores en cero (ADR 0030) | Ídem, con prueba; el aviso de «pasado a mano» sale de la base | Igual |
| Pasar a mano | Solo sin conexión; sin auditoría del pase en QR (sí en Point) | Solo sin conexión; audita (`:622`) | Distinto: ver MP-M2 |
| Cierre Z | Cobro en `EsperandoPago` lo traba | Ídem; pasado a mano no | Igual (ADR 0128 §9) |
| Pago tardío | Confirma, avisa (D6), vincula (D1) o «devolvelo» (ADR 0030, 0035) | Une, o queda pendiente: anotar, unir o devuelto; sin caja abierta también (`:678`) | Deliberado (ADR 0128 §7 y §8, propuesta 0139) |
| Devolución del pago antes de resolverlo | El intento sigue abierto: la consulta lo ve devuelto y lo cierra | El intento ya está `Aprobado` y no se vuelve a consultar | Distinto: ver MP-M1 |
| Devolución por API | `refund` de un tramo mixto (ADR 0094) | No hay; anular no devuelve plata | Deliberado (ADR 0126) |
| Point | Sí | No (`no_disponible`) | Deliberado (ADR 0128, consecuencias) |

### MP-M1 — Un pago tardío de una deuda se puede anotar aunque ya se haya devuelto
- Gravedad: Bajo (hace falta devolver en Mercado Pago y después elegir «Anotarlo» en vez de «Lo devolví»)
- Módulo y archivos: `backend/internal/contabilidad/servicio/cobro_integrado.go:678` (`resolverTardio`) y `:1017` (`cobradoCC`)
- Regla que rompe: consultar antes de actuar; no registrar ni facturar plata que no está.
- Qué pasa: el pago tardío deja el intento `Aprobado`, así que el poller no lo mira más. «Anotarlo» no vuelve a consultar la orden: baja la deuda y pide la factura de un pago ya devuelto. En una venta el intento sigue abierto y la devolución se detecta.
- Cómo se comprobó: prueba puntual en copia temporal (ya borrada): pago procesado tras pasar a mano, orden puesta en `refunded`, `POST …/anotar` dio 200 con 0 consultas, 1 `pago` y 1 pedido de factura.
- Arreglo sugerido: antes de anotar, consultar la orden; si está devuelta, responder 409 y ofrecer «Lo devolví». Sin respuesta, permitirlo como hoy.
- Esfuerzo: S

### MP-M2 — Pasar un QR de venta a mano no queda auditado; el de una deuda y el de Point sí
- Gravedad: Bajo (trazabilidad; el cobro a mano posterior sí se audita)
- Módulo y archivos: `backend/internal/pos/servicio/cobro_qr.go:748` (`PasarCobroQRAManual`); compararlo con `contabilidad/servicio/cobro_integrado.go:622` y `pos/servicio/cobro_point.go:456`
- Regla que rompe: una regla, igual en los tres caminos. No rompe la letra de RN-21, que solo lista el pase del cobro de cuenta.
- Qué pasa: no queda quién dejó de esperar el pago ni cuándo, justo el paso que abre la posibilidad de cobrar dos veces.
- Cómo se comprobó: lectura de la función entera: no llama a `auditarQR`.
- Arreglo sugerido: auditar el pase del QR de venta como el de Point.
- Esfuerzo: S

Comprobación general: las pruebas `-run CobroQR` de `contabilidad/adaptadores/http` pasan (incluyen reinicio, cancelar con pago, 429, token rechazado, tardío y concurrencia). No hay una tabla de casos común que corra contra los dos motores (ARQ-07 sigue valiendo como riesgo). No se compararon las dos búsquedas de transferencias ni los avisos por WebSocket caso por caso.
