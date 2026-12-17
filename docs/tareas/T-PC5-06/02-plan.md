# Plan — T-PC5-06 Ranking, rentabilidad neta y mapa de productos

Estado: **borrador** (modo backend; decisiones «(Dueño delegado)» a confirmar en la aprobación)

> **Bloqueo de orden (Dueño delegado):** la 0041 está reservada, pero el runner no admite huecos: la 0039 (T-PC5-01) y la 0040 (CIERRE-PC-4-H4) todavía no están en main. La tarea se implementa cuando ambas lleguen.

## Resumen (lo que ve el Dueño)
El Dueño carga la comisión de cada cuenta de cobro por medio (y por cuotas en Tarjeta); cada cambio es una fila nueva con vigencia. `GET /api/informes/rentabilidad` da por producto y rubro: unidades, monto, costo, ganancia, comisión prorrateada y neta, cada una marcada real o estimada, con las comisiones de cuenta corriente y cobros recibidos aparte y un aviso por cuenta sin comisión. `GET /api/informes/mapa-productos?dias=30|60` clasifica Estrella / Gancho / Inmovilizado / A revisar con reglas fijas. Se prueba con Go (tabla + integración); la pantalla queda diferida.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0041_rentabilidad_comisiones.sql` | nuevo | `comision_cobro` (7.2, solo agregado), `pago.comision_real_centavos` (7.2) y `cobro_recibido.comision_real_centavos` (**requiere ADR 0055**); recrea `pago_inmutable` sumando la columna y copiando tal cual la excepción de `id_externo` de la 0007 |
| `backend/migrations/rentabilidad_comisiones_test.go` | nuevo | triggers y CHECK de la 0041 |
| `backend/internal/pagos/dominio/comision.go` (+`_test`) | nuevo | `ComisionCobro`, validación del alta, `TarifaVigente(filas, cuenta, medio, cuotas, fecha)` con fallback a 1 pago |
| `backend/internal/pagos/adaptadores/sqlite/comisiones.go` (+`_test`) | nuevo | insertar y listar filas (sin UPDATE/DELETE) |
| `backend/internal/pagos/servicio/comisiones.go` (+`_test`) | nuevo | `CargarComision` (con `verificarPIN` existente y `CONFIGURACION_CAMBIADA` en la misma transacción), `ListarComisiones(cuenta)`, `TodasLasComisiones` (para pos) |
| `backend/internal/shared/dinero/dinero.go` (+`_test`) | mod | `CostoPorMargen(importe, margen_pb)` = importe×10000/(10000+margen), mitad lejos de cero |
| `docs/decisiones/0055-comision-real-cobro-recibido.md` | nuevo | columna fuera de 7.2 en `cobro_recibido` |
| `backend/internal/pagos/adaptadores/http/comisiones.go` (+`_test`), `rutas.go` | nuevo/mod | `GET/POST /api/cuentas-cobro/{id}/comisiones` |
| `backend/internal/pagos/dominio/pagos.go`, `adaptadores/mercadopago/pagos.go`, `adaptadores/falso/pagos.go` (+`_test`) | mod | `PagoMP.ComisionCentavos *dinero.Centavos` desde `fee_details` (cada `amount` como `json.Number` + `dinero.ParsearPuntoExacto`, igual que `transaction_amount`; suma en centavos de los `fee_payer: collector`); ausente, vacío o ilegible = nil |
| `backend/internal/pagos/servicio/cobros_recibidos.go`, `adaptadores/sqlite/cobros_recibidos.go` | mod | el cobro recibido guarda su comisión real al insertarse (si llega) |
| `backend/internal/pos/servicio/cobro_transferencia.go`, `servicio.go`, `cobro_parcial.go` | mod | la candidata, `CobroIntegrado` y el tramo llevan la comisión real hasta el pago |
| `backend/internal/contabilidad/dominio/clientes.go`, `adaptadores/sqlite/clientes.go` | mod | `Pago`/`TramoPagoVenta.ComisionRealCentavos`; `insertarPago` la guarda en el INSERT (nunca UPDATE) |
| `backend/internal/pos/dominio/rentabilidad.go` (+`_test`) | nuevo | `ArmarRentabilidad(DatosRentabilidad)`: costo, ganancia, comisión por pago, prorrateo RN-08, neta, totales aparte, avisos |
| `backend/internal/pos/dominio/mapa_productos.go` (+`_test`) | nuevo | `ClasificarMapa` y `ConfigRentabilidad` (parseo y defectos) |
| `backend/internal/pos/adaptadores/sqlite/rentabilidad.go` (+`_test`) | nuevo | `DatosRentabilidad(desde,hasta)`: reutiliza la lectura del informe + costos, pagos con cuenta/cuotas/fecha/real, devoluciones con su ítem, pagos CC, cobros recibidos sin pago, productos |
| `backend/internal/pos/servicio/rentabilidad.go` (+`_test`) | nuevo | `Rentabilidad(desde,hasta)`, `MapaProductos(dias)`; puerto `Comisiones` |
| `backend/internal/pos/adaptadores/pagos/adaptador.go` | mod | implementa `Comisiones` sobre `pagos/servicio` |
| `backend/internal/pos/adaptadores/http/rentabilidad.go` (+`_test`), `rutas.go` | nuevo/mod | `GET /api/informes/rentabilidad`, `GET /api/informes/mapa-productos` |
| `backend/internal/shared/permisos/rutas.go` | mod | las 4 rutas nuevas en `Vedadas` (solo Dueño) |
| `backend/cmd/server/main.go`, `rentabilidad.go` | mod/nuevo | carga `rentabilidad.json` al arrancar (sin archivo: defecto; inválido: no arranca), cableado |
| `config/rentabilidad.json` | nuevo | `margen_alto_pb` 2500, `margen_bajo_pb` 1000, `gancho_ticket_factor_pb` 13000, `frecuencia_corte_pb` 2000, `inmovilizado_alta_dias` 60 |
| `CHANGELOG.md`, `docs/tareas/FRONTEND-PENDIENTE.md` | mod | entrada y pantalla diferida |

## Diseño
- Módulos: tarifas y comisión real en `pagos` (dueño de `cuenta_cobro`); cálculo y lectura en `pos` (igual que el informe de ventas). `pos/dominio` no importa `pagos`: recibe `[]TarifaComision` por el puerto `Comisiones`.
- Puertos: sin sistema externo nuevo. La comisión real sale de `GET /v1/payments/search` que el poller ya hace (sin consultas nuevas, RN-26); el falso la informa a pedido. QR y Point (Orders) no traen el dato: quedan estimadas.
- Datos (0041): `comision_cobro(id, cuenta_cobro_id NOT NULL FK, medio IN ('TRANSFERENCIA','QR','TARJETA'), cuotas NULL salvo TARJETA (1..99; NULL en TARJETA = 1 pago), comision_pb 0..10000, vigente_desde, usuario_id FK, created_at)`, índice `(cuenta_cobro_id, medio, cuotas, vigente_desde)`, triggers sin UPDATE/DELETE/reemplazo. `ALTER TABLE pago ADD COLUMN comision_real_centavos INTEGER CHECK (NULL o 0..10000000000)` y la misma columna en `cobro_recibido` (su trigger de inmutabilidad la suma); `DROP/CREATE TRIGGER pago_inmutable` con la columna agregada y la excepción de `id_externo` desde `aprobado_manual` copiada tal cual de la 0007 (la vigila `migrations/clientes_cc_pagos_test.go`). Tabla y columna de `pago` están en 7.2; la de `cobro_recibido` no → ADR 0055 (reservado).
- Cálculo (centavos/pb, redondeo solo en `shared/dinero`):
  - Costo de línea: real o con `costo_unitario > 0` → `ImporteLinea(costo_unitario, cantidad)`; estimada con costo 0 → `dinero.CostoPorMargen(importe_ajustado, margen)` = importe×10000/(10000+margen) (el margen es recargo sobre costo, RF-40) con margen = `producto.margen_estimado_pb` ?? `categoria.margen_objetivo_pb` ?? 0 (sin margen: ganancia 0).
  - Comisión de un pago digital `APROBADO`: `comision_real_centavos` si no es NULL («real»); si no, `AplicarPorcentaje(monto, pb)` con la tarifa vigente en `pago.created_at` («estimada»); sin tarifa: 0 + aviso por cuenta y medio. Efectivo y Fiado: sin comisión.
  - Venta: Σ comisiones de sus pagos, prorrateada con `dinero.Prorratear` sobre los importes ajustados de las líneas de mercadería (sin `SENA`/`ENVASE`); sin líneas de mercadería → total aparte «ventas sin productos».
  - Devoluciones: restan en su fecha monto, costo devuelto (del `item_venta`) y la comisión del pago original revertida en proporción (`comisión_original × monto_devuelto / monto_original`, con `dinero`), con la misma marca real/estimada del original; nunca la tarifa de la fecha de devolución. Una venta devuelta entera netea a cero. Se prorratea entre las líneas devueltas; lo no explicado va a «Devoluciones sin detalle» (como el informe).
  - Neta = importe ajustado − costo − comisión. Agrupación por la misma clave que `ArmarInforme`: el Σ monto por producto y el neto igualan a `GET /api/informes/ventas`.
  - Aparte: pagos de CC (`movimiento_cc_id`) y cobros recibidos sin `pago_id` y no `NoEsVenta`: su `comision_real_centavos` si llegó; si no, la tarifa según el medio del cobro (`TRANSFERENCIA_CVU` y `ENVIO_MP` → TRANSFERENCIA; `OTRO_INGRESO` → QR).
  - Vigencia: la **primera** fila de una cuenta+medio(+cuotas) puede traer `vigente_desde` pasada (retroactiva); las siguientes, ahora o futura. Pagos anteriores a la primera vigencia: comisión 0 y aviso «La cuenta «X» tiene pagos de QR anteriores a su primera comisión: se toman como cero.».
- Mapa: universo = productos con ventas en el período; frecuencia = tickets distintos; orden `(tickets desc, producto_id asc)`; superior = primeros `techo(N×frecuencia_corte_pb/10000)`, inferior = últimos ídem. Margen neto comparado por producto cruzado (`neta×10000 ≥ margen_alto_pb×importe`, `< margen_bajo_pb`), sin redondeo; importe ≤ 0 nunca Estrella/Gancho. Gancho: `prom_tickets_producto ≥ AplicarPorcentaje(ticket_promedio_general, gancho_ticket_factor_pb)`. Inmovilizado: activo, `created_at` < ahora − `inmovilizado_alta_dias`, en el inferior o sin ventas; los genéricos (`PRECIO_LIBRE`) nunca. Prioridad A revisar > Estrella > Gancho > Inmovilizado > sin clasificar. Reloj inyectado: dos corridas iguales.
- Estados (7.4): ninguno. Outbox: ninguno (solo lectura y altas de configuración).
- Frontend: diferido (ver «Pantalla diferida»).

## Contrato de la API
Importes en centavos `int64`, márgenes en pb. Errores con el formato `{"error":{"codigo","mensaje"}}`. Todas: solo Dueño (`Vedadas`; Cajero → `403` del filtro de roles). Solo el `POST` de comisiones pide PIN (no se pide si el operador ya es Dueño verificado), como las rutas vecinas de `/api/cuentas-cobro`.
| Ruta | Pide | Devuelve | Errores |
| :--- | :--- | :--- | :--- |
| `GET /api/cuentas-cobro/{id}/comisiones` | — | `{ "vigentes":[{id,medio,cuotas,comision_pb,vigente_desde}], "historial":[{…,usuario_id,created_at}] }` (historial más nuevo primero) | `404 no_existe` «No encontramos esa cuenta de cobro.» |
| `POST /api/cuentas-cobro/{id}/comisiones` | `{ "medio":"QR"\|"TRANSFERENCIA"\|"TARJETA", "cuotas":null\|1..99 (null en Tarjeta = 1 pago), "comision_pb":0..10000, "vigente_desde":null\|"AAAA-MM-DD" (pasada solo en la primera fila), "pin":"…" }` | `201` la fila creada; sin fecha rige desde ahora. Audita `CONFIGURACION_CAMBIADA` (cuenta, medio, cuotas, pb anterior y nuevo) | `404` ídem; `409 cuenta_inactiva` «Esa cuenta está dada de baja.»; `400 datos_invalidos`: «Elegí Transferencia, QR o Tarjeta.», «Las cuotas solo van con Tarjeta.», «Las cuotas van de 1 a 99.», «La comisión va de 0 a 10.000 puntos básicos (0 % a 100 %).», «Esa fecha no es válida.», «Ya hay una comisión cargada: la nueva rige desde hoy o más adelante.»; `400 pin_formato`, `403 pin_incorrecto`, `409 pin_requerido` «Ingresá el PIN del Dueño.», `409 falta_dueno`, PIN bloqueado como `usuarios.ResponderBloqueado` |
| `GET /api/informes/rentabilidad?desde=AAAA-MM-DD&hasta=AAAA-MM-DD` | — | `{ desde, hasta, totales:{monto_centavos,costo_centavos,ganancia_centavos,comision_centavos,neta_centavos}, productos:[{producto_id,nombre,cantidad_milesimas,unidad,monto_centavos,costo_centavos,ganancia_centavos,ganancia_tipo:"real"\|"estimada",comision_centavos,comision_tipo:"real"\|"estimada"\|"ninguna",neta_centavos}], rubros:[{rubro_id,nombre,…mismos importes}], comisiones_aparte:{cuenta_corriente_centavos,cobros_recibidos_centavos,ventas_sin_productos_centavos}, avisos:[{cuenta_cobro_id,cuenta,medio,cuotas,mensaje:"La cuenta «X» no tiene comisión de QR cargada: se toma como cero."}] }`. Orden: neta desc, nombre, id | `400 datos_invalidos` «Esa fecha no es válida.», «La fecha desde no puede ser posterior a la fecha hasta.», «Elegí un período de hasta un año.» |
| `GET /api/informes/mapa-productos?dias=30\|60` | — | `{ dias, desde, hasta, ticket_promedio_centavos, umbrales:{…rentabilidad.json}, productos:[{producto_id,nombre,categoria:"A_REVISAR"\|"ESTRELLA"\|"GANCHO"\|"INMOVILIZADO"\|"SIN_CLASIFICAR",tickets,monto_centavos,neta_centavos,margen_neto_pb,ticket_promedio_centavos,ganancia_tipo,comision_tipo}], avisos:[…] }`. Período = hoy local y los `dias−1` anteriores. Orden: categoría (prioridad) y producto_id. Sin `capital_parado` (stock no existe; lo suma T-PC6-04) | `400 datos_invalidos` «Elegí 30 o 60 días.» |
- `ganancia_tipo` es «estimada» si alguna línea del producto lo es; `comision_tipo` «estimada» si alguna parte lo es, «ninguna» si no tuvo pagos digitales.
- Eventos de WebSocket: ninguno.

## Pantalla diferida (solo en modo backend)
- «Rentabilidad» en Informes (ranking por producto/rubro con marcas real/estimada, totales aparte y avisos), «Mapa de productos» (30/60 días, cuatro grupos) y, en Configuración › Cuentas de cobro, «Comisiones» por medio y cuotas con historial. Sin teclas nuevas.
- Para probar en pantalla: @PC-5 HU-12 «La rentabilidad neta descuenta la comisión» y «Mapa de productos»; CP-66 y CP-67 (lectura de marcas y avisos).

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestRentabilidad_YerbaQR99` (10.000/7.000/99 pb → ganancia 300000, neta 290100, «estimada») | tabla | @PC-5 HU-12 «descuenta la comisión», RN-26, RF-22 | `pos/dominio/rentabilidad_test.go` |
| `TestRentabilidad_CP66_Mixta` (efectivo+QR 99+Tarjeta 3 cuotas 1.500, descuento total; Σ partes exacta; pago con real → «real») | tabla | CP-66, RN-08, RN-26 | ídem |
| `TestRentabilidad_CuotasSinFilaUsaUnPago` | tabla | RN-26 | `pagos/dominio/comision_test.go` |
| `TestTarifaVigente_PorFecha` (y empate por id) | tabla | RN-26, CP-67 (vigencia) | ídem |
| `TestRentabilidad_ExcluyeSenaEnvase`, `_DevolucionRestaCostoYComision`, `_SinTarifaAvisaYCero`, `_GenericoMargenEstimado`, `_AparteCCyCobrosRecibidos` | tabla | RF-22, RN-17, RN-26, 7.3 | `pos/dominio/rentabilidad_test.go` |
| `TestMapa_CP67_UnaCategoriaYNegativoARevisar`, `_Determinista`, `_CortesYEmpates`, `_ImporteCeroNoEstrella`, `_InmovilizadoSinVentasYAlta` | tabla | CP-67, @PC-5 HU-12 «Mapa de productos» | `pos/dominio/mapa_productos_test.go` |
| `TestConfigRentabilidad_DefectoEInvalida` | tabla | RF-22 | ídem |
| `TestRentabilidad_SumaIgualInformeVentas` (mismo período, ventas, ajustes, devoluciones) | integración SQLite | criterio *Acepta*, RF-64 | `pos/servicio/rentabilidad_test.go` |
| `TestRentabilidad_CambioDeComisionNoTocaPasado` | integración | CP-67, RN-26 | ídem |
| `TestComisionReal_TransferenciaFalsoLlegaAlPago` (`POS_MP=falso` con `fee_details`) y `_SinDatoQuedaNull` | integración | CP-66, RN-26 | `pos/servicio/cobro_transferencia_test.go` |
| `TestBuscarPagos_FeeDetails` (`httptest`: collector suma en centavos exactos con `ParsearPuntoExacto`, payer no, ausente/ilegible nil) | integración | RN-26 | `pagos/adaptadores/mercadopago/pagos_test.go` |
| `TestComisionCobro_SoloAgregado`, `TestPago_ComisionRealInmutable` | integración | RN-26, reglas de registro | `migrations/rentabilidad_comisiones_test.go` |
| `TestComisiones_HTTP` (alta, validaciones, 404/409, historial, GET sin PIN) | integración HTTP | RN-26, RF-07 | `pagos/adaptadores/http/comisiones_test.go` |
| `TestCargarComision_SinPINNoInserta`, `_PINMaloNoInserta`, `_AltaAuditaUnaFila` (1 fila `CONFIGURACION_CAMBIADA` con pb anterior y nuevo) | integración | RN-21, RN-26 | `pagos/servicio/comisiones_test.go` |
| `TestCargarComision_RetroactivaSoloPrimera`, `TestRentabilidad_PagosAntesDePrimeraVigenciaAvisa` | integración / tabla | RN-26 | ídem, `pos/dominio/rentabilidad_test.go` |
| `TestCostoPorMargen` (margen 0, 3000, 25000 > 10.000 pb, redondeo) | tabla | RN-17, RF-40 | `shared/dinero/dinero_test.go` |
| `TestRentabilidad_DevolucionRevierteProporcionYMarca`, `_DevueltaEnteraNeteaCero`, `TestTarjetaCuotasNullEsUnPago`, `TestMapa_UmbralesDesdeConfig`, `TestRentabilidad_CobroRecibidoMedioYReal` | tabla | RN-26, RF-22 | `pos/dominio/*_test.go`, `pagos/dominio/comision_test.go` |
| `TestPagoInmutable_ExcepcionIDExternoIntacta` (sigue pasando `clientes_cc_pagos_test.go`) | integración | reglas de registro | `migrations/rentabilidad_comisiones_test.go` |
| `TestRentabilidadHTTP_Contrato`, `TestMapaHTTP_Dias`, `TestRutasNuevasVedadasAlCajero` | integración HTTP | RF-22, permisos | `pos/adaptadores/http/rentabilidad_test.go`, `shared/permisos` |

