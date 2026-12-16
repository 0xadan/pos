# Pantallas pendientes (modo «backend primero»)

Cada tarea que cierra su backend en modo `backend` (`.agents/ORQUESTADOR.md` §12) deja acá lo que falta en pantalla. Es la entrada para el diseño en Claude Design y, después, para `dev-frontend`. El contrato de cada ruta está en `docs/tareas/<ID>/02-plan.md` → «Contrato de la API».

**Primero el diseño, después el código** (§12.3): cada pantalla se dibuja en estilo Mostrador (`modo: diseno`), el Dueño la aprueba o pide cambios con `/pos:disenar`, y recién entonces se programa (`modo: frontend`). El estado del diseño está en la fila `Diseño` del `ESTADO.md` de cada tarea.

Una entrada por tarea, siempre con este formato (se agregan al final; dos carriles a la vez no chocan):

```
## <ID> — <título>
- Pantalla o sección: dónde va (pantalla nueva, sección de una existente, modal de la caja).
- Rutas: `MÉTODO /api/...` que usa.
- Teclas: atajos nuevos para `config/atajos.json` y la ayuda `H` (o «ninguna»).
- Falta probar en pantalla: escenarios `@PC-n` y CP que necesitan Vitest o Playwright.
- Notas para el diseño: estados (vacío, sin red, error), textos, lo que el Dueño ve.
```

- Cambio de diseño aprobado por el Dueño (2026-12-15): el modal de PIN (`components/configuracion/ModalPIN.svelte` y sus usos, `motivo: { para, que }`) pasa a una sola línea con mayúscula («Descuento al ticket», «Datos del cliente»); se saca el «Para…». Se aplica en todas las pantallas al programar en `modo: frontend` (guía Mostrador §3.7).

## T-PC4-03 — Backup a Google Drive
- Pantalla o sección: sección «Backup en Google Drive» dentro de Configuración (`components/configuracion/BackupDrive.svelte`, montada en `views/Configuracion.svelte`).
- Rutas: `GET /api/backups`, `POST /api/backups/{id}/reintentar`, `GET /api/backups/drive`, `POST /api/backups/drive/conectar`, `POST /api/backups/drive/conectar/cancelar`, `POST /api/backups/drive/desconectar`.
- Teclas: ninguna.
- Falta probar en pantalla: escenario `@PC-4` «Backup del Cierre Z en Drive» y CP-19, con Playwright `configuracion-backup-drive.spec.ts` (`POS_DRIVE=falso`): conectar con PIN, ver el código y la URL, «Conectada», Z con frase y backup «Subido», Z sin red y backup «Pendiente».
- Notas para el diseño: estados Desconectada, Esperando autorización (código grande y URL), Conectada, y error; cada backup con su estado (Pendiente, Subiendo, Subido, Falló) y el botón Reintentar. Conectar y desconectar piden PIN.

## T-PC4-02 — Usuarios Cajero, roles y cambio de operador
- Pantalla o sección: modal «Cambiar operador» (tecla U) en la caja; indicador del operador activo (nombre, rol y «Dueño verificado»); sección «Usuarios» en Configuración (alta, baja y cambio de PIN de Cajeros).
- Rutas: `GET/POST /api/operador`, `POST /api/operador/salir` (botón «Salir» del Dueño), `GET/POST /api/usuarios`, `POST /api/usuarios/{id}/baja`, `POST /api/usuarios/{id}/pin`; `pin` opcional en `/api/clientes/{id}/pagos` y `/api/caja/ticket/cobrar`.
- Teclas: habilitar `cambiar_usuario` = `U` en `config/atajos.json` y en la ayuda `H`.
- Falta probar en pantalla: HU-03 @PC-4 «Cambiar operador sin perder el ticket» (U, PIN y después Q) y «Acción sensible bloqueada para Cajero» (modal de PIN en D, G y anulación); CP-20; que con el Dueño verificado no aparezca el modal de PIN; el mensaje de bloqueo con la espera.
- Notas para el diseño: ocultar a los Cajeros los menús vedados (Compras, Fiscal, Importar, Aumento, historial); el formulario de producto del Cajero no manda costo ni margen (el alta rápida manda costo 0 o nada); estados de error 403, 429 y pin_requerido; el selector de usuario muestra «bloqueado hasta HH:MM».
## T-PC4-04 — Resumen diario y avisos de salud
- Pantalla o sección: banda de avisos en la caja (al abrir el turno), lista de avisos en la previa y el resultado del Cierre Z, botón «Enviar resumen» tras el Z y en la lista de cierres (F6).
- Rutas: `GET /api/salud/avisos`, `POST /api/caja/turno/cierre-z/previa` y `POST /api/caja/turno/cierre-z` (campo `avisos`), `GET /api/caja/cierres/{id}/resumen-diario`.
- Teclas: ninguna.
- Falta probar en pantalla: `@PC-4` HU-19 «Aviso de backup fallido» y «Resumen diario por WhatsApp» (Playwright, `POS_DRIVE=falso`).
- Notas para el diseño: dos niveles (advertencia, grave); sin avisos no se muestra nada; el resumen se abre en `wa.me` sin teléfono y se puede copiar el texto. Contrato completo en `docs/tareas/T-PC4-04/02-plan.md`. El 404 de un cierre que no existe o sigue abierto usa el código `no_existe`.
- Corrección del backend pedida por el Dueño (2026-12-15, al aprobar el diseño), antes de programar esta pantalla: textos de `contabilidad/dominio/salud.go` con punto final y sin jerga — «Hay 3 facturas trabadas hace más de 24 h.» (hoy «comprobantes sin CAE»), «Falta cargar la frase del backup.» (hoy «El último backup no se hizo: faltó la frase del Dueño», obsoleto con ADR 0063; ver si T-PC6-14 ya lo cambió); en el resumen diario, CUIT con guiones y la diferencia como «Faltan $300» / «Sobran $150». La caja no muestra en la banda el aviso `PENDIENTE_CAE` (ya está el chip «N sin facturar»); el Cierre Z sí.

