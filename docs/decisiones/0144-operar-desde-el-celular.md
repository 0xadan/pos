# 0144 — Operar desde el celular: rutas, precio, cobro y cancelar desde la PC

- Estado: aceptada (2026-12-29, Dueño, Parada 1)
- Tarea: T-AND1-02
- Requisitos: RF-23, RF-21, RF-33, RF-40, RF-93, RN-21, RNF-04; 7.2 (`SOLICITUD_CELULAR`, `PAGO_CELULAR`, `ESPERA_TRANSFERENCIA_CC`), 7.4 (intento de cobro)
- Amplía: 0142 (la entrada) y 0143 (quién opera). Propuesta 0173 (el Cajero cambia precios, RN-21 y 7.2). Propuesta 0174 (7.2 y RN-21, aplicada en la v3.50)

## Contexto

Desde el celular se escanea, se cambia el precio, se carga un producto, se imprime su etiqueta y se cobra una venta.
Cada una de esas acciones existe en la caja, pero en la PC algunas tienen efectos que el celular no debe disparar: abrir
el cajón, imprimir solo, mostrar el visor, mandar un documento o un teléfono a un aparato que no lo necesita. Además, un
celular se corta a mitad de un cobro y no se sabe si la venta quedó cobrada, y una venta a medio hacer en un celular
traba el Cierre Z de la PC.

## Opciones

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| **A. Rutas del celular en lista cerrada, por tanda, con la PC sin cambios** | Una ruta nueva no se abre sola; lo que la PC no tiene no se toca | Cada tanda suma una lista que hay que mantener |
| B. Abrir todo el mux y tapar lo de plata con una lista negra | Menos mantenimiento | Una ruta nueva queda abierta sin que nadie la mire |
| **A. Precio con «precio visto» y clave de pedido** | Un cambio sobre un precio que ya cambió se rechaza; un corte no repite el cambio | Un pedido repetido con otros datos da 409 |
| B. Último precio gana | Sin ida y vuelta | Dos personas pisan el precio sin saberlo |
| **A. Cobro desde el celular atado a `venta_id` y `total_centavos`** | Un pedido demorado no cobra otro ticket; el total visto se compara | El celular tiene que guardar esos dos datos antes de pedir |
| B. Cobro por la venta abierta, sin atar | Menos campos | Un pedido viejo cobra un ticket que ya cambió |
| **A. PIN del Dueño contado aparte, con `intentos_restantes`** | Un celular perdido no bloquea la caja (lo que decidió el 0143) | Dos cuentas de PIN que explicar |
| B. Misma cuenta que la caja | Una sola regla | Un celular bloquea al Dueño en la caja |
| **A. Cancelar desde la PC la venta de un celular, con motivo y «Cancelar igual»** | El Cierre Z se destraba; un pago tardío queda a la vista | Si no hay internet, el pago que llega después se ve como aviso y no se cuenta solo |
| B. No cancelar si Mercado Pago no contesta | Nunca se cancela un cobro que pudo entrar | La venta queda trabada hasta que vuelva la conexión |

## Decisión

1. **Rutas.** `permisos.Celular` es un mapa cerrado: lo que no está, no se atiende, ni al Dueño. Cada módulo registra sus
   rutas propias con `RutasCelular`; la PC no las tiene, así que no cambia. Cada tanda abre su parte y su lista se prueba
   (`celulares_rutas_test.go` y `testdata/rutas-sin-celular.txt`). Quedan cerradas a propósito: `cobro-qr/manual`,
   `cobro-qr/entendido`, `reimprimir-ultimo`, panel, turno, cierres, movimientos, informes, ventas, `PUT /api/productos/{id}`,
   descuentos, espera, Point, el cajón, `aptitud-cobro-cc`, `impresora/avisos` y la foto del producto.
   Al Cajero se le sacan siempre las claves de costo. Los carteles son solo del Dueño.
2. **Precio** (`POST /api/celular/productos/{id}/precio`), en una sola transacción y en este orden:
   1. Clave repetida con la misma huella (SHA-256 de los datos): devuelve lo guardado. Con otros datos, 409 `clave_repetida`.
   2. El precio actual no es el visto: 409 `precio_cambio`, con quién lo cambió y cuándo.
   3. Producto de grupo: el Cajero recibe `sin_permiso`; el Dueño confirma con `confirmar_grupo` (RF-93, ADR 0081).
   4. El Cajero no baja del costo cargado: no se guarda, 409 `precio_muy_bajo` sin nombrar el costo, y queda anotado
      `PRECIO_BAJO_RECHAZADO` en una transacción aparte. Con costo 0 no hay piso.
   5. `cambiarPreciosContandoTx` con origen manual: historial, auditoría a nombre de quien lo cambió y etiqueta. Después
      del commit, `despertarPLU`.
   «Deshacer» es otro cambio con clave nueva. El Dueño puede quedar por debajo del costo y lo ve en pantalla.
   El botón «+5 / +10 / +15 %» pide `precio-subido`: el servidor calcula con el múltiplo y no guarda (RF-40). Para el Cajero
   el cálculo no usa el costo, así la respuesta no lo revela; el piso de costo se aplica solo al Dueño.
