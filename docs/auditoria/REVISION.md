# Revisión de la auditoría del 2026-12-26

Hecha el 2026-12-26, antes de corregir nada. No se tocó código.

- **Base:** rama `frontend/desde-cero`, commit `ecad1889`, 147 archivos sin commitear. **El árbol no cambió desde la auditoría** (ningún archivo de `backend/`, `frontend/`, `config/` ni `scripts/` es posterior a las 18:07): una cita que no coincide es un error del auditor, no un corrimiento.
- **Qué se leyó entero:** `INFORME_BACKEND.md`, `INFORME_FRONTEND.md`, `INFORME_UX.md`, `backend/verificacion.md`, `frontend/verificacion.md` y `CRITERIOS_UX.md`.
- **Cómo se comprobó:** seis revisores independientes de solo lectura abrieron el código citado buscando por qué cada hallazgo podía ser falso (ADR, propuesta aprobada, lámina del lienzo, prueba que fije lo contrario). Yo revisé U-124, U-125 y U-126, comprobé a mano los puntos donde un revisor contradecía al informe (F-011, U-083, U-020, U-065) y muestreé bajos.
- **Qué no se hizo:** no se usó la aplicación (queda para la Tanda 8, ítem por ítem), no se corrió la e2e, y nada contra ARCA, Mercado Pago, Drive, Gemini ni la impresora.
- **Estados:** **sigue** · **ya no aplica** · **cita corrida** (va la buena) · **no es error** (con el ADR o la regla) · **sin comprobar**.
- Rutas del backend relativas a `backend/internal/`; las del frontend, a `frontend/src/`; «lienzo» es `../pos-rediseno/desde-cero/`.

---

## 1. Resultado en corto

| Informe | Revisados | Siguen | No es error o decisión tomada | Falso | Notas |
| :-- | --: | --: | --: | --: | :-- |
| Backend, altos y medios (B-001 a B-024) | 24 | 24 | — | — | 6 con el arreglo mal planteado o incompleto |
| Backend, bajos (muestreo) | 20 de 48 | 18 | 1 (B-038) | — | B-070 dudoso |
| Frontend, altos y medios (F-001 a F-018) | 18 | 18 | — | — | F-011 con la causa equivocada; F-006 con la cita corrida |
| Frontend, bajos (muestreo) | 8 de 35 | 8 | — | — | Una sospecha descartada, otra confirmada |
| UX, gravedad 4 | 2 | 2 | — | — | U-125 es el diseño aprobado: decisión |
| UX, gravedad 3 | 25 | 21 | 3 (U-020, U-063, U-064) | 1 (U-083) | Faltan 9 marcas ◆ |
| UX, gravedad 2 (muestreo) | 11 de 73 | 7 | 3 (U-038, U-065, U-136) | — | U-077 con la evidencia confundida |

**Lo que cambia respecto de los informes:**

1. **La auditoría es confiable en los hechos.** De 69 altos, medios y graves revisados, uno solo es falso en lo central (U-083).
2. **Donde falla es en los arreglos y en las marcas.** Varios arreglos propuestos no resuelven el problema (F-011, B-007, B-023, B-002) o cambian más de lo que dicen (B-017, B-006, F-006).
3. **El informe de UX no miró las decisiones ya tomadas.** Cinco hallazgos chocan con propuestas o ADR aprobados, dos de ellos del mismo 26/12 (propuestas 0141 y 0142). Y nueve cambios que tocan láminas aprobadas no llevan la marca ◆.
4. **Aparecieron 16 cosas que la auditoría no tiene** (sección 6). Dos pesan: un cobro de cuenta que puede facturarse a Consumidor Final en el Cierre Z (N-02) y el instalador que ejecuta el paquete como root antes de pedir el PIN (N-06).

---

## 2. Backend

### Altos y medios