## T-PC4-05 — Informe de aperturas de cajón y anulaciones
- Pantalla o sección: «Informe de control» dentro de Informes (junto al informe de ventas), con el mismo selector de período.
- Rutas: `GET /api/informes/control?desde&hasta`, `GET /api/informes/control.csv?desde&hasta`.
- Teclas: ninguna.
- Falta probar en pantalla: escenario `@PC-4` «Informe de aperturas de cajón y anulaciones» (HU-19) con Playwright: 3 aperturas sin venta y 2 anulaciones en la semana, cada evento con fecha, usuario, autorizante y motivo; bajar el CSV.
- Notas para el diseño: resumen arriba (cajones, anulaciones, descuentos, importes) y total por usuario; tabla de eventos con tipo, fecha y hora, usuario, autorizante, motivo y importe; estado vacío «Sin eventos en el período». El motivo puede venir vacío (cajón y descuento): mostrar «—».

## T-PC4-08 — Notas para el turno siguiente
- Pantalla o sección: aviso al abrir el turno (no bloquea; con el aviso a la vista el lector y el cobro siguen andando), con un botón «Hecha» por nota; alta de notas (campo de hasta 200 caracteres) y lista de notas hechas.
- Rutas: `GET /api/notas-turno?estado=pendientes|hechas|todas`, `POST /api/notas-turno`, `POST /api/notas-turno/{id}/hecha`; `POST /api/caja/turno/apertura` trae `notas_pendientes`.
- Teclas: ninguna.
- Falta probar en pantalla: `@PC-4` HU-06 «Nota para el turno siguiente» y CP-72 (Playwright): nota «Controlar vencimiento de lácteos», abrir el turno con `F`, ver el aviso, escanear y cobrar con el aviso a la vista, marcarla hecha y que no vuelva.
- Notas para el diseño: contador de pendientes; cada nota con quién y cuándo la dejó; las hechas muestran quién y cuándo. Contrato completo en `docs/tareas/T-PC4-08/02-plan.md`.

## T-PC4-07 — Antigüedad del fiado y saldo vencido
- Pantalla o sección: lista de deudores de clientes (columnas por tramo y marca «Vencido»), aviso al asignar con `W` (`ModalAsignarCliente`), campo «Plazo de pago (días)» en la ficha del cliente y etiqueta de `fiado_plazo_dias` en `Flags.svelte`.
- Rutas: `GET /api/clientes?q=` y `GET /api/clientes/{id}` (campos `plazo_dias`, `plazo_efectivo_dias`, `antiguedad`), `GET /api/clientes/deudores?min_dias&orden=saldo|antiguedad`, `POST`/`PUT /api/clientes` (`plazo_dias`), `PUT /api/configuracion/flags` (`fiado_plazo_dias`).
- Teclas: ninguna.
- Falta probar en pantalla: `@PC-4` HU-07 «Lista de deudores con saldo vencido» y «Aviso al asignar con W» (no bloquea, sin sonido de error), CP-63 (texto del `wa.me` «… tiene $X vencidos»; botón deshabilitado sin teléfono; nunca envía solo).
- Notas para el diseño: tramos 0–30, 31–60 y más de 60; «Vencido» = `vencido_centavos > 0`; `ModalCobroCC` (`Alt+W`) no cambia y conserva el orden por saldo. Contrato completo en `docs/tareas/T-PC4-07/02-plan.md`. `dias_deuda` de cada deudor es desde el último movimiento; `min_dias` y `orden=antiguedad` usan `antiguedad.dias_deuda_mas_vieja`.

## T-PC5-04 — Fotos de productos
- Pantalla o sección: ficha del producto (Gestión de productos) con miniatura, «Subir foto» (`.jpg,.png`), «Sacar con la webcam» (`getUserMedia` → canvas → `toBlob('image/jpeg')` → misma subida), «Quitar fondo» (espera de hasta 45 s y aviso de que la foto se manda a Google; deshabilitado mientras espera o si ya no tiene fondo), «Quitar foto» y vista antes/después; foto opcional en los botones de pesables del panel de caja (RF-63).
- Rutas: `POST /api/productos/{id}/foto` (cuerpo binario), `GET /api/productos/{id}/foto`, `DELETE /api/productos/{id}/foto`, `POST /api/productos/{id}/foto/quitar-fondo`; `foto_url` en el producto y en cada botón de `GET /api/caja/panel`.
- Teclas: ninguna.
- Falta probar en pantalla: subir desde archivo y desde webcam y ver el resultado con el fondo quitado (adaptador falso, `POS_LLM=falso`); mensajes de error del contrato.
- Notas para el diseño: contrato y mensajes exactos en `docs/tareas/T-PC5-04/02-plan.md`; sin foto, el botón queda como hoy.