## Verificación
- `make test`, `make lint`. Sin e2e (no toca la caja visible).
- [Persona]: ninguna.

## Decisiones (Dueño delegado)
1. Comisión estimada calculada al leer con la tarifa vigente en la fecha del pago (no se congela). 2. Real solo de `fee_details` de payments/search (transferencias); QR/Point estimadas; columna NULL. 3. `pago.comision_real_centavos` se escribe solo en el INSERT. 4. Tarjeta: fila por cuotas exactas, sin fila → la de 1 pago. 5. Carga por `POST …/comisiones`. 6. El alta de comisión pide PIN del Dueño (salvo Dueño ya verificado) y audita `CONFIGURACION_CAMBIADA` en la misma transacción (RN-21: cambio de configuración). 7. Primera fila por cuenta+medio(+cuotas) puede ser retroactiva; las demás desde ahora o futuras; aviso por pagos anteriores a la primera vigencia. 9. La devolución revierte en proporción la comisión del pago original y hereda su marca. Además: Tarjeta con cuotas null = 1 pago; costo estimado = importe×10000/(10000+margen); cobros recibidos por su medio y con su `fee_details`; umbrales del mapa todos desde `ConfigRentabilidad`. 13. Corte `techo(N×20 %)` por `(tickets desc, id)`. 14. Importe ≤ 0: margen 0, nunca Estrella/Gancho. 15. Umbrales iniciales del maestro en `rentabilidad.json`, por confirmar. 16–18. Rutas y período como el contrato; solo Dueño. Extra: genéricos nunca Inmovilizado; costo estimado con margen vigente del producto/categoría; `rentabilidad.json` se lee al arrancar.
- ADR: **0055** (reservado) por `cobro_recibido.comision_real_centavos`, que 7.2 no tiene. Propuestas al maestro: ninguna. Dependencias nuevas: ninguna.
- Carriles: migración **0041** y ADR **0055** reservados (implementar después de 0039 y 0040 en main); zona `cobro` (toca `internal/pagos` y el cobro por transferencia de `internal/pos`).

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pagos, revisor-pruebas (riesgo alto), revisor-rendimiento (SELECT de informes), revisor-seguridad (`cmd/server`, permisos).