| ID | Estado | Evidencia de hoy | Matiz o corrección al informe |
| :-- | :-- | :-- | :-- |
| B-001 | Sigue. Es regla, no error | `pos/servicio/validacion_fiscal.go:153` toma el receptor solo si `exige \|\| tope == 0`. ADR 0041 punto 14: «si el tramo queda bajo el tope, el receptor se ignora y no se valida» | El arreglo de fondo es chico: columnas, validación y copia al comprobante ya existen; el cobro de cuenta ya lo hace (ADR 0104). Hay un solo receptor por venta y vale para todos sus comprobantes: hay que decidir el mixto. Esconder el botón toca la lámina K-Receptor |
| B-002 | Sigue | `components/consultar/VentanaNotaCreditoVenta.svelte:67` crea la clave al montar y `:103` la cambia con cada dato. El backend reconoce la misma clave (`fiscal/servicio/nota_credito_venta.go:65-80`) | La repetición solo entra cuando la primera NC ya tiene CAE: mientras está en trámite da 409 `nc_pendiente`. **Copiar el patrón de devoluciones no alcanza:** vive en memoria (se pierde al recargar) y suelta la clave ante `clave_repetida`. Conviene atar la clave a factura y monto, guardarla como `lib/cobroCuentaPendiente.ts` y, ante `clave_repetida`, avisar y recargar |
| B-003 | Sigue | Línea de base de hoy en la sección 7 | — |
| B-004 | Sigue. Las tres citas de los tres informes son correctas | Cadena: `fiscal/servicio/contingencia.go:296` marca alerta a toda rechazada → `fiscal/servicio/salud.go:16-25` cuenta → `contabilidad/dominio/salud.go:236-238` pone el texto | Cambiar el texto ahí y que `PendientesCAE` (`cmd/server/salud.go:164-170`) no cuente las rechazadas. **No tocar** `armarPendiente` ni `ContarAlertasCAE`: los usan la pantalla y el diagnóstico. El texto está fijado en 3 pruebas de Go y 2 e2e |
| B-005 | Sigue | `pagos/servicio/facturas_cierre.go:55-113`, 6 consultas por cobro dentro de la transacción del Z | **El índice ya existe** (`pago_anotado_a_mano`, migración 0109) y SQLite no lo elige. Alcanza con un cambio en la consulta; sin migración |
| B-006 | Sigue. Cita corrida: `pagos/servicio/cobros_recibidos.go:216-219` | `ListarPendientesAntesDe` sin tope; el Z lee todos los `Recibido` | Índice y filtro en SQL no cambian resultados. **El tope a los pendientes viejos contradice el ADR 0114** («los pendientes vienen todos») y la prueba `TestCobrosRecibidos_LosPendientesViejosNoSeCaen`: es decisión |
| B-007 | Sigue | `pagos/servicio/facturacion_cobros.go:227-296` frena solo con lo ya guardado; `fiscal/servicio/facturacion_cobro.go:101` | No contradice el ADR 0114: lo amplía (hay que ajustarlo, y la regla de Red de CLAUDE.md). **No se arregla cambiando la bandera del worker:** hay que consultar a Mercado Pago en el pedido, antes de la transacción, y contestarle al Dueño. Esfuerzo S–M |
| B-008 | Sigue (reproducido con la prueba del auditor) | Cortan por «ahora»: `contabilidad/servicio/cierres.go:143`, `:292-293`, `:81-86`, `:447-454` y las consultas de `adaptadores/sqlite/movimientos.go` y `cierres.go` | La venta no se pierde (conserva su turno y sale en informes por fecha); lo que queda mal y congelado es el esperado del Z. Guardar una hora de cierre «en el futuro» desordena la lista de cierres: más seguro dejar cierre = ahora y sacar el corte también en las lecturas del turno cerrado. Mantener el corte del Cierre X impreso |
| B-009 | Sigue (reproducido) | `cmd/server/actualizacion.go:86`, `:165-170`. `ClaveFrase.Coincide` existe (`shared/cifrado/clave_frase.go:49`) | Comparar antes de parar la caja. «Pedirla dos veces» sin frase cargada cambia el ADR 0027 punto 2 |
| B-010 | Sigue (reproducido) | `compras_ia/adaptadores/herramientas/compras.go:58`, `:69`, `:116`, `:127` | Filtrar antes de recortar |
| B-011 | Sigue (lectura) | `pos/servicio/ticket.go:917-985` no aplica ofertas; los otros cinco caminos sí | Afecta a la oferta de PRECIO de grupo; la de CANTIDAD se corrige sola en la acción siguiente |
| B-012 | Sigue (lectura) | `catalogo/servicio/compras_precios.go:28-34` y `:55-69` | Mismo grupo con el mismo precio tiene que seguir pasando, contado una vez |
| B-013 | Sigue (lectura) | `pos/dominio/ofertas.go:613-647` anuncia el descuento nominal sin simular | El cobro es correcto. Esfuerzo M |
| B-014 | Sigue | `docs/tareas/T-PC3-10/persona.md:54` dice «CUIL (tipo 80)»; el código usa 86 | Solo documentos. Depende de la decisión de B-001 |
| B-015 | Sigue | `fiscal/adaptadores/sqlite/contingencia.go:233-236` lista dos de los tres eventos | Les pasa también a las facturas que pide el Cierre Z: rechazar «Facturar» sin punto de venta no las cubre. Esfuerzo S–M (falta el renglón en pantalla) |
| B-016 | Sigue | `pos/adaptadores/sqlite/informe.go:25-70`; `rentabilidad.go:61` | «Sumar en SQL» puede mover centavos (prorrateos en Go). Lo seguro: por tramos de días. También lo dispara el asistente de IA |
| B-017 | Sigue | `backups/paquete.go:146-186`; `contabilidad/servicio/cierres.go:378-381` | **«Después de responder» sí cambia la respuesta y la pantalla** (el Z devuelve el estado de la copia). Sin cambio visible solo se baja la memoria a una copia; no baja los 5 s |
| B-018 | Sigue. Una cita corrida: `clientes.go:515` | Todas dan `SCAN outbox` | Son dos casos: tres consultas se arreglan repitiendo la condición del índice (comprobado con `EXPLAIN`); las otras tres buscan eventos ya procesados y piden un índice nuevo (migración) |
| B-019 | Sigue | 0 usos de la llave apagada y 0 citas de CP-99 en todas las pruebas | Conviene la prueba en `cmd/server`, con el cableado real |
| B-020 | Sigue | `catalogo/adaptadores/supermercados/cliente.go` sin `_test.go`; rutas `/api/fotos-internet/*` sin prueba | `Opciones.Transporte` ya sirve para `httptest` |
| B-021 | Sigue | `scripts/actualizar.sh:132` acepta `http://`; `:135` la suma sale del mismo lugar | Es peor de lo que dice el informe: ver N-06 |
| B-022 | Sigue, en parte riesgo aceptado | `shared/usuarios/bloqueo.go:17-18`, `:168-170` | **El ADR 0052 ya acepta** los dos contadores. «Un solo contador» deja que un Cajero bloquee al Dueño, lo que ese ADR evitaba |
| B-023 | Sigue | `pagos/adaptadores/http/cobros_recibidos.go:17-40` no manda el campo | **Hay que mandar `FacturaPedida \|\| FacturaEnCola`.** `FacturaPedida` vale solo para pedidos a mano; con ese solo, el caso del informe (la pidió el Z) sigue mal |
| B-024 | Sigue. Hoy es lo que dice el ADR 0084 | `shared/permisos/rutas.go:339-340`; `components/pendientes/ElegirTransferencia.svelte` sin control de rol | Pide enmendar el ADR 0084 y una propuesta para RN-21 |