## T-PC5-01 — Ofertas en caja
- Pantalla o sección: ABM de ofertas del Dueño (lista con «vigente», «costo estimado» y «bajo el piso»; formulario por tipo con simulador en vivo vía `/simular`; forzar bajo el piso con PIN) y aviso de alertas de piso (CP-60). En la caja: tarjeta de venta cruzada no bloqueante (una a la vez, sin sonido, oculta con el cobro abierto), con «Agregar» (pesable → recuadro con la cantidad sugerida); no volver a mostrar una tarjeta cerrada; línea de oferta y su ajuste en el ticket. Tecla de acceso y ayuda `H` (`config-atajos`) se definen con la pantalla.
- Rutas: `GET /api/ofertas?estado=`, `GET /api/ofertas/{id}`, `POST /api/ofertas`, `PUT /api/ofertas/{id}`, `POST /api/ofertas/{id}/activar`, `POST /api/ofertas/{id}/finalizar`, `POST /api/ofertas/simular`, `GET /api/ofertas/alertas`; caja: `GET /api/caja/ofertas/aviso`, `POST /api/caja/ofertas/aviso/mostrado` y `POST /api/caja/ofertas/aviso/aceptado` (ambos con `{oferta_id}`; responden `{aviso_id}`). Contrato completo en `docs/tareas/T-PC5-01/02-plan.md` → «Contrato de la API».
- Teclas: ninguna en esta tarea (la tecla de acceso se define con la pantalla).
- Mensajes que hay que mostrar tal cual:
  - 409 `oferta_incompleta` (devolución parcial de una oferta, AD-2): «Ese producto entró en la oferta "<título>": devolvé todo lo de esa oferta junto y volvé a cobrar lo que el cliente se queda.»
  - Neto ≤ 0 al escanear (la operación se rechaza y el ticket no cambia; bloquea el escaneo siguiente de ese producto): «Ese producto tiene un descuento que, con la oferta, lo deja en $0 o menos: sacá el descuento primero.»
  - 409 `bajo_piso`: «La oferta queda por debajo del margen mínimo (15 %). El descuento máximo seguro es $420.» (PRECIO/CANTIDAD/COMBO: «El precio mínimo seguro es $X.»). 409 `pin_requerido`: «Ingresá el PIN del Dueño para guardar la oferta bajo el margen mínimo.»
  - 409 `oferta_solapada`: «<producto> ya está en la oferta "<título>" en esas fechas. Terminala o cambiá las fechas.»; 409 `oferta_con_ventas`: «Esa oferta ya tuvo ventas: terminala y creá una nueva.»; 409 `oferta_finalizada`: «Esa oferta ya terminó: no se puede editar.»
  - 409 `aviso_no_corresponde`: «Ese aviso ya no corresponde.»; 404 `sin_ticket`: «No hay un ticket abierto.»
- Falta probar en pantalla: `@PC-5` HU-11 «La oferta se aplica en caja», «Venta cruzada con piso de margen» y «No se guarda una oferta por debajo del piso»; CP-26, CP-59 y CP-61 (Playwright).
- Notas para el diseño: estados de la oferta (borrador, activa, vigente o vencida, finalizada); el simulador muestra margen en $ y %, costo real o estimado y «ventas extra cada 100»; la tarjeta de cruzada se cierra y no vuelve; «costo estimado» y «bajo el piso» como marcas visibles en la lista; las ofertas con ventas solo dejan editar título y fin de vigencia (el formulario lo explica).
## T-PC5-05 — Visor cliente
- Pantalla o sección: pantalla nueva `/visor-cliente` (`views/VisorCliente.svelte`), segunda pantalla de solo lectura, sin teclado ni controles; usa la sesión del navegador de la caja (misma cookie).
- Rutas: `GET /api/visor/ticket` (estado inicial y al reconectar; 404 `visor_apagado` con el flag apagado) y mensaje WS `ticket_visor` `{estado: vacio|en_curso|esperando_pago, items[{descripcion, cantidad_milesimas, precio_unitario_centavos, importe_centavos}], total_centavos, cobro_qr: {venta_id, monto_centavos, estado, vence_en} | null}`; `cobro_visor` (T-PC2-04) sigue cambiando el estado del QR.
- Teclas: ninguna.
- Falta probar en pantalla: HU-13 @PC-5 «QR en segunda pantalla» y CP-16 (Playwright con dos páginas: cobrar con `3` QR y ver ítems, total y «Escaneá el QR de la caja»).
- Notas para el diseño: estados vacío («¡Bienvenido!»), en curso (lista y total grande), esperando pago con QR (aviso «Escaneá el QR de la caja» y monto), sin conexión (reconectar y pedir el estado). El texto del aviso lo pone el frontend. Pendiente (decisión conservadora, sin ampliar alcance): emparejar un dispositivo tipo VISOR con token propio (RNF-04) no se hizo; hoy el visor usa la sesión de «Caja PC».
- **Diseño aprobado (Dueño, 2026-12-16):** sin nombre del comercio en «¡Bienvenido!»; «¡Gracias!» 5 s y aviso «Sin conexión» recién a los 5 s sin WebSocket; pesable deducido por la fracción (1,000 kg justo se ve como unidad). **Corrección de backend antes de programar:** `ticket_visor` suma los ajustes del ticket (descuento o recargo, con su importe) para mostrar «Descuento −$500» arriba del total; sin eso la suma de las filas no da el total.

