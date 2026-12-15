# Plan — T-PC5-12 Combos sugeridos y resultado de ofertas

Estado: **borrador**

## Resumen (lo que ve el Dueño)
Por API (pantalla diferida), el Dueño pide «Combos sugeridos»: el sistema mira las ventas de los últimos 90 días y lista pares y ternas que se compran juntos («Hamburguesa + Pan → Cheddar»), con tickets, frecuencia relativa y el descuento máximo seguro de RN-25. Aceptar una sugerencia crea una venta cruzada en BORRADOR (`origen=SUGERIDA`), que no toca la caja hasta que la active (con el piso y el PIN que ya existen). Para cada oferta, `GET …/resultado` da avisos mostrados y aceptados, ventas asociadas y margen (real o estimado, con la comisión de T-PC5-06). Todo es local, sin IA y sin red. Se prueba con `make test`.

Huecos del análisis: se toman todas las recomendaciones (1a, 2a, 3a, 4a, 5a, 6a, 7b, 8a, 9a, 10a).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/ofertas/dominio/combos.go` (+`_test`) | nuevo | `TicketProductos`, `ConfigCombos` (+`Validar`, `PorDefecto`) y `ContarCombos`: conteo puro de pares y ternas (apriori, `minimo_tickets`), roles disparador/complemento, frecuencia en pb, orden |
| `backend/internal/ofertas/servicio/combos.go` (+`_test`) | nuevo | `Sugerencias`, `AceptarSugerencia`, `Resultado` |
| `backend/internal/ofertas/servicio/ofertas.go` | modif. | `Crear` pasa a un `crear` interno con `origen` y controles extra dentro de la transacción (sin cambiar la conducta de `Crear`); `Activar` llama a `Solapadas` con la firma nueva (`incluirBorradores=false`, misma conducta) |
| `backend/internal/ofertas/servicio/servicio.go` | modif. | puerto `Ventas` (`ProductosPorTicket`, `ResultadoVentas(ofertaID)`), `ConVentas`; en `Repositorio`: `ContarAvisos`, `Duplicada` y la firma nueva de `Solapadas` |
| `backend/internal/ofertas/adaptadores/sqlite/repositorio.go` | modif. | `ContarAvisos(oferta_id)` (mostrados y aceptados de `oferta_aviso`); `Solapadas(…, incluirBorradores bool)`; `Duplicada(disparadores, complemento)`: una consulta sobre `oferta`/`oferta_producto` con `estado IN ('BORRADOR','ACTIVA') AND deleted_at IS NULL`, sin vigencia, que devuelve id y título |
| `backend/internal/ofertas/adaptadores/ventas/adaptador.go` | nuevo | implementa `servicio.Ventas` sobre `pos/servicio` (como `adaptadores/catalogo`) |
| `backend/internal/ofertas/adaptadores/http/{rutas,salida}.go` | modif. | 3 rutas nuevas y su salida (`S`, `R`) |
| `backend/internal/pos/servicio/ofertas_analisis.go` (+`_test`) | nuevo | `ProductosPorTicket(desde, hasta)` y `RentabilidadOferta(ofertaID)` |
| `backend/internal/pos/adaptadores/sqlite/ofertas_analisis.go` (+`_test`) | nuevo | la consulta agregada de 90 días (con `JOIN producto`); `VentasDeOferta(ofertaID)` sobre `item_venta_oferta`; cargador `DatosRentabilidadVentas(ids)` en lotes (reusa los armadores de `rentabilidad.go`; `DatosRentabilidad(desde, hasta)` no cambia) |
| `backend/internal/pos/dominio/rentabilidad.go` (+`_test`) | modif. | `ArmarRentabilidadOferta`: el mismo `calcRent` con filtro opcional, salida `oferta` y `conjunto`; `OfertaID` en `LineaDevolucionRentabilidad` |
| `backend/internal/shared/permisos/rutas.go` | modif. | las 3 rutas, vedadas al Cajero |
| `backend/cmd/server/{main,combos}.go` (+`combos_test.go`, `ofertas_test.go`) | nuevo/modif. | cargar `config/combos.json` (inválido corta el arranque), cablear `ConVentas`, prueba de punta a punta |
| `config/combos.json` | nuevo | `{"minimo_tickets":5,"maximo_sugerencias":20,"vigencia_dias":30}` |
| `docs/decisiones/<N>-combos-sugeridos.md` | nuevo | ADR (número reservado con `reservar.py`; no se asume 0058) |
| `CHANGELOG.md`, `docs/tareas/FRONTEND-PENDIENTE.md`, `docs/ideas.md` | modif. | al cerrar; idea de pesables en combos |

## Diseño
- **Módulos.** `ofertas` es dueño del análisis, del piso y del resultado. Lee las ventas por un puerto `Ventas`, con un adaptador `ofertas/adaptadores/ventas` que llama a `pos/servicio`. `pos` no importa `ofertas` ni al revés. No hay ciclo: `pos/adaptadores/ofertas` → `ofertas/servicio` y `ofertas/adaptadores/ventas` → `pos/servicio`. Se cablea en `main.go` después de crear `svcPOS`. Sin sistemas externos: no hay adaptador falso de red. En las pruebas, el puerto `Ventas` tiene un falso en memoria.
- **Consulta agregada única (`ProductosPorTicket`).** `SELECT iv.venta_id, iv.producto_id FROM venta v JOIN item_venta iv ON iv.venta_id = v.id JOIN producto p ON p.id = iv.producto_id AND p.tipo = 'NORMAL' AND p.activo = 1 WHERE v.estado IN ('Confirmada','DevueltaParcial') AND v.fecha_hora >= ? AND v.fecha_hora < ? AND iv.tipo = 'PRODUCTO' AND iv.cantidad_milesimas > iv.devuelto_milesimas GROUP BY iv.venta_id, iv.producto_id ORDER BY 1, 2`. Usa `venta_estado_fecha` e `item_venta_venta`. Quedan afuera genéricos, pesables, bajas, AJUSTE, SENA y ENVASE, líneas suprimidas o devueltas del todo y ventas anuladas. El rango va del inicio del día local de hace 89 días al inicio de mañana (America/Argentina/Buenos_Aires, como `MapaProductos`). Corre solo a pedido, fuera de la caja y en el pool de lectura.
- **Conteo (`ContarCombos`, puro).** Tickets por producto, pares con ≥ `minimo_tickets` y ternas cuyos 3 pares también llegan al mínimo (apriori). **Complemento** = el producto del grupo que aparece en menos tickets (empate: id mayor); los demás son disparadores, ordenados por tickets desc y después por id. Si el cheddar suelto se vende más que la hamburguesa, el complemento es la hamburguesa: los roles salen de los datos y `S` los devuelve explícitos. `tickets_disparadores` = tickets con todos los disparadores. `frecuencia_pb` = `tickets_grupo × 10000 / tickets_disparadores`, truncada con `dinero.MultiplicarDividirHaciaCero`. En el ejemplo: 35/120 = 2916 pb.
- **Pesables (limitación aceptada).** ADR 0054 p.12 admite pesables en CRUZADA, pero esta tarea los deja afuera: el ticket los trae en milésimas y el piso por kg necesita una cantidad que el análisis no fija. Va al ADR como limitación y a `docs/ideas.md`. Los genéricos quedan afuera siempre.
- **Sugerencias (servicio).** 1) `ProductosPorTicket`. 2) `ContarCombos`. 3) `Catalogo.ProductosParaOferta` solo para los ids de los candidatos, como segunda barrera (no está, baja o no `NORMAL` → se descarta). Tampoco se sugiere un grupo si algún producto no tiene costo real > 0 ni margen estimado > 0 (producto o categoría): el estimado con margen 0 da costo = precio. 4) Se arma una `dominio.Oferta` CRUZADA (1 unidad por producto, margen = flag `oferta_margen_minimo_pb`) y se llama a `dominio.Evaluar`, sin duplicar el piso. `descuento_maximo_seguro` (DMS) = el de `Evaluar` (RN-25): es un tope, no el valor por defecto. `descuento_propuesto` = mín(⌊DMS / 2⌋, ⌊precio del complemento / 2⌋) con costo real; con costo estimado (RN-17), mín(⌊DMS / 4⌋, ⌊precio del complemento / 2⌋) y `aviso` = «El costo es estimado: cargá el costo real antes de activarla.». Con la división hacia cero de `dinero`, el complemento conserva al menos la mitad de su precio. 5) `oferta_existente_id` sale de `repo.Duplicada` (la misma consulta del control al aceptar, no de `Listar`). `solapa_con_oferta_id` sale de `repo.Solapadas(…, incluirBorradores=true)` sobre [ahora, ahora + `vigencia_dias`]. `aceptable` = propuesto ≥ 1 y sin duplicado ni solape; si no, se lista igual (con descuento 0 si no hay margen). 6) Orden: `tickets_grupo` desc, `frecuencia_pb` desc, tamaño desc, ids; se corta en `maximo_sugerencias`.
- **Título.** Plantilla fija «D1 + D2 → C» con los nombres del catálogo. La IA queda para T-PC6-09 (RF-85 la marca como opcional).
- **Aceptar.** El cuerpo trae solo `disparadores` y `complemento_id`; el servidor recalcula todo y no confía en números del cliente. **Antes** de abrir la transacción de escritura, en el pool de lectura: `ProductosPorTicket`, `ContarCombos`, el catálogo y `Evaluar`. El grupo, con ese complemento, tiene que seguir siendo candidato con ≥ `minimo_tickets` (no hace falta que esté en el top) y tener propuesto ≥ 1. Después, `crear(origen=SUGERIDA, estado=BORRADOR)` con CRUZADA, `descuento_centavos` = el propuesto (la mitad o la cuarta parte del tope, ver arriba), `margen_minimo_pb` = flag y vigencia [ahora, ahora + `vigencia_dias`]. Dentro de la transacción quedan solo, **en este orden**: 1) duplicado (`repo.Duplicada`) → `409 sugerencia_ya_aceptada`; 2) solape (`repo.Solapadas` con `incluirBorradores=true`: ACTIVA o BORRADOR con `deleted_at IS NULL` y vigencia cruzada) → `409 oferta_solapada`; 3) el `INSERT`. El duplicado va primero porque una oferta igual siempre solapa: así el doble clic da `sugerencia_ya_aceptada`. Una sola conexión de escritura serializa el doble clic. Para cambiar el descuento, el Dueño edita el borrador con el `PUT /api/ofertas/{id}` que ya existe (con su piso y PIN). Nace cumpliendo el piso: sin PIN ni `OFERTA_BAJO_PISO`. Activarla sigue igual que hoy (RN-21, solape solo contra ACTIVA).
- **Resultado (RF-85 b).** Avisos: `repo.ContarAvisos` → `COUNT(*)`, `SUM(aceptado)` de `oferta_aviso`. Ventas y margen: `Ventas.ResultadoVentas(ofertaID)` → `pos.RentabilidadOferta(ofertaID)`: toma los `venta_id` con `SELECT DISTINCT venta_id FROM item_venta WHERE oferta_id = ?` (índice parcial `item_venta_oferta`), carga `DatosRentabilidadVentas(ids)` (esas ventas y todas sus devoluciones hasta ahora) y aplica `ArmarRentabilidadOferta`. **Ventana única:** la pertenencia es por `oferta_id`, sin rango de fechas, para avisos y ventas. `ArmarRentabilidadOferta` es el `calcRent` de T-PC5-06 con un filtro opcional: la comisión de cada venta se reparte entre **todas** sus líneas, como hoy, y solo suman las líneas filtradas. Da dos totales:
  - `oferta`: líneas con `oferta_id = X` o con un AJUSTE activo con `oferta_id = X` que las ajusta (el complemento de CRUZADA). En devoluciones, `OfertaID` en `LineaDevolucionRentabilidad` con el mismo criterio, en SQL con `COALESCE`.
  - `conjunto`: lo de `oferta` más, en cada venta asociada, las líneas completas de los productos disparadores de la oferta (aunque no tengan `oferta_id`). En PRECIO, CANTIDAD y COMBO coincide con `oferta`.
  - `conjunto.cumple_piso` = `ganancia_centavos ≥ margen_requerido_centavos`, con `margen_requerido_centavos` = ⌈`costo_centavos` × `margen_minimo_pb` de la oferta / 10000⌉: la misma regla de `Evaluar` (RN-25, antes de comisión), aplicada a lo vendido. Sin ventas: costo 0, requerido 0, `true`.

  `ventas_asociadas` = ventas `Confirmada` o `DevueltaParcial` con al menos una línea de la oferta no devuelta del todo. Sin filtro, el resultado es idéntico al de hoy: las pruebas de T-PC5-06 corren sin tocar sus valores esperados. `final` = FINALIZADA o `vigencia_hasta < ahora`; una ACTIVA en vigencia da `final:false`. BORRADOR → 409.
- **Datos:** **sin migración** ni tabla nueva. Sugerencias y resultado se derivan al leer. `origen='SUGERIDA'` ya está en el CHECK de 0039; el CHECK de `estado` tiene solo BORRADOR, ACTIVA y FINALIZADA.
- **Estados (7.4):** no toca venta, intento ni comprobante. `oferta`: solo nace en BORRADOR (ADR 0054 p.7).
- **Outbox:** ninguno; no hay efectos posteriores a confirmar.
- **Offline/IA (CP-61):** todo sale de SQLite y del reloj; el flujo de caja no cambia.
- **Frontend:** diferido (ver «Pantalla diferida»).

## Contrato de la API
Las 3 rutas son del Dueño. Con el Cajero: `403 sin_permiso` «Esto lo puede hacer solo el Dueño.». Ninguna pide PIN y ninguna audita: no son acciones de RN-21, y el borrador nace sobre el piso. Errores `{"error":{"codigo","mensaje"}}`; `500 error_interno` «Algo falló. Probá de nuevo.».

| Ruta | Pide | Devuelve | Errores | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/ofertas/sugerencias` | — | `200 {"dias":90,"desde":"2026-09-17","hasta":"2026-12-15","tickets_periodo":0,"minimo_tickets":5,"margen_minimo_pb":1500,"sugerencias":[S]}` | — (lista vacía si no hay ventas) | Dueño |
| `POST /api/ofertas/sugerencias/aceptar` | `{"disparadores":[1,2],"complemento_id":3}` (no lleva descuento: se edita después con `PUT /api/ofertas/{id}`) | `201 {"oferta": <ofertaSalida de GET /api/ofertas/{id}>}` con `estado:"BORRADOR"`, `origen:"SUGERIDA"`, `tipo:"CRUZADA"` | `400 datos_invalidos` «Elegí una sugerencia de la lista.» (vacío, repetidos, complemento entre los disparadores, más de 3 productos); `409 sugerencia_vencida` «Esa sugerencia ya no sale de las ventas. Actualizá los combos sugeridos.»; `409 sin_margen` «Ese combo no deja margen para hacer descuento.»; `409 sugerencia_ya_aceptada` «Ya hay una oferta con esos productos: "<título>". Revisala en Ofertas.» (se evalúa antes que el solape); `409 oferta_solapada` «"<producto>" ya está en la oferta "<título>". Revisala en Ofertas.» | Dueño |
| `GET /api/ofertas/{id}/resultado` | — | `200 R` | `400 datos_invalidos` «El identificador de la oferta no es válido.»; `404 no_existe` «Esa oferta no existe.»; `409 oferta_sin_resultado` «Esa oferta todavía es un borrador: no tiene resultado.» | Dueño |

