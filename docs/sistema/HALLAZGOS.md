# Hallazgos al documentar

Errores, código sin uso, duplicados y documentos que contradicen al código, vistos mientras se
documentaba. Nada de esto está corregido: lo decide el Dueño. Leelo antes de corregir algo, para
ver si ya está anotado. No es una auditoría: nadie salió a buscar errores.

Formato: gravedad, qué pasa, evidencia (archivo y función), tanda. Primero lo de seguridad, plata y facturación.

## Seguridad

- **Baja.** Al recuperar una copia, una contraseña equivocada no deja rastro en la auditoría. Pasa desde la pantalla
  (`preparar`, `backend/cmd/server/restaurarpantalla.go`), donde además se puede probar sin límite, y por terminal
  (`descifrarBackup`, `backend/cmd/server/restaurarbackup.go`, 3 intentos por corrida). En las otras dos entradas que piden
  esa contraseña sí se audita: `dueno-pin restablecer` (ADR 0121) y `actualizar-guardia` (N-40, ADR 0027). Poco riesgo: hace falta el PIN del Dueño, o que ya esté verificado (por terminal en una PC nueva o con la base dañada no se pide, pero hace falta `sudo`), y cada intento es lento. No hay un ADR que lo haya decidido así. Sale de
  leer el código; no se reprodujo. Tanda 10.

## Plata y facturación

- **Media.** Un cobro con QR o Point que quedó **sin confirmar** se anuncia en la caja como «No se cobró». El servidor lo
  cierra con el motivo «No pudimos confirmar el cobro QR de $X: revisá en Mercado Pago.» (`sinConfirmar`,
  `backend/internal/pos/servicio/seguidor_qr.go`), y el caso `cancelado-aviso` de
  `frontend/src/stores/cobroCaja.svelte.ts` le pone adelante «No se cobró: » a cualquier motivo. El cajero lee las dos
  cosas juntas, además del aviso correcto. Pudo haberse cobrado: si se guía por las primeras palabras, le cobra dos
  veces al cliente. Es distinto del seguimiento pendiente del ADR 0139. No alcanza con sacar el «No se cobró: », porque
  una cancelación común lo necesita, y en `cobro_qr` no viene nada que distinga los dos casos salvo el texto: falta una
  marca. Sale de leer el código; no se reprodujo. Tandas 5 y 13.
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

- **Baja.** Un aumento masivo en pesos se redondea aunque nadie lo pida. RF-40 dice que en pesos se redondea solo si en
  la pantalla se elige un redondeo, y el servidor lo cumple, pero `cargarRedondeo`
  (`frontend/src/components/productos/AumentoMasivo.svelte`) deja elegido el múltiplo de Configuración y `previsualizar`
  lo manda (salvo que no haya podido leer la configuración). Con múltiplo de $50, sumar $30 a algo de $500 da $550. Se
  evita eligiendo «Sin redondeo», y la vista previa muestra el precio final. No hay una decisión escrita. Sale de leer
  el código; no se reprodujo. Tanda 13.
- **Baja.** Un cobro recibido, devuelto en parte, cuyo monto original llega al tope de RN-09 pero lo que quedó no, no
  muestra «Facturar»: `accionesCobro` (`frontend/src/lib/cobrosFacturacion.ts`) compara el monto entero, y el servidor
  resta lo devuelto. El servidor lo aceptaría. Tanda 7, revisión extra.
- **Baja, de documentación.** `.claude/rules/arca.md` (conflicto de número, ADR 0099) dice que tiene que coincidir la
  fecha. El ADR y el código (`recuperarConNumero`, `backend/internal/fiscal/servicio/contingencia.go`) piden otra cosa:
  que la de ARCA no sea anterior al comprobante, y se toma la de ARCA. Vale el código; falta que el Dueño apruebe
  corregir la frase. Tanda 7, revisión extra.
- **Baja.** Compra a un proveedor: si se pierde la respuesta de guardar y antes de reintentar se cambia **solo el pago**, la
  pantalla dice que guardó y queda lo del primer intento. Pasa con la boleta leída por la IA y con la compra a mano. El
  servidor devuelve la compra original, como debe, pero el control de la pantalla no mira el pago (`esLaMismaConfirmacion`,
  `frontend/src/lib/boleta.ts`, y `esLaMismaCompra`, `frontend/src/lib/compra.ts`). Si se pasó de «ya pagada» a «queda a
  pagar», la deuda con el proveedor no queda anotada; al revés, queda una deuda que ya se pagó. Sale de leer el código; no
  se reprodujo. Tanda 9.

## Otros