## Fuera de alcance
Pantallas; herramienta del asistente (T-PC5-10); combos/ofertas (T-PC5-12); boletas (T-PC5-09); pre-cierre (T-PC5-08); stock y capital parado (T-PC6-04); CSV/impresión del ranking; comisión real de QR/Point.

## Riesgos
- Cuadre con el informe: se arma sobre `ProrratearItemsVenta` y la misma clave; prueba de igualdad.
- El cableado de la comisión real toca el cobro por transferencia: campo opcional con `omitempty`; si se complica, se corta ahí y todo queda estimado (columna NULL) sin cambiar el resto.
- Costo estimado por margen usa el margen actual (no congelado): un cambio de margen mueve ventas viejas estimadas.
- Descartado: congelar la comisión en el pago (UPDATE sobre registro); tabla aparte para la real (7.2 ya la pone en `pago`).

## Plan de pantalla (modo frontend, 2026-12-17)
Estado: v1, para la aprobación del Dueño delegado. Manda el dibujo Almacén del mismo nombre (`../pos-rediseno/almacen/project/<Nombre>.dc.html`, renders en `almacen/render/`) y las decisiones de `diseno.md` (con las del Dueño del 2026-12-16). Entran 17 artboards: `Rentabilidad`, `RentabilidadRubro`, `RentabilidadAvisos`, `RentabilidadVacia`, `RentabilidadFecha`, `RentabilidadError`, `MapaProductos`, `MapaProductosARevisar`, `MapaProductosGrupoVacio`, `CuentasCobroComisiones`, `Comisiones`, `ComisionesHistorial`, `ComisionesVacia`, `ComisionesTarjeta`, `ComisionesError`, `ComisionesErrorFecha` y `ComisionesPin`. No entran `MapaProductosInmovilizado*` (`capital_parado`, T-PC6-04) ni `OfertaResultadoSinComision` (T-PC5-12): la pantalla ignora `capital_parado_centavos` y `capital_estimado`. No hay teclas nuevas ni cambios en `H`. El dinero llega en centavos enteros y se muestra solo con `formatearPantalla` (`lib/dinero`). Los porcentajes llegan y se mandan en puntos básicos enteros, convertidos sobre el texto, sin `float`.

