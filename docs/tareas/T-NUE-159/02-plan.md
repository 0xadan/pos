# Plan — T-NUE-159 Oferta por categoría

Estado: **aprobado por delegación del Dueño (2026-12-31)** · Riesgo: **alto** (cálculo del ticket, devolución, una re-evaluación que cruza tres módulos)

> **Ajuste del orquestador:** `.claude/rules/dinero.md` no se edita en esta tarea (las reglas de los agentes las cambia el Dueño): el cambio se le propone en el resumen final.
> **Ajustes por las láminas (2026-12-31, `laminas.md`), mandan sobre el texto de abajo:**
> 1. **Orden de los motivos:** `SIN_COSTO` > `NO_LLEGA_AL_MARGEN` > `NO_CUBRE_COMISION` (así lo dibuja la lámina aprobada: Leche La Martona, $50 · 3,8 %, dice «No llega a tu margen» aunque tampoco cubre la comisión). Un producto participa solo si pasa las tres.
> 2. `400 datos_invalidos` suma `"campo": "categoria_id" | "descuento_pb"`.
> 3. Categoría sin productos (`total: 0`): `409 sin_participantes` con «<Categoría> no tiene productos para esta oferta.».
> 4. `afuera` llega ordenada: salidos del último al primero, después por motivo, y al final los que se pueden sumar; `salio_en` se conserva en `VUELVE_A_CUMPLIR`.
> 5. Sin comisión cargada: `"comision": {"pb":0,"medio":null,"cuotas_pb":0}`. El `AJUSTE` del ticket lleva de descripción «Oferta: <título de la oferta>», como toda oferta. Tras un `409 no_cumple` la pantalla vuelve a leer la ficha.

## Resumen (lo que ve el Dueño)
En Ofertas aparece el tipo «Por categoría»: un porcentaje para los productos de una categoría. Participan solo los que tienen costo cargado, conservan el margen mínimo y no quedan bajo el costo con la comisión más alta. Los demás se listan con su motivo. Si uno deja de cumplir, sale solo y se avisa; vuelve únicamente con «Sumarlo». Tiene cartel de 80 mm, A4 y WhatsApp. No se puede forzar con PIN. Se prueba con CP-134, CP-135, CP-146 y CP-147.