- **Media.** Los permisos por cajero para descuentos y cajón no sirven en la pantalla. El servidor no pide el PIN a un
  Cajero con permiso (`autorizarConPermiso`, `backend/internal/pos/servicio/pin.go`; ADR 0087: «Con permiso no se pide
  PIN»), pero la pantalla no conoce esos permisos: solo se saltea el PIN con el Dueño verificado (`pinDirecto`,
  `frontend/src/lib/ventanaPin.ts`). `ModalAjuste.svelte` y `VentanaPin.svelte` no dejan seguir con el PIN vacío, así que
  el pedido no sale. En devoluciones el campo aparece igual, pero se puede dejar vacío y anda. No encontré una prueba de
  pantalla de un Cajero con permiso. Sale de leer el código; no se reprodujo. Tanda 10.
- **Baja.** `actualizar.sh` termina sin decir por qué si el PIN está mal o si falla la copia previa. `runActualizarGuardia`
  (`backend/cmd/server/actualizacion.go`) devuelve el error sin escribirlo, `main` sale con código 1 y el guion hace
  `exit "$rc_guardia"` antes de llegar a su mensaje. No se rompe nada: la caja sigue, o vuelve, con la versión de
  siempre. `restaurar-backup` sí lo explica (`textoFallaRestaurar`, `backend/cmd/server/restaurarbackup.go`). Sale de leer el código; no se reprodujo. Tanda 10.
- **Baja.** Recuperar una copia que obliga a emparejar de nuevo no muestra los avisos de lo que quedó en pausa. Ante un 401,
  `esperar` (`frontend/src/components/configuracion/RecuperarCopia.svelte`) arma el resultado con la lista de avisos vacía.
  El Dueño puede no enterarse de que la factura automática quedó apagada. Lo mismo si se apagó la PC: nadie más lee
  `restauracion-resultado.json`. Sale de leer el código; no se reprodujo. Tanda 10.
- **Baja.** Al recuperar una copia, la lista de lo que se pierde cuenta solo ventas, facturas y movimientos de cuentas
  (`posterioresAlBackup`, `backend/cmd/server/restaurarbackup_perdidas.go`). Productos, precios, compras, stock y movimientos de caja no figuran. La pantalla dice antes que se pierde todo lo posterior; la terminal no, y si esas tres cuentas dan cero ni pide `VOLVER`. Tanda 10.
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
- **Baja.** Al cambiar el nombre del local en Configuración, los carteles de ofertas siguen saliendo con el anterior hasta
  reiniciar. `ConComercio` (`backend/internal/ofertas/servicio/cartel.go`) se llama una sola vez, al arrancar, y el `Aplicar`
  de `seccionComercio` (`backend/cmd/server/configuracion.go`) solo avisa a la impresora y al catálogo. El ADR 0136 dice, en
  general, que la configuración rige al instante. El ticket y el mensaje de WhatsApp sí toman el nuevo. Tanda 9.
- **Baja.** Una oferta con el cartel hecho solo en A4 (Vidriera) sigue figurando «Sin imprimir» y suma en el número de la
  pestaña: `estadoCartel` (`frontend/src/lib/colaCarteles.ts`) mira la cola de la Epson, y `CartelesPDF`
  (`backend/internal/ofertas/servicio/cola_cartel.go`) anota el PDF en otra tabla. El aviso de sacarlo sí lo cuenta. Tanda 9.
- **Baja.** Comentarios viejos o mal ubicados: el de `Solapadas` quedó sobre `FijarPasoAsistente`
  (`backend/internal/ofertas/servicio/servicio.go`) y el de `PlazoQuitarFondo`, sobre `maxFotoAIA`
  (`backend/internal/compras_ia/servicio/fondo.go`); el de `AbrirCajon` (`backend/internal/hardware/servicio/panel.go`) dice
  que pide el PIN siempre, y con el Dueño verificado no (ADR 0133); el de `ClaseHerramienta`
  (`backend/internal/compras_ia/dominio/asistente.go`) dice que solo existe LECTURA; el de `agregarCodigo` quedó sobre
  `enEspera` (`frontend/src/components/etiquetas/PestanaEtiquetas.svelte`); y el de `NOMBRES_FUNCION`
  (`frontend/src/lib/asistente.ts`) dice 11 funciones de lectura y 5 de borrador, igual que un título de
  `asistente.test.ts`, y son 12 y 4. Tandas 9 y 13.
- **Baja.** Un cartel impreso con un modelo subido por el Dueño queda siempre «Pendiente: cambió la oferta» en la pestaña
  Carteles, aunque no haya cambiado. `EncolarEImprimirConModelo` (`backend/internal/ofertas/servicio/cola_cartel.go`) guarda
  la versión combinada con el modelo (`VersionConModelo`), y `estadoCartel` (`frontend/src/lib/colaCarteles.ts`) la compara
  con la versión simple. Lleva a reimprimir de más. Sale de leer el código; no se reprodujo. Tanda 9.
