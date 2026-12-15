# Plan — T-PC5-07 Mermas y consumo interno (RF-51, CP-15)

Modo backend, plan aprobado por el carril (Dueño delegado, decisiones conservadoras abajo). Sin revisores como subagentes (ver ESTADO.md).

## Alcance
- Migración `0043_merma_consumo.sql` (reservada): tabla `merma_consumo` del modelo 7.2 (+ `dispositivo_id`, `costo_real`), solo agregado (triggers contra UPDATE, DELETE y reemplazo).
- `contabilidad/dominio/merma.go`, `servicio/mermas.go`, `adaptadores/sqlite/mermas.go`, `adaptadores/http/mermas.go`.
- Rutas vedadas al Cajero (`permisos.Vedadas`): muestran costos.

## Decisiones (Dueño delegado, conservadoras)
- Solo el Dueño registra y consulta (el Cajero no ve costos). Sin PIN: RN-21 no lista las mermas. Sin turno abierto obligatorio: la tabla del modelo 7.2 no tiene `turno_id`; no toca el arqueo.
- Se guarda el costo unitario del momento; `costo_real=false` marca costo estimado (RN-17).
- Costo de la baja = costo × cantidad con `dinero.ImporteLinea` (mitad lejos de cero).
- Productos NORMAL: cantidad entera; PESABLE: milésimas; PRECIO_LIBRE y dados de baja: rechazados.
- No descuenta stock (RN-05: apagado hasta PC-6). Sin clave de idempotencia (acción manual del Dueño).
- La rentabilidad (T-PC5-02/03) todavía no existe: `GET /api/mermas` entrega el costo por período para que la reste.

## Contrato de la API
- `POST /api/mermas` `{producto_id, tipo: "MERMA"|"CONSUMO_INTERNO", cantidad_milesimas, motivo}` → 201 `{id, producto_id, producto, tipo, cantidad_milesimas, costo_unitario_centavos, costo_centavos, costo_real, motivo, usuario, fecha_hora}`.
  - 400 `datos_invalidos`: «El tipo tiene que ser merma o consumo interno.», «La cantidad tiene que ser mayor a cero.», «Este producto se cuenta por unidad: poné una cantidad entera.», «Escribí el motivo.», «El motivo puede tener hasta 120 caracteres.», «Elegí un producto.».
  - 404 `no_existe` «Ese producto no existe.»; 409 `producto_inactivo` «Ese producto está dado de baja.»; 409 `producto_no_aplica` «Ese producto no se puede dar de baja: es de precio libre.».
- `GET /api/mermas?desde=AAAA-MM-DD&hasta=AAAA-MM-DD` (hora de Buenos Aires, ambos inclusivos; vacío = del 1 del mes a hoy) → 200 `{desde, hasta, mermas: [...más nueva primero], costo_merma_centavos, costo_consumo_centavos, costo_total_centavos, costo_estimado, por_producto: [{producto_id, producto, tipo, cantidad_milesimas, costo_centavos}]}` (por costo descendente). 400 «El período tiene que ser fechas AAAA-MM-DD, con «desde» no posterior a «hasta».».
- Sin eventos de WebSocket.

## Pruebas (`mermas_test.go`, HTTP con SQLite temporal)
Flujo y resumen CP-15 (costo del momento, redondeo, usuario, hora, vacío sin null), todos los errores, tabla de solo agregado. Permisos: la prueba que recorre todos los patrones queda en verde con las dos rutas vedadas.

## Pantalla diferida
Registrar baja desde el panel del Dueño y listado por período: ver `docs/tareas/FRONTEND-PENDIENTE.md`.