### Bajos (muestreo: 20 de 48)

| ID | Estado | Nota |
| :-- | :-- | :-- |
| B-025 | Sigue (reproducido) | Cita corrida una línea: `pagos/servicio/servicio.go:649` |
| B-027 | Sigue, discutible | RN-21 dice «ticket o cierre» |
| B-028 | Sigue | `slog.SetDefault` es global: las pruebas de `cmd/server` levantan varios servidores y se pisarían |
| B-029, B-030, B-032, B-034, B-035, B-039, B-042, B-043, B-052, B-053, B-071 | Siguen | B-032 suma una acción nueva a la auditoría. B-042 rompe la regla de redondeo de ofertas de CLAUDE.md |
| B-031 | Sigue | El ADR 0128 no pide consultar; el arreglo es más que S y suma un 409 |
| B-033 | Sigue en lo mirado | No se revisaron Point falso ni `make dev` |
| B-036 | Sigue | «No devolver el monto» rompe `components/ModalDeclaracion.svelte:436` |
| B-038 | **No es error** | Riesgo aceptado en el ADR 0052 |
| B-065 | Sigue | `shared/permisos/rutas.go:215` |
| B-070 | Dudoso | El «Guardar» único ya figura en `CHANGELOG.md:322`; lo que falta es la mención en «Sin publicar» |

---

## 3. Frontend

### Altos y medios

| ID | Estado | Evidencia de hoy | Matiz o corrección al informe |
| :-- | :-- | :-- | :-- |
| F-001 | Sigue | `components/ModalCobro.svelte:1164-1166` (botón) y `:1513-1517` (texto) | Igual que B-001 |
| F-002 | Sigue | Igual que B-002 | Recargar la página (única salida de F-006) borra las claves en memoria: F-002 y F-006 se potencian |
| F-003 | Sigue. No hay ADR ni propuesta que lo fije | `teclado/caja.ts:238-245` | La prueba `teclado/facturaC.test.ts:59` es anterior al cobro rediseñado. **El lienzo aprobado dibuja la `C` en el cobro** (`src/cobro.py:176`) |
| F-004 | Sigue | `lib/ultimaVenta.ts:35-36` | Los datos están a mano (`res.pagos`, `res.venta.cliente` en `stores/cobroCaja.svelte.ts:211-220`). Hay otra copia del texto en `lib/cobroQR.ts:557`. Hay que distinguir FIADO, no «sin efectivo» |
| F-005 | Sigue, también para Point y transferencia | `stores/cobroCaja.svelte.ts:352-370` | — |
| F-006 | Sigue. **Cita corrida: `lib/api.ts:88-93`** | Solo hay `signal` si el llamador lo pasa | **Un plazo que aborte el pedido cancela el trabajo del backend** (Go usa el contexto del pedido). Tiene que ser un plazo de pantalla: soltar la ventana y consultar, sin abortar |
| F-007 | Sigue | `views/FacturacionPendiente.svelte:370-378` | El texto está en el lienzo y lo fija `e2e/gestion-diseno-d.spec.ts` |
| F-008 | Sigue | `components/configuracion/CuitFicha.svelte:306-310` | `probadoEn` ya llega |
| F-009 | Sigue | `components/configuracion/guardado.svelte.ts:24` calcula `cambiado` y no lo anota | Un solo lugar para las secciones; Usuarios va aparte |
| F-010 | Sigue | `views/FacturacionPendiente.svelte:214-218`, `:502-533` | Hoy un Cajero sí puede reenviar con PIN (`shared/permisos/rutas.go:381-382`, ADR 0045). Decisión |
| F-011 | Sigue. **La causa es otra** | `views/Hoy.svelte` no instala el lector; tampoco `PanelControl` ni `Emparejar`. Las otras 13 vistas sí | El arreglo propuesto (tocar `PinEnVentana`) no lo cubre: sin lector instalado la guarda nunca reconoce la ráfaga. Hay que instalar el lector en Hoy. `VentanaConPin` tiene 7 usos en 4 archivos (el informe de UX dice 15: mal) |
| F-012 | Sigue | Sin `<form>` ni manejo de Enter | Lo más chico es un `<form>` en las dos ventanas |
| F-013 | Sigue | Igual que B-004 | — |
| F-014 | Sigue | Igual que B-023 | — |
| F-015 | Sigue (lectura) | `frontend/src-tauri/src/enlaces.rs:13-20` | — |
| F-016 | Sigue | Sección 7 | — |
| F-017 | Sigue | `frontend/e2e/servidor.sh:64` fuerza la llave prendida | — |
| F-018 | Sigue | Igual que B-024 | — |