- **Baja.** Si se pierde la respuesta al activar una oferta en borrador, el reintento dice «Se guardó como borrador; no se
  activó.» con la oferta ya activa: `correr` (`frontend/src/components/ofertas/FichaOferta.svelte`) pone ese texto ante
  cualquier error que no sea del PIN, también cuando el servidor contesta que ya no es un borrador. Tanda 9.
- **Baja.** `.claude/rules/consultas-externas.md` dice que `ia_module_enabled` viene apagada. En `config/features.json` viene
  prendida, y el ADR 0009 lo dice así; la apagada es solo `asistente_enabled`. Tanda 9.
- **Baja.** `scripts/volver-atras.sh` puede dejar la caja apagada. Para el servicio y después pide el PIN y la contraseña; si en
  ese momento se cierra la ventana de la terminal, no hay nada que lo vuelva a prender. `restaurar.sh` y `actualizar.sh` sí lo
  hacen (función `cleanup`). Se arregla prendiendo el servicio o reiniciando la PC. Sale de leer el código; no se reprodujo.
  Tanda 10.
- **Baja.** Al recuperar por terminal una copia de otro modo de ARCA, el mensaje manda a correr `scripts/instalar.sh` desde la
  carpeta del paquete (`textoCopiaOtroModoARCA`, `backend/cmd/server/restaurarbackup.go`). Si la PC ya tiene la clave de firma,
  ese guion se niega (ADR 0138) y da otro comando, sin `POS_ARCA=<modo>`: seguido tal cual, conserva el modo que había. El completo está en `docs/runbooks/recuperar-en-otra-pc.md`. Tanda 10.
- **Baja.** «Recuperar una copia» no vuelve a leer quién opera si el servidor contesta que falta el PIN (`abrir`,
  `frontend/src/components/configuracion/RecuperarCopia.svelte`): dice «Ingresá el PIN del Dueño.» sin mostrar dónde. La
  ventana de la contraseña (`FraseModal.svelte`) sí lo hace. Solo pasa si el Dueño dejó de estar verificado sin que la pantalla
  se entere; se arregla al volver a abrirla. Tanda 10.
- **Baja.** Comentarios viejos: en `frontend/src/lib/backupsApi.ts`, tres campos figuran como «Todavía no lo manda el backend»
  (`espacio_usado_bytes`, `progreso_pb` y `cajero_nombre`) y ya los manda, igual que en `porQue` (`BackupDrive.svelte`); ahí y en `FraseModal.svelte` dice que el PIN se pide
  siempre, y desde el ADR 0133 con el Dueño verificado no. Tanda 10.
- **Baja.** `docs/tareas/BACKEND-PENDIENTE.md` dice que las copias de `pos-server crear-backup` se cuentan en el recorte
  siguiente. No: `recortarCopias` (`backend/internal/backups/servicio/retencion.go`) solo mira las anotadas en la base, y esas no
  se anotan. Quedan en el disco para siempre. Tanda 10.
- **Baja.** Reposición: elegir el proveedor de un producto borra las cantidades que se habían corregido a mano.
  `asignar` (`frontend/src/components/compras/reposicion/ReposicionLista.svelte`) termina en `recargar`, que vacía los
  cambios; `anotar` y `quitarAnotado` los conservan. Sale de leer el código; no se reprodujo. Tanda 11.
- **Baja.** Configuración › Fiado: un Cajero puede escribir el «Límite de deuda para clientes nuevos» y tocar
  «Guardar», pero ese valor no se manda y nada se lo dice. `alGuardar`
  (`frontend/src/components/configuracion/Fiado.svelte`) lo saltea si no recibió cómo pedir el PIN, y
  `views/Configuracion.svelte` no se lo pasa al Cajero. No hay riesgo: el límite no cambia. Sale de leer el código; no
  se reprodujo. Tanda 11.
- **Baja.** Hoy: la fecha se fija al abrir la pantalla (`hoy`, en `frontend/src/views/Hoy.svelte`). Si queda abierta
  pasada la medianoche, «Actualizar» y la vuelta de la conexión siguen pidiendo las ventas del día anterior. Se
  arregla saliendo y volviendo a entrar. Sale de leer el código; no se reprodujo. Tanda 11.
- **Baja.** Compras: al terminar de guardar, la pantalla salta al detalle de la compra aunque la persona ya se haya
  ido a otro lado mientras esperaba (`guardar`, en `frontend/src/components/compras/FormCompra.svelte`, navega sin
  mirar dónde está). La compra queda bien guardada. Sale de leer el código; no se reprodujo. Tanda 11.
- **Baja.** La bandera `etiquetas` de las ventanas de la caja no la prende nadie
  (`frontend/src/stores/modalesCaja.svelte.ts` y `frontend/src/teclado/modalesCaja.ts`): quedó de cuando las etiquetas
  eran una ventana. Tanda 11.