**Nombres verificados contra el Go:**
- `rentabilidad.go` (l. 13–118): `totales{monto,costo,ganancia,comision,neta}_centavos`; `productos[]` con `producto_id` (puede ser null), `nombre`, `cantidad_milesimas`, `unidad` («u», «kg» o vacío), los cinco importes, `ganancia_tipo` y `comision_tipo`; `rubros[]` con `rubro_id` (puede ser null) y lo mismo, sin cantidad; `comisiones_aparte{cuenta_corriente,cobros_recibidos,ventas_sin_productos}_centavos`; `avisos[]{cuenta_cobro_id,cuenta,medio,cuotas,mensaje}`.
- El mapa: `dias`, `desde`, `hasta`, `ticket_promedio_centavos`, `umbrales`, y `productos[]` con `producto_id`, `nombre`, `categoria`, `tickets`, `monto_centavos`, `neta_centavos`, `margen_neto_pb`, `ticket_promedio_centavos`, `ganancia_tipo` y `comision_tipo`, más `avisos`.
- `comisiones.go`: `vigentes[]` e `historial[]`, con `id`, `medio`, `cuotas`, `comision_pb`, `vigente_desde`, `usuario_id` y `created_at` (UTC, `db.Fecha`). El `POST` recibe `{medio, cuotas, comision_pb, vigente_desde, pin}` y responde 201 con la fila.

**Conversión de la comisión (% → pb), `lib/comisiones.ts`:**
- `entradaComisionPermitida(texto)` filtra lo que se tipea o se pega: acepta solo `^\d{0,3}([.,]\d{0,2})?$`. Lo que no cumple se rechaza entero, sin recortar, y el campo queda como estaba. Así no se pueden escribir signos, letras, más de 2 decimales («0,999») ni miles con punto («1.234,5»).
- `parsearComision(texto)` usa `parsearPuntosBasicosNoNegativo`, que ya existe en `lib/dinero` (aritmética entera sobre el texto):
  - «» da `vacio`, y el botón queda apagado (decisión 6 del Dueño);
  - «0,99» y «0.99» dan 99; « 1,5 » da 150; «22,5» da 2250; «15» da 1500; «0» da 0; «100» y «100,00» dan 10000;
  - «100,01» y «150» dan error «La comisión va de 0 % a 100 %.» bajo el campo, y no sale ningún pedido;
  - lo que no se entiende, si llegara a pasar el filtro, da el mismo error.
- `textoPb(pb)` muestra el porcentaje exacto, sin redondear y sin ceros de más: 99 da «0,99 %», 80 da «0,8 %», 1500 da «15 %», 0 da «0 %», 2937 da «29,37 %» y −150 da «− 1,5 %».
- `cuotasParaEnviar(medio, texto)`: fuera de Tarjeta, `null`. En Tarjeta, «» y «1» dan `null`, que es 1 pago según el contrato y es la forma canónica (así no se arman dos filas distintas para lo mismo). De «2» a «99» da el entero. Lo demás da «Las cuotas van de 1 a 99.» (texto del contrato), sin pedir.

### Tanda 0: corrección de backend (zona `cobro`, hoy libre; se toma y se suelta en la misma tanda)
| Archivo | Cambio |
| :--- | :--- |
| `backend/internal/pagos/dominio/comision.go` (l. 57) | El texto pasa a «La comisión va de 0 % a 100 %.» (decisión 8 del Dueño). El código sigue siendo `datos_invalidos` y el rango, 0..10000. |
| `backend/internal/pagos/dominio/comision_test.go` (l. 29–30), `backend/internal/pagos/adaptadores/http/comisiones_test.go` (l. 96) | Se cambia primero el texto esperado: la prueba falla y después se corrige `comision.go`. |
| `CHANGELOG.md` | Una línea. |

Esta sección reemplaza ese único texto del «Contrato de la API» de arriba, que no se edita. Verificación: `go test ./internal/pagos/...`.

