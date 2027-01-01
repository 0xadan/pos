# Plan — T-NUE-160 Descuento por monto

Estado: **propuesto** · Riesgo: **alto** (total del ticket, plata que se devuelve, migración sobre `item_venta`) · Base: T-NUE-159 terminada


> **Aprobado por delegación del Dueño (2027-01-01, `docs/tareas/DELEGADO-20261231.md` filas 63 y 64).** `.claude/rules/` y `CLAUDE.md` no se editan en esta tarea: lo que haga falta ahí va como pedido al Dueño.
> **Ajustes por las láminas (`laminas.md`), mandan sobre el texto de abajo:**
> 1. El renglón del descuento en la caja no es el verde «Oferta: <título>»: la lámina aprobada lo dibuja con «%», en tinta normal, «Descuento 5 % por llevar $30.000 o más» y debajo «sobre $22.950». El texto sale de los datos del descuento por monto (porcentaje, monto mínimo y base), no del título.
> 2. `participantes` suma el motivo `PRECIO_LIBRE` y la cuenta `para_sumar`; un producto nuevo se muestra «Producto nuevo». `ejemplo.lineas[].motivo` lleva texto («Ya tiene oferta», «No llega a tu margen» y los de `laminas.md`).
> 3. `POST /api/ventas/{id}/devoluciones/previa` trae también el reparto por medio de pago y si sale nota de crédito, si hoy eso lo calcula la pantalla.
> 4. Ticket impreso (42 columnas): el renglón del descuento se parte por palabra, con el importe en el segundo renglón.
> 5. El aviso «Le faltan…» no va en el celular (sin lámina; pregunta al Dueño).

## Resumen (lo que ve el Dueño)
En Ofertas aparece el tipo «Por monto»: un porcentaje cuando la compra llega a un importe. Lo reciben solo los productos que conservan su margen; los demás se listan con su motivo. En la caja sale un solo renglón al final («Descuento 5 % por llevar $30.000 o más, sobre $22.950») y, cuando falta poco, «Le faltan $2.400 para el 5 % de descuento.». No se suma a un descuento a mano al total: vale el mayor. Si el cliente devuelve algo y ya no llega al monto, se le descuenta una sola vez lo que deja de corresponderle. Se prueba con CP-136, CP-137, CP-144 y CP-145.

