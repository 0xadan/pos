# 0043 — Factura impresa, espera del CAE, plazos ARCA y entrega digital

- Estado: aceptada (2026-12-11) por el Dueño delegado (plan aprobado en la Parada 1). Los plazos de ARCA (8 s y 9 s) y el timeout de `FECAESolicitar` los decidió el Dueño el 2026-12-11.
- Cambiado en parte por: ADR 0074 (la emisión en ARCA ya no comparte worker con la impresión; plazos y espera del CAE no cambian)
- Tarea: T-PC3-06
- Requisitos: RF-55 (factura impresa y entrega), RN-13 (ventana corta del ticket), RN-04 (una factura por pago digital), RN-10 y RN-11 (numeración y consulta antes de reintentar), RN-16 (CUIT emisor), RN-21 (auditoría), RF-39 y RF-47 (falla de impresión y reimpresión), CP-23 y CP-10, sección 11.1 (contenido de la factura), S9 (no enviar mensajes solos). Se apoya en ADR 0018 (ventana corta de impresión), ADR 0038 (cliente WSFEv1), ADR 0039 (cola por CUIT + PV) y ADR 0040 (un comprobante por pago digital). No cambia ADR 0038 ni 0039; solo fija sus consecuencias de plazo.

## Contexto
Desde T-PC3-04 una venta con pagos digitales genera comprobantes con CAE pendiente. Hay que decidir cómo sale la factura en papel, cuánto espera el ticket al CAE, qué plazo se le da a ARCA, cómo se registra la entrega al cliente y cómo se arma el QR. La impresora y ARCA comparten el worker del outbox, así que un plazo largo de ARCA retrasa también el ticket. La ventana de 120 s de RN-13 sigue mandando.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Ticket al confirmar y facturas en trabajos aparte cuando llega el CAE | El ticket es siempre inmediato | Las facturas se intercalan con la venta siguiente; la leyenda aparece casi siempre |
| B. Un solo trabajo (ticket y facturas) con espera acotada del CAE | Factura en el mismo papel, sin intercalar; el ticket espera como mucho 10 s y solo si la facturación no está resuelta | El ticket puede demorarse hasta 10 s; ARCA comparte el worker mientras se espera |
| C. Que el worker fiscal publique el ticket | No toca el hardware | Ata la impresión de PC-1 a una espera de 5 min |
| D. Tabla `comprobante_entrega` para el historial | Historial completo de entregas | Otra tabla para un dato que se puede sobrescribir con rastro en la auditoría |

## Decisión
**Opción B**, y para la entrega, sobrescribir `entrega` con el rastro en la auditoría (no la opción D).

1. **Un trabajo por venta.** El ticket de PC-1 sale primero e intacto. Después, una Factura C por cada comprobante con CAE, cada una con su corte. Sin pulso de cajón. Todo en un solo `Enviar`. Si al imprimir queda algún comprobante `PendienteCAE`, el ticket lleva la leyenda "Comprobante en trámite".
2. **Espera del CAE: `EsperaCAE` = 10 s** desde la confirmación (`espera_cae_hasta` en el payload del ticket). El manejador espera solo si la facturación de la venta no está resuelta (`!Resuelta || Pendientes > 0`) y no hay un `ConError`. La espera es un `SeguirEn` de 2 s que no suma intento ni avisa. Además el manejador acota la espera a 10 s desde que vio el evento (`maxEsperaCAE`); ese tope se pierde al reiniciar, pero manda `espera_cae_hasta`.
3. **Plazos de ARCA** (decisión del Dueño, 2026-12-11; ARCA y la impresión comparten worker):
   - `wsfe.PlazoSolicitarCAE` = **8 s** para `FECAESolicitar`, menor que `EsperaCAE`. Solo afecta a esa operación.
   - `fiscal/servicio.PlazoEmision` = **9 s** total por `Emitir`. Un solo contexto cubre `puntoVenta` (TA de WSAA), `FECompUltimoAutorizado`, `FECAESolicitar` y `FECompConsultar`. Las escrituras en la base usan el contexto original, así que el resultado se guarda aunque el plazo haya vencido.
   - **TA de WSAA en segundo plano.** Si hay que renovar el TA, el pedido a WSAA y su guardado corren en una goroutine con contexto desligado. El llamador espera hasta su propio contexto; si vence, devuelve `ErrWSAANoDisponible`. Un TA que llega tarde se guarda y el próximo `Emitir` lo usa. La goroutine retiene el candado de la serie (CUIT) hasta guardar el TA: nadie pide un segundo TA en paralelo.