### Tanda 1: zona `pantalla-rentabilidad` (modal sin punto de entrada todavía)
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/periodo.ts` (+`periodo.test.ts`) | `PeriodoRapido` suma `'mes'`. `PERIODOS_RAPIDOS` queda igual, con 3 píldoras, y se agrega `PERIODOS_CON_MES`, con 4: Hoy, Ayer, Esta semana y Este mes. `rangoDe('mes', hoy)` va del día 1 del mes a hoy. `periodoElegido(desde, hasta, hoy, opciones = PERIODOS_RAPIDOS)` y `rotuloPeriodo('mes')` da «este mes». |
| `src/components/marco/PildorasPeriodo.svelte` | Dos props opcionales: `conMes = false` y `error = ''`. Con `error`, el texto «✕ …» va bajo la fila y los campos de fecha quedan con borde `error`, `aria-invalid` y `aria-describedby` (dibujo `RentabilidadFecha`). **Opción conservadora (decisión 7):** «Este mes» aparece solo con `conMes`. Informe de ventas, Ventas y Control no cambian: sus dibujos Almacén (`Informe`, `Control*` y `Ventas`) tienen 3 píldoras, y sus e2e no se tocan. |
| `src/lib/rentabilidadApi.ts` | `rentabilidad({desde,hasta})` y `mapa(dias: 30\|60)` pasan de snake a camel, con enteros validados (`Number.isSafeInteger`). Sin recálculos. |
| `src/lib/rentabilidad.ts` | Funciones puras, todas descritas abajo de la tabla. |
| `src/lib/fixtures/rentabilidad.json`, `src/lib/fixtures/mapaProductos.json` | Tienen todas las claves de los structs de `rentabilidad.go` (l. 13–118) y citan el archivo. Valores: Yerba 1 kg de HU-12, un producto con comisión real, uno con ganancia estimada, uno sin pagos digitales, un rubro con `rubro_id` null y dos avisos con el texto del backend. En el mapa, uno de cada categoría, uno `SIN_CLASIFICAR` y un Inmovilizado sin ventas. |
| `src/components/rentabilidad/ModalRentabilidad.svelte` | Ver abajo de la tabla. |
| `src/components/rentabilidad/CuerpoRentabilidad.svelte` | Recibe `estado`, `vista` (`producto` o `rubro`) y `onReintentar`. Arriba, las 4 tarjetas: «Ganancia neta», con fondo oscuro si hay datos o error de fecha y suave en el vacío (dibujo `RentabilidadVacia`), Vendido, Ganancia y Comisiones. Después la caja ámbar de avisos, con un renglón por `mensaje` y «Cargar comisiones», y la tabla `TablaGestion`. Por producto, las columnas son Producto, Cantidad, Vendido, Ganancia, Comisión y Neta; por rubro, sin Cantidad. Cada fila lleva su barra. Al pie va la franja «Otras comisiones». Vacío: «Sin ventas en el período.». Error: «✕ No se pudo cargar el informe.» con «Reintentar» y tarjetas «—». Error de fecha: tarjetas «—» y la tabla con encabezados y en blanco. |
| `src/components/rentabilidad/CuerpoMapa.svelte` | Ver abajo de la tabla. |

**`src/lib/rentabilidad.ts`:**
- `importeConSigno(c)`: los negativos van con «− » más `formatearPantalla(−c)`, como `cierre.ts`.
- `celdaGanancia(f)` y `celdaComision(f)` devuelven `{texto, estimada}`. La ganancia lleva «≈» si es `estimada`. La comisión lleva «≈» si es `estimada`, va sin marca si es `real` y muestra «—» si es `ninguna`. La neta nunca lleva marca (decisión 3).
- `textoCantidad(milesimas, unidad)`: «u» da «42»; «kg» da «18,45 kg» o «9,2 kg», sin ceros de más; vacío da «—».
- `otrasComisiones(aparte)`: solo las partes que no son cero, con los rótulos «Cuenta corriente», «Cobros recibidos» y «Ventas sin productos»; `[]` si las tres son cero (decisión 4).
- `hayEstimadas(filas)` decide si se ve la leyenda «≈ Estimada» (no está en Vacía, Error ni GrupoVacío).
- `pasoBarraNeta(neta, maxNetaPositiva)` reusa `pasoBarra` de `lib/barras`: la fila de mayor neta llena la barra, y una neta ≤ 0 deja la barra vacía.
- El mapa:
  - `GRUPOS_MAPA`, en el orden de RF-22, con las frases aprobadas: Estrella «Se vende mucho y deja. / Que no falte.»; Gancho «Trae gente y deja poco. / Cuidá el precio.»; Inmovilizado «Casi no se vende. / No repongas.»; A revisar «Da pérdida. / Revisá precio y costo.».
  - `gruposMapa(productos)` da la cantidad por grupo, sin `SIN_CLASIFICAR`.
  - `filasGrupo(productos, cat)` ordena por tickets de mayor a menor y después por `producto_id`, como el dibujo.
  - `textoMargen(pb, montoCentavos)` usa `textoPb`; con monto ≤ 0 da «—».
  - En el mapa la neta lleva «≈» solo si `ganancia_tipo` es `estimada` (decisión 7).
- `crearCargaRentabilidad` y `crearCargaMapa` siguen el patrón de `crearCargaControl`: descartan la respuesta vieja, `reintentar` repite el último pedido y un período incompleto no pide. Un 400 `datos_invalidos` da `{tipo:'fecha', mensaje}` con el texto del backend; cualquier otro error (403, 500 o sin conexión) da `{tipo:'error'}`.

**`ModalRentabilidad.svelte`:**
- `MarcoModal` «Rentabilidad», 960×680 (`h-[42.5em] max-w-[60em]`, como Control), sin pie.
- `Segmentado`: «Por producto | Por rubro | Mapa de productos». ←/→ lo mueven, salvo en los campos de fecha.
- `PildorasPeriodo` con `conMes` y `error`. Arranca en «Este mes» (decisión 7). En el mapa se reemplaza por `Pildoras` «30 días | 60 días».
- La leyenda «≈ Estimada» va a la derecha.
- Producto y rubro comparten un solo pedido; el mapa pide la primera vez que se entra y cada vez que cambia `dias`.
- Props: `onCerrar` y `onCargarComisiones`. Expone `confirmar()` para el Enter que reparte la caja: con el foco en un botón del modal, lo activa; si no, recarga la vista (un solo pedido).

**`CuerpoMapa.svelte`:**
- Cuatro tarjetas que se tocan, `button` con `aria-pressed` y tono `seleccion` (`TarjetaResumen`, o una variante si no admite botón). Cada una tiene nombre, cantidad y las dos frases. Entra con «Estrella».
- Abajo, la tabla del grupo elegido: Producto, Tickets, Vendido, Neta (en negrita) y Margen, con la barra.
- Grupo vacío: «Sin productos en este grupo.». Los avisos van en la misma caja ámbar.
- Error de carga: «✕ No se pudo cargar el informe.» con «Reintentar». Un 400 muestra el mensaje en el mismo lugar.

Se reutilizan `MarcoModal`, `Segmentado`, `Pildoras`, `PildorasPeriodo`, `TablaGestion`, `EstadoVacio`, `AvisoGestion` (ámbar y rojo), la escala `ANCHOS` de barras del Informe (la constante pasa a `lib/barras.ts` si hace falta compartirla), solo tokens y sin `style=` (CSP).

`data-testid`:
- el modal y la vista: `rentabilidad` y `rent-vista`;
- `rent-periodo-*`, que lo da `PildorasPeriodo id="rent"`, `rent-leyenda-estimada` y `rent-tarjeta-{neta|vendido|ganancia|comisiones}`;
- avisos: `rent-avisos`, `rent-aviso` y `rent-cargar-comisiones`;
- tabla: `rent-tabla`, `rent-fila` (con `data-producto-id`), `rent-celda-{cantidad|vendido|ganancia|comision|neta}`, `rent-otras-comisiones`, `rent-vacio` y `rent-error`;
- mapa: `mapa-dias`, `mapa-grupo-{ESTRELLA|GANCHO|INMOVILIZADO|A_REVISAR}`, `mapa-fila`, `mapa-celda-{tickets|vendido|neta|margen}` y `mapa-vacio`.

El «≈» es un `<span aria-label="estimada">` (decisión 3).

**Pruebas que fallan primero (tanda 1, Vitest; e2e no, porque el modal todavía no tiene entrada):**
- `src/lib/periodo.test.ts`:
  - `rangoDe('mes','2026-12-17')` va del 2026-12-01 al 2026-12-17;
  - el rango del 1 al 17 es `'otro'` con las opciones por defecto y `'mes'` con `PERIODOS_CON_MES`;
  - el 2026-12-01, «Este mes» y «Hoy» coinciden y se marca «Hoy» (gana la primera, como el lunes con «Esta semana»);
  - `PERIODOS_RAPIDOS` sigue con 3.
- `src/components/marco/PildorasPeriodo.test.ts` (nuevo, `svelte/server`): por defecto, 3 píldoras y sin «Este mes»; con `conMes`, 4; con `error` y el rango abierto, se ven «✕ Elegí un período de hasta un año.» y `aria-invalid` en las dos fechas.
- `src/lib/rentabilidadApi.test.ts`:
  - **Forma exacta.** El fixture se mapea campo por campo, incluidos `producto_id` y `rubro_id` en null y `cuotas` en null.
  - `rentabilidad` pide `/api/informes/rentabilidad?desde=…&hasta=…`; `mapa(60)` pide `/api/informes/mapa-productos?dias=60`.
  - Un importe no entero hace tirar el pedido.
- `src/lib/rentabilidad.test.ts`:
  - **HU-12 @PC-5 «La rentabilidad neta descuenta la comisión».** La fila de Yerba 1 kg (1000000, 700000, 300000 `real`, 9900 `estimada` y 290100) da Ganancia «$3.000» sin «≈», Comisión «≈ $99» con `estimada` y Neta «$2.901».
  - **CP-66.** Con `comision_tipo` `real` va sin «≈», con `estimada` lleva «≈» y con `ninguna` da «—». Con ganancia `estimada` lleva «≈». La neta nunca lleva marca. −4430 da «− $44,30».
  - `otrasComisiones`: con (120000, 0, 18000) salen solo dos; con ceros, `[]`.
  - `hayEstimadas`, `textoCantidad` (18450 kg, 9200 kg, 42000 u y vacío) y `pasoBarraNeta` (máximo 20 pasos, negativo 0 pasos).
  - **HU-12 @PC-5 «Mapa de productos» y CP-67 en pantalla.**
    - Con el fixture, cada producto está en exactamente un grupo o en `SIN_CLASIFICAR`, que no se muestra; los grupos no se pisan y, sumados, dan todos.
    - El de neta negativa está en «A revisar», con la neta «− $…» y el margen «− 1,5 %».
    - `filasGrupo` ordena por tickets y después por id; dos llamadas dan lo mismo.
    - El Inmovilizado sin ventas da Tickets 0 y Margen «—».
  - `textoPb`, con los casos de arriba.
  - Las cargas: la respuesta vieja se descarta; un 400 da `fecha` con su mensaje y un 500 da `error`; `reintentar` repite.
- `src/components/rentabilidad/CuerpoRentabilidad.test.ts` y `CuerpoMapa.test.ts` (`svelte/server`, como `Flags.test.ts`):
  - con el fixture de HU-12, la fila tiene «$3.000», «≈ $99» con `aria-label="estimada"` y «$2.901»;
  - con avisos, se ven los dos renglones y «Cargar comisiones»;
  - con el error de fecha, cuatro «—»;
  - en el vacío, «Sin ventas en el período.» y no hay leyenda;
  - en el mapa, el grupo Estrella elegido tiene `aria-pressed`, y Gancho vacío muestra «Sin productos en este grupo.».

### Tanda 2: zona `pantalla-configuracion` (Comisiones, con e2e)
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/comisionesApi.ts` | `listar(cuentaId)` devuelve `{vigentes, historial}` en camel. `cargar(cuentaId, {medio, cuotas, comisionPb, vigenteDesde}, pin)` manda exactamente `{"medio","cuotas","comision_pb","vigente_desde","pin"}`; `cuotas` es null fuera de Tarjeta y `vigente_desde` es null si está vacío. |
| `src/lib/comisiones.ts` (+test) | Lo de la conversión de arriba, más las funciones que siguen la tabla. |
| `src/components/configuracion/ModalComisiones.svelte` | Ver abajo de la tabla. |
| `src/components/configuracion/CuentasCobro.svelte` | Botón chico «Comisiones» (`.boton-fila`) entre «Probar» y «Editar» (decisión 8), solo en las cuentas activas y solo si el operador no es Cajero, porque la ruta está vedada. Abre el modal y le devuelve el foco al cerrar. |
| `src/views/Configuracion.svelte` | El modal cuenta en `hayModal`. El lector (RN-15) ya suena el error y avisa con `AVISO_MODAL`; además, el contexto de `instalarLector` toma `instantanea()` y `restaurarInstantanea()` del modal, como hace el editor de atajos, y una ráfaga que llegó al campo se deshace. |