### Bajos (muestreo: 8 de 35) y sospechas

- **Siguen:** F-019, F-021, F-024, F-025, F-031, F-036, F-046, F-047.
- **Sospecha confirmada por lectura:** `components/ModalAsignarCliente.svelte:204-211`. `Enter` y `Esc` dentro de la demora de la búsqueda asignan igual (N-11).
- **Sospecha descartada:** `components/ModalDevolucion.svelte:395` y `:463` no dibujan pesables (van por el campo de kilos, con coma).

---

## 4. Experiencia de uso

### Gravedad 4

| ID | Estado | Evidencia | Matiz |
| :-- | :-- | :-- | :-- |
| U-124 | Sigue. **Cita corrida: `components/productos/BloquePrecioProducto.svelte:277-292`** | Un efecto pensado para «al abrir la ficha» (`margenMirado`) se dispara cuando el costo pasa de vacío a tener algo, o sea con el primer dígito, y fija el margen una sola vez. Con costo 7 y precio $110 da 1471,4 %; pasa el tope de 1000 % y el guardado queda trabado | Pasa en productos que abren **sin costo**. El arreglo es chico: ese efecto solo al abrir |
| U-125 | Sigue. **Es el diseño aprobado, no un descuido** | `:129-135` escribe el precio. El encabezado del archivo lo describe: «se calcula solo… el precio se escribe arriba» (láminas P-Productos y P-Producto-nuevo) | RF-40 habla de calcular «al crear un producto»; para uno ya guardado no lo pide. Decisión del Dueño; cambiarlo es ◆ |

### Gravedad 3