## Archivos
| Archivo (`backend/internal/` salvo aviso) | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0150_oferta_monto.sql` y su prueba | nuevo | Ver «Migración» |
| `backend/migrations/{esquema,oferta_escalera,oferta_categoria}_test.go`, `cruces_tablas_test.go` | modif. | Tabla nueva; las pruebas que insertan un `MONTO` sin monto migran solo hasta la 0149 |
| `ofertas/dominio/{oferta,piso,apagado,partes,cartel,cartel_colgado,publicacion}.go` | modif. | Tipo `MONTO`, validación, textos, cartel propio |
| `ofertas/dominio/ejemplo_monto.go` | nuevo | «Ganás con este ticket de ejemplo» |
| `ofertas/servicio/participantes.go` | modif. | Generalizar de «categoría» a «universo» (una categoría o todo el catálogo) |
| `ofertas/servicio/{servicio,ofertas,caja,ritmo,combos,cartel_colgado,publicacion}.go` | modif. | Alta, edición, lectura liviana para la caja, avisos, resultado |
| `ofertas/servicio/resultado_monto.go` | nuevo | «Cómo le fue» y vendido en tickets |
| `ofertas/adaptadores/{sqlite/repositorio,catalogo/adaptador,ventas/adaptador,http/{rutas,salida,copia,combos,publicacion}}.go` | modif. | Columna, catálogo en una consulta, contrato, `no_aplican`; `Solapadas` sin `MONTO` |
| `catalogo/adaptadores/ofertas/ofertas.go`, `compras_ia/adaptadores/ofertas/ofertas.go` | modif. | La ficha del producto no lo lista como precio; el asistente lo lee y no lo crea |
| `pos/dominio/ofertas_monto.go` | nuevo | Base, renglones que reciben, elección, pausa del descuento a mano, aviso |
| `pos/dominio/devolucion_monto.go` | nuevo | Devolución recalculada |
| `pos/dominio/{ofertas,ticket,ajustes,devolucion,restaurar,ofertas_renglones}.go` | modif. | Paso final, agrupado por marca, cálculo sin el monto, renglón único |
| `pos/servicio/{ofertas,ticket,balanza,ajustes,devolucion,recuperar,restaurar,ticket_impreso,ofertas_analisis}.go` | modif. | Marcar al cargar, recalcular tras un ajuste, previas, copia del ticket |
| `pos/adaptadores/{ofertas/adaptador,sqlite/{repositorio,ofertas_analisis},http/{ticket,ajustes,ofertas,devoluciones}}.go` | modif. | Puerto, columnas, contrato |
| `shared/flags/flags.go`, `config/features.json`, `shared/permisos/rutas.go` | modif. | `oferta_monto_aviso_pb` (9.000 si falta); ruta nueva |
| `frontend/src/components/ofertas/{FichaOferta,ListaOfertas,PanelResultado,ParticipantesOferta}.svelte`, `lib/{ofertasApi,ofertasVista,participantesOferta,margenOferta,resultadoOferta}.ts` | modif. | Ficha, lista, resultado |
| `frontend/src/components/ofertas/EjemploMonto.svelte` | nuevo | Panel «¿Conviene?» de la lámina |
| `frontend/src/components/caja/{CajaTicket,TarjetaCruzada}.svelte`, `views/CajaPC.svelte`, `lib/{ticket,lineaTicket,cruzadaCaja,ajustePrevia,operacionesCajaPuro}.ts` | modif. | Renglón único, aviso sin «Agregar», previa |
| `frontend/src/components/ModalDevolucion.svelte`, `lib/{devolucionesApi,devolucionForm}.ts` | modif. | El importe lo da el servidor |
| `frontend/src/components/carteles/moldes/*`, `lib/publicar/*`, `lib/{cartelesApi,cartelesModelos,publicacionApi}.ts`, `celular/vistas/Vender.svelte`, `celular/lib/ofertasCelular.ts` | modif. | Cartel, WhatsApp, celular |
| `docs/sistema/modulos/ofertas-monto.md` | nuevo | `ofertas.md` y `pos-ticket.md` están al tope de 200 líneas: ahí va solo el enlace |
| `docs/sistema/` (devolución, ofertas, datos, generado), `CHANGELOG.md`, ADR 0156, propuesta 0196 | modif. / nuevo | Mismo commit |

## Migración `0150_oferta_monto.sql` (número libre; solo `ADD COLUMN` y una tabla, sin rehacer nada)
- `oferta.monto_minimo_centavos INTEGER CHECK ((tipo = 'MONTO') = (monto_minimo_centavos IS NOT NULL) AND (monto_minimo_centavos IS NULL OR monto_minimo_centavos > 0))`.
- `item_venta.monto_minimo_centavos` y `item_venta.monto_descuento_pb`, las dos NULL o las dos con valor, solo en `AJUSTE` con `oferta_id`. **Es la regla de la venta (decisión 33)**: viaja en cada `AJUSTE` del descuento. Trigger: no cambian.
- `item_venta.en_pausa INTEGER NOT NULL DEFAULT 0`: descuento a mano al total que hoy no suma. `CHECK`: en 1 solo en un `AJUSTE` sin oferta ni renglón, con cantidad e importe en 0. Trigger: cambia solo con la venta `EnCurso`.
- `item_venta_monto(item_venta_id FK, oferta_id FK, created_at, PRIMARY KEY (item_venta_id, oferta_id))`, STRICT, solo agregado (triggers contra `UPDATE`, `DELETE` y reemplazo): **marca de que el renglón participaba al cargarlo (decisión 34)**. Trigger: la oferta es `MONTO`.
- Ventas anteriores: NULL, 0 y sin marcas; siguen por el código de hoy. Los renglones que recibieron el descuento son los que tienen un `AJUSTE` con regla.

## Diseño
**1. Participantes (reutiliza T-NUE-159).** El universo de `MONTO` son todos los productos activos: `Catalogo.ProductosActivos(ctx, q)`, una sola consulta. `fijar`, `revisarParticipantes`, `AceptarParticipante`, salidas, comisión y cada minuto cambian `TipoCategoria` por «en porcentaje». Con pocos productos cambiados, `revisarParticipantes` lee solo esos (`ProductosPorID`). No existe `OTRA_CATEGORIA`. Un producto nuevo es `NUEVO`: espera «Sumarlo».
- `BajoCosto` devuelve «no»; «Ganás» es el que menos deja. `SePisaCon` y `Solapadas` excluyen `MONTO`: se calcula al final y no se pisa con nadie.
- `modificarConVentas` compara también el monto. Nada se fuerza con PIN.

**2. La caja no lee el catálogo.** `VigentesParaCaja` y `ParaCaja` devuelven la oferta `MONTO` **sin ítems**. Al cargar un producto, el puerto nuevo `Ofertas.ParticipaEnMonto(ctx, q, productoID) ([]int64, error)` mira solo ese producto (su fila vigente, costo y comisión de hoy) y el servicio guarda la marca. Sin una `MONTO` vigente no hay ninguna consulta de más.
- Se marca en los cinco caminos que cargan un producto: escaneo, botón o búsqueda, pesable, `+` y alta rápida, con una sola función `marcarMonto`. No se marcan: pack, importe libre, sin costo real, etiqueta con importe impreso ni importe tecleado (ver D1).
- `AgregarProducto` junta unidades solo si el producto y el renglón tienen **las mismas marcas**: una unidad de un producto que salió va en otro renglón.

**3. Cálculo en el ticket (`AplicarMonto`, paso final de `AplicarOfertas`).** Las `MONTO` se separan al entrar; las demás ofertas corren igual que hoy.
- **Base** = suma de renglones `PRODUCTO`, `PESABLE` y `GENERICO` + los `AJUSTE` de otras ofertas + los descuentos a mano por renglón. No cuenta señas, envases, recargos, descuentos a mano al total ni este descuento. Se alcanza con base ≥ monto.
- **Reciben** los renglones marcados sin otra oferta ni descuento propio. «Otra oferta» es: precio de oferta puesto en el renglón, un `AJUSTE` de otra oferta, o ser disparador de una cruzada que está descontando. Marcado para «2 por» pero sin descuento, recibe. Va por renglón entero: si 2 de 3 unidades entraron en «2 por», la tercera no recibe.
- **Importe:** `DescuentoTruncado(precio, pb)` × unidades, o sobre el importe si es por gramos. Un `AJUSTE` por renglón, con la regla.
- **Dos montos:** el que más descuenta; empate, el más reciente (`masReciente`).
- **Terminada con el ticket abierto (decisión 36):** un renglón lo conserva si está marcado y **alguna vez tuvo** un `AJUSTE` de esa oferta (las filas anuladas quedan en la base). Así baja del monto, vuelve a subir o se deshace, y no lo pierde. `ofertasDelTicket` lee también las `MONTO` con `AJUSTE` anulado.
- **Contra el descuento a mano al total (decisión 35):** se comparan la suma de los descuentos a mano al total y el de monto. El que pierde no suma: el de monto se anula; los de mano pasan a `en_pausa` y vuelven con su `precio_unitario_centavos` cuando ganan. Empate: monto. Si al volver dejan el ticket en $0 o menos, la acción se rechaza, como hoy.
- **Ajustes nuevos:** `AgregarAjuste` y su previa calculan un descuento sobre el ticket **sin** el de monto y con los pausados puestos; un recargo, sobre el total ya con el descuento ganador. Después corre solo `AplicarMonto`, no todas las ofertas.
- **Cobro abierto:** nada recalcula fuera de `EnCurso`. Recuperar un ticket descartado copia marcas, regla y pausa; la huella de «Deshacer» suma la pausa.
- **Regla de no cambio:** sin una `MONTO` en la lista ni en el ticket, el resultado es idéntico. `TestVectoresTicket_RF95` no se regenera.

**4. Aviso (RF-84).** Sale con base entre el `oferta_monto_aviso_pb` del monto y el monto, oferta vigente, y solo si lo que descontaría hoy es mayor que 0 y que el descuento al total que ya tiene. Entre montos, cruzada y «falta una», gana el que más ahorra. «No, gracias» usa el `omitir` de hoy. Al aplicarse, si se había mostrado, la pantalla marca `aceptado`.

**5. Devolución (decisiones 31 a 33, CP-144).** Solo si la venta tiene `AJUSTE` con regla; si no, corre el código de hoy. Por renglón `i`: `V` = lo pagado (`ProrratearItemsVenta`, con su parte de los ajustes al total), `D` = su descuento por monto, `W = V + D`.
- `conservado = Σ (W − acum(W, devuelto nuevo))`, con `acum` = `MultiplicarDividir`, el redondeo de hoy. `base conservada`: la misma función de la base, con las cantidades que quedan.
- **Llega al monto de la venta:** se devuelve lo de hoy, `Σ acum(V, nuevo) − acum(V, previo)`.
- **No llega:** `a devolver = total de la venta − conservado − ya devuelto`. Como resta lo ya devuelto, el descuento se pierde una sola vez. En CP-144: 31.250 − 20.000 − 0 = $11.250.
- **Total, o completa todo:** el remanente exacto, como hoy.
- Si da $0 o menos: `409 sin_plata_para_devolver`, sin escribir nada.
- `devolucion_item.monto_centavos` suma exacto: en la devolución que pierde el descuento, el importe se reparte con `dinero.Prorratear` según lo pagado por cada renglón; en las siguientes, y en la total, cada renglón va por `W`.
- Idempotencia: la misma `clave_solicitud`; se recalcula dentro de la transacción y `ticket_modificado` sigue igual. La nota de crédito usa este importe, nunca mayor que el de hoy, y el acumulado termina en el total: no supera la factura. `fiscal` no cambia.
- `controlarDevolucionConOferta` saltea `MONTO`. La pantalla no repite la cuenta: pide la previa.

**6. Renglón único.** `RenglonesConOfertas` junta los `AJUSTE` de `MONTO` en uno, último: «Descuento 5 % por llevar $30.000 o más», «sobre $22.950». Ticket y factura con renglones salen de ahí; `lineaTicket.ts` repite la regla. El visor ya suma los ajustes y no cambia. El texto sale de la regla guardada, no del título.

**7. Quién la arma (RN-30).** Solo el Dueño en la PC. Encargado, celular y asistente reciben el rechazo que ya tiene `CATEGORIA`. El celular con sistema ve el renglón; sin sistema va en `no_aplican` y se cobra sin él (RF-95). El Cajero no recibe motivos, costos ni márgenes.

**8. Ficha (lámina).** Título por defecto «5 % llevando $30.000 o más», «Llevando desde», «Descuento», «Margen mínimo», vigencia y días. «Quedan afuera solos» cuenta por motivo, incluido «de precio libre»; van primero los salidos y después los más vendidos en 30 días. Ejemplo (decisión 37): último ticket real que llega al monto, con su costo de ese día y los participantes de hoy; sin datos del cliente. «Cómo le fue»: tickets del monto o más por día contra el período anterior igual, tickets con descuento y total descontado. La lista dice «38 tickets».

**9. Cartel y WhatsApp (decisión 37).** Modelo propio `monto` en 80 mm y A4: «5 % MENOS / llevando $30.000 o más / en productos participantes» y la vigencia, sin precios. Versión del papel: monto, porcentaje, vigencia y días. Sin participantes, «Sacá el cartel», como en categoría.

**Teclas:** el maestro no pide ninguna; no se agregan.

## Contrato de la API
Sin eventos de WebSocket nuevos. Las rutas de participantes y salidas de T-NUE-159 sirven igual para `MONTO`.
| Ruta | Pide | Devuelve | Errores | PIN |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/ofertas`, `PUT …/{id}`, `POST …/simular` | `{"tipo":"MONTO","monto_minimo_centavos":3000000,"descuento_pb":500,"margen_minimo_pb":1000,…}` | `{oferta}`; simular suma `participantes` y `ejemplo` | `400 datos_invalidos` con `campo` `monto_minimo_centavos`: «Escribí desde qué importe vale.», o `descuento_pb`: el texto de hoy; `409 sin_participantes`: «Ningún producto llega a tu margen con ese descuento.»; `409 oferta_con_ventas` | no |
| `GET /api/ofertas`, `GET /api/ofertas/{id}` | — | Suman `monto_minimo_centavos` (null en los demás); el detalle, `participantes.por_motivo` y `ejemplo` | — | no |
| `GET /api/ofertas/{id}/resultado` | — | Suma `monto`: `{"tickets":96,"dias":30,"antes_tickets":63,"antes_dias":30,"con_descuento":38,"descontado_centavos":4180000}` o null | — | no |
| `GET …/cartel`, `GET …/publicacion` | — | Suman `monto_minimo_centavos`; precios en null | los de categoría | no |
| Todas las que devuelven la venta, y `GET /api/ventas/{id}` | — | `descuento_monto`: `{"oferta_id":12,"descuento_pb":500,"monto_minimo_centavos":3000000,"base_centavos":2295000,"importe_centavos":-114750}` o null; `descuentos_en_pausa`: `[{"item_id":9,"descripcion":"Descuento","importe_centavos":-50000}]`; los `AJUSTE` siguen en `items` con `oferta_tipo: "MONTO"` | — | no |
| `POST /api/caja/ticket/items/{id}/quitar` y `…/supr` | igual | Aceptan también un descuento en pausa | los de hoy | no |
| `POST /api/caja/ticket/ajustes/previa` | igual | Suma `vale`: `"MANO"`, `"MONTO"` o null, y `descuento_monto_centavos` | `400 datos_invalidos`: «Con ese descuento el cliente pagaría más: pierde el descuento por monto.» (D2; también al aplicar) | no |
| `GET /api/caja/ofertas/aviso` | igual | Suma `tipo`: `CRUZADA`, `FALTA_UNA` o `MONTO`, y `falta_centavos`; en `MONTO`, `complemento: null` y `texto`: «Le faltan $2.400 para el 5 % de descuento.» | — | no |
| `POST /api/caja/ofertas/aviso/{mostrado,aceptado}` | igual | acepta una oferta `MONTO` | los de hoy | no |
| `POST /api/ventas/{id}/devoluciones/previa` **nueva**, Cajero y Dueño | `{"total":false,"items":[{"item_id":1,"cantidad_milesimas":1000}]}` | `{"monto_centavos":1125000,"pagado_centavos":1200000,"descuento_perdido_centavos":75000}`; no escribe ni audita | `404 no_existe`; `400` los de hoy; `409 sin_plata_para_devolver` | no |
| `POST /api/ventas/{id}/devoluciones` | igual | igual | suma `409 sin_plata_para_devolver`: «Con esto no queda plata para devolver: devolvé más o hacé la devolución total.» | igual que hoy |

`ejemplo` (null sin un ticket que llegue): `{"lineas":[{"descripcion":"Coca-Cola 2,25 L","cantidad_milesimas":2000,"pesable":false,"importe_centavos":700000,"descuento_centavos":0,"motivo":"YA_TIENE_OFERTA","gana_centavos":99840}],"total_centavos":3135000,"base_centavos":2295000,"descuento_centavos":114750,"paga_centavos":3020250,"gana_centavos":648340,"gana_pb":2730,"sin_descuento_gana_centavos":763090,"con_comision_gana_centavos":458064}`.

## Tandas de F3
1. **Dominio, sin base.** 1a `pos/dominio`: `AplicarMonto`, ajustes, aviso, renglón único. 1b `pos/dominio`: devolución, después de 1a (usa la función de la base). 1c `ofertas/dominio`: tipo, textos, ejemplo; en paralelo con 1a.
2. **2a Integración:** migración, repositorios, participantes sobre todo el catálogo, marcas, caja, previas, devolución, rutas, flag y fixtures. **2b Cartel, WhatsApp y «Cómo le fue» del servidor:** después de 2a (comparten `ofertas/servicio` y `salida.go`).
3. **Pantalla PC**, en paralelo con 2a sobre este contrato, con las láminas que faltan ya dibujadas: 3a Ofertas (ficha, lista); 3b Caja y devolución. 3a y 3b van en paralelo: no comparten archivos.
4. **Cartel, WhatsApp y celular en pantalla**, después de 2b.
5. **Cierre:** e2e, documentación, ADR y propuesta.

## Estados visibles sin lámina (para `disenador`, antes de la tanda 3)
1. Ficha: nueva, errores de campo, sin ticket de ejemplo, borrador, terminada, con ventas.
2. Ficha: ninguno afuera, ninguno participa, «Sumarlo» en esta lista, lista larga.
3. Caja: descuento a mano que gana; descuento a mano en pausa (se ve y se puede quitar); previa que avisa que no suma; previa rechazada porque el cliente pagaría más.
4. Devolución: renglón «menos el descuento que ya no corresponde», rechazo sin plata, previa cargando y con error.
5. Ticket y factura impresos con el renglón; cartel de 80 mm, A4 y lista; imagen de WhatsApp.
6. Celular: el renglón en «Vender» con sistema y la oferta en la lista de las que no aplican sin sistema.

## Plan de pruebas
Tanda 1 (dominio, escrita; las firmas están al principio de cada archivo):

| Archivo | Pruebas (`TestMonto_…`, `TestDevolucionMonto_…`) | Cubre |
| :--- | :--- | :--- |
| `pos/dominio/ofertas_monto_test.go` (1a) | `CP136`, `TicketDeLaLamina`, `CP145`, `BaseJustaYUnCentavoMenos`, `OtraOfertaO…BajanLaBase` | CP-136, CP-145, RN-18, renglón único |
| ídem | `RenglonesQueNoReciben`, `LaMarcaSeFijaAlCargar`, `Truncado`, `DosMontos` | RN-31, decisión 34, D1, D4, D5 |
| ídem | `DescuentoAMano_CP137`, `PorcentajeYRecargo`, `PausaVuelveYSeQuita`, `AlVolverDejaCero`, `RechazaSiPagariaMas` | CP-137, decisión 35, D2, D3 |
| ídem | `CobroAbierto`, `TerminadaConElTicketAbierto`, `TestAvisoMonto`, `TicketEnormeEsRapido` | decisión 36, RF-84, RNF-01 |
| `pos/dominio/devolucion_monto_test.go` (1b) | `CP144`, `ConservaElDescuento`, `LimiteDeLaBase`, `QueCuentaParaLaBase`, `SinPlata`, `PagoMixto`, `SinReglaActiva`, `Propiedad` | CP-144, decisiones 31 a 33 |
| `ofertas/dominio/oferta_monto_test.go` (1c) | validar, evaluar participantes, nunca se apaga, `TestArmarEjemplo_…` | RF-14, RN-31, decisión 37 |
| `ofertas_todas_las_combinaciones_test.go` | suma `controlarMontoAlFinal` en los 4.000 casos; vectores sin regenerar | regla de no cambio |

Tanda 2a (integración): CP-136, 137, 144 y 145 por la API; texto «Le faltan $2.400 para el 5 % de descuento.»; `PRECIO_LIBRE` y `para_sumar`; migración, marcas por cada camino de carga, previas, permisos, idempotencia y medición con 1.300 productos.
Tanda 2b: cartel, WhatsApp y «Cómo le fue». Tandas 3 y 4: Vitest de renglón único y previas. Cierre: e2e.

Que no falten en las tandas que siguen:
- Vectores sin regenerar. CP-136, 137, 144 y 145 por la API. El ticket de la lámina: $1.147,50 y $30.202,50.
- Base justa, un centavo menos, y una oferta que la hace bajar del monto. Cada renglón que no recibe: «2 por» con y sin descuento, cruzada con su disparador, pack, importe libre, etiqueta, descuento propio. Dos montos y empate.
- Producto que sale antes de llegar al monto; `+`, Supr, deshacer, espera, recuperar; oferta terminada que baja y vuelve a subir.
- A mano contra monto: pausa, vuelta, empate, porcentaje, recargo, vuelta que deja $0, cobro abierto.
- **Devolución, propiedad al azar:** cualquier secuencia de parciales, por unidad y por gramos, con recargo al total y seña, cumple lo devuelto = pagado − conservado una vez perdido, nunca devuelve $0 ni negativo, y la total cierra exacto. Con pago mixto, fiado, varias facturas y la misma clave repetida.
- Oferta editada o terminada después de la venta: la devolución no cambia. Venta anterior a la 0150: importe idéntico.
- Solo agregado, `CHECK` y triggers; Encargado, celular y asistente rechazados; Cajero sin costos.
- 1.300 productos: escaneo bajo 100 ms con 60 renglones, activar, abrir la ficha y la lista, medidos.

## Decisiones
- **ADR 0156:** la regla de la venta en cada `AJUSTE`; marca por renglón en lugar de mandar el catálogo a la caja; descuento a mano en pausa; importe de la devolución calculado solo en el servidor.
- **Propuesta 0196 al maestro:** decisiones 31 a 36 en RN-18 y RN-31; D1 a D5; en 7.2, las columnas y la tabla nuevas; en 10.5, `oferta_monto_aviso_pb` pasa a estar en el archivo.
- **Pedido al Dueño, sin editar:** en `.claude/rules/dinero.md`, que el descuento por monto también trunca por unidad; en `cobros.md`, que la devolución de una venta con descuento por monto se recalcula en el servidor.

## Revisores previstos
revisor-alcance, verificador, disenador, revisor-dinero, revisor-datos, revisor-caja, revisor-pagos (cobro mixto y tramos de la devolución), revisor-fiscal (nota de crédito con varias facturas), revisor-seguridad (ruta nueva, lo que ve el cajero), revisor-pruebas. `revisor-rendimiento` corre en el cierre de etapa; acá alcanza con las mediciones.

**Fuera de alcance:** sorteos, aplicarla sin sistema, forzarla con PIN, editar el porcentaje del aviso desde Configuración, modelos de cartel subidos.

## Riesgos
| Riesgo | Mitigación |
| :--- | :--- |
| Devolver de más o dos veces el descuento | Fórmula por diferencia contra lo ya devuelto; prueba de propiedad; una sola cuenta, en el servidor |
| Cambiar ofertas o ventas de hoy | Las `MONTO` se separan al entrar; todo lo nuevo depende de la regla guardada; vectores sin regenerar |
| Prorrateo RN-08 | El descuento va por renglón, así que entra en `V`; solo los ajustes al total se prorratean, como hoy. Los informes toman `devolucion_item`, que suma exacto |
| Pago mixto y facturas | El descuento queda fijo al abrir el cobro; los tramos y la NC reciben un importe menor o igual al de hoy |
| Un camino de carga sin marcar | El renglón no recibe el descuento (no pierde plata); una prueba por camino |
| Un descuento a mano en pausa olvidado | Se ve en el ticket y se puede quitar; no cuenta en totales ni informes porque queda en 0 |
| Velocidad | La caja lee un producto, no 1.300. La ficha, la lista y Hoy leen el catálogo una vez: medir antes de cerrar 2a |
| Una oferta por renglón baja la base del monto y el cliente paga más que sin ella | Es lo que dice RN-18 (el monto va al final); el aviso le dice cuánto falta |

**Descartado:** mandar los 1.300 productos en cada escaneo (lento); leer la regla de la oferta al devolver (puede cambiar); un `AJUSTE` global (se prorratearía sobre renglones que no participan); borrar el descuento a mano que pierde (no podría volver); repetir la cuenta de la devolución en el frontend.

## Decisiones propuestas (para aprobar)
| # | Decisión | Motivo |
| :--- | :--- | :--- |
| D1 | Un pesable cargado por **importe tecleado** suma para llegar, pero no recibe el descuento | La decisión 34 nombra solo «por gramos», y RN-06 dice que su importe no se recalcula. El análisis (hueco 6) recomendaba lo contrario |
| D2 | Un descuento a mano que le haría pagar **más** al cliente, porque pierde el de monto, se rechaza con su texto | Nadie pide un descuento para subir el total |
| D3 | El descuento a mano al total no baja la base del monto; el de un renglón, sí | RN-18 mide «antes de este descuento»; los dos al total compiten, no se encadenan |
| D4 | Un renglón con parte de sus unidades en otra oferta, o de un disparador de cruzada aplicada, no recibe nada | RN-18 habla de renglones; es lo que menos descuenta |
| D5 | Un renglón cargado antes de que la oferta empiece, o antes de «Sumarlo», no recibe el descuento | La participación se fija al cargar (decisión 34). Difiere de categoría, donde «Sumarlo» alcanza a todo el ticket |
| D6 | `oferta_monto_aviso_pb` se cambia solo en el archivo de configuración | El maestro no pide pantalla y no hay lámina |
