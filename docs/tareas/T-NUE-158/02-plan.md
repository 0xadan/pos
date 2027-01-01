# Plan — T-NUE-158 Oferta por escalera

Estado: **aprobado por delegación del Dueño (2026-12-31)** · Riesgo: **alto** (cálculo del ticket, migración que rehace `oferta`)

> **Ajustes al contrato (2026-12-31, láminas):** los `400 datos_invalidos` de un escalón suman `"escalon": <índice desde 0>` y `"campo": "cantidad_desde" | "precio_centavos"`; la pantalla además valida con los mismos textos antes de enviar. Un pack no se rechaza en la ficha: en la caja sus unidades no cuentan para la escalera. Láminas nuevas y textos: `laminas.md`.

## Resumen (lo que ve el Dueño)
En Ofertas aparece el tipo «Escalera»: de 1 a 3 escalones para un producto o un grupo de precio. En la caja, todas las unidades llevan el precio del escalón alcanzado y una sola paga el normal. Cada escalón muestra cuánto deja; uno bajo el margen se guarda solo con el PIN del Dueño. Tiene cartel de 80 mm y texto de WhatsApp. Si se pisa con otra oferta, la caja cobra lo que más le conviene al cliente. Se prueba con CP-133 y CP-143.

## Archivos
| Archivo (`backend/internal/` salvo aviso) | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0148_oferta_escalera.sql` | nuevo | Rehace `oferta` por el `CHECK` y crea `oferta_escalon` |
| `ofertas/dominio/escalera.go` | nuevo | `Escalon`, validación, evaluación por escalón, texto para el cliente |
| `ofertas/dominio/{oferta,piso,apagado}.go` | modif. | Tipo y `Oferta.Escalones`; `Evaluar` y `BajoCosto` suman su caso |
| `ofertas/dominio/{partes,cartel,publicacion}.go` | modif. | Cartel, versión y renglón de WhatsApp |
| `ofertas/servicio/{ofertas,combos,sin_oferta,publicacion,cola_cartel}.go` | modif. | Alta, edición, PIN y auditoría; resultado; textos; rechazo de modelo subido |
| `ofertas/adaptadores/{sqlite/repositorio,http/{rutas,salida,copia,combos,publicacion},ventas/adaptador}.go` | modif. | Escalones en la base y en la API; copia del celular |
| `pos/dominio/ofertas_escalera.go` | nuevo | Reparto de la escalera, sola y en disputa; `MejorEscalon` |
| `pos/dominio/{ofertas,ofertas_competencia,ofertas_menos_juegos,ofertas_renglones,consultor,ticket,busqueda,panel}.go` | modif. | Sumar el tipo donde hoy se mira `CANTIDAD` |
| `pos/dominio/margen_ajuste.go` | nuevo | Renglones con oferta que un descuento a mano deja bajo el margen |
| `pos/servicio/{ofertas,ticket,ajustes,ofertas_analisis}.go`; `pos/adaptadores/{ofertas/adaptador,sqlite/ofertas_analisis,http/{ticket,busqueda,ajustes}}.go` | modif. | Pasar escalones, aviso de la previa y tickets por escalón |
| `catalogo/{adaptadores/ofertas/ofertas,servicio/ficha,adaptadores/http/ficha}.go` | modif. | Oferta vigente en la ficha: hoy saldría a $0 |
| `compras_ia/adaptadores/herramientas/ofertas.go` | modif. | El asistente la lee con sus escalones; armarla ya lo rechaza |
| `cruces_tablas_test.go`, `backend/migrations/esquema_test.go` | modif. | Dueño y lista de la tabla nueva |
| `frontend/src/components/ofertas/Escalones.svelte` | nuevo | Tabla de escalones de la ficha |
| `frontend/src/components/ofertas/{FichaOferta,Simulador,PanelResultado,ListaOfertas,ProductosOferta}.svelte` | modif. | Tipo nuevo y láminas |
| `frontend/src/lib/{ofertasApi,ofertasVista,combosApi,resultadoOferta,publicacionApi,cartelesApi,cartelesModelos,cartelesTextos,precioOferta,ticket,lineaTicket,fichaProductoApi,modalesDinero,ajustePrevia}.ts` | modif. | Contrato y textos |
| `frontend/src/components/{ModalConsultor,PanelBusqueda,ModalAjuste}.svelte`, `caja/BotonProducto.svelte`, `carteles/moldes/{Molde80Vertical,MoldeLista}.svelte`, `lib/publicar/` | modif. | Precio a la vista, aviso, cartel e imagen |
| `frontend/src/celular/{lib/{copia,fichaCelular,ofertasCelular},stores/copia.svelte,vistas/Vender.svelte}` | modif. | Lista de las que no se aplican; ficha y borradores no muestran $0 |
| `docs/sistema/` (ofertas, carteles, pos-ticket, flujos, datos, generado), `CHANGELOG.md`, ADR 0154, propuesta 0194 | modif. / nuevo | Mismo commit |

## Diseño
**Dominio de ofertas.** `Oferta.Escalones []Escalon{CantidadDesde int64, PrecioCentavos}`, ordenados. `PrecioCentavos`, `CantidadMinima` y descuentos van en 0.
- `Validar`: 1 a 3 escalones; cantidades enteras crecientes, de 2 a 100.000; precios > $0 y decrecientes; un producto o un grupo, solo `NORMAL`. Las demás no aceptan escalones.
- «Menor al precio normal» depende del precio de hoy: se mira aparte en el alta, la edición sin ventas, la simulación y al activar (en un grupo, contra el menor precio). No en `Validar`, que también corre con ventas.
- `Evaluar`: por unidad, un `EscalonEvaluado` por escalón. En un grupo usa el mayor costo y el menor precio normal, sin cambiar `ComoUno` para los otros tipos. La `Evaluacion` general es la del escalón más barato, y `CumplePiso` exige todos. Cálculos con las funciones que ya hay en `shared/dinero`.
- `BajoCosto`: precio del escalón más barato contra el costo de una unidad, producto por producto. Se apaga toda la escalera; tabla, aviso y excepción de la forzada, los de T-NUE-157.
- `modificarConVentas` compara también los escalones. La auditoría `OFERTA_BAJO_PISO` suma `escalones` (cantidad, precio, margen, si cumple).

**Ticket (`pos/dominio`).** La línea queda a precio normal y marcada con la oferta, como por cantidad; el descuento va en `AJUSTE`.
- *Sola:* U = unidades de sus líneas; se busca el escalón de U. Cada línea baja `importe − ImporteLinea(precio del escalón, cantidad)`, y nada si no conviene. Es exacto por línea: no hay resto que prorratear (RN-08). En un grupo se suman todos los productos.
- *En disputa (RN-18):* en `mejorConMenosJuegos`, un «juego» de la escalera es **una unidad**: se prueba tomar n unidades, desde las libres hasta 0, y todas van al escalón de n. n menor al primer escalón no descuenta y no se prueba. Reusa la búsqueda, los repartos de grupo y el tope `maxPruebas`.
- `usable`, `delJuego`, `sirve`, `seJunta`, `lineasDistintas`, `repartos`, `alcanza` y `convieneUnidad` pasan a incluirla. Toma solo líneas `ItemProducto` sin pack.
- *Terminada o apagada:* conserva y no toma nada nuevo. Lo descontado por línea se topea con `topes`, también en la terminada. Si se saca una unidad baja al escalón que corresponda.
- Un producto que dejó de ser `NORMAL`: el adaptador de `pos` lo saca de los ítems de la escalera; lo ya cargado conserva.
- `pideDeLinea` devuelve 0, así que no aparece «(N veces)». Sin aviso «llevando 1 más»: `AvisoFaltaUna` y `MarcarAviso` siguen solo con los suyos.
- **Regla de no cambio:** todo caso nuevo cuelga de `Tipo == ESCALERA`. Los vectores de `testdata/ofertas/ticket.json` no se regeneran y el motor TS del celular no se toca.

**Devolución (CP-143):** sin código nuevo. `controlarDevolucionConOferta` ya exige junto todo lo que la oferta marcó o ajustó, y la nota de crédito pasa por ahí. Una sola unidad, sin `AJUSTE`, se devuelve sola. Coincide con RN-18; se fija con pruebas.

**Aviso de RN-31 (descuento a mano):** en la previa que ya existe, sobre la copia del ticket. Un renglón cuenta si tiene precio o `AJUSTE` de oferta y, repartido el descuento como en la devolución, le queda menos que costo + margen mínimo de esa oferta. Vale para todos los tipos. No bloquea ni cambia `AgregarAjuste`. Devuelve nombres, nunca costo ni margen (RN-21).

**Datos: `0148_oferta_escalera.sql`** (probado en una copia con filas, ítems, cartel y apagada: referencias enteras).
- Rehace `oferta` como `usuario` en la 0137: `PRAGMA defer_foreign_keys = ON`, copia auxiliar, `DROP`, mismo nombre, volver a insertar **nombrando las 24 columnas**. Después, los 5 triggers y los 3 índices (`oferta_estado`, `oferta_grupo_precio`, `oferta_clave_solicitud`), al final.
- `tipo` acepta los siete de 7.2 (`ESCALERA`, `CATEGORIA`, `MONTO`): así 159 y 160 suman columnas sin rehacerla. El dominio sigue rechazando los dos últimos. `ESCALERA`: precio, cantidad y descuentos en NULL. `CATEGORIA` y `MONTO`: solo `descuento_pb` de 1 a 9999. `grupo_precio_id` admite `ESCALERA`.
- `oferta_escalon(oferta_id FK, cantidad_desde CHECK 2..100000, precio_centavos CHECK > 0, PK (oferta_id, cantidad_desde)) STRICT`. Trigger al insertar: la oferta es `ESCALERA` y tiene menos de 3. Al editar: se borran, se actualiza `oferta` y se insertan.

**Cartel:** `partes.modelos.vertical = ["escalera"]`, los demás vacíos. No entra en `ModelosFijos` (no se elimina ni se predetermina), así que no se toca `modelo_cartel_fijo`. Un modelo subido con una escalera da `datos_invalidos`. La versión suma los escalones solo en este tipo. «Imprimir las vigentes» la incluye.

**Estados, outbox, teclas y permisos:** sin cambios. Encargado, celular y asistente ya tienen lista cerrada de tipos: se fija con pruebas (RN-30).

**Frontend.** Imitar `P-Oferta-escalera-1920` y `-bajo-margen-1920`. En el selector, cinco tipos: Precio, Por cantidad, Escalera, Combo, Venta cruzada. «Por categoría», «Por monto», la pestaña «Sorteos», el aviso «productos salieron solos» y «Salió 1 producto» **no se muestran** hasta su tarea.
- De `P-Ofertas-tipos-nuevos-1920` entran ahora: Tipo 120, Fechas 120, Vendido 80, fila de 42 y la fila de escalera («Ganás» = el escalón que menos deja).
- «Conviene.» con ventas: ganancia real ≥ la que habría sin ella. No usar el aviso de ritmo de hoy, que contradice la lámina. Porcentajes truncados a un decimal.
- En la ficha: «6 o más» solo en el último escalón. Para el cliente, todos dicen «N o más».

### Estados visibles sin lámina (para `disenador`)
1. Ficha: sin escalones y con uno; errores en su celda (cantidad repetida o menor a 2, precio no menor al anterior o al normal); producto que no se admite.
2. Ficha: PIN incorrecto o bloqueado; forzada vigente; con ventas (campos apagados); apagada sola, con y sin ventas (base `P-Oferta-apagada*`); terminada.
3. «¿Conviene?»: sin ventas y todo sobre el margen; con ventas y no conviene; costo estimado.
4. Caja: «2 o más: $1.750 c/u» en búsqueda y botón; consultor con tres escalones. El renglón del ticket reusa el de por cantidad.
5. `ModalAjuste`: aviso de renglón con oferta bajo el margen.
6. Cartel 80 mm vertical con 1 y 3 escalones, su fila en la lista impresa, y la imagen y el texto de WhatsApp.
7. Celular, «Vender» sin sistema: lista de las que no se aplican.

No hacen falta: borrador, «se pisa con», «Cómo le fue» vacío y el mensaje de devolución (ya existen).

## Contrato de la API
Sin rutas nuevas ni cambios de permisos. `Escalon` = `{"cantidad_desde":2,"precio_centavos":175000}`.
| Ruta | Pide | Devuelve | Errores (código y mensaje) | PIN |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/ofertas`, `PUT /api/ofertas/{id}` | Suma `"tipo":"ESCALERA"` y `"escalones":[Escalon]`. Un ítem con `cantidad_milesimas: 1000`, o `grupo_precio_id`. Sin precio, cantidad ni descuentos | `{oferta}` | `400 datos_invalidos` (abajo); `409 bajo_piso` «El escalón de 6 o más pide al menos $1.518.» (el más barato); `409 oferta_con_ventas`; PIN, los de hoy | `forzar_bajo_piso` y `pin`, bajo el piso |
| `POST /api/ofertas/{id}/activar` | igual | igual | los mismos | ídem |
| `GET /api/ofertas`, `GET /api/ofertas/{id}` | — | Suma `escalones: [Escalon]`, `[]` en los demás; `precio_centavos` y `cantidad_minima` null; `evaluacion.escalones` | — | no |
| `POST /api/ofertas/simular` | como el alta | `evaluacion.escalones` | `400` | no |
| `GET /api/ofertas/{id}/resultado` | — | Suma `tickets_por_escalon: [{"cantidad_desde":1,"tickets":38}, …]`, `[]` en los demás | — | no |
| `GET /api/ofertas/{id}/cartel`, `GET /api/ofertas/carteles`, publicación | — | Suman `escalones`; `precio_centavos` null, `antes_centavos` = precio normal | Imprimir con modelo propio: `400` «Esta oferta usa su propio cartel.» | no |
| Búsqueda, panel y consulta de precio de la caja | — | Suman `oferta_escalera: null \| {"oferta_id":1,"cantidad_desde":2,"precio_centavos":175000}`: el primer escalón que mejora el precio de hoy | — | no |
| Consultor | — | `oferta`: «2 o más: $1.750 c/u · 3 o más: $1.650 c/u hasta el 05/01» | — | no |
| `POST /api/caja/ticket/ajustes/previa` | igual | Suma `oferta_bajo_margen: ["Leche La Serenísima 1 L"]`, `[]` si no hay o es recargo | los de hoy | no |
| Ficha del producto | — | `oferta_vigente` suma `escalones`; `precio_centavos` null | — | no |
| `GET /api/celular/copia/ofertas` | — | `ofertas` sin escaleras; suma `no_aplican: [{"id","titulo","vigencia_desde","vigencia_hasta","dias_semana"}]` | — | no |