| ID | Estado | Evidencia | Matiz |
| :-- | :-- | :-- | :-- |
| U-001 | Sigue. **Es diseño aprobado: falta ◆** | `components/caja/CajaAvisos.svelte:184` | El aviso de retiro **nunca** lo ve la cajera (solo Dueño verificado, `views/CajaPC.svelte:1279`). La banda de salud se aprobó dibujada con un Cajero (`docs/tareas/T-PC4-04/diseno.md`, decisiones 1 y 4) |
| U-007 | Sigue. Cita corrida: `components/productos/FormProducto.svelte:318` | Dibujado en `:676-678` | No es de lámina (el lienzo lo marca «agregado… descuido»). En la oferta el cartel lleva el botón «Imprimir cartel»: hay que reubicarlo. 33 aserciones en 10 specs |
| U-009 | Sigue. ◆ correcta | `views/Hoy.svelte:400-406` | De puesta en marcha son 4 ámbar, no 5; el certificado por vencer era dato de la base de prueba. Los avisos de tope en Hoy son del ADR 0112 |
| U-020 | **Decisión tomada: falta ◆** | `components/ModalCobro.svelte:1218-1219`, `:1457-1463` | RF-67 y la propuesta 0142 (aprobada el 26/12): «lo que falta se muestra en el mismo recuadro que el vuelto». El diseño aprobado dibuja el botón «Falta $…» |
| U-037 | Sigue. Falta ◆ para el chip de la caja | `components/IndicadorFacturacion.svelte:20` | El chip «1 sin facturar» está en el lienzo y en una decisión del Dueño. El resto de los textos, no |
| U-039 | Sigue. **Falta ◆** | `components/productos/CamposPanelProducto.svelte:347`; `components/mermas/ModalMermaBaja.svelte:274` | «Dar de baja» = desactivar es el patrón de toda la aplicación (proveedor, cliente, usuario, CUIT, cuenta). El raro es Mermas: conviene renombrar ese |
| U-041 | Sigue | `components/caja/CajaTicket.svelte:120`, `:249` | Arreglar en pantalla con `itemAjustadoId`. No cambiar la descripción del backend: la usa el ticket impreso |
| U-050 | Sigue | `lib/ultimaVenta.ts:43-47` | Conservar el formato de la lámina para efectivo solo |
| U-051 | Sigue | `lib/ultimaVenta.ts:35-36` | — |
| U-053 | Sigue | `views/CajaPC.svelte:1780`, `:1787` | El doble envío por corte ya está cubierto (propuesta 0137). Falta solo la confirmación |
| U-063 | **Decisión tomada y riesgo exagerado** | `views/CajaPC.svelte:919`; `components/EsperaQR.svelte:73` | ADR 0030 punto 7, 0034 y 0035: «el cajero cancela con `Esc`». En QR y Point el backend consulta después de cancelar; «el pago entra sin venta» **vale solo para transferencia** (N-13) |
| U-064 | Sigue, a propósito. Cita buena: `stores/cobroCaja.svelte.ts:157-161` | Comentario: «Al salir del cobro no queda nada anotado» | Se pierde lo tipeado, no plata. Gravedad real 2 |
| U-066 | Sigue en 3 de 4 | `components/productos/ListaProductos.svelte:331-341`; `components/ofertas/BuscarProductoOferta.svelte:82-87`; `components/compras/ModalElegirProducto.svelte:158-163` | En `Alt+W`, `Enter` ya elige el primero. Patrón para copiar: `components/mermas/ModalMermaBaja.svelte:134-141` |
| U-073 | Sigue. ◆ correcta | `components/ModalProductoRapido.svelte:295-345` | Además toca CP-13 del maestro («deja el foco en costo y precio») |
| U-080 | Sigue. Falta ◆ si se renombra | `views/Hoy.svelte:485` | «Ver el turno» es texto de la lámina I-Hoy. Que abra «Cómo va el turno» no la toca |
| U-081 | Sigue, confirmado entero | `views/CobrosRecibidos.svelte:427`; `components/configuracion/CuentaFicha.svelte:514-522` | El backend exige el rubro para facturar a mano y ya acepta guardarlo con la automática apagada: falta solo la pantalla |
| U-082 | Sigue | `backend/internal/backups/adaptadores/http/rutas.go:273-275` | Arreglar en la pantalla por el código `falta_frase`. La lámina fija otro texto |
| U-083 | **Falso en lo central** | `components/ModalDeclaracion.svelte:229-241` guarda conteo, nota y lotes; `stores/conteoCierre.ts`; fijado por `e2e/caja-cierre.spec.ts:298-330` (CP-45) | Lo cierto: el Z se cierra y hay que apretar `Z` otra vez. No guarda la previa a propósito (RN-22). Gravedad real 1–2 |
| U-088 | Sigue | `components/configuracion/PreciosStock.svelte:218-230` | Los tres niveles son el ADR 0071; falta solo la pista |
| U-094 | Sigue. **Falta ◆** | `components/productos/FormProducto.svelte:536` | «Completá el nombre y el precio para guardarlo.» es texto literal de la lámina |
| U-095 | Sigue | `components/ofertas/FichaOferta.svelte:575-579` | Título propuesto y «Hasta» con fecha son comportamiento nuevo, no arreglo |
| U-096 | Sigue | `components/ofertas/Simulador.svelte:43` | También falta el título, no solo «Hasta» |
| U-123 | Sigue. Cita corrida: `components/ModalCobro.svelte:1513-1530` | — | Igual que B-001. Esconder el botón toca K-Receptor |
| U-126 | Sigue | Misma causa que U-124 | Sale con U-124 y con la decisión de U-125 |
| U-137 | Sigue, **mucho más acotado** | Un renglón «seguro» sí entra cargado (`lib/boleta.ts:109`, `:252-258`; `e2e/compras-boleta.spec.ts:572-583`) | El evaluador vio solo «para revisar» por la base de prueba. Abrir vacío sin propuesta es decisión del plan de T-PC5-09. Queda: al elegirle producto a una línea no reconocida, no se arma con lo leído. No es S |

### Gravedad 2 (muestreo)

| ID | Estado | Nota |
| :-- | :-- | :-- |
| U-003, U-005, U-012, U-014, U-057, U-107 | Siguen | U-005: cita buena `views/CajaPC.svelte:1415-1417`. U-014: cita buena `components/productos/ListaProductos.svelte:279-283`. U-012 inflado y con ◆. U-057: ocultar la fila calla el «margen bajo» del ADR 0057. U-107: el backend guarda solo el importe |
| U-010 | Sigue | Es B-004 |
| U-065 | **Decisión tomada: falta ◆** | Propuesta 0141 (26/12): un monto que no alcanza «sigue avisando y no cobra» |
| U-077 | Evidencia confundida | El orden por acentos existe, pero «mar + Enter → Marta» fue por «deudores primero», que es decisión del Dueño |
| U-136 | **Decisión tomada** | RF-65: «Ya la pagué» por defecto (propuesta 0066, aprobada el 23/12) |
| U-038 | **Decisión tomada** | «Seña» en los tickets en espera: propuesta 0138, costumbre del Dueño |

---

## 5. Repetidos y contradicciones

### El mismo problema con dos o tres ID