**`src/lib/comisiones.ts`, además de la conversión:**
- `textoMedio(medio, cuotas)`: «Transferencia», «QR», «Tarjeta · 1 pago» (con `null` o 1) y «Tarjeta · 6 cuotas».
- `ordenarVigentes`: Transferencia, QR y Tarjeta, y dentro de Tarjeta por cuotas, empezando por 1 pago (dibujo `Comisiones`).
- `medioInicial(cuenta)`: el primer medio que admite la cuenta (Transferencia, QR, Tarjeta) o, si no admite ninguno, Transferencia. Con «Almacén MP», QR, como el dibujo.
- `campoDeError(mensaje)`:
  - va a **medio** «Elegí Transferencia, QR o Tarjeta.»;
  - van a **cuotas** los dos textos de cuotas;
  - va a **comisión** «La comisión va de 0 % a 100 %.»;
  - van a **fecha** «Esa fecha no es válida.» y «Ya hay una comisión cargada: la nueva rige desde hoy o más adelante.»;
  - todo lo demás va al **renglón bajo el formulario**: `cuenta_inactiva` «Esa cuenta está dada de baja.», 404 «No encontramos esa cuenta de cobro.», `falta_dueno` y otros (decisión 10).
- `motivoPin(medio, cuotas, pb)`: «Comisión de QR de 0,99 %» (dibujo `ComisionesPin`, en una sola línea: `para: ''`) o «Comisión de Tarjeta · 6 cuotas de 22,5 %».
- `fechaCorta` y `fechaHoraCorta` en hora de Buenos Aires: «01/12/2026» y «28/11 10:14».

**`ModalComisiones.svelte`:**
- `MarcoModal` «Comisiones · <cuenta>», 960×660, con `CampoGestion`, `Chips`, `Segmentado`, `TablaGestion`, `EstadoVacio`, tokens y `.boton-gestion-primario`.
- A la izquierda, `Segmentado` «Vigentes | Historial». Vigentes: Medio, Comisión y Desde; vacío, «Todavía no hay comisiones.». Historial: Medio, Comisión, Rige desde y Cargada, del más nuevo al más viejo. Sin usuario (decisión 10).
- A la derecha, la tarjeta `bg-suave` «Nueva comisión»:
  - Medio en `Chips`;
  - Cuotas solo con Tarjeta (`inputmode=numeric`, vacío = 1 pago);
  - Comisión con «%» adentro (`inputmode=decimal`, filtro `entradaComisionPermitida`);
  - Rige desde: campo de fecha con la indicación «Hoy» si está vacío.
- El error va bajo su campo, con «✕», borde `error`, `aria-invalid` y `aria-describedby`.
- Pie: «Guardar comisión · PIN», apagado si la comisión está vacía o mientras envía. Valida en la pantalla: el rango y las cuotas no salen.
- Si todo está bien, el PIN va con `ModalPIN` (`pedirPin`), con `motivoPin`. Con el Dueño verificado va directo, como en las demás secciones. El PIN va en el mismo `POST` (RN-21: el backend valida y audita `CONFIGURACION_CAMBIADA`).
- Un error de PIN deja abierta la ventanita; cualquier otro vuelve al modal según `campoDeError`.
- Si sale bien, vuelve a pedir `GET`, vacía Comisión, Cuotas y Fecha, y conserva el medio.
- Si falla la carga: el panel `AvisoGestion` rojo «✕ No se pudieron cargar las comisiones.» con «Reintentar» (texto nuevo: ver dudas).