3. **Cobro atado a venta y total.** Desde un celular, `cobrar` y el inicio de un cobro exigen `venta_id` y `total_centavos`
   (400 si faltan). El total se pasa como `TotalVisto`: si el ticket cambió, `ticket_modificado`. Un solo medio por el total
   exacto (409 `un_solo_medio`); la tarjeta se rechaza (409 `tarjeta_en_la_caja`). `imprimir` se ignora. El celular no
   guarda el PIN: guarda `venta_id`, total y medio antes de pedir (ver 6).
4. **Sin cajón, sin impresión sola y sin visor.** La regla es por sesión y por venta, no por parámetro:
   `desdeCelular(ctx)` (tipo `PWA` de la sesión) corta `AbrirCajon` y el visor del cobro; `CelularDeVenta(ventaID)` corta el
   visor cuando el pago llega por el poller (`ventaDeUnCelular`). El celular no publica `CajonAperturaPedida`, ni por venta
   ni por cobro de deuda. La primera impresión del ticket es `POST /api/celular/ventas/{id}/imprimir` (solo de ese celular);
   sale sin «REIMPRESIÓN» la primera vez, y luego lo es.
5. **PIN del Dueño aparte.** Autorizar con el PIN del Dueño desde un celular cuenta sus fallos en una cuenta propia
   (`claveCuenta` con `autoriza`), separada de la de entrar al celular. Son 5 por persona, sumando todos los celulares, y
   bloquean solo los celulares. Un PIN malo devuelve `intentos_restantes` (`ConIntentos` y `ResponderBloqueado` en
   `shared/usuarios`), como al entrar. La caja no cambia. Entrar bien con el PIN propio no borra los fallos de autorizar.
6. **Consultar antes de reintentar.** Antes de pedir un cobro, el celular guarda `venta_id`, total y medio en el
   almacenamiento local (nunca el PIN). Si no puede guardar, no sale el cobro (`SIN_GUARDAR`). Mientras haya algo
   guardado no sale otro cobro: se consulta `GET /api/celular/ventas/{id}`, que dice `Confirmada`, `EsperandoPago`, `EnCurso`,
   `Cancelada` o 404. Sin respuesta, se muestra «No sabemos si la venta se cobró» y la flecha Atrás aparece recién a los 30 s.
   Un cobro de deuda que quedó sin respuesta se consulta en `GET /api/celular/pagos-cuenta/{clave_solicitud}` antes de
   dejar repetirlo; una sola clave por cliente, para cualquier medio. Un QR o transferencia repetida con la misma clave da
   el mismo cobro; con otro medio, 409 `clave_repetida`.
7. **Pago tardío sin anotar frena el cobro.** Si hay un pago de ese cliente sin anotar (un QR de deuda que llegó tarde y no
   se resolvió), el celular rechaza cobrar la deuda con cualquier medio y también confirmar una transferencia en espera de
   ese cliente: 409 `pago_sin_anotar`, «Miralo en la PC». La espera sí se puede cancelar; la PC resuelve el pago.
8. **El celular no recibe documento, teléfono ni receptor.** `sinDatosPersonales` quita el documento y el teléfono de las
   respuestas de clientes y de los pagos de cuenta; la previa de cobro no manda el bloque de receptor; el ticket que va al
   celular no lleva el teléfono del cliente. Las facturas de los cobros del celular salen por el mismo camino que las de la
   caja (ARCA, RN-09 y tope).