## Archivos
| Archivo (`backend/internal/` salvo aviso) | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0149_oferta_categoria.sql` | nuevo | Columnas de `oferta`, tabla `oferta_participante` y su vista |
| `backend/migrations/{esquema,oferta_escalera}_test.go`, `cruces_tablas_test.go` | modif. | Tabla nueva. La prueba de la 0148 inserta una `CATEGORIA` sin categoría: tiene que migrar solo hasta la 0148 |
| `shared/dinero/dinero.go` | modif. | `DescuentoTruncado(importe, pb)`: la única cuenta del porcentaje, para `ofertas` y `pos` |
| `ofertas/dominio/participantes.go` | nuevo | Evaluador por producto, motivos, situación y resumen. No sabe de categorías |
| `ofertas/dominio/{oferta,piso,apagado,partes,cartel,publicacion,cartel_colgado}.go` | modif. | Tipo `CATEGORIA`, evaluación general, textos y aviso de cartel |
| `ofertas/servicio/participantes.go` | nuevo | Fijar al activar, revisar, aceptar, listar salidas; puerto `Comisiones` |
| `ofertas/servicio/{servicio,ofertas,apagado,caja,combos,ritmo,sin_oferta,carteles,cola_cartel,cartel_colgado,publicacion}.go` | modif. | Alta, edición, caja, resultado, cartel |
| `ofertas/adaptadores/sqlite/participantes.go`, `ofertas/adaptadores/pagos/adaptador.go`, `ofertas/adaptadores/http/participantes.go` | nuevo | Tabla; comisión más alta; rutas nuevas |
| `ofertas/adaptadores/{sqlite/repositorio,catalogo/adaptador,http/{rutas,salida,copia,combos,publicacion}}.go` | modif. | Columnas, `Solapadas`, lectura por categoría, contrato |
| `pagos/dominio/comision.go`, `pagos/servicio/{comisiones,servicio}.go` | modif. | `ComisionMasAlta`; puerto `AlCambiarComisiones` |
| `pagos/adaptadores/ofertas/adaptador.go` | nuevo | Avisa a `ofertas` en la misma transacción |
| `catalogo/servicio/{productos,categorizacion}.go`, `catalogo/adaptadores/{sqlite/productos,ofertas/ofertas}.go` | modif. | Avisar cambio de categoría y baja; leer una categoría en una consulta; ficha del producto |
| `pos/dominio/ofertas_categoria.go` | nuevo | Porcentaje por línea, reparto por unidad, precio rebajado |
| `pos/dominio/{ofertas,ofertas_competencia,ofertas_menos_juegos,margen_ajuste,consultor}.go` | modif. | Sumar el tipo; «salió» por producto |
| `pos/servicio/{ofertas,ticket,ofertas_analisis}.go`, `pos/adaptadores/{ofertas/adaptador,sqlite/ofertas_analisis}.go` | modif. | Ítems con `Fuera`, etiqueta con importe, devolución, unidades y kilos |
| `compras_ia/adaptadores/{herramientas,ofertas}/ofertas.go`, `shared/permisos/rutas.go`, `backend/cmd/server/main.go` | modif. | El asistente la lee; rutas del Dueño; cableado |
| `frontend/src/components/ofertas/{ParticipantesOferta,ConvieneParticipantes}.svelte`, `lib/participantesOferta.ts` | nuevo | «Quedan afuera solos» y «¿Conviene?»; los reutiliza T-NUE-160 |
| `frontend/src/components/ofertas/{FichaOferta,ListaOfertas,PanelResultado}.svelte`, `views/Hoy.svelte` | modif. | Ficha, «Salió N producto», franja |
| `frontend/src/lib/{ofertasApi,ofertasVista,combosApi,resultadoOferta,margenOferta,hoyVista,ticket,fichaProductoApi,consultorFichaApi,auditoriaVista,cartelesApi,cartelesModelos,publicacionApi}.ts` | modif. | Contrato y textos |
| `frontend/src/components/carteles/moldes/{Molde80Vertical,MoldeA4,MoldeLista}.svelte`, `moldes/dibujoA4.ts`, `lib/publicar/{piezaVarias,piezaFotos}.ts`, `celular/lib/{ofertasCelular,fichaCelular}.ts` | modif. | Cartel, imagen y celular |
| `docs/sistema/` (ofertas, carteles, pos-ticket, cobros, catálogo, flujos, datos, generado), `.claude/rules/dinero.md`, `CHANGELOG.md`, ADR 0155, propuesta 0195 | modif. / nuevo | Mismo commit |

## Migración `0149_oferta_categoria.sql` (número libre; `ADD COLUMN` y vista probados en SQLite)
- `oferta.categoria_id INTEGER REFERENCES categoria(id) CHECK ((tipo = 'CATEGORIA') = (categoria_id IS NOT NULL))`. No rehace la tabla.
- `oferta.salidas_vistas_id INTEGER NOT NULL DEFAULT 0`: última fila de participante que el Dueño vio (apaga la franja).
- `oferta_participante(id, oferta_id FK, producto_id FK, participa 0/1, motivo, subio_costo 0/1, precio_centavos, costo_centavos, comision_pb, usuario_id FK NULL, creado_en)`, STRICT, índice `(oferta_id, producto_id, id)`. **Solo agregado**: triggers contra `UPDATE`, `DELETE` y reemplazo, y otro que exige tipo `CATEGORIA` o `MONTO`. Cada fila es un cambio y manda la última. `participa = 1` lleva `motivo` NULL; `usuario_id` va solo en lo aceptado.
- Motivos: `SIN_COSTO`, `NO_CUBRE_COMISION`, `NO_LLEGA_AL_MARGEN`, `OTRA_CATEGORIA`, `DADO_DE_BAJA`, `NO_ADMITIDO` (precio libre o sin precio). La lista la valida el dominio.
- Vista `oferta_participante_vigente`: la última fila de cada producto más `participo` (alguna vez entró).

## Diseño
**1. Piso por producto (`ofertas/dominio`, RN-31).** `EvaluarProducto(ItemOferta, descuentoPB, margenPB, ComisionAlta) ProductoEvaluado`, sobre 1 unidad o 1 kg. Precio con oferta = precio − `DescuentoTruncado`. Motivos en orden: sin `CostoReal` → `SIN_COSTO`; precio − `AplicarPorcentaje(precio, comisión)` < costo → `NO_CUBRE_COMISION`; precio − costo < `MargenRequerido` → `NO_LLEGA_AL_MARGEN`. El costo estimado se muestra, pero no habilita.
- `Evaluar` de una `CATEGORIA` es la del participante que menos deja (por porcentaje): así «Ganás» de la lista sale sin cambios. `BajoCosto` devuelve siempre «no»: esta oferta nunca se apaga entera ni entra en `OFERTA_BAJO_PISO`.
- **Comisión:** puerto `ofertas/servicio.Comisiones.ComisionMasAlta(ctx, q) (ComisionAlta{PB, Medio, CuotasPB}, error)`. La cuenta vive en `pagos/dominio.ComisionMasAlta(cuentas, filas, ahora)`: máximo de `TarifaVigente` entre cuentas activas; sin filas, 0. `CuotasPB` es solo para mostrarla aparte (RN-31).

**2. Estado de los participantes.**
- *Alta activa o «Activar»:* dentro de la transacción se evalúa la categoría y se guarda una fila por producto, con los que quedan afuera incluidos. Con 0 que cumplan, `409 sin_participantes`. Un borrador no guarda filas: se calcula al leer.
- *Editar sin ventas:* si cambia la categoría o el tipo, se fija de nuevo y los anteriores salen. Si cambian porcentaje o margen, solo salen los que dejan de cumplir; los que pasan a cumplir piden «Sumarlo». Con ventas, `modificarConVentas` compara también la categoría.
- *Situación al leer:* participa, `NO_CUMPLE`, `NUEVO` (cumple y no tiene fila, o volvió de `OTRA_CATEGORIA` o `DADO_DE_BAJA`) o `VUELVE_A_CUMPLIR`. Un producto de otra categoría no se lista.

**3. Re-evaluación.** `revisarParticipantes(ctx, tx, g, cambiados)` inserta una fila de salida por cada participante que ya no cumple; nunca hace entrar. Un producto dado de alta o reactivado no guarda nada: aparece como `NUEVO` al leer.
| Qué cambia | Cómo llega, en la misma transacción |
| :--- | :--- |
| Costo o precio (compra, edición, aumento, grupo, importador) | `PreciosCambiados` → `RevisarCostos`, que hoy mira `g.Items`: suma el caso |
| Categoría o baja | `guardar` y `BajaProducto` llaman a `anotarCambio`; `categorizacion.go` pasa a `enTxConPrecios` |
| Comisión; baja o reactivación de una cuenta | `pagos/servicio.AlCambiarComisiones.ComisionesCambiadas(ctx, tx)`, en `CargarComision` y `cambiarEstadoCuenta` |
| Margen o porcentaje | En el guardado |
| Comisión con fecha futura | `RevisarTodas` al arrancar. **Se mueve en `main.go` después de cablear `pagos`**: hoy corre antes y miraría comisión 0 |
- Red de seguridad, como en T-NUE-157: la caja evalúa al leer, y el que no cumple va como «salió» aunque falte la fila. Con 0 participantes sigue `ACTIVA` y no aplica. No se imprime ni entra en «las vigentes».

**4. Ticket (`pos/dominio`).** `OfertaTicket.Items` lleva los que participan y los que alguna vez entraron, con `ItemOfertaTicket.Fuera`.
- La línea queda libre (`OfertaID` nil) a precio normal. El descuento es un `AJUSTE` por línea: `DescuentoTruncado(importe de la línea)`. Solo `ItemProducto` sin pack y `ItemPesable` por gramos. Se calcula sin mirar las demás líneas, así que no hay resto que prorratear.
- **Competencia (RN-18):** la categoría **no une grupos en disputa**: se suma a cada grupo que ya arman las otras ofertas. Si uniera, todos los combos de Lácteos irían a una sola búsqueda y se agotaría `maxPruebas`. El reparto sigue siendo exacto, porque su descuento no depende de otras líneas.
- Dentro de un grupo, toma lo que dejan libre cantidad, combo, cruzada y escalera: por línea va la mejor entre precio y categorías; empate, la más reciente. Dos categorías que se pisan se resuelven igual. Una oferta de otro tipo que estaba sola entra en disputa solo si comparte una línea libre con la categoría.
- **Cruzada (CP-147):** sus disparadores consumen las unidades, así que no reciben el porcentaje. Sin complemento no aplica y el disparador lo lleva; lo pierde si después conviene la cruzada.
- **Cuándo se fija:** en cada recálculo, una línea toma el descuento si el producto participa **y su precio no es menor al de hoy** (el piso se miró con ese precio). Lo puesto no se pierde: con el producto `Fuera`, la oferta terminada o el precio cambiado se topea con `puestoPorLinea`, como una apagada. Una unidad nueva de un producto `Fuera` va en otra línea (`sinApagadas`) y paga el normal (CP-135, también en espera).
- `ofertasDelTicket` descarta las terminadas que solo estaban en un `AJUSTE` bajado con Supr: la categoría se exceptúa, si no perdería lo ya cargado.
- **Por importe tecleado (RN-06):** se cobra lo pedido y suben los gramos, con el precio por kilo rebajado en la línea (`OfertaTipo` `CATEGORIA`), si le gana a la oferta por kilo. Con **etiqueta con importe**, el servicio saca las categorías antes de `ConOfertaPorKilo`; con peso impreso, va como por gramos.
- **Regla de no cambio:** sin una `CATEGORIA` en la lista corre el código de hoy. `TestVectoresTicket_RF95` no se regenera.

**5. Devolución.** `controlarDevolucionConOferta` saltea `CATEGORIA`: una parte se devuelve por lo pagado, con el prorrateo de siempre. Si la misma línea tiene además otra oferta con ajuste, rige la regla de esa. La nota de crédito usa ese monto: nunca supera la factura.

**6. Aceptar.** «Sumarlo» vuelve a evaluar dentro de la transacción, agrega la fila con `usuario_id` y audita `OFERTA_PRODUCTO_ACEPTADO` (oferta, producto, precio, costo, margen, comisión). Solo el Dueño, sin PIN (RN-21), con la oferta activa y no vencida. Repetirlo responde igual y no audita de nuevo. Encargado, celular y asistente no crean ni editan este tipo (RN-30).

**7. Lecturas.**
- *Velocidad:* `ProductosParaOferta` hace varias consultas por producto. Para esto se agrega al puerto `Catalogo` `ProductosDeCategoria(ctx, q, categoriaID)`, una sola consulta, sin códigos ni fotos.
- *Caja:* búsqueda, panel, consulta de precio y visor muestran el precio rebajado en el campo de oferta que ya existe (`MejorPrecioOferta` suma el tipo): sin cambio de contrato. Consultor: «10 % menos: $900 hasta el 31/01». Ficha del producto: precio rebajado, nunca $0.
- *«Cómo le fue»:* ritmo y ganancia se suman por producto que entró alguna vez, con una consulta para todos. Unidades y kilos van separados: «212 u. y 3,4 kg».
- *Avisos:* «Subió el costo y 2 productos salieron solos de su oferta.» en Ofertas y en Hoy, hasta abrir la ficha. Si no fue el costo, «2 productos salieron solos de su oferta.». El estado «Salió N producto» dura mientras haya salidos sin aceptar; no cuenta los que cambiaron de categoría o se dieron de baja.
- *«Sacá el cartel»:* con 0 participantes, si hay un cartel impreso sin sacar. Usa `oferta_cartel` y «Ya lo saqué», sin tabla nueva.
- *Se pisa con:* `Solapadas` une `oferta_item` con los participantes vigentes.

**8. Cartel y WhatsApp.** `partes.modelos`: `vertical: ["categoria"]`, `a4: ["categoria"]`, sin tira ni horizontal; un modelo subido se rechaza, como en la escalera. Textos de la lámina: «OFERTA / LÁCTEOS / 10 % / MENOS / en productos participantes / Martes y jueves / hasta el 31/01/2027». La versión usa categoría y porcentaje, no los participantes: el papel sigue valiendo si sale uno. WhatsApp: «10 % menos en Lácteos, en productos participantes», sin precios. Copia del celular: va en `no_aplican`.

**9. Pantalla.** Selector de seis tipos: se agrega «Por categoría» y no se muestran «Por monto» ni «Sorteos». Con este tipo la ficha cambia productos y precio por Categoría y Descuento. `ParticipantesOferta` tiene scroll propio, y «se pisa con…» reutiliza el aviso actual. Sin teclas nuevas: selector y «Sumarlo» se alcanzan con Tab y mouse.

### Estados visibles sin lámina (para `disenador`)
1. Ficha nueva, borrador y terminada; selector abierto; categoría sin productos; 0 que cumplan al guardar; vigente con 0; ninguno afuera; lista larga.
2. Fila «Vuelve a cumplir» con «Sumarlo»; «Sumarlo» en curso y con error; comisión de las cuotas; sin comisión cargada.
3. Hoy: franja de salidos y «Sacá el cartel» por quedar sin productos. Lista: vigente sin productos.
4. Cartel A4, renglón en la lista impresa, imagen de WhatsApp y cartel con nombre de categoría largo.

## Contrato de la API
Rutas solo del Dueño; las nuevas se agregan a `permisos/rutas.go`. Eventos de WebSocket: ninguno.
| Ruta | Pide | Devuelve | Errores | PIN |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/ofertas`, `PUT /api/ofertas/{id}`, `POST …/simular` | `{"tipo":"CATEGORIA","categoria_id":7,"descuento_pb":1000,"margen_minimo_pb":1000,…}`, sin `items`, precios ni grupo | `{oferta}`; simular suma `participantes` | `400 datos_invalidos`: «Elegí una categoría.» · «El descuento va de 0,01 % a 99,99 %.»; `409 sin_participantes`: «Ningún producto de Lácteos llega a tu margen con ese descuento.»; `409 oferta_con_ventas` | no; `forzar_bajo_piso` no tiene efecto |
| `POST /api/ofertas/{id}/activar` | igual que hoy | igual | suma `409 sin_participantes` | no |
| `GET /api/ofertas/{id}` | — | Suma `categoria: {"id":7,"nombre":"Lácteos"} \| null` y `participantes` (null en los demás tipos) | — | no |
| `GET /api/ofertas` | — | Suma `categoria`, `participan: 18` y `salidos: 1` | — | no |
| `POST /api/ofertas/{id}/participantes/{producto_id}/aceptar` **nueva** | — | `{"participantes":{…}}` | `404 no_existe`; `409 no_cumple`: «Ese producto ya no llega a tu margen.»; `409 transicion_invalida`: «Esa oferta no está vigente.» | no |
| `GET /api/ofertas/salidas` **nueva** | — | `{"salidas":[{"oferta_id":12,"titulo":"Lácteos 10 % menos","por_costo":true,"productos":["Manteca Sancor 100 g"]}]}` | — | no |
| `POST /api/ofertas/{id}/salidas/vistas` **nueva** | `{"hasta_id":345}` | `204`; idempotente, nunca baja | `404 no_existe` | no |
| `GET /api/ofertas/carteles/colgados` | — | `tipo` suma `SIN_PRODUCTOS` | — | no |
| `GET …/cartel`, `GET …/publicacion` | — | Suman `categoria` y `descuento_pb`; precios en null (`precio_oferta_centavos` en 0 en la publicación) | Modelo subido: `400` «Esta oferta usa su propio cartel.» | no |
| `GET …/resultado` | — | Suma `vendidas_gramos` y `antes_gramos` | — | no |