- `S` = `{"titulo":"Hamburguesa + Pan → Cheddar","disparadores":[{"producto_id":1,"nombre":"Hamburguesa","tickets":120}],"complemento":{"producto_id":3,"nombre":"Cheddar","tickets":35},"tickets_grupo":35,"tickets_disparadores":120,"frecuencia_pb":2916,"precio_normal_centavos":0,"costo_total_centavos":0,"costo_estimado":false,"descuento_maximo_seguro_centavos":0,"descuento_propuesto_centavos":0,"aviso":null,"aceptable":true,"oferta_existente_id":null,"solapa_con_oferta_id":null}`. `aviso` es texto solo con costo estimado.
- `R` = `{"oferta_id":7,"titulo":"…","tipo":"CRUZADA","estado":"FINALIZADA","vigencia_desde":"…Z","vigencia_hasta":"…Z","final":true,"avisos_mostrados":0,"avisos_aceptados":0,"ventas_asociadas":0,"margen_minimo_pb":1500,"oferta":T,"conjunto":T+{"margen_requerido_centavos":0,"cumple_piso":true},"avisos_comision":[{"cuenta_cobro_id":1,"mensaje":"…"}]}`, con `T` = `{"monto_centavos":0,"costo_centavos":0,"ganancia_centavos":0,"comision_centavos":0,"neta_centavos":0,"ganancia_tipo":"real|estimada","comision_tipo":"ninguna|estimada|real"}`. Tipos y avisos, los mismos de `GET /api/informes/rentabilidad`.
- Eventos de WebSocket: ninguno (es una consulta a pedido).