| Problema | ID | Dónde se arregla |
| :-- | :-- | :-- |
| Receptor descartado bajo el tope | B-001, F-001, U-123 | Tanda 3 |
| Nota de Crédito parcial repetida | B-002, F-002 | Tanda 3 |
| Suites en rojo | B-003, F-016 | Tanda 1 |
| Aviso falso de «24 h» | B-004, F-013, U-010 | Tanda 3 |
| `factura_pedida` | B-023, F-014 | Tanda 3 |
| Elegir transferencia | B-024, F-018 | Tanda 5 |
| Tarjeta a mano sin lotes sin pruebas | B-019, F-017 | Tanda 1 |
| Compra por pack $2.999,88 | B-026, F-042 | Tanda 10 |
| Point vencido por texto | B-058, F-046 | Tanda 10 |
| 429 que bloquea el PIN | B-059, F-047 | Tanda 10 |
| Campos que faltan y botones que dan error | B-060, F-041 | Tanda 10 |
| Operación repetida sin aviso | B-061, F-048 | Tanda 10 |
| Rutas sin pantalla | B-108, F-040 | Tanda 9 |
| Baja de cuenta con cobro abierto | B-025 y nota de `INFORME_FRONTEND.md` 4.1 | Tanda 10 |
| Tecla `C` en el cobro | F-003, U-071 | Tanda 4 |
| Resumen de la última venta | F-004, F-020, U-050, U-051 | Tanda 4 |
| «Cobrar de nuevo» | F-005, U-091 | Tanda 4 |
| Pedidos sin plazo | F-006, U-060 | Tanda 4 |
| Textos de Facturas y del CUIT | F-007, F-008, F-024, U-150 | Tanda 3 |
| Configuración pierde lo cargado | F-009, U-059 | Tanda 8 |
| PIN dos veces al Cajero | F-010, U-120 | Tanda 3 |
| Lector como PIN | F-011, U-076 | Tanda 4 |
| Enter no confirma | F-012, U-070 | Tanda 8 |
| «Sin conexión» que queda | F-021, U-005 | Tanda 4 |
| Signo menos y formatos | F-028, U-045, U-152 | Tanda 10 |
| Dos «Ver» en Hoy | F-037, U-080 | Tanda 8 |
| Bloqueo del PIN | B-022 y `INFORME_FRONTEND.md` 6.1 | Tanda 7 |

### Contradicciones

- **Cantidad de pruebas en rojo.** El encabezado de `INFORME_BACKEND.md` y el final de la sección 6 de `INFORME_FRONTEND.md` dicen 14 en 9 paquetes; las tablas de suites, 28 en 10. Vale la corrida: sección 7.
- **Usos de `VentanaConPin`.** `INFORME_FRONTEND.md` dice 7; `INFORME_UX.md` dice 15. Son 7.
- **«Movimientos» (F-023).** El informe de frontend lo da como bajo; el de UX lo descarta. Queda descartado.
- **«Volver», «Cancelar» y «Cerrar».** El informe de frontend lo trae como decisión 9; el de UX lo descarta. Queda descartado mientras `Esc` cierre todas.
- **Gravedad de B-005 y B-006.** El detalle del agente dice Alto; el informe, Medio. Queda Medio.
- **U-027.** Ya resuelta en el informe: sacar «Se devuelve» solo cuando coincide.
- **Sin resolver, viene del informe:** si se ve el modo de ARCA con el certificado por vencer (F-026). Se mira en la aplicación al llegar.

---

## 6. Lo que le faltó a la auditoría