## T-PC5-09 — Leer boleta y alertas de costo
- Pantalla o sección: Compras → «Leer boleta» (subir foto + proveedor, revisión, confirmar) y alertas de costo en la compra manual.
- Rutas: `POST /api/compras/boleta/leer?proveedor_id=N` (cuerpo crudo JPEG/PNG) → `{boleta_token, proveedor_id, lineas[], descartadas, ya_cargada, lecturas_restantes_hoy}`; `POST /api/compras/boleta/confirmar` → compra con `origen:"BOLETA_IA"`, `alertas_costo[]`, `aviso_foto`; `POST /api/compras` suma `alertas_costo[]`; `POST /api/compras/revisar-costos` (vista previa); ofertas bajo piso por `GET /api/ofertas/alertas`. Contrato completo en `docs/tareas/T-PC5-09/02-plan.md`.
- Teclas: ninguna (la tecla de acceso se define con la pantalla).
- Mensajes tal cual: 400 `boleta_invalida` «Esa imagen no se puede leer. Subí una foto JPG o PNG.»; 413 `boleta_muy_grande` «La foto es muy pesada (hasta 10 MB).»; 409 `ia_desactivada` «La IA está desactivada. Cargá la compra a mano.»; 409 `ia_sin_clave` «Falta cargar la clave de la IA.»; 409 `leyendo_boleta` «Ya se está leyendo una boleta. Esperá que termine.»; 429 `tope_lecturas` «Llegaste al tope de lecturas de hoy. Cargá la compra a mano.»; 503 `ia_no_disponible` «No se pudo conectar con la IA. Probá más tarde o cargala a mano.»; 404 `boleta_no_existe` «Esa boleta no existe. Leela de nuevo.»; 410 `boleta_vencida` «Pasaron más de 24 horas desde que leíste la boleta. Leela de nuevo.»; 409 `boleta_ya_cargada` «Esa boleta ya se cargó como compra.»; 409 `boleta_repetida` «Esa misma foto ya se cargó como compra. Confirmá si es otra compra.»; 400 «Ese producto está dos veces. Sumá las cantidades en una línea.»; `aviso_foto` «La compra quedó guardada, pero la foto no se pudo archivar.»
- Falta probar en pantalla: CP-17 (dudosas en amarillo), HU-20 «Subió 15 %», HU-12 márgenes, CP-60 aviso de ofertas bajo piso (Playwright).
- Notas para el diseño: dudosas en amarillo y sin tildar; `tildable:false` bloqueado con su motivo; el texto leído al lado del número convertido; elegir candidato; editar cantidad/costo/pack; aviso «ya cargada»; chip «Subió X %», variación grande, margen bajo y precio sugerido (botón a la ruta de precio existente); lecturas restantes hoy.
- **Diseño aprobado (Dueño, 2026-12-16). Corrección de backend antes de programar:** cada revisión de costo suma la variación con signo en puntos básicos (hoy `suba_pb` es `null` en las bajadas), para mostrar «Bajó 22%» sin calcular porcentajes en la pantalla.
## T-PC5-07 — Mermas y consumo interno
- Pantalla o sección: sección «Mermas y consumo» del Dueño (analítica): formulario «Dar de baja» (buscar producto, tipo, cantidad, motivo) y listado por período con totales.
- Rutas: `POST /api/mermas`, `GET /api/mermas?desde=&hasta=`. Solo Dueño (vedadas al Cajero). Contrato y mensajes exactos en `docs/tareas/T-PC5-07/02-plan.md`.
- Teclas: ninguna.
- Falta probar en pantalla: CP-15 (parte de merma): dar de baja y ver el costo en el resumen del período.
- Notas para el diseño: período por defecto = mes en curso; aviso «costo estimado» cuando `costo_estimado`; cantidad entera para productos por unidad y en kg/g para pesables; estados vacío y error.
- **Diseño aprobado (Dueño, 2026-12-16). Corrección de backend antes de programar:** `GET /api/mermas` suma `pesable` en cada fila de `mermas` y de `por_producto`, para mostrar «2» o «2,000 kg» sin adivinar.
## T-PC5-11 — Sinónimos de búsqueda
- Pantalla o sección: «Sinónimos de búsqueda» en Configuración o Productos (solo Dueño): lista con término, equivalente o categoría, sentido (↔ / →) y activo; alta de palabra («cloro» ↔ «lavandina», un solo sentido o ambos) y de categoría («fiambre» → Fiambrería); botón para activar y desactivar. La búsqueda de la caja no cambia de pantalla: los resultados llegan mejor ordenados.
- Rutas: `GET /api/sinonimos?solo_activos=`, `POST /api/sinonimos` (`termino`, `tipo` PALABRA|CATEGORIA, `equivalente`, `categoria_id`, `ambos_sentidos`; todos obligatorios, los que no aplican en `null`/`false`), `POST /api/sinonimos/{id}/activar` y `/desactivar`. Errores: 400 `datos_invalidos` (una sola palabra por lado), 409 `sinonimo_repetido`, 409 `padre_inactivo` (categoría dada de baja), 404 `no_existe`. `PUT /api/configuracion/flags` acepta `busqueda` (`tolerante`, `dias_mas_vendidos` de 1 a 365; aplica al reiniciar) y `Flags.svelte` necesita su etiqueta.
- Teclas: ninguna.
- Falta probar en pantalla: `@PC-5` HU-01 «Búsqueda con un error de tipeo» (`M` + «yerva playadito» en menos de 300 ms desde la última tecla) y «Búsqueda por sinónimo» (cargar «cloro» ↔ «lavandina», `M` + «cloro»), CP-64 y CP-65.
- Notas para el diseño: los sinónimos se editan solo creando y activando o desactivando (sin PUT); la palabra se guarda sin tildes ni mayúsculas. Contrato en `docs/tareas/T-PC5-11/02-plan.md`.
- **Diseño aprobado (Dueño, 2026-12-16). Corrección de backend antes de programar:** mensajes «Va una sola palabra.» (`datos_invalidos`), «Esa categoría está dada de baja.» (`padre_inactivo`) y «Esa categoría ya no existe.» (`no_existe`).
## T-PC5-08 — Conciliación del mes y paquete para el contador
- Pantalla o sección: «Conciliación del mes» (Dueño): selector de mes y de CUIT («Todos»); por CUIT, facturado (facturas − NC), «C» a pedido aparte, cobrado digital y avance del tope anual (con la aclaración de qué mide); lista de inconsistencias con su acción sugerida (botones que abren la pantalla que ya existe: Alt+T comprobantes, contingencia, cobros recibidos, devoluciones); «facturado en otro mes», NC y devoluciones del mes; hora de la última consulta de cada cuenta; botones «Descargar CSV» (un CUIT) y «Descargar paquete del mes».
- Rutas: `GET /api/fiscal/conciliacion?mes=AAAA-MM[&cuit=]`, `GET /api/fiscal/exportacion/comprobantes?mes=&cuit=` (CSV), `GET /api/fiscal/exportacion/paquete?mes=[&cuit=]` (ZIP). Contrato en `docs/tareas/T-PC5-08/02-plan.md`.
- Teclas: ninguna en esta tarea.
- Mensajes: 400 `datos_invalidos` («Elegí un mes con la forma AAAA-MM (por ejemplo 2026-11).», «Elegí un CUIT.»). Los textos de cada tipo de inconsistencia los pone el frontend a partir de `tipo` (`sin_comprobante`, `pendiente_vencido`, `rechazado`, `descartado`, `cobro_sin_factura`, `monto_distinto`, `devolucion_sin_nc`); `detalle` trae una frase corta de respaldo.
- Falta probar en pantalla: HU-12 `@PC-5` (conciliación), CP-68 y CP-69 (Playwright: ver las cinco inconsistencias y descargar el paquete).
- Notas para el diseño: la pantalla nunca ejecuta nada; las acciones solo navegan. El resumen y la pantalla muestran los mismos totales.
- Cambio de H15 (CIERRE-PC-5): en `devoluciones[]`, `facturada` dice si algún medio **devuelto** tenía factura con CAE y `cuit` es el menor CUIT de esos medios; con filtro por CUIT, una devolución de dos medios sale en los dos. `devolucion_sin_nc` puede venir dos veces para la misma devolución (una por medio, cada una con su CUIT y su monto).
- Cambio de H16 (CIERRE-PC-5): `rechazado` y `pendiente_vencido` también pueden venir de una **Nota de Crédito** trabada (sin pago): `comprobante_id` es la NC, `devolucion_id` o `cobro_recibido_id` dicen qué anula, `monto_centavos` y `monto_comprobante_centavos` son los de la NC y `pantalla` es `contingencia`. Esas vienen con el campo nuevo `nota_credito: true` (se omite en las demás): el texto de la pantalla habla de «Nota de Crédito» en vez de «comprobante».
- **Diseño aprobado (Dueño, 2026-12-16). Corrección de backend antes de programar:** en `devoluciones[]`, el estado de la Nota de Crédito (con CAE, en trámite, rechazada) y no solo la cantidad, para no mostrar «✓ Con Nota de Crédito» con una NC trabada. En pantalla, «Pedidas con C» pasa a «Facturado con C».