4. **Orden de publicación en el repartidor:** cajón → facturación → ticket. El cajón ya no queda detrás de ARCA. El ticket va al final porque necesita el id de la facturación. La cola toma `ORDER BY id`, así que el orden se mantiene.
5. **Reimpresión** (`P` y el botón de `Alt+T`; ver la enmienda de 2026-12-31 para el primer pedido): el ticket sale con "REIMPRESIÓN" más las facturas con CAE, sin espera, y con la misma leyenda de "en trámite" que el original (`!Resuelta || Pendientes > 0`). Imprimir una factura desde `Alt+T` manda solo esa factura, sin ticket. Una factura sin CAE se rechaza como error permanente (no reintenta).
6. **Entrega** (campo `entrega` de `comprobante_fiscal`: `IMPRESO`, `DIGITAL`, `RECHAZADO`, o NULL = sin entrega):
   - `IMPRESO` lo marca `MarcarImpresos`, en la misma transacción que cierra el evento. Sin sobrescribir: la impresión automática y `P` solo escriben si `entrega IS NULL`.
   - `DIGITAL` (se abrió el enlace de WhatsApp) y `RECHAZADO` (el cliente no la quiere, elección explícita) los registra la API con `PUT /api/fiscal/comprobantes/{id}/entrega`, sobrescribiendo. El botón "Imprimir factura" de `Alt+T` también sobrescribe, porque es una acción deliberada. El rechazo de ARCA (`RechazadaARCA`) es otra cosa y no se mezcla.
   - La entrega solo es posible con CAE. Triggers: 0023 (`comprobante_fiscal_entrega`) aborta si `entrega` no es NULL y no hay CAE, y si `entrega` vuelve a NULL. 0024 (`BEFORE INSERT`) rechaza `entrega` sin CAE. 0019 queda intacta: su trigger de inmutabilidad no menciona `entrega`. Sin tabla ni columna nuevas.
   - Rastro: la reimpresión audita `TICKET_REIMPRESO` sin PIN (RN-21). El `PUT` de entrega no audita, porque no está en RN-21. `IMPRESO` sobrescribe sin historial.
7. **WhatsApp** (`wa.me`): el enlace se arma solo con teléfono válido. Sin teléfono, el botón queda deshabilitado con el texto "Sin teléfono" y el campo "Teléfono" de `Alt+T` permite cargarlo. Nunca se envía solo (S9). El texto lleva tipo, PV-número, fecha, monto, CAE, vencimiento, razón social y el enlace del QR de ARCA. Al abrir el enlace se registra `DIGITAL`. En pantalla la etiqueta es "Abierta en WhatsApp".
8. **QR nativo** `GS ( k`: modelo 2, módulo 5, corrección M, centrado al final de la factura. La URL base es `https://www.afip.gob.ar/fe/qr/?p=` (constante) seguida del base64 estándar del JSON v1 de ARCA: `ver`, `fecha`, `cuit`, `ptoVta`, `tipoCmp` 11, `nroCmp`, `importe`, `moneda` "PES", `ctz` 1, `tipoDocRec`, `nroDocRec`, `tipoCodAut` "E", `codAut`. Los campos numéricos van como número. Se arma con `strconv` en orden fijo, sin float. Si faltan CAE, número, fecha, o el importe es <= 0 o el CAE es "0", la URL queda vacía y no se imprime QR (se registra solo el id del comprobante). **`GS v 0` (imagen) no se implementa.** Si el modelo no soporta `GS ( k`, no hay QR en papel. Si el símbolo no entra, la impresora lo omite sin error.
9. **Contenido de la factura (11.1):** la línea del concepto dice "Según ticket Nº N" (a confirmar con el contador). No hay concepto "Cobro de cuenta" (ver punto 12). La condición frente al IVA del emisor es fija, "Responsable Monotributo" (decisión 5). Si falta un dato del emisor, se omite su línea y el resto imprime igual. Receptor: "A CONSUMIDOR FINAL" con condición 5 y documento 99; con documento real, DNI, CUIT o CUIL completos. El importe usa `dinero.FormatearImpreso`. Con ARCA fuera de producción (`homologacion` o `falso`), la factura y la nota de crédito impresas llevan «PRUEBA - SIN VALIDEZ FISCAL» justo antes del título (2026-12-25, auditoría M174).
10. **Efecto del enlace de WhatsApp:** el enlace del QR lleva el documento del receptor en base64, porque así lo exige el formato de ARCA. Viaja dentro del texto del mensaje (decisión 1 del Dueño). Alternativa si el Dueño la rechaza: sacar el enlace del texto. Queda en AUTONOMO "Para revisar".
11. **Al menos una vez.** Si la impresora imprime y el proceso se reinicia antes de cerrar el evento, se vuelve a imprimir (doble impresión, aceptada como en ADR 0018). Una escritura parcial repite el trabajo entero. El `Aplicar` de la marca `IMPRESO` se recuerda por id de evento: si el cierre falla y el evento vuelve, no reimprime y repite la misma marca.
12. **Alcance que queda afuera:**
    - `TipoCbte` 11 (Factura C) fijo hasta T-PC3-07 (notas de crédito).
    - La factura del cobro de cuenta (`Alt+W`, CP-47) no se imprime ni se envía. No tiene tarea y necesita una propuesta del Dueño.
    - Una factura cuyo CAE llega después de la espera no sale sola: se imprime desde `Alt+T`.
    - Sin teclas nuevas.