`data-testid`:
- botones y modal: `cuenta-comisiones-<id>`, `comisiones` y `comisiones-vista`;
- tablas: `comisiones-vigentes`, `comisiones-historial` y `comision-fila`;
- formulario: `comision-medio-{TRANSFERENCIA|QR|TARJETA}`, `comision-cuotas`, `comision-valor` y `comision-desde`;
- errores: `comision-{campo}-error` y `comisiones-error`;
- `comisiones-guardar`.

**Pruebas que fallan primero (tanda 2):**
- `src/lib/comisiones.test.ts` (RN-26, RN-21):
  - **Conversión % ↔ pb.** Todos los casos de arriba: «0,99» da 99, «0.99» da 99, «22,5» da 2250, «100» da 10000, «100,01» y «150» dan error de rango y «» da vacío. El filtro rechaza «0,999», «1.234,5», «-1», «abc» y «,5». `textoPb` va ida y vuelta: `parsearComision(textoPb(pb) sin « %»)` da `pb` para 0, 1, 80, 99, 1500, 2250, 9999 y 10000.
  - `cuotasParaEnviar`: «» y «1» dan null; «6» da 6; «0», «100» y «1,5» dan error; con QR, null.
  - `campoDeError`, con cada mensaje del contrato; `ordenarVigentes`; `medioInicial`; `motivoPin`; `textoMedio`.
- `src/lib/comisionesApi.test.ts`:
  - el `GET` de un fixture que copia la forma de `comisionSalida` (`comisiones.go` l. 12–20) se mapea entero;
  - **el cuerpo del `POST` exacto:** QR con 99 manda `{"medio":"QR","cuotas":null,"comision_pb":99,"vigente_desde":null,"pin":"…"}`; Tarjeta con 6 y 2250 manda `cuotas: 6`; con fecha manda `"vigente_desde":"2026-11-01"`;
  - el 400 conserva el `mensaje`.
- `e2e/comisiones.spec.ts` (nuevo, backend real con `POS_MP=falso`; cada spec crea su cuenta MANUAL con QR y Tarjeta y un nombre con `Date.now()`, por API con PIN, como `cobro-qr.spec.ts`):
  1. **`CuentasCobroComisiones`.** En cada tarjeta activa, «Comisiones» está entre «Probar» y «Editar». Se abre con el mouse y el título es «Comisiones · <nombre>». **`ComisionesVacia`:** «Todavía no hay comisiones.» y el botón apagado.
  2. **Alta QR 0,99 (`Comisiones`, `ComisionesPin`).** Elegido QR, se escribe «0,99» y se hace clic en «Guardar comisión · PIN». Aparece la ventanita con «Comisión de QR de 0,99 %» y se carga `PIN_E2E`. `waitForRequest` comprueba el cuerpo exacto: `comision_pb: 99`, `cuotas: null` y `vigente_desde: null`. En Vigentes, «QR · 0,99 % · <hoy>»; en Historial, una fila con la hora.
  3. **`ComisionesTarjeta`.** Tarjeta con 6 y «22,5» manda `cuotas: 6` y `comision_pb: 2250`, y se lee «Tarjeta · 6 cuotas · 22,5 %». Tarjeta sin cuotas, con «3,25», manda `cuotas: null` y se lee «Tarjeta · 1 pago».
  4. **`ComisionesError`.** Con «150» se ve «✕ La comisión va de 0 % a 100 %.» bajo el campo, con `aria-invalid`, y no sale ningún `POST` (se cuentan los pedidos). Tipear «0,999» deja «0,99».
  5. **`ComisionesErrorFecha`.** QR con fecha de ayer, cuando ya hay fila, devuelve un 400 del backend. Se ve «✕ Ya hay una comisión cargada: la nueva rige desde hoy o más adelante.» bajo Rige desde y no se inserta nada (el `GET` da el mismo historial).
  6. **PIN (RN-21).** Con un PIN incorrecto, la ventanita sigue abierta con el error y el `GET` no tiene filas nuevas. Si se cancela la ventanita, tampoco se inserta nada.
  7. **Cuenta de baja.** Con el modal abierto se da de baja la cuenta por API; al guardar, «Esa cuenta está dada de baja.» aparece en el renglón bajo el formulario.
  8. **Lector (RN-15).** Con el foco en Comisión se usa `escanearConLector`: `tonosError` sube 1, el campo queda igual y no sale ningún `POST`.
  9. **Carga fallida.** Con `page.route` el `GET` da 500: se ve el panel con «Reintentar» y, sacando la ruta, aparecen las filas.
  10. **Cajero.** Operando como Cajero (como `operador-cajero.spec.ts`), no hay «Comisiones».
  - Capturas de los 8 artboards de Comisiones y de `CuentasCobroComisiones`, con `page.route` para los datos del dibujo («Almacén MP», 4 vigentes y 5 en el historial).

### Tanda 3: zona `caja` (la tiene T-PC5-01; espera a que se suelte)
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/modalesCaja.ts` (+`modalesCaja.rentabilidad.test.ts`) | Bandera opcional `rentabilidad`: `{sinConsultor: true, cancelar: true, confirmar: true, bloqueo: 'modal', tipo: 'ignorar'}`, al lado de `informeControl`. La lectura se ignora con error (RN-15). |
| `src/stores/modalesCaja.svelte.ts` | `abrirRentabilidad` y `cerrarRentabilidad`, como los del Informe de control. |
| `src/views/CajaPC.svelte` | En «Caja y cierres», grupo «Otros», el ítem `{id: 'rentabilidad', texto: 'Rentabilidad'}` va después de `informe-control`: sin tecla, solo si el operador no es Cajero, deshabilitado con `!conOSinTurno`. Esc cierra; Enter va a `confirmar()`. `onCargarComisiones` cierra el modal y navega a `hrefSeccionConfiguracion('cuentas-de-cobro')`. |

**Pruebas (tanda 3):**
- **Vitest.** En `modalesCaja.rentabilidad.test.ts`, la bandera existe, `tipoModalCaja` da `'ignorar'` y Esc y Enter van a `rentabilidad`. Si `caracterizacion-modales` o las pruebas de `BANDERAS_MODAL` cuentan las banderas, se ajustan.
- **`e2e/rentabilidad.spec.ts`** (nuevo):
  1. **HU-12 @PC-5 «La rentabilidad neta descuenta la comisión»** (backend real).
     - Se arma una cuenta MANUAL «Almacén MP <ts>» con QR, con la comisión de QR en 99 cargada por API con PIN.
     - Se arma «Yerba 1kg <ts>» a $10.000, con costo real de $7.000: se carga por la vía de `compras.spec.ts` si con `costo_centavos` del alta la ganancia no sale `real`, y la primera aserción mira `ganancia_tipo === 'real'` en la respuesta.
     - Se vende con QR por esa cuenta en modo Manual, con los helpers de `ayudas-medios`.
     - En «Caja y cierres» se abre «Rentabilidad», que arranca en «Este mes»: el pedido lleva `desde` = día 1. Después se elige «Hoy».
     - La fila de Yerba muestra Ganancia «$3.000» sin «≈», Comisión «≈ $99» con `aria-label="estimada"` y Neta «$2.901».
  2. **CP-67 (cambio de comisión).** Se carga hoy la comisión de QR en 500 pb por API con PIN; al volver a abrir, la neta de Yerba sigue en «$2.901».
  3. **HU-12 @PC-5 «Mapa de productos» y CP-67** (backend real).
     - «Fideos <ts>» a $1.000, con costo real de $2.000 y una venta en efectivo.
     - En «Mapa de productos», con 30 días, la fila está solo en «A revisar», con la neta y el margen negativos, y no aparece en Estrella, Gancho ni Inmovilizado (se hace clic en cada tarjeta).
     - Cada producto aparece en un solo grupo: se juntan los `data-producto-id` de las cuatro tablas y no hay repetidos.
     - Se vuelve a cargar: las tablas dan el mismo texto.
     - «60 días» pide `dias=60`.
  4. **Estados del dibujo** (`page.route` con los fixtures): `Rentabilidad` y `RentabilidadAvisos`, con la franja «Otras comisiones» y los dos avisos; «Cargar comisiones» cierra el modal y deja `#/configuracion/cuentas-de-cobro`. También `RentabilidadRubro`, `RentabilidadVacia`, `RentabilidadError` («Reintentar» con un solo pedido) y `MapaProductos`, `MapaProductosARevisar` y `MapaProductosGrupoVacio`, con capturas para el comparador.
  5. **`RentabilidadFecha`** (backend real). En «Otro rango», del 01/10/2025 al 12/12/2026, se ve «✕ Elegí un período de hasta un año.» bajo la fila, con las fechas en rojo, las tarjetas en «—» y la tabla en blanco.
  6. **Mouse y táctil (ADR 0028).** Todo lo anterior se hace con clics; no hace falta ninguna tecla.
  7. **Lector (RN-15).** Con el modal abierto se usa `escanearConLector(EAN_COCA)`: `tonosError` sube 1, el ticket no cambia y el modal sigue abierto.
  8. **Cajero.** En «Caja y cierres» no está «Rentabilidad».