## T-PC5-06 — Ranking, rentabilidad neta y mapa de productos
- Pantalla o sección: «Rentabilidad» en Informes (Dueño): selector de período, ranking por producto y por rubro con ganancia, comisión y neta, marcas «real» o «estimada» (`ganancia_tipo`, `comision_tipo`), totales, comisiones aparte (cuenta corriente, cobros recibidos, ventas sin productos) y avisos de cuentas sin comisión; «Mapa de productos» (30 o 60 días) con los cuatro grupos; y en Configuración › Cuentas de cobro, «Comisiones» por medio y cuotas con historial y alta con PIN.
- Rutas: `GET /api/informes/rentabilidad?desde=&hasta=`, `GET /api/informes/mapa-productos?dias=30|60`, `GET` y `POST /api/cuentas-cobro/{id}/comisiones`. Contrato en `docs/tareas/T-PC5-06/02-plan.md`. Todas son del Dueño.
- Teclas: ninguna.
- Mensajes: 400 `datos_invalidos` («Elegí 30 o 60 días.», «Esa fecha no es válida.», «Elegí un período de hasta un año.», los de la comisión del plan), 409 `cuenta_inactiva`, `pin_requerido`; los textos de los avisos vienen en `avisos[].mensaje`.
- Falta probar en pantalla: HU-12 `@PC-5` «La rentabilidad neta descuenta la comisión» y «Mapa de productos»; CP-66 y CP-67.
- Notas para el diseño: la categoría `SIN_CLASIFICAR` no se lista salvo que el producto haya vendido; `capital_parado` no existe todavía (lo suma T-PC6-04).
- **Diseño aprobado (Dueño, 2026-12-16). Corrección de backend antes de programar:** el error de la comisión fuera de rango dice «La comisión va de 0 % a 100 %.» (hoy habla de puntos básicos). La píldora «Este mes» se suma al componente de período compartido.


## T-PC5-10 — Asistente IA de consultas
- Pantalla o sección: botón «Asistente» en el menú (solo para el Dueño) que abre un modal con la conversación, el campo de consulta y el botón Cancelar; cada respuesta muestra una tabla «Datos usados» por paso (herramienta, argumentos, estado, filas y resultado); historial de conversaciones con «Cargar más» (`antes_de_id`) y cupo restante. Sección 11 del documento maestro (inventario de pantallas) y ADR 0028.
- Rutas: `GET /api/asistente/estado`, `POST /api/asistente/mensajes`, `POST /api/asistente/cancelar`, `GET /api/asistente/conversaciones?antes_de_id=&limite=20`, `GET /api/asistente/conversaciones/{id}`. Contrato completo en `docs/tareas/T-PC5-10/02-plan.md` → «Contrato de la API» (con los ajustes de la ronda 1: no hay `envia_costos` en `GET /estado`).
- Teclas: ninguna en esta tarea (el botón va en el menú; si el Dueño quiere una tecla, se define con la pantalla). En el modal, el lector se ignora con sonido de error (RN-15).
- Falta probar en pantalla: `@PC-5` HU-23 «Consulta de más vendidos» (la respuesta coincide con el ranking de 7 días y muestra el pedido con su función) y «El asistente no cambia precios» («subí 10% el aceite» → responde que no puede; ningún precio cambia); CP-55 (aviso «No me pude conectar con la IA. Revisá internet; la caja sigue funcionando igual.», con Playwright y `POS_LLM=falso` que corta la conexión). Con el falso, la respuesta sale del resultado.
- Notas para el diseño: estados vacío (primera consulta, con ejemplos de preguntas), en curso (con botón Cancelar y mensaje «El asistente está respondiendo…»), cupo agotado (`cupo_agotado`: «Llegaste al tope de N consultas de hoy. Mañana se renueva.»), desactivado (`asistente_desactivado`: enlace a Configuración), IA sin clave (`ia_sin_clave`) y sin conexión (`respuesta.estado = SIN_CONEXION`, mismo texto de arriba). Estados de la respuesta: `RESPONDIDO`, `CORTADO_PASOS` (más de 6 pasos), `CORTADO_TIEMPO` (más de 90 s), `CANCELADO`, `CLAVE_RECHAZADA`, `RESPUESTA_INVALIDA`; los textos exactos están en el plan. Los importes vienen ya formateados: mostrarlos tal cual. Un 400 `datos_invalidos` por número de documento o teléfono muestra «No escribas números de documento ni teléfonos en la consulta.». Solo lo ve el Dueño: un Cajero no tiene el botón y, si llega, recibe 403 `sin_permiso`.
- **Diseño aprobado (Dueño, 2026-12-16). Correcciones de backend antes de programar:** la instrucción del sistema pide respuesta en texto plano (sin Markdown); el adaptador falso (`POS_LLM=falso`) arma una frase legible en vez de «Esto encontré: {…}».
## T-PC5-12 — Combos sugeridos y resultado de ofertas
- Pantalla o sección: «Combos sugeridos» dentro de Ofertas (Dueño): lista de sugerencias con productos, tickets, frecuencia, descuento máximo seguro y propuesto, marca de costo real o estimado y botón «Crear borrador»; y panel «Resultado» en cada oferta.
- Rutas: `GET /api/ofertas/sugerencias`, `POST /api/ofertas/sugerencias/aceptar` (`{disparadores, complemento_id}`; 201 con la oferta en BORRADOR), `GET /api/ofertas/{id}/resultado`. Contrato en `docs/tareas/T-PC5-12/02-plan.md`. Todas son del Dueño (403 `sin_permiso` para el Cajero); ninguna pide PIN.
- Teclas: ninguna.
- Mensajes: 409 `sugerencia_ya_aceptada`, `oferta_solapada`, `oferta_sin_resultado` («Esa oferta todavía es un borrador: no tiene resultado.») y los demás del plan.
- Falta probar en pantalla: HU-11 `@PC-5` «Combo sugerido desde las ventas» y CP-61 (Playwright: ver la sugerencia 120/35, crear el borrador y ver que la caja no cambia hasta activarlo).
- Notas para el diseño: mostrar el resultado como «real» solo cuando `final` es verdadero (antes, «parcial»); marcas visibles «costo estimado» y «bajo el piso» (`conjunto.cumple_piso`); sugerencia solapada (`solapa_con_oferta_id`) no aceptable.


