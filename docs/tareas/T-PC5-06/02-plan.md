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