- **Specs existentes.** `informe-ventas.spec.ts` e `informe-control.spec.ts` siguen con 3 píldoras, sin cambios. Se revisan las aserciones que cuentan los ítems del menú «Caja y cierres» (`caja-diseno*`).

### Diferencias deliberadas contra el dibujo
1. **Hay que confirmarla.** El artboard `Rentabilidad` («B · Rentabilidad», la vitrina de la variante Almacén) tiene otro armado: panel oscuro a la izquierda con «Otras comisiones» y una lista con barras. Contradice a `RentabilidadAvisos`, `RentabilidadRubro`, `RentabilidadVacia`, `RentabilidadFecha` y `RentabilidadError`, y a las decisiones 2 y 4 (cuatro tarjetas y franja al pie). Se programa como los cinco hermanos; `Rentabilidad` se compara contra `RentabilidadAvisos` sin la caja de avisos.
2. Los negativos van con «− » (U+2212), como `cierre.ts`; el dibujo usa «– ».
3. El margen del mapa se muestra exacto, hasta con 2 decimales («29,37 %»), sin redondear; el dibujo solo tiene ejemplos de 1 decimal.
4. La leyenda «≈ Estimada» se ve solo si hay algún «≈» en pantalla; así coincide con Vacía, Error y GrupoVacío.
5. Avisos en el mapa, Comisiones con la cuenta de baja o con el Cajero, y errores de PIN y de carga del modal: no están dibujados y se resuelven como dicen las decisiones 5 y 10.
6. «Rige desde» vacío muestra «Hoy» con una indicación sobre el campo de fecha nativo. Si Chromium no deja igualarlo, se anota.
7. Los importes, las cantidades de los grupos y el menú lateral dependen de la base; solo se igualan en las capturas con `page.route`.
8. Lo que encuentre el comparador (`disenador`, trabajo C) se corrige o se lista en `ESTADO.md`, en «Diferencias con el lienzo».

### Verificación por tanda y revisores
- **Tanda 0:** `go test ./internal/pagos/...`.
- **Tandas 1 a 3:** `make test-frontend`, y en 2 y 3 `make test-e2e SPEC="e2e/comisiones.spec.ts"` y `e2e/rentabilidad.spec.ts`, más las specs que se ajusten.
- **Al cierre:** `make test`, `make lint` y `make test-e2e` completo.
- Comparación lado a lado de los 17 dibujos; los pares quedan en `../pos-rediseno/T-PC5-06/`.
- **Revisores:** revisor-alcance, revisor-dinero (formato y conversión % ↔ pb), revisor-pruebas, revisor-caja (tanda 3, sección 1 de `diseno-mostrador`), disenador (trabajo C) y verificador. Al final, el Dueño delegado (riesgo alto).

### Plan v2: veredicto y abogado del diablo (2026-12-17)
**Dueño delegado: APROBADO** (dudas 1–7 resueltas como propone el plan: se sigue a los hermanos de `Rentabilidad`, `conMes` apagado por defecto, «− » U+2212, día 1 = «Hoy», «Rige desde» vacío = `null`). Condición: en `rentabilidad.spec.ts` la comisión nueva de CP-67 se manda con `vigente_desde: null`.

**Abogado del diablo (18 objeciones), triage:**
- Se aplican como condiciones de implementación:
  - (2) El `motivoPin` del alta dice cuenta, medio, porcentaje y fecha: «Guardar 0,99 % para QR en Almacén MP desde hoy.» (o «desde el dd/mm/aaaa»), para que un «99» por «0,99» se vea antes del PIN.
  - (4) Tras un error que no es 400 ni de PIN (red, 500), el modal vuelve a pedir el `GET` antes de dejar reintentar: si la fila ya se guardó, aparece en la lista.
  - (5) `409 pin_requerido` abre `ModalPIN` (igual que el primer guardado sin Dueño verificado), no queda como renglón rojo.
  - (6)(7)(8) Lector (RN-15): una ráfaga nunca envía el `POST` ni activa un botón; en Comisiones el campo se restaura con la instantánea; con `ModalPIN` abierto la ráfaga se ignora con error y no sale ningún pedido; en Rentabilidad una ráfaga con el foco en una fecha o en «Cargar comisiones» no cambia el período ni navega. Pruebas: Vitest del filtro y e2e con código corto («04») y con foco en la fecha.
  - (9) Filtro: «,5», «,» y «.» se rechazan (la regla pasa a `^\d{1,3}([.,]\d{0,2})?$` o vacío); «5,» da 500; «0,9» da 90; «0,09» da 9; los espacios al pegar se recortan antes de filtrar.
  - (11) Una fila con fecha futura no está en `vigentes` (el backend lista lo que rige hoy): tras guardarla el modal pasa a «Historial», donde se ve con su «Rige desde».
  - (12) `pasoBarraNeta` con máximo ≤ 0 da 0 pasos (sin dividir por cero); prueba.
  - (13) Todo importe y cantidad negativos pasan por `importeConSigno` / el mismo «− »; `ninguna` con comisión ≠ 0 muestra el importe sin «≈» (nunca se oculta dinero); prueba.
  - (16) Claves de `each` por índice + id; `data-producto-id` solo si hay id; `filasGrupo` desempata por nombre y después por índice.
  - (17) La e2e verifica el rango pedido (`desde` = día 1 del mes), no la píldora apretada.
  - (18) `rotuloPeriodo` cubre `'mes'` (prueba) y `svelte-check` sobre las tres pantallas que usan el componente.
- Ya resueltas en el backend: (3) con filas previas, una fecha de hoy rige desde ahora (`servicio/comisiones.go`); (10) `CuotasEfectivas` unifica `null` y 1.
- No se aplican (diseño aprobado por el Dueño): (1) y (14) marcas — decisiones 3 y 7 de `diseno.md`; (15) rótulo «Ganancia neta» — decisión 5 del Dueño.