9. **Cancelar desde la PC** (`POST /api/caja/tickets-celular/{venta_id}/cancelar`, solo la PC, motivo de 1 a 500 caracteres).
   Solo cancela ventas de un celular `PWA` (también dado de baja). Sin PIN, auditado como `TICKET_CANCELADO` con el nombre del
   celular (RN-21, como F11).
   - Venta `EnCurso`: pasa a `Cancelada`.
   - Venta `EsperandoPago` sin `cancelar_cobro`: 409 `cobro_en_curso`, con el medio y el monto. Con `cancelar_cobro`, cancela
     el cobro en Mercado Pago y consulta antes de cerrar (la lógica de `CancelarCobroQR`).
   - Si el cobro ya estaba pagado, o la venta ya está `Confirmada`: `venta_ya_cobrada` (409, «El pago llegó: la venta quedó
     cobrada.»). Si la venta está `Cancelada`, no existe o es de la PC: `venta_no_encontrada` (404).
   - Mercado Pago no contesta: `mp_no_contesta` (409, «No sabemos si pagó.») y no cambia nada.
   - **«Cancelar igual»** (`cancelar_igual: true`), en una sola transacción:
     - Sin respuesta de Mercado Pago: el intento queda `Timeout` pasado a mano y la venta, `Cancelada`. Si el pago llega
       después, la PC lo muestra como pago «sin venta».
     - Informa un pago que no coincide (otro monto o ya usado en otra venta o en un cobro de cuenta): la venta se cancela, el
       pago queda como «sin venta» con auditoría `PAGO_QR_NO_COINCIDE`, motivo `pago_en_otra_venta` cuando ya estaba usado. No
       entra en Cobros recibidos ni se factura solo. La PC avisa: «El pago que informó Mercado Pago ya está en otra venta.
       Revisalo.» El pago que entra al cancelar queda a nombre de quien vendió.
   - Con una parte cobrada o un pago sin cerrar, no se cancela (`cobro_parcial` o el error de pago sin cerrar).
   Todo se relee dentro de la transacción final. Una transferencia se cierra sin consultar, como hoy: si llega, queda en
   Cobros recibidos. El Cierre Z de la PC muestra qué celular tiene la venta a medio hacer y deja cancelarla (ver la pantalla
   en `docs/diseno/desde-cero/propuestas-2026-12-29-celulares/`).
10. **Migraciones.** Todas de solo agregado, con disparadores que rechazan `UPDATE` y `DELETE`:
    - `0134_solicitud_celular`: claves de los pedidos de precio y de alta (`clave_solicitud` única, `huella`, precio antes y
      después, etiqueta, usuario, dispositivo).
    - `0135_dispositivo_cobro_cc`: columna `espera_transferencia_cc.dispositivo_id` (NULL = de la PC) y la tabla
      `pago_celular` (`pago_id` PK, `dispositivo_id`), para saber de qué celular es un cobro en efectivo o a mano. El cobro
      por QR o transferencia ya lo dice su intento o su espera. Solo el dispositivo que inició una espera la confirma o cancela.
    - `0136_indice_impresion_venta`: índice parcial del outbox para «ya se pidió el ticket», solo con los eventos
      `TicketImpresionPedida` y `VentaFacturacionPedida`.
11. **Lo que no se programa.** Encargado y vista simple (T-AND1-04), tarjeta desde el celular, pago partido, descuentos,
    ventas sin conexión, cambiar el costo, publicar ofertas, y cobros recibidos sin unir, facturar ni crear clientes.

## Consecuencias

- Un celular que opera deja cada cambio auditado a nombre de quien lo hizo. El Cajero puede cambiar precios; no ve el costo
  ni puede bajar del costo cargado. Se acepta que probando precios se pueda acercar al costo: la auditoría lo deja a la vista.
- Un corte de señal al cobrar no produce doble venta ni doble cobro: la consulta va antes que el reintento.
- Un pago que llega después de «Cancelar igual» no se pierde: queda como aviso en la PC y no se factura solo.
- Riesgo abierto (P4, para tarea aparte): una transferencia cargada a mano puede confirmar otra venta del mismo monto y cuenta.
  Ya pasaba en la PC; la prueba mostró dos ventas confirmadas y un solo `id_externo`. Las facturas dobles no se probaron.
- Cambios en `CLAUDE.md`: ninguno en esta decisión (la línea de celulares sigue valiendo: el backend escucha en `127.0.0.1`).
- Sin comprobar con un celular real: la cámara, el corte de señal con la app abierta y la impresión de una etiqueta con un
  modelo propio.

## Cómo se revierte

- Rutas: quitar la entrada del mapa `permisos.Celular` y de `testdata/rutas-sin-celular.txt`; la PC no se toca.
- Precio, cobro y cancelación: son código de servicio; revertir sin tocar las migraciones (ya aplicadas, solo hacia adelante).
  Las tablas quedan con sus datos.
- PIN aparte: unir las dos cuentas en `shared/usuarios/pin_celular.go` (vuelve a la cuenta de la caja).