`participantes`: `{"total":24,"participan":18,"ultima_salida_id":345,"comision":{"pb":630,"medio":"TARJETA","cuotas_pb":1800},"menos_dejan":[P…5],"mas_deja":P,"afuera":[A…]}`.
- `P`: `{"producto_id":9,"nombre":"Manteca La Serenísima 200 g","por_kilo":false,"precio_centavos":320000,"precio_oferta_centavos":288000,"costo_centavos":260000,"margen_centavos":28000,"margen_pb":1076,"con_comision_centavos":9856}`.
- `A` = `P` más `"costo_estimado":false,"situacion":"NO_CUMPLE","motivo":"NO_CUBRE_COMISION","salio_en":"2026-12-20T…Z","subio_costo":true`. Sin costo ni estimado, costo y márgenes en null. En `NUEVO` y `VUELVE_A_CUMPLIR`, `motivo` es null.
- Ticket: líneas y ajustes con `oferta_tipo: "CATEGORIA"`. La caja no recibe motivos, costos ni márgenes.

## Tandas de F3
1. **Dominio:** `shared/dinero`, `ofertas/dominio`, `pos/dominio`, `pagos/dominio`. Sin base. `ofertas` y `pos` se pueden hacer en paralelo una vez escrita `DescuentoTruncado`.
2. **2a Integración:** migración, repositorio, servicios, puertos, `catalogo`, `pagos`, caja, devolución, rutas y fixtures. **2b Cartel y WhatsApp del servidor:** después de la 2a (comparten `ofertas/servicio` y `salida.go`).
3. **Pantalla PC:** ficha, lista, Hoy, caja. En paralelo con la 2a, con este contrato y las láminas que falten: no comparten archivos, salvo los fixtures, que escribe la 2a.
4. **Cartel, WhatsApp y celular en pantalla:** después de la 2b; puede ir en paralelo con el final de la 3 si no toca `ofertasApi.ts` ni `ofertasVista.ts`.