- `evaluacion.escalones`: `[{"cantidad_desde":6,"precio_centavos":149000,"margen_centavos":11000,"margen_pb":797,"cumple_piso":false,"precio_minimo_centavos":151800,"veces_decimas":43}]`. `veces_decimas` 43 = «4,3 veces más»; null si no deja ganancia. `margen_pb` null con costo $0. `[]` en los demás tipos.
- `400`: «Agregá al menos un escalón.» · «Hasta 3 escalones.» · «Cada escalón va desde 2 unidades.» · «Cada escalón tiene que pedir más unidades que el anterior.» · «Cada escalón tiene que ser más barato que el anterior.» · «El precio de cada escalón tiene que ser menor al normal ($1.850).» · «Una escalera lleva un solo producto o un grupo.» · «Los productos por peso no van en una escalera.»
- Ticket: líneas y ajustes con `oferta_tipo: "ESCALERA"`. Si hay `oferta_cantidad` y `oferta_escalera`, se muestra la primera.
- Celular: `no_aplican` es opcional al leer (copia vieja); el celular filtra por fecha y día. Eventos de WebSocket: ninguno.

## Tandas de F3
1. **Dominio:** `ofertas/dominio` y `pos/dominio` (reparto, margen del descuento). Sin base.
2. **Integración:** migración, repositorio, servicios, HTTP, ficha, copia, cartel. Al final, los fixtures del contrato.
3. **Pantalla PC:** ficha, lista, caja, consultor, previa. En paralelo con la 2, con las láminas que falten.
4. **Cartel, WhatsApp y celular:** después de la 2 y la 3.