13. **Serie ocupada y `ConError`.** La facturación no espera si ya tiene fallas. `ConError` es verdadero si el evento de emisión está en `ERROR`, o no procesado con `intentos > 0` o con `ultimo_error`, o si la serie (CUIT + PV + tipo) tiene otro comprobante con número, sin CAE e `intentos > 0` (incierto o incidente). Lo que lee la fuente va en un único snapshot (`EnLectura`): primero el evento de facturación, después la lista de comprobantes y los eventos de emisión.

## Consecuencias
- **ADR 0038 (cliente WSFEv1):** `FECAESolicitar` corta a los 8 s. Si vence después de que salió el pedido, queda `ErrResultadoIncierto` y se resuelve con `FECompConsultar` antes de reintentar. Nunca se reenvía a ciegas.
- **ADR 0039 (cola por CUIT + PV):** vencido con número guardado = incierto. Se conserva el número, suma un intento y el próximo `Emitir` consulta `FECompConsultar` antes de reenviar. Vencido antes de guardar el número = no se envió nada, y no hay número ni intento. Vencido en un rechazo con consulta colgada = incierto; no libera el número. Con serie bloqueada, la espera del ticket se corta por `ConError`.
- **Plazo por `Emitir`, no por venta.** Con dos pagos digitales, las dos emisiones van en serie en el mismo worker, y el ticket sale detrás de ellas. Puede demorarse unos 17 s, dentro de la ventana de 120 s de RN-13. El cajón ya salió antes.
- **Renovación del TA:** el candado de la serie queda tomado hasta que WSAA responde o su cliente corta (15 s). Con WSAA caído, la serie puede esperar ese tiempo.
- **Sin cambios de estados (7.4)** ni de transiciones. `entrega` no es un estado de la máquina de comprobante.
- **Idempotencia:** no hay llamadas a ARCA ni a la impresora dentro de la transacción de la venta. No cambian `external_reference`, `X-Idempotency-Key` ni los `UNIQUE` de pagos.
- **Cambios en `CLAUDE.md`:** sí. Sección Hardware (factura, espera del CAE, ADR 0043) y, en Stack, los plazos de WSFEv1. Sin versiones nuevas. Se regenera con `python3 scripts/agentes/generar.py`.
- **Dependencias nuevas:** ninguna.
- **Pendiente de verificar en T-PC3-10 (homologación) y [Persona]:** el QR impreso en la TM-T20II (que se escanee y que entre el símbolo) y los supuestos de `FECompConsultar` ya anotados en ADR 0039.

## Cómo se revierte
- Se quita el paso de facturas del manejador del ticket y la espera (`EsperaCAE` = 0 y sin `espera_cae_hasta`): el ticket vuelve a PC-1.
- Los plazos vuelven a los de ARCA anteriores (`PlazoSolicitarCAE` y `PlazoEmision` quitados).
- Las migraciones 0023 y 0024 no se revierten (solo hacia adelante, RF-74). Sus triggers no impiden nada en el uso de PC-1.
- Los datos de `entrega` ya guardados quedan como están.

## Enmienda (2026-12-31, FIX-20261231-prueba-real)

Aprobada por el Dueño el 2026-12-31 («Perfecto, apruebo los cambios»), después de probar con la impresora real. Cambia la
decisión 1 y el contenido de la factura (decisión 9). Lo demás queda igual.

- **Papel único.** Si un solo medio digital (Transferencia, QR o Tarjeta) paga toda la venta, sin vuelto, y el comprobante
  tiene CAE, no sale el ticket: sale una sola Factura C con los renglones de la venta (número, fecha y operador; renglones
  con sus ofertas y ajustes; total; pagos; pie con nota y mensaje del comercio) y al final CAE y QR. Lo arma
  `ComponerFacturaConDetalle` (`hardware/dominio/factura_detalle.go`) y lo decide `PapelUnico`. No lleva «Documento no
  válido como factura». En «Imprimir factura» (`Alt+T`), el papel único lleva «REIMPRESIÓN» si esa factura ya figuraba entregada en papel (`entrega` = `IMPRESO`); la factura común no lleva esa marca.
- **Reimpresión del ticket (`P`, `Alt+P`, `Alt+T` de la venta y el celular).** El primer pedido del ticket de la venta, sea el del cobro o el primero que se pide después, sale sin «REIMPRESIÓN», sin `TICKET_REIMPRESO` y esperando el CAE si hay facturación en curso. Desde el segundo pedido, sale con «REIMPRESIÓN» y queda auditado sin PIN (RN-21). Lo decide `reimprimir` (`pos/servicio/reimpresion.go`) dentro de la transacción, mirando si ya hay un `TicketImpresionPedida` de la venta en el outbox.
- **Sin cambios:** los mixtos (ticket y una factura por pago, como en la decisión 1); los casos sin CAE a tiempo (ticket
  con «Comprobante en trámite»); la espera de 10 s (decisión 2); la entrega (decisión 6).
- **Decisión 9:** la factura común sigue sin los renglones. El papel único sí los trae; las partes del ticket que usan
  los dos papeles son `datosVenta`, `renglonesVenta`, `pagosVenta` y `pieVenta`.
- Dependencias nuevas: ninguna. Cambios en `CLAUDE.md`: no. Golden nuevos: `testdata/escpos/factura-c-detalle-*` (`golden_factura_detalle_test.go`).