## Plan de pruebas
Que no falten: vectores sin regenerar; categoría contra precio, cantidad, escalera, combo, cruzada y otra categoría, comparada con todas las combinaciones; dos combos ajenos en la misma categoría (no unen grupo); CP-134, 135, 146 y 147 por la API; producto que sale con el ticket abierto, en espera, con `+`, Supr y deshacer; oferta terminada con Supr; precio que subió con la línea cargada y «Sumarlo» después; por gramos, por importe y las dos etiquetas; cada camino de la re-evaluación; comisión futura, cuenta dada de baja y arranque con `pagos` cableado; la salida persiste si el costo vuelve a bajar; aceptar dos veces audita una; devolver 1 de 3 con NC; solo agregado; Encargado, celular y asistente rechazados; cajero sin costos; 500 productos en la categoría (RNF-01).
`o/` = `backend/internal/ofertas/`, `p/` = `backend/internal/pos/`, `f/` = `frontend/src/`. La completa `qa-pruebas`.

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| **1** `TestDescuentoTruncado_RN31`; `TestComisionMasAlta_RN31` | tabla | RN-31 | `shared/dinero/descuento_test.go`, `pagos/dominio/comision_alta_test.go` |
| **1** `TestValidarCategoria_RF14`, `TestEvaluarProducto_*`, `TestEvaluarCategoria_*`, `TestBajoCosto_CategoriaNunca`, `TestResumir_*` | tabla | RF-14, RN-31, CP-134, CP-135 | `o/dominio/categoria_test.go` |
| **1** `TestCategoria_*` en el ticket (pack, salió, precio, gramos e importe, búsqueda), `TestOfertasBajoMargen_Categoria_RN31` | tabla | RF-14, RN-31, RN-06, CP-134, CP-135, CP-146 | `p/dominio/ofertas_categoria_test.go` |
| **1** `TestCategoria_{Cruzada,Compite,Combo,IgualQueTodas,NoUneGrupos,TicketEnorme}*` (guarda: `TestVectoresTicket_RF95`) | tabla, azar | RN-18, CP-147, RNF-01 | `p/dominio/ofertas_categoria_disputa_test.go`, `ofertas_todas_las_combinaciones_test.go` |
| **2a** Migración: `CHECK` de categoría, solo agregado, vista vigente, la prueba de la 0148 | SQLite | RF-14, RN-31 | `backend/migrations/oferta_categoria_test.go` |
| **2a** Alta, activar, editar (`409 sin_participantes`, `oferta_con_ventas`), cada camino de re-evaluación, comisión futura y cuenta de baja, la salida persiste | integración | RF-14, RN-31, CP-135 | `o/servicio/categoria_test.go` |
| **2a** Aceptar (audita una), salidas y vistas, contrato, Encargado y celular rechazados, arranque con `pagos` cableado | integración | RN-31, RN-21, RN-30 | `backend/cmd/server/categoria_test.go` |
| **2a** CP-134, 135, 146 y 147 por la API; en espera, `+`, Supr, deshacer, terminada, etiquetas, cajero sin costos, devolver 1 de 3 con NC, 500 productos | integración | CP-134, CP-135, CP-146, CP-147, RN-18, RNF-01 | `backend/cmd/server/categoria_caja_test.go` |
| **2a** El asistente la lee y no la crea | integración | RN-30 | `compras_ia/adaptadores/ofertas/categoria_test.go` |
| **2b** Textos, versión, sin precios, modelo subido `400`, «Sacá el cartel» sin productos, WhatsApp, copia del celular `no_aplican` | tabla, integración | RF-16 | `o/dominio/cartel_categoria_test.go`, `o/servicio/cartel_categoria_test.go` |
| **3** Textos, ficha (Categoría y Descuento), «Quedan afuera solos», «Sumarlo» y `409`, «Salió N producto», franja de Hoy | Vitest | RF-14, RN-31 | `f/lib/participantesOferta.test.ts` |
| **3** Alta, activar y cobrar con el descuento; sale por costo y «Sumarlo», con Tab y mouse | Playwright | CP-134, CP-135 | `frontend/e2e/oferta-categoria.spec.ts` |
| **4** Cartel 80 mm, A4, lista, imagen de WhatsApp y celular: «en productos participantes», sin precios | Vitest | RF-16 | `f/lib/cartelCategoria.test.ts`, `f/celular/lib/categoria.test.ts` |