## Pantalla diferida (solo en modo backend)
- «Combos sugeridos»: una sección de Ofertas, con lista de tarjetas (título, roles, tickets, frecuencia, descuento máximo seguro y propuesto, aviso de costo estimado) y botón «Crear borrador». Si no hay margen, el botón va deshabilitado con «Sin margen»; si ya hay oferta, «Ver oferta»; si solapa, «Ya está en otra oferta» con enlace.
- «Resultado» de la oferta: un panel en el detalle de la oferta con avisos, ventas, margen de la oferta y del conjunto (real o estimado) y si el conjunto cumplió el piso.
- Sin teclas nuevas (no es la caja). Falta probar en pantalla: HU-11 @PC-5 «Combo sugerido desde las ventas» (Playwright: ver el título y el descuento, aceptar, ver el borrador), con `ADR 0028` (mouse/táctil).

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| **Tanda 1 — dominio puro** | | | |
| `TestContarCombos_HamburguesaPanCheddar` (120/35 → terna, complemento cheddar, 2916 pb) | tabla | RF-85 a, @PC-5 HU-11 | `ofertas/dominio/combos_test.go` |
| `TestContarCombos_Umbral/Empates/Orden/TernaSoloConParesFrecuentes` | tabla | RF-85 a | ídem |
| `TestContarCombos_CheddarSueltoMasVendido` (complemento = hamburguesa, roles explícitos) | tabla | RF-85 a | ídem |
| `TestConfigCombos_Validar` (0, negativos, faltantes) | tabla | RF-85 a | ídem |
| `TestArmarRentabilidadOferta_*`: solo líneas de la oferta, comisión repartida en toda la venta, complemento CRUZADA por su AJUSTE, devolución resta, anulada no cuenta, costo estimado marcado, sin filtro = `ArmarRentabilidad` | tabla | RF-85 b, RN-17, RN-26 | `pos/dominio/rentabilidad_test.go` |
| `TestArmarRentabilidadOferta_CruzadaConjuntoConDisparadores` (el complemento solo da pérdida, el conjunto da ganancia) | tabla | RF-85 b, RN-25 | ídem |
| `TestArmarRentabilidadOferta_CumplePiso` (en el requerido cumple, un centavo menos no; redondeo hacia arriba; sin ventas = true) | tabla | RN-25 | ídem |
| **Tanda 2 — pos sobre SQLite** | | | |
| `TestProductosPorTicket_Filtros` (fuera de 90 días, anulada, EnCurso, pesable, genérico, dado de baja, AJUSTE, línea suprimida o devuelta del todo) | integración | RF-85 a | `pos/servicio/ofertas_analisis_test.go` |
| `TestRentabilidadOferta_VentasYDevolucionPosterior` | integración | RF-85 b | ídem |
| `TestRentabilidadOferta_SoloVentasDeLaOferta` (venta ajena del mismo día no suma; avisos y ventas en la misma ventana) | integración | RF-85 b | ídem |
| `TestRentabilidadOferta_NoUsaRangoDeFechas` (falso de repositorio cuyo `DatosRentabilidad(desde, hasta)` falla si se lo llama) | integración | RF-85 b | ídem |
| `TestVentasDeOferta_UsaIndiceItemVentaOferta` (`EXPLAIN QUERY PLAN` contiene `item_venta_oferta`) | integración | RF-85 b | `pos/adaptadores/sqlite/ofertas_analisis_test.go` |
| **Tanda 3 — servicio de ofertas** | | | |
| `TestSugerencias_EjemploHU11` (título, DMS, propuesto) | integración | @PC-5 HU-11, RF-85 a | `ofertas/servicio/combos_test.go` |
| `TestSugerencias_DMSCumplePisoYUnCentavoMasNo` | integración | CP-58, RN-25 | ídem |
| `TestSugerencias_PropuestoEsMitadYComplementoConservaMitad` | integración | RN-25 | ídem |
| `TestSugerencias_CostoEstimadoPropuestoCuartoYAviso`, `_CostoCeroSinMargenNoSeSugiere`, `_CostoRealCeroNoSeSugiere` | integración | RN-17, RN-25 | ídem |
| `TestSugerencias_ExcluyeBajaYNoNormal`, `_SinMargenNoAceptable`, `_TopeYOfertaExistente` | integración | RF-85 a | ídem |
| `TestSugerencias_SolapadaNoAceptable` (`solapa_con_oferta_id` con id y `aceptable:false`) | integración | RF-85 a | ídem |
| `TestAceptar_BorradorSugerida` (BORRADOR, SUGERIDA, CRUZADA, descuento = propuesto, vigencia 30 días, sin auditoría) | integración | @PC-5 HU-11, RN-21 | ídem |
| `TestAceptar_Errores` (vencida, sin margen, duplicada, datos inválidos; doble aceptación seguida da `sugerencia_ya_aceptada` y no `oferta_solapada`) | integración | RF-85 a | ídem |
| `TestAceptar_DuplicadoActivaVencidaNoFinalizada` | integración | RF-85 a | ídem |
| `TestAceptar_SolapaConActiva`, `_SolapaConBorrador`, `_SinSolapeFueraDeVigencia` | integración | RF-85 a, RF-84 | ídem |
| `TestAceptar_AnalisisFueraDeLaTransaccion` (falsos de `Ventas` y catálogo que fallan si se los llama con la transacción de escritura abierta: el repositorio de prueba marca la transacción mientras corre) | integración | RF-85 a | ídem |
| `TestResultado_AvisosVentasMargen` (sobre SQLite: afirma `oferta` y `conjunto`, con `cumple_piso`), `_BorradorEs409`, `_ActivaParcial` (`final:false`) | integración | RF-85 b, RF-84, RN-25 | ídem |
| **Tanda 4 — HTTP y arranque** | | | |
| `TestCombos_PuntaAPunta`: ventas sembradas por la caja → `GET sugerencias` → `POST aceptar` → escanear H, P, C en la caja = sin AJUSTE (borrador sin efecto) → activar → vender → `GET resultado` | integración `cmd/server` | @PC-5 HU-11, CP-61, RF-85 b | `cmd/server/ofertas_test.go` |
| `TestCombos_CajeroSinPermiso` (3 rutas → 403) | integración | RN-21 | ídem |
| `TestConfigCombos_InvalidoCortaArranque` / `_SinArchivoPorDefecto` | tabla | RF-85 a | `cmd/server/combos_test.go` |
| Pruebas de rentabilidad de T-PC5-06 sin cambios en sus valores esperados | regresión | RF-22, RN-26 | `pos/dominio/rentabilidad_test.go` y existentes |