| ID | Qué | Evidencia | Comprobado | Va en |
| :-- | :-- | :-- | :-- | :-- |
| N-01 | El cobro dice «Se factura sola» aunque el CUIT no tenga certificado ni punto de venta. El informe lo anotó «de paso», sin ID | El texto lo decide solo la pantalla (`components/cobro/vistaCobro.ts:40-58`). El dato ya viaja (`pos/servicio/aptitud_cobro.go:95`) y `lib/aptitudApi.ts:11-21` no lo mapea | Lectura; visto en la verificación | Tanda 3 |
| N-02 | **Cobro de cuenta con transferencia que llega tarde: el Cierre Z lo puede facturar a Consumidor Final.** La espera dura hasta 12 h pero el control mira solo 3 minutos antes y 5 después. No da doble factura; la factura sale sin el nombre del cliente | `pagos/adaptadores/sqlite/cobros_recibidos.go:492`; `cmd/server/main.go:989` | Lectura. **Falta la prueba** | Tanda 3, con decisión |
| N-03 | Hoy, Panel de control y Emparejar no instalan el lector: cualquier campo recibe la ráfaga entera | 13 de 20 vistas llaman a `instalarLector` | Comprobado | Tanda 4 (es la causa de F-011) |
| N-04 | La pantalla arranca con «controlar lotes» prendido y el backend con apagado: si falla `/api/caja/features`, exige lote y cupón | `views/CajaPC.svelte:179`; `components/ModalCobroCC.svelte:216`; `lib/tramosCobro.ts:173` | Lectura | Tanda 4 |
| N-05 | «Hacer factura por esta venta» se ofrece solo en efectivo; el lienzo y el comentario del componente dicen efectivo y fiado | `components/ModalCobro.svelte:1024-1027` | Lectura | Tanda 4 |
| N-06 | **El instalador ejecuta el binario del paquete como root antes de pedir el PIN**, copia los scripts del paquete a `/opt/pos/scripts` y borra la release del mismo nombre antes del PIN | `scripts/actualizar.sh:177`, `:304`, `:191` | Lectura | Tanda 7, con B-021 |
| N-07 | Dos números para el mismo efectivo esperado: el del Z corta por hora y el de «ver efectivo» y el aviso de retiro no | `contabilidad/adaptadores/sqlite/clientes.go:825` | Lectura | Tanda 5, con B-008 |
| N-08 | «Facturar igual» un cobro con devolución **parcial** factura el monto entero | `pagos/servicio/facturacion_cobros.go:260` | Lectura. Falta la prueba | Tanda 3, con B-007 |
| N-09 | Tres avisos son ámbar en «Cómo está el sistema» y rojos en Hoy | `lib/hoyVista.ts:221`; `lib/saludVista.ts:14`, `:47` | Lectura | Tanda 8, con U-009 |
| N-10 | `UltimaRestauracion` recorre toda la auditoría una vez por cobro, dentro del Z | `pagos/adaptadores/sqlite/tickets_espera.go:93` | Lectura; sin medir | Tanda 6, con B-005 |
| N-11 | «Asignar cliente»: `Enter` y `Esc` seguidos asignan igual | `components/ModalAsignarCliente.svelte:204-211` | Lectura | Tanda 4 |
| N-12 | Una venta sin punto de venta recién alerta a las 24 h | `fiscal/servicio/contingencia.go:374-379` | Lectura | Tanda 3, con B-015 |
| N-13 | Cancelar la espera de una transferencia de venta no tiene la red de QR y Point: si llega después, entra como cobro sin venta | `stores/cobroCaja.svelte.ts:316-330` | Lectura | Tanda 4, con U-063 |
| N-14 | Un rubro elegido y después escondido igual se guarda | `components/configuracion/CuentaFicha.svelte:280` | Lectura | Tanda 8, con U-081 |
| N-15 | En una venta digital común la frase nunca dice «a nombre de …»: los CUIT se cargan solo al tocar `C` | `stores/ticket.svelte.ts:574` | Lectura | Tanda 10 |
| N-16 | Los triggers de ofertas de grupo son solo `AFTER UPDATE`: un alta futura que ponga el grupo directo dejaría el producto fuera | `backend/migrations/0128_oferta_grupo.sql:12`, `:22` | Lectura. Hoy no pasa | Tanda 10 |

**Descartado:** los mensajes de `/ws` a un Cajero no llevan costo, margen, comisión ni nombre del pagador (un solo punto de salida, `shared/tiemporeal/difusor.go:68`, revisados los 13 tipos).

**Fuera del código:** quedaron 12 procesos `pos-server-*` de la sesión de auditoría corriendo y la copia `/tmp/verif-36PC`. No los toqué.

---

## 7. Suites: línea de base de hoy

Corrida propia sobre el mismo árbol, con adaptadores falsos. La e2e y `-race` no se corrieron: van en la Tanda 1.

**Coincide exactamente con la corrida final de la auditoría.**

| Suite | Resultado de hoy |
| :-- | :-- |
| Go (`go test ./...`) | **Falla.** 28 pruebas en 10 paquetes; 82 paquetes pasan |
| Vitest | **Falla.** 3 de 6.833, en 2 archivos |
| `make lint` | No se repitió (pasaba en la auditoría) |
| `make test-e2e`, `make test-race` | No se corrieron: Tanda 1 |

| Paquete | Pruebas en rojo |
| :-- | :-- |
| `cmd/server` (14) | `TestRun_TextoIAOfertas`, `TestAPI_Asistente_CajeroYDuenoSinVerificar403`, `TestAPI_Asistente_ConFotoCajero403`, `TestRun_ClientesCC_HU07_RN22_Y_Reinicio`, `TestRun_FiadoDeshabilitadoPorConfig`, `TestRun_ImpresionModosConfig`, `TestRun_ConfiguracionAlInstanteYPersiste`, `TestRun_ImpresionYComercioAlInstante_RF47`, `TestCopiaAhora`, `TestCierreZ_FraseCargadaUnaVez`, `TestServidor_FuentesCodigos_SoloLoopback`, `TestLotesTarjeta_API`, `TestRecuperarCopiaDesdeLaPantalla`, `TestRN21_TablaCompletaPC1_19` |
| `shared/atajos` (3) | `TestPorDefecto_Catalogo`, `TestCatalogo_Seccion5`, `TestRutaTeclado_Forma` |
| `shared/flags` (3) | `TestCatalogo_RNF10`, `TestFeatures_StructCoincideCon105`, `TestFeaturesRepo` |
| `shared/usuarios` (2) | `TestHTTPUsuarios_AltaErrores`, `TestHTTPUsuarios_BajaYPIN` |
| `catalogo/adaptadores/http` (1) | `TestHTTP_FotoSugerida_ProductoGuardado_RF12` |
| `contabilidad/dominio` (1) | `TestValidarCobroVenta_TarjetaIntegradaYManual_RF06_RN12` |
| `hardware/dominio` (1) | `TestRenglonesOferta` |
| `ofertas/servicio` (1) | `TestEditarActivaBajoPiso` |
| `shared/configuracion` (1) | `TestAvisoRetiro_GuardarOtraLlaveNoLoPierde` |
| `migrations` (1) | `TestCatalogo_Columnas` |
| Vitest (3) | `FuentesCodigos.test.ts` (2) y `FormProducto.test.ts:132` (1) |