## T-PC5-03 — Carteles de ofertas (A4/PDF y Epson 80 mm)
- Pantalla o sección: botón «Cartel» en cada oferta de la pantalla de Ofertas (lista y detalle), solo para el Dueño.
- Rutas: `GET /api/ofertas/{id}/cartel.pdf` (abre el PDF inline para ver e imprimir). Contrato en `docs/tareas/T-PC5-03/02-plan.md` → «Contrato de la API».
- Teclas: ninguna (si el Dueño quiere una, se define con la pantalla en `config/atajos.json`).
- Falta probar en pantalla: aceptación de RF-16 (sin escenario ni CP propio; Playwright: abrir el cartel de una oferta desde la lista y ver que la respuesta es `application/pdf`). En Tauri, verificar si el webview muestra el PDF o hay que abrirlo con el visor del sistema.
- Notas para el diseño: el cartel sale para cualquier estado (borrador, activa, terminada), así que el botón va siempre habilitado. Estados: cargando, error (`no_existe`: «Esa oferta no existe.»; `error_interno`: «Algo falló. Probá de nuevo.») y sin comercio (el cartel sale sin encabezado). El texto del cartel no se puede editar desde la pantalla.
- **Antes de programar (decisión del Dueño, 2026-12-16):** esta pantalla espera a T-PC6-18 (propuesta 0043, ADR 0068): carteles con los modelos del Dueño en Epson 80 mm (vertical, horizontal, tira) y A4 (1, 2 o 4 por hoja), datos del cartel calculados en el backend (`GET /api/ofertas/{id}/cartel`), molde dibujado en la pantalla y salida como imagen por la cola de la Epson o en PDF. Reemplaza el PDF de texto de ADR 0061. Análisis: `docs/tareas/T-PC5-03/carteles-analisis.md`.
## T-PC5-02 — Diseñador de imagen
- Pantalla o sección: «Publicar» dentro de Ofertas (solo Dueño): selector de formato Posteo 1080×1350 / Estado 1080×1920 (RF-73) y de plantilla (oferta única, combo, grilla, fin de semana), vista previa en canvas con el nombre del comercio (`nombre_fantasia` de `GET /api/configuracion`), foto sin fondo o plantilla sin foto, precio y `vigencia_texto`; texto editable que arranca con `texto_propuesto`; botones «Copiar imagen», «Copiar texto» y «Abrir WhatsApp Web» (`https://web.whatsapp.com`, lo abre el navegador o Tauri, nunca el backend). Al copiar o abrir WhatsApp Web llama a `POST …/publicada` y muestra «Publicada el dd/mm hh:mm» (Buenos Aires).
- Rutas: `GET /api/ofertas/{id}/publicacion`, `POST /api/ofertas/{id}/publicada`, `GET /api/productos/{id}/foto` (existente), `GET /api/configuracion` (existente).
- Teclas: ninguna.
- Falta probar en pantalla: HU-11 `@PC-5` «Publicar una oferta desde la PC» (imagen y texto al portapapeles en ese orden y WhatsApp Web abierto) y HU-22 `@PC-5` «Oferta en formato Estado» (imagen 1080×1920 con foto, precio y vigencia). Sin CP de PC-5 (CP-27 es AND-3).
- Notas para el diseño: la imagen se dibuja en el frontend y no se sube (`imagen_path` queda vacío). Avisos (texto sujeto a la aprobación del diseño): oferta en BORRADOR o no vigente («Esta oferta todavía no se aplica en caja»); FINALIZADA se puede redibujar pero no marcar como publicada (409 `oferta_finalizada`); sin portapapeles; sin internet solo falla «Abrir WhatsApp Web» (dibujar y copiar andan offline). Variantes «grilla» y «fin de semana» a definir en el diseño. Operable con mouse y táctil (ADR 0028).
- Corrección del backend pedida por el Dueño (2026-12-15, al aprobar el diseño), antes de programar esta pantalla: `texto_propuesto` de `GET /api/ofertas/{id}/publicacion` no repite la oferta — «¡Oferta! <título>» y en otra línea `vigencia_texto` (hoy suma una segunda línea con cantidad, producto y precio). Aviso de oferta en borrador o vencida: «Esta oferta no está vigente.».