## Verificación
- Comandos: `make test`, `make lint`. No hace falta `make test-e2e`: no se toca la caja ni el frontend.
- Criterio manual para el Dueño: ninguno; se hace con la pantalla diferida.
- [Persona]: no aplica.

## Decisiones
- ADR necesario: número a reservar con `scripts/agentes/reservar.py` antes de escribirlo (no se asume 0058). Cubre el algoritmo (pares/ternas, complemento, frecuencia), la exclusión de productos, el descuento propuesto, `config/combos.json`, la aceptación como CRUZADA en BORRADOR la definición de resultado, margen de oferta y conjunto, y la limitación de pesables.
- Migración: **ninguna**. Propuesta al maestro: ninguna. Dependencias nuevas: ninguna.
- Zonas calientes: ninguna (no toca `caja`, `cobro` ni `config-atajos`); `plan` solo al cerrar.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero (`internal/pos`, descuentos y prorrateo), revisor-datos (`**/sqlite*`, `repositorio`), revisor-seguridad (`cmd/server`, permisos), revisor-rendimiento (`SELECT` nuevos sobre `item_venta`/`venta` y el cargador por ids).

## Fuera de alcance
- Pantallas (diferidas); IA para título u orden (T-PC6-09); candidatos por baja rotación o vencimiento (T-PC5-04/05); simulador (hecho en T-PC5-01); grupos de más de 3; tipo COMBO a precio fijo; cambios en la caja.