## Plan de pruebas
Que no falten: vectores sin regenerar; escalera contra precio, cantidad, combo, cruzada y otra escalera, comparada con todas las combinaciones; 5 unidades con otra oferta donde conviene dejarle una; grupo en varios renglones; `+`, Supr, deshacer, espera, terminada y apagada; bajó el precio normal; CP-133 y CP-143 por la API, con NC; migración desde una base con filas, triggers e índices.

Tandas 1 a 4 en la primera columna. `o/` = `backend/internal/ofertas/`, `p/` = `backend/internal/pos/`, `f/` = `frontend/src/`.

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| 1 · `ValidarEscalera`, contra el normal, evaluación por escalón, apagado | tabla | RF-14, RN-31, RN-25, CP-133 | `o/dominio/escalera_test.go` |
| 1 · Sola: escalón alcanzado, grupo, pack, bajó el normal, `MejorEscalon`, `+`, Supr, deshacer, espera, terminada, apagada | tabla | RF-14, RN-18, RN-08 | `p/dominio/ofertas_escalera_test.go` |
| 1 · En disputa, contra todas las combinaciones (y 2000 al azar); terminada; 60 unidades | tabla, azar | RN-18, RNF-01 | `p/dominio/ofertas_escalera_disputa_test.go` |
| 1 · Descuento a mano bajo el margen | tabla | RN-31 | `p/dominio/margen_ajuste_test.go` |
| 1 · Vectores sin regenerar (`TestVectoresTicket_RF95`, ya existe) | golden | RF-95 | `p/dominio/ofertas_vectores_test.go` |
| 2 · Migración 0148 con filas: referencias, triggers, índices, `CHECK`, máximo 3 | integración | 7.2, RF-14 | `backend/migrations/oferta_escalera_test.go` |
| 2 · Alta, edición (con ventas), activar, PIN, auditoría, errores con `escalon` y `campo`; encargado y asistente rechazados | integración HTTP | CP-133, RN-31, RN-30 | `backend/cmd/server/ofertas_escalera_test.go` |
| 2 · Escanear, cobrar, devolver 5 de 6 (rechaza) y 6, con NC; previa con `oferta_bajo_margen` | integración HTTP | CP-143, RN-18, RN-31 | el mismo |
| 2 · Lectura: búsqueda, panel, consultor, ficha (nunca $0), resultado por escalón, `no_aplican` en la copia | integración HTTP | RF-30, RF-63, RF-93, RF-95 | el mismo |
| 2 · Cartel (`escalera`, modelo subido rechazado), versión y WhatsApp | tabla | RF-16, RF-57 | `o/dominio/escalera_cartel_test.go` |
| 3 · Validación de escalones, ficha, lista, «¿Conviene?», aviso de la previa | Vitest | RF-14, RN-31 | `f/lib/{ofertasVista,resultadoOferta,ajustePrevia,precioOferta,lineaTicket}.test.ts` |
| 3 · Crear con PIN, vender 3, quitar 1, cobrar; teclado y mouse | Playwright | CP-133, CP-143, RF-14 | `frontend/e2e/ofertas-escalera.spec.ts` |
| 4 · Cartel 80 mm con 1 y 3 escalones, lista e imagen | Vitest | RF-16, RF-57 | `f/lib/{cartelesModelos,cartelesTextos}.test.ts` |
| 4 · Celular: «no se aplican», ficha y borradores sin $0, copia vieja sin el campo | Vitest | RF-95 | `f/celular/lib/ofertasCelular.test.ts` |

