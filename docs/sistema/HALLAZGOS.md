# Hallazgos al documentar

Errores, código sin uso, duplicados y documentos que contradicen al código, vistos mientras se
documentaba. Nada de esto está corregido: lo decide el Dueño. Leelo antes de corregir algo, para
ver si ya está anotado. No es una auditoría: nadie salió a buscar errores.

Formato: gravedad, qué pasa, evidencia (archivo y función), tanda. Primero lo de plata y facturación.

## Plata y facturación

- **Media.** Un cobro con QR o Point que quedó **sin confirmar** se anuncia en la caja como «No se cobró». El servidor lo
  cierra con el motivo «No pudimos confirmar el cobro QR de $X: revisá en Mercado Pago.» (`sinConfirmar`,
  `backend/internal/pos/servicio/seguidor_qr.go`), y el caso `cancelado-aviso` de
  `frontend/src/stores/cobroCaja.svelte.ts` le pone adelante «No se cobró: » a cualquier motivo. El cajero lee las dos
  cosas juntas, además del aviso correcto. Pudo haberse cobrado: si se guía por el principio, le cobra dos veces al
  cliente. Es distinto del seguimiento pendiente del ADR 0139 y se arregla solo con el texto. Sale de leer el código; no
  se reprodujo. Tanda 5.
- **Baja.** Point: un corte de luz seguido de un 429 hace olvidar que puede haber una orden viva. Si la PC se apaga al
  mandar la orden, al volver el reenvío está en duda (`enDuda`, en `enviarPoint`,
  `backend/internal/pos/servicio/cobro_point.go`). Si ese reenvío recibe un 429, marca `sinOrden`, que solo es cierto
  para ese envío y no para el de antes del corte. Desde ahí un rechazo cierra como `Rechazado` y un vencimiento como
  `Vencido`, sin el aviso de revisar en Mercado Pago, y el cliente pudo haber pagado. Es el caso que faltó en el arreglo
  de B-030 (`docs/auditoria/INFORME_BACKEND.md`). Muy poco probable. Sale de leer el código; no se reprodujo. Tanda 5.
- **Baja.** Cobro de cuenta: un rechazo seguro se trata como «no sabemos». Si se anota a mano un pago de un cliente que tiene
  un QR esperando, el servidor responde `cobro_en_curso` sin cobrar nada (`sinCobroEsperando`,
  `backend/internal/contabilidad/servicio/cobro_integrado.go`), pero ese código falta en `CODIGOS_RECHAZO`
  (`frontend/src/lib/cobroCuentaPendiente.ts`). La pantalla dice «No sabemos si se registró», guarda el pedido y lo manda
  sola al reabrir la ventana. Si para entonces el QR ya se resolvió y queda deuda, se anota un cobro que quizá no se
  hizo. Pasa con efectivo o con el Dueño operando; con un Cajero y otro medio lo frena el PIN. Muy poco probable: la
  ventana normalmente muestra el QR esperando y no deja cobrar. Sale de leer el código; no se reprodujo. Tanda 6.
- **Baja.** La nota de crédito de un cobro recibido no lleva clave contra repetidos (`NotaCreditoCobro`,
  `backend/internal/fiscal/servicio/nota_credito_cobro.go`); las otras dos sin devolución sí la exigen (ADR 0093 y 0109).
  Con la pantalla no hay riesgo: pide siempre el total, y repetirlo choca con la nota en trámite o sin saldo. Una nota
  **parcial**, que solo se puede pedir por la API (ADR 0048), repetida cuando la primera ya tiene CAE y queda saldo, haría
  una segunda nota y anularía de más. Importa si algún día se agrega la parcial a la pantalla. Sale de leer el código; no se
  reprodujo. Tanda 7.
- **Baja.** El aumento masivo no nota un costo que cambió después de la vista previa. La huella que compara
  (`huellaAumento`, `backend/internal/catalogo/servicio/aumento.go`) incluye el precio de cada producto, pero el costo
  solo si se pidió aumentarlo (así la define el ADR 0021, anterior al piso de costo). El costo igual influye: es el
  piso del redondeo. Si en el medio se carga una compra, algún precio puede salir distinto del que se mostró, sin
  aviso; nunca por debajo del costo por culpa del redondeo. Muy poco probable. Sale de leer el código; no se
  reprodujo. Tanda 8.

- **Baja.** Un cobro recibido, devuelto en parte, cuyo monto original llega al tope de RN-09 pero lo que quedó no, no
  muestra «Facturar»: `accionesCobro` (`frontend/src/lib/cobrosFacturacion.ts`) compara el monto entero, y el servidor
  resta lo devuelto. El servidor lo aceptaría. Tanda 7, revisión extra.