- **Baja.** `.agents/skills/teclado-lector/SKILL.md` dice que una acción nueva se suma en cuatro lugares. Faltan
  `caja.ts` y `despachoCaja.ts` (en `frontend/src/teclado/`) y `CajaPC.svelte`. La lista completa está en
  la receta [Atajo](recetas/atajo.md). Tanda 11.
- **Baja.** Comentarios viejos en `frontend/src/`: `ModalRentabilidad.svelte` y `ModalInformeControl.svelte` dicen que
  no se imprimen, y `components/control/BotonesInforme.svelte`, que el servidor no atiende la planilla ni la impresión (las rutas
  existen); `lib/gestion.ts` dice que el Cajero ve solo Ventas (ve también Mermas); `teclado/modos.ts` da por futuras
  las ventanas de cobro y pesable; y en `lib/api.ts` «El pedido llevó un PIN escrito» quedó sobre otra constante.
  Tanda 11.
- **Baja.** En la lista de Ofertas y en Ideas, una lectura del lector se pierde sin sonido ni aviso (`alLeer`,
  `frontend/src/views/Ofertas.svelte`); las demás pantallas que no la usan hacen sonar el error. Tanda 11.
- **Baja.** `docs/decisiones/0110-redondeo-precio-al-mas-cercano.md` dice que el alta rápida calcula el precio en la
  pantalla y lo redondea al peso. Hoy se lo pide al servidor, con el múltiplo y el piso del costo
  (`crearPrecioDesdeMargen`, en `frontend/src/lib/productoRapidoCuenta.ts`). Solo está viejo el texto. Tanda 12.
- **Baja.** Asistente: si alguna etiqueta que pidió el Dueño ya estaba en la cola, la pantalla pierde la respuesta entera.
  `borradoresDe` (`frontend/src/lib/asistenteApi.ts`) espera textos en `ya_estaban` y el servidor manda números
  (`YaEstaban`, `backend/internal/compras_ia/servicio/asistente.go`). El asistente viene apagado. Tanda 11, revisión extra.
- **Baja.** La planilla de Auditoría sale con el período pero sin los otros filtros elegidos (`BotonesInforme`, en
  `frontend/src/components/auditoria/PanelAuditoria.svelte`). Tanda 11, revisión extra.
- **Baja.** Cuenta de cobro: si se pierde la respuesta al guardar la comisión y se repite, quedan dos renglones con el
  mismo porcentaje (`guardar`, `frontend/src/components/configuracion/CuentaFicha.svelte`). No cambia ningún cálculo.
  Tanda 11, revisión extra.
- **Baja.** Código sin uso: la lista `NOMBRES` de `frontend/src/components/configuracion/flagsComun.ts`. Tanda 11, revisión extra.
- **Baja, informados por la revisión y sin volver a comprobar.** Tanda 11, revisión extra:
  guardar una compra o confirmar una boleta no relee los avisos de pagos (`FormCompra.svelte` y `stores/boleta.svelte.ts`);
  abrir una lectura guardada descarta una revisión a medias sin preguntar (`abrirLectura`, `stores/boleta.svelte.ts`);
  sumar por código una etiqueta destildada no la vuelve a tildar (`agregarCodigo`, `PestanaEtiquetas.svelte`);
  importar de StarPOS no relee rubros y categorías (`views/Productos.svelte`); el aviso «Borrador guardado solo» de Compras
  promete más de lo que hace: el borrador vive en memoria (`FormCompra.svelte`).
- **Baja.** El «Operador» del ticket es quien lo empezó, no quien lo cobró. Sale de `venta.usuario_id`
  (`VentaParaTicket`, `backend/internal/pos/adaptadores/sqlite/ticket_impreso.go`), que se fija al crear el ticket. Si se
  lo deja en espera y lo cobra otro, el papel nombra al primero, y en una venta en efectivo no queda guardado quién cobró.
  No se encontró una decisión. Además, la vista previa de Configuración dice «Atendió: Ana» y el papel, «Operador: Ana».
  Sale de leer el código. Tanda 13.
- **Baja.** Dos ofertas del mismo producto en días distintos figuran como que se pisan: `Solapadas`
  (`backend/internal/ofertas/adaptadores/sqlite/repositorio.go`) compara fechas y no los días de la semana. Al guardar a
  mano es solo un aviso de más; un borrador automático (idea o asistente) se rechaza. El ADR 0098 no habla de días. Sale
  de leer el código; no se reprodujo. Tanda 13.
- **Baja, de documentación.** `CLAUDE.md` y `.claude/rules/cobros.md` dicen que toda consulta sobre pagos de la caja mira
  `intento_cobro` e `intento_cobro_cc`. Para saber si un pago externo ya se usó también hay que mirar `pago.id_externo`,
  como hace `PagoExternoUsado`. Tanda 5.