## Verificación
- `make test`, `make lint`, `make test-e2e` en verde. Sin pruebas a mano para el Dueño.

## Decisiones
- ADR 0154: la escalera va en `AJUSTE`, compite unidad por unidad, y `oferta` se rehace una sola vez con los siete tipos. No se guarda el escalón alcanzado: con ventas no se editan los escalones, así que se deduce.
- Propuesta 0194 al maestro: (a) RN-25, un escalón bajo el costo apaga toda la escalera; (b) RN-31, en un grupo, mayor costo y menor precio; (c) 7.2, `grupo_precio_id` también en `ESCALERA`; (d) RF-95, la copia lleva solo título y vigencia de las que no se aplican.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, disenador, revisor-dinero, revisor-datos, revisor-caja, revisor-seguridad (PIN, auditoría y lo que ve el cajero), revisor-pruebas.

## Fuera de alcance
- Categoría, monto y sorteo; aviso «llevando 1 más»; escalera en ventas sin sistema; otros modelos de cartel.

## Riesgos
- Un ticket con muchas unidades y varias ofertas llega antes a `maxPruebas`: queda el mejor reparto encontrado, nunca peor que el de los órdenes. Medir uno de 60 unidades (RNF-01).
- El aviso de margen llega con la previa: si se aplica muy rápido puede no verse. Un cajero con permiso de descuentos podría tantear el margen probando importes; RN-31 pide avisar igual.
- Sin conexión, la ficha del producto en el celular dice «Ninguna vigente» aunque tenga escalera.
- Descartado: escalera como varias ofertas por cantidad (cobraría por lotes: 4 unidades no irían todas al escalón de 3); precio en la línea (cambia con cada unidad y se pierde el normal); escalones en JSON (7.2 pide tabla).