## T-PC6-02 — Lista de reposición y pedidos al proveedor
- Pantalla o sección: «Reposición y proveedores» (solo Dueño): lista sugerida agrupada por proveedor y «Sin proveedor» (selector de días 1–90, filtro por proveedor), armado y edición del borrador de cada proveedor (cantidades, unidades por pack, «Incluir último costo», descartar), historial de pedidos y «Enviar por WhatsApp» (abre `url_whatsapp`; si es `null`, aviso «Sin teléfono» y «Copiar texto» con `texto_vista_previa`).
- Rutas: `GET /api/reposicion`, `GET /api/pedidos`, `POST /api/pedidos`, `GET /api/pedidos/{id}`, `PUT /api/pedidos/{id}`, `POST /api/pedidos/{id}/descartar`, `POST /api/pedidos/{id}/enviar`. Contrato en `docs/tareas/T-PC6-02/02-plan.md` → «Contrato de la API». Todas son del Dueño (403 `sin_permiso` para el Cajero); ninguna pide PIN.
- Teclas: ninguna (van con el diseño).
- Mensajes: 409 `pedido_no_editable` («Ese pedido ya se envió y no se puede editar.»), 409 `pedido_ya_enviado` («Ese pedido ya fue enviado.»: recargar con `GET /api/pedidos/{id}`), 409 `padre_inactivo` (proveedor o producto dado de baja), 400 «Elegí entre 1 y 90 días.».
- Falta probar en pantalla: HU-14 `@PC-6` «Reposición por rotación» y «Pedido al proveedor desde la reposición», y CP-70 (Playwright: lista 24/12, editar a 36, enviar y ver el enlace `wa.me/5491112345678`; proveedor sin teléfono con «Copiar texto»).
- Notas para el diseño: un pedido `ENVIADO` es de solo lectura y no muestra costos; el proveedor de un borrador no se cambia (se descarta y se arma otro). WhatsApp lo abre el navegador o Tauri, nunca el backend. Operable con mouse y táctil (ADR 0028).
## T-PC6-15 — Cobro de cuenta corriente sin pagos dobles
- Pantalla o sección: modal «Cobrar cuenta» de la caja (`components/clientes/ModalCobroCuenta.svelte`, `Alt+W`) y `lib/clientesApi.ts`. Es una pantalla de cobro: la aprueba solo el Dueño.
- Rutas: `POST /api/clientes/{id}/pagos` con `clave_solicitud` (UUID). Contrato en `docs/tareas/T-PC6-15/02-plan.md`.
- Teclas: ninguna nueva.
- Falta probar en pantalla: CP-29 y CP-47 con doble toque en «Cobrar»; respuesta cortada → cerrar el modal → reabrir → un solo pago; lo mismo recargando la pantalla.
- Notas para el diseño:
  - La clave es por **cobro sin resolver**, no por apertura del modal. Ante un corte, timeout o 5xx se guardan clave y datos por cliente, aunque se cierre el modal o se recargue.
  - Al reabrir con un cobro sin resolver, se reenvía lo mismo con la misma clave antes de permitir otro cobro a ese cliente. La clave se renueva solo tras un 200 o 201, o si el cajero decide hacer otro cobro después de ver el primero registrado.
  - `200`: el cobro ya estaba hecho; se muestra como hecho. El saldo de `cliente` es el de ahora y puede diferir de `saldo_actual_centavos`.
  - `409 clave_repetida`: avisar y ofrecer ver la cuenta; nunca reenviar solo con otra clave. Un error de PIN en un reintento no quiere decir que no se cobró.
  - **Condición de cierre:** al mandar la clave la pantalla, la API pasa a exigirla (ADR 0062, punto 7). Hasta entonces la caja sigue expuesta al pago doble.