## Riesgos
- Lectura de 90 días en HDD: una sola consulta indexada, a pedido; ternas solo desde pares frecuentes (descartado: un self-join en SQL, cúbico en tickets grandes).
- Tocar `calcRent` de T-PC5-06: se agrega solo un filtro opcional; las pruebas existentes de rentabilidad tienen que seguir iguales.
- `ProductosParaOferta` consulta de a un producto: se limita a los ids de los candidatos.
- Descartado guardar sugerencias o resultados en tablas: hoy es derivable, sin migración.

## Vuelta 1: abogado del diablo y Dueño delegado (resumen)
Integrado en el cuerpo; se adoptó siempre la opción conservadora.
- AD-1: `R` da `oferta` y `conjunto`; el piso se compara con `conjunto` (`cumple_piso`).
- AD-2: el propuesto es la mitad del tope (sin elegir descuento al aceptar: se edita con el `PUT` existente).
- AD-3/AD-4: al aceptar, duplicado (estado no finalizado, sin vigencia, en SQL) antes que solape (ACTIVA o BORRADOR).
- AD-5: costo estimado → un cuarto del tope y aviso; sin costo real ni margen estimado no se sugiere.
- AD-6: roles de los datos; pesables afuera como limitación aceptada.
- AD-7: resultado por `oferta_id` con `item_venta_oferta` y cargador por ids, ventana única.
- AD-8: análisis en el pool de lectura, antes de la transacción; bajas filtradas en SQL.
- Delegado: título por plantilla; ACTIVA en vigencia = `final:false`; ADR reservado; T-PC5-06 sin tocar valores esperados.