## Decisiones
- ADR 0155: participantes como registro de solo agregado (manda la última fila); la categoría no une grupos en disputa; comisión por puerto, con aviso en la misma transacción.
- Propuesta 0195 al maestro: (a) RN-31, qué es la comisión más alta y que cambiarla también saca productos; (b) 0 participantes: no se activa, y si queda en 0 sigue vigente sin aplicar; (c) 7.2, columnas de `OFERTA_PARTICIPANTE` y `OFERTA.salidas_vistas_id`; (d) RN-31, una línea cargada a un precio menor que el de hoy no toma el descuento.
- **Reutiliza T-NUE-160:** el evaluador, la tabla y su vista (el trigger ya admite `MONTO`), la re-evaluación, las rutas de aceptar y de salidas, la comisión y los dos componentes. Cambia el universo (todo el catálogo) y el cálculo en el ticket.

## Revisores previstos
revisor-alcance, verificador, disenador, revisor-dinero, revisor-datos, revisor-caja, revisor-seguridad (auditoría, rutas nuevas, lo que ve el cajero), revisor-pruebas.

**Fuera de alcance:** por monto, sorteos y su pestaña; aplicarla en ventas sin sistema; forzarla con PIN; tira de estante, horizontal y modelos subidos.

## Riesgos
- `VigentesParaCaja` corre en cada escaneo y búsqueda: con una categoría grande suma dos consultas. Medir con 500 productos antes de cerrar la 2a.
- Un camino de `catalogo` que cambie la categoría sin `anotarCambio` no deja la fila de salida. La caja igual no lo aplica, pero si vuelve a la categoría entraría solo: se fija con una prueba por camino.
- El porcentaje se trunca sobre la línea y el piso se mira por unidad: con muchas unidades puede quedar menos de un centavo por unidad por debajo del margen.
- Descartado: guardar los productos en `oferta_item` (no dice motivo ni fecha); tabla que se actualiza en el lugar (pierde la historia); recalcular al vuelo (el producto vuelve sin aceptación); outbox (la caja vendería un rato bajo el margen).