El encargo habla de 27 atrasadas más una sin explicar; son las 28. En la Tanda 1 se mira una por una: qué esperaba, qué espera ahora y qué ADR lo cambió. Si alguna resulta un error real, la prueba no se toca y se avisa.

**La prueba sin explicar** (`shared/configuracion/aviso_retiro_test.go:150`) **es una prueba atrasada por el ADR 0133**, no un error de plata. La prueba es anterior al commit que dejó al Dueño verificado después del primer PIN bueno. `Guardar` devuelve la huella de la vista de antes del PIN y la lectura siguiente ya es la completa; el código acepta esa huella parcial en el guardado siguiente (`shared/configuracion/servicio.go:271-277`) y el monto no se pierde. Qué vuelta de la prueba falla se dedujo por lectura: se aísla en la Tanda 1.

---

## 8. Plan de corrección ajustado

El orden es el pedido. Lo que cambia va en **negrita**.

**Tanda 1 — Suites en verde, sin cambiar el comportamiento.** Como estaba. Se suma: **`aviso_retiro` se actualiza como prueba atrasada**; **comprobar que la e2e de CP-45 (conteo del Z) pasa**; la prueba de B-019 va en `cmd/server` con el cableado real.

**Tanda 2 — Precios en la ficha.** U-124 y U-126: el efecto de `:277-292` solo al abrir la ficha. **U-125 espera la decisión 2** y, si cambia, va como propuesta (toca la lámina P-Productos).

**Tanda 3 — Facturas y cobros recibidos.** B-002/F-002 (**clave atada a factura y monto, guardada fuera de la memoria**), B-004/F-013, B-007 (**consulta en el pedido; ajuste del ADR 0114**) con N-08, B-015 con N-12, B-023/F-014 (**pedida o en cola**), F-007, F-008, B-014, **N-01** y **N-02**. B-001 según la decisión 1; F-010 según la decisión 3.

**Tanda 4 — Caja y cobro.** Resumen de la última venta (F-004, F-020), F-003 según la decisión 9, F-005 (también Point y transferencia), F-006 (**plazo de pantalla, sin abortar el pedido**), F-011 (**instalar el lector en Hoy: N-03**), «Sin conexión» que queda, retiro e ingreso sin confirmación, **N-04, N-05, N-11**. **Frenados hasta decidir:** `Esc` en la espera (U-063, decisión 10), `Esc` con partes anotadas (U-064), dos «Falta» y `Enter` parcial (U-020 y U-065, decisión 11).

**Tanda 5 — Backend, medios que quedan.** B-008 (**sin corte por hora, cierre = ahora**) con N-07, B-009, B-010, B-011, B-012, B-013, B-024 (**enmienda del ADR 0084 y propuesta para RN-21**).

**Tanda 6 — Rendimiento.** B-005 (**cambio en la consulta, sin migración**) con N-10, B-006 (**índice y filtro; el tope, según la decisión 12**), B-016 (**por tramos de días**), B-017 (**solo memoria; lo demás, decisión 13**), B-018 (**dos partes: condición del índice y un índice nuevo**).

**Tanda 7 — Seguridad.** B-021 con **N-06**, B-022 (**respetando el ADR 0052**), bajos de seguridad.

**Tanda 8 — Experiencia de uso.** Las cinco tandas de la sección 6 de `INFORME_UX.md`, con estos cambios:
- **Pasan a propuesta (◆ que faltaba):** U-001, U-020, U-037 (el chip), U-039, U-065, U-080 (si se renombra), U-094 (el texto), U-123, U-012.
- **No se hacen sin una propuesta al maestro:** U-136 (RF-65), U-063 (ADR 0030).
- **Bajan:** U-083 (queda como «volver a apretar `Z`», gravedad 1–2), U-064 (gravedad 2), U-137 (queda solo la línea no reconocida).
- **Ya decidido, no se toca:** «Seña» en los tickets en espera (U-038).

**Tanda 9 — Estructura** y **Tanda 10 — Bajos.** Como estaban. B-038 sale (no es error); B-070 se revisa al llegar.

---

## 9. Decisiones del Dueño

Las ocho del encargo y las que aparecieron en la revisión. El detalle, las opciones y la recomendación de cada una están en `AVANCE.md`, sección «Decisiones del Dueño».