- **Baja, de documentación.** `.claude/rules/arca.md` (conflicto de número, ADR 0099) dice que tiene que coincidir la
  fecha. El ADR y el código (`recuperarConNumero`, `backend/internal/fiscal/servicio/contingencia.go`) piden otra cosa:
  que la de ARCA no sea anterior al comprobante, y se toma la de ARCA. Vale el código; falta que el Dueño apruebe
  corregir la frase. Tanda 7, revisión extra.

## Otros

- **Baja.** Columna sin uso: ningún código lee ni escribe `oferta.imagen_path`. Está en el documento maestro (7.2). Tanda 3.
- **Baja.** `.claude/rules/dinero.md` y `CLAUDE.md` dicen que el precio y el costo cambian solo por
  `cambiarPreciosTx`. No es exacto: la ficha, los grupos y los genéricos llaman directo a `guardar` o a
  `cambiarPreciosGrupoTx` (`backend/internal/catalogo/servicio/`). El resultado es correcto (historial, auditoría y
  grupo); la que no coincide es la regla escrita. La lista completa está en `flujos/cambio-de-precio.md`. Tandas 3 y 8.
- **Baja.** `PRODUCT.md` cita el documento maestro v3.19; el vigente es v3.42. Tanda 1.
- **Baja.** `docs/tareas/FIX-20261228-visual/ESTADO.md` dice «F3 (pruebas en rojo)», pero los cinco arreglos
  figuran hechos ahí mismo y están en el commit `9eade3a6`; faltan la revisión y la verificación. Tanda 1.
- **Baja.** En `frontend/src/stores/ruta.svelte.ts`, el comentario que describe `partes` quedó pegado sobre
  `hashVigente`, que hace otra cosa. Tanda 1.
- **Baja.** Doce reglas de `.claude/rules/` están repetidas, con casi el mismo detalle, en skills de `.agents/skills/`
  (`dinero-centavos`, `mercadopago-orders`, `arca-wsfev1`, `sqlite-migraciones`, `outbox-idempotente`,
  `maquinas-estados`, `seguridad-secretos`, `escpos-tm-t20`, `teclado-lector`, `hexagonal-puertos`, `backend-go`). No se borró
  ninguna: hay que decidir cuál manda y dejar un enlace en la otra. Mientras tanto, vale la de `.claude/rules/`. Tanda 1.
- **Baja.** En `backend/cmd/server/actualizacion.go`, el comentario que describe `runActualizarGuardia` quedó pegado sobre
  la variable `errFraseDistinta`, y la función quedó sin comentario. Tanda 2.
- **Baja.** El comentario de paquete de `backend/internal/shared/tiemporeal/difusor.go` dice que por el WebSocket solo
  va el saludo; hoy van 12 tipos de aviso más (`docs/sistema/generado/eventos.md`). Tanda 2.
- **Baja.** Al pasar por el lector un pesable que tiene código de barras propio, la caja muestra un texto viejo: «Los pesables por
  código llegan en una próxima versión.» (`ErrNoDisponible`, que devuelve `validarProductoEscaneable` en
  `backend/internal/pos/servicio/ticket.go`). Hoy se carga por PLU, panel o etiqueta de balanza. Tanda 4.
- **Baja.** El aviso de una venta con una parte cobrada manda a cerrarla y hacer la devolución desde Consultar ventas
  (`ErrCobroParcial`, `backend/internal/pos/dominio/errores.go`). Desde el ADR 0094 se puede «Devolver y salir». Tanda 4.
- **Baja.** Al devolver las partes de un cobro mixto, si falta el PIN la API responde con el texto del fiado por encima del límite
  (`ErrPINRequerido`, usado en `backend/internal/pos/servicio/devolver_partes.go`). Tanda 4.
- **Baja.** Dos comentarios viejos: el de `Repartidor` (`backend/internal/pos/servicio/repartidor.go`) anuncia el evento fiscal
  como futuro, y el de `volverATicket` (`backend/internal/pos/servicio/seguidor_qr.go`) dice que es el único camino a `EnCurso`;
  `anotarDevoluciones` es otro. Tanda 4.
- **Baja.** Comentario viejo: el campo `Medio` de `IntentoQR` (`backend/internal/pos/servicio/cobro_qr.go`) dice «QR o
  TRANSFERENCIA»; también vale `POINT`. Tanda 5.
- **Baja.** Cierre Z: si se pierde la respuesta y se vuelve a tocar «Cerrar el turno», la ventana dice «Abrí la caja con F antes
  de vender.» (`ErrSinTurno`, que devuelve `CerrarZViendo` en `backend/internal/contabilidad/servicio/cierres.go`). No dice
  que el turno ya se cerró. No cierra dos veces ni se pierde plata. Tanda 6.
- **Baja.** Al cerrar el turno, la ventana dice «El cierre se imprimió.» siempre: es un texto fijo de
  `frontend/src/components/ModalDeclaracion.svelte`. En ese momento solo se pidió imprimir; con la impresora apagada no salió
  nada. Tanda 6.