## T-PC6-14 — Backup sin frase en el Cierre Z
- Pantalla o sección: (a) sección «Frase del backup» en Configuración, junto a «Backup en Google Drive» (solo Dueño): cargar o cambiar; (b) Cierre Z (`ModalDeclaracion.svelte`): **sacar** el campo de la frase y su validación, no mandar `frase_backup` y mostrar el backup de ese Z con la respuesta. El Cierre lo aprueba solo el Dueño.
- Rutas: `GET /api/backups/frase`, `POST /api/backups/frase`, `POST /api/caja/turno/cierre-z` (suma `backup: {estado, texto, frase_ignorada}`). Contrato en `docs/tareas/T-PC6-14/02-plan.md` → «Contrato de la API».
- Teclas: ninguna.
- Falta probar en pantalla: CP-44 (parte de caja): cargar la frase con PIN, cerrar el Z sin que la pida y ver «Copia local creada»; Z sin frase cargada cierra y muestra el aviso; dos frases distintas se rechazan. Las specs del cierre que hoy escriben la frase (`caja-cierre.spec.ts`, `modales-diseno-*.spec.ts`) cambian.
- Notas para el diseño: estados «sin cargar» (aviso visible: los Cierres Z no hacen backup) y «cargada el dd/mm/aaaa» con el botón «Cambiar». El formulario pide la frase dos veces (con botón para verla) y el PIN, siempre, aunque el Dueño esté verificado. Textos a decir al cargar: «Anotala fuera de la PC: sin esta frase no se puede restaurar»; al cambiar: «Los backups de antes se abren con la frase anterior». En el Z, `SIN_FRASE` y `NO_CREADO` van como aviso grave sin frenar el cierre; la frase se carga después en Configuración (el Cajero no puede: ve solo el aviso). Cuando la pantalla deje de mandarla, retirar `frase_backup` del backend: sin frase cargada, hoy la escribe quien cierra, también un Cajero.
## T-PC6-01 — Listas de corredores con IA
- Pantalla o sección: sección «Listas de corredores» dentro de Compras IA (solo Dueño). Tiene la subida de PDF, JPG o PNG (≤ 10 MB) con el proveedor, la grilla de revisión y la vista comparativa. **Sin historial de cargas** (no hay ruta para eso en esta etapa).
- Rutas: `POST /api/compras/listas/leer?proveedor_id=N` (cuerpo binario crudo), `POST /api/compras/listas/confirmar`, `GET /api/compras/listas/comparar?producto_id=&q=` (y el lote interno de `producto_id`; la respuesta trae `hay_mas` si se cortó en 500 productos). Contrato en `docs/tareas/T-PC6-01/02-plan.md` → «Contrato de la API» y «Cambios de la Parada 1».
- Teclas: ninguna.
- Subida y revisión: la grilla muestra las líneas con las dudosas en amarillo, sin tildar por defecto. Las líneas con `tildable:false` (pack inválido, repetido) no se pueden tildar. Cada línea muestra el texto literal leído al lado del número convertido, permite corregir producto, pack y costo, y muestra `costo_vigente` y `mejor_otra_cotizacion`. Motivos de dudosa: `confianza_baja`, `sin_cruce`, `ambiguo`, `codigo_sin_nombre`, `sin_costo`, `pack_invalido`, `repetido`, `variacion_grande`, `factor_sospechoso`.
- Confirmación: pide `vigencia_desde` (obligatoria, no futura, formato AAAA-MM-DD) y una confirmación explícita. Dice que es una cotización y que **no cambia costos ni precios**. Con `aceptar_lista_repetida` se reconfirma un archivo ya cargado.
- Mensajes: 400 `datos_invalidos` («Elegí el proveedor.», «Elegí una fecha de vigencia válida.», «Esa lista se leyó para otro proveedor.», «El costo por unidad queda en menos de un centavo. Revisá el pack.»); 400 `lista_invalida` («Ese archivo no se puede leer. Subí un PDF o una foto JPG o PNG.»); 413 `lista_muy_grande` («El archivo es muy pesado (hasta 10 MB).»); 404 `lista_no_existe` («Esa lista no existe. Subila de nuevo.»); 410 `lista_vencida` («Pasaron más de 24 horas desde que leíste la lista. Subila de nuevo.»); 409 `lista_ya_cargada` («Esa lista ya se guardó.»); 409 `lista_repetida` («Ese mismo archivo ya se cargó como lista. Confirmá si querés guardarlo de nuevo.»); 409 `clave_repetida` («Esa solicitud ya se usó con otros datos.»); 409 `leyendo_lista` («Ya se está leyendo una lista. Esperá que termine.»); 429 `tope_lecturas` («Llegaste al tope de lecturas de listas de hoy.»); 409 `ia_desactivada`, `ia_sin_clave`, `ia_clave_danada`; 502 `ia_clave_rechazada`, `ia_respuesta_invalida`; 503 `ia_no_disponible`. Los 409 de la IA se muestran con el texto de la API.
- Vista comparativa: una fila por producto con el costo unitario (por pack normalizado), el mejor proveedor y la diferencia máxima en porcentaje (sin dividir por cero). Muestra la vigencia de cada cotización para ver qué tan vieja es. Si `hay_mas` es verdadero, avisa que hay más productos que no se muestran (buscar por nombre para acotar). Funciona **sin internet y sin IA**.
- Falta probar en pantalla: Playwright con `POS_LLM=falso` (leer dos listas de dos proveedores, ver la grilla con la dudosa sin tildar, confirmar, comparar y comprobar que el costo del producto no cambió); CP-17 (comparación entre dos proveedores con packs distintos) y CP-54 (lista hostil: el texto del PDF no cambia nada; más de 500 líneas se descartan).
- Notas para el diseño: estados (cargando la lectura, sin IA o sin clave con mensaje y la caja sigue igual, error con reintento, vacío en la comparación). Los archivos no se muestran, solo el nombre del proveedor y la fecha. Operable con mouse y táctil (ADR 0028). La lectura no cambia nada hasta confirmar: el botón de confirmar lo dice claro. Ver `docs/decisiones/0067-listas-corredores-ia.md`.

## T-PC6-05 — Vencimientos y precios desactualizados
- Pantalla o sección: (a) panel «Precios desactualizados» (solo Dueño), con acceso desde el tablero y aviso con el total; cada fila muestra nombre, categoría, precio y días sin cambio, y lleva a editar el precio del producto; (b) campo «Nota de vencimiento» en la ficha de producto, con su indicación visible en la ficha y en el listado; (c) campo numérico de `precio_desactualizado_dias` en la sección de Configuración (`components/configuracion/Flags.svelte`, hoy de solo lectura: pasa a editable con PIN).
- Rutas: `GET /api/productos/desactualizados` (query opcional `desde`, `limite`; solo Dueño), `PUT /api/productos/{id}/nota-vencimiento` (cuerpo `{"nota_vencimiento": "…" | null}`; Cajero y Dueño, sin PIN), y `nota_vencimiento` sumado a `GET /api/productos` y `GET /api/productos/{id}`. La edición de X usa `PUT /api/configuracion/flags` (con PIN, como hoy). Contrato en `docs/tareas/T-PC6-05/02-plan.md` → «Contrato de la API».
- Teclas: ninguna (van con el diseño).
- Mensajes: 400 `datos_invalidos` («La nota de vencimiento puede tener hasta 120 letras.», «Ese número no es válido.»); 404 `no_existe` («Eso no existe.»); 403 `sin_permiso` («Esto lo puede hacer solo el Dueño.») al Cajero en el panel; en Configuración, 400 para X fuera de 1–365 («Hay un dato que no es válido.»), 403 `pin_incorrecto` y 409 `configuracion_cambiada`.
- Falta probar en pantalla: HU-15 `@PC-6` «Panel del Dueño» (parte de precio): con Playwright, un producto sin cambio de precio hace 45 días aparece en el panel, uno cambiado hace 10 días no, y el aviso del total se actualiza al cambiar X. Escenario de nota: guardar, ver en la ficha, borrar con campo vacío. Sin CP de PC-6 para RF-36 ni RF-45. La parte de auditoría de HU-15 queda con T-PC6-06 (RF-46), no con esta pantalla.
- Notas para el diseño: estados vacío («No hay productos con el precio sin tocar hace más de X días») y error con reintento; el panel no tiene «dejar así» (posponer un producto queda fuera de alcance). Lo que el Dueño ve: días sin cambio en números y el orden del más viejo al más nuevo. La nota es texto libre de hasta 120 letras; nada de vencimientos con fecha ni bloqueos por vencimiento. Operable con mouse y táctil (ADR 0028). Cambiar X avisa que aplica al instante y que queda registrado con PIN.
