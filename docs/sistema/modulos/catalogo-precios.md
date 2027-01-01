# catalogo: precios y costos

Las funciones por las que pasa un precio, los grupos de precio, el aumento masivo, el precio sugerido y los impuestos
de un costo. Leelo antes de tocar cualquiera de esos temas. El recorrido completo, con la lista de quién escribe un
precio, está en [cambio de precio](../flujos/cambio-de-precio.md). Qué guarda cada tabla y cuál manda está en
[Datos](../datos/productos-y-precios.md). El índice está en [catalogo](catalogo.md). Las rutas cortas (`catalogo/…`)
cuelgan de `backend/internal/`.

## Para qué está

El **costo** es lo que se paga, con impuestos. El **precio** es lo que se cobra. El **margen** es cuánto se le suma
al costo: con 30 % de margen, algo que costó $100 se vende a $130. En la base el costo es siempre el final; el
desglose de impuestos es un dato aparte que se puede perder sin que cambie nada.

Los importes van en centavos enteros. Las cuentas y el redondeo están en `backend/internal/shared/dinero/`; ningún
otro archivo redondea.

## Las tres funciones que importan

Todas en `backend/internal/catalogo/servicio/`, y siempre dentro de una transacción.

| Función | Qué hace |
| :--- | :--- |
| `guardar` (`productos.go`) | Escribe **un** producto. Compara el precio y el costo con los de antes y, por cada uno que cambió, deja historial y auditoría. Si corresponde, encola la etiqueta y pide el archivo de la balanza |
| `cambiarPreciosGrupoTx` (`grupos_precio.go`) | Cambia **un grupo**: llama a `guardar` por cada producto activo que quede distinto y al final escribe el grupo |
| `cambiarPreciosTx` (`productos.go`) | La entrada para código nuevo. Mira si el producto tiene grupo y elige una de las dos de arriba |

Cuando lo que se tiene es un precio o un costo nuevo y un producto, se usa `cambiarPreciosTx`. Recibe punteros: lo que
va en `nil` no se toca. También recibe el **origen** y un **lote**.

El origen decide si se encola la etiqueta:

| Origen | Quién | Encola etiqueta |
| :--- | :--- | :--- |
| `MANUAL` | La ficha, un grupo, aplicar los precios de una compra | Sí |
| `AUMENTO_MASIVO` | El aumento | Sí |
| `COMPRA` y `BOLETA_IA` | El costo de una compra, o su anulación | No: no cambian el precio |
| `IMPORTACION` | Actualizar desde StarPOS | No, aunque cambie el precio |

El lote junta los cambios de una misma operación. Si es `compra-N`, el historial queda enlazado a esa compra
(`compraDelLote`).

Pedir el mismo precio que ya tiene no deja rastro: ni historial, ni fecha de precio, ni etiqueta.

## Grupos de precio

Los productos de un grupo comparten precio y costo, como los sabores de un jugo. Solo entran los `NORMAL`.

| Operación | Qué pasa con los precios |
| :--- | :--- |
| Crear un grupo vacío | No tiene precio hasta que entra el primero, que le pone el suyo |
| Sumar uno que vale distinto | Pide confirmación (`precio_distinto`) y toma el del grupo, con historial y etiqueta |
| Juntar varios sueltos (`JuntarEnGrupo`) | De 2 a 200. El precio tiene que ser uno de los que ya tienen; el costo queda en **el más alto** |
| Cambiar el precio en la ficha de un producto | Pide confirmación (`confirmar_grupo`) y cambia todos |
| Cambiar el precio en la ficha del grupo | Lo mismo |
| Sacar uno, o darlo de baja | Conserva el último precio. Si era el último, el grupo queda sin precio |

**Cambiar el precio o el costo de algo agrupado es solo del Dueño.** Las rutas de grupos y del aumento son suyas, y la
ficha frena al Cajero dos veces: por traer un costo y, si tiene grupo, en el servicio. Además hay que confirmar: si la
pantalla no manda la confirmación, el servidor contesta 409.

Dos ayudas no escriben nada. `GruposSugeridos` propone juntar productos de nombre y precio parecidos.
`GruposConCostoNuevo` avisa que el costo subió con una compra y todavía nadie subió el precio, y propone uno que
conserva la proporción.

## Aumento masivo

Sube o baja, por porcentaje o por pesos, todo lo que cumpla los filtros (categoría, rubro, marca, proveedor). Hace falta
al menos uno. Son dos pasos:

1. `PrevisualizarAumento` calcula y devuelve una **huella**: un resumen del pedido, del redondeo y del precio de cada
   producto elegido. No escribe.
2. `AplicarAumento` recibe la huella, vuelve a calcular adentro de la transacción y compara. Si algo cambió en el
   medio, contesta `vista_previa_vencida` y no toca nada.

Eso también lo protege de repetirse: después de aplicado los precios son otros, así que la misma huella ya no sirve.

- **Alcanza a los hermanos de grupo que no cumplen el filtro**, porque valen lo mismo. La vista previa los muestra.
- Se aplica todo o nada: un producto fuera de rango frena el lote entero.
- Se puede pedir que suba también el costo.
- Un pack con precio propio no cambia; se avisa.

## Redondeo y precio sugerido

El múltiplo (`redondeo_precio_multiplo_centavos`, en `config/features.json`) se lee en cada cálculo. En un aumento se
puede elegir otro para esa vez. **En un aumento en pesos, el servidor no redondea si el pedido no trae un múltiplo**,
pero la pantalla manda uno ya elegido ([HALLAZGOS.md](../HALLAZGOS.md)). Las reglas de para dónde se redondea están en
`.claude/rules/dinero.md`; el código, en `shared/dinero/precio.go`.

`PrecioSugerido` y las alertas solo proponen. **Ningún precio de venta cambia porque cambió un costo o un margen.**

`RevisarCostos` (`costos.go`) compara un costo nuevo con el que había, sin escribir. Marca tres cosas: subió más que el
umbral (`alerta_costo_pb`, 10 % por defecto), el margen quedó por debajo del de la categoría, o el costo es diez veces
más o menos y puede estar mal leído.

## Impuestos de un costo

El proveedor suele pasar el precio sin IVA. La ficha y la compra dejan cargar ese número y qué se le suma.

- Hay dos formas: con los impuestos que tienen nombre (`impuesto_compra`) o con porcentajes sueltos.
- `resolverCostoNeto` (`impuestos_compra.go`) exige que la cuenta dé **exacto** el costo final que mandó la pantalla. Si
  no coincide, rechaza en vez de corregir.
- Cualquier cambio de costo por otro camino borra el desglose (`sinCostoNeto`): ya no se sabe de dónde salió.
- Al cambiar el costo de un grupo desde la ficha de un producto, el desglose queda solo en ese producto. Desde la ficha
  del grupo, queda en todos.
- Cambiar el porcentaje de un impuesto con nombre da de baja el viejo y crea otro, así lo ya cargado no se mueve. Pide
  PIN.

## Volver atrás un costo

Al anular una compra hay que saber qué costo tendría hoy cada producto si esa compra no hubiera existido. Lo calcula
`HistoriaCostos` (`catalogo/dominio/historia_costo.go`) con las compras, los cambios a mano y **en qué grupo estaba
cada producto en cada momento**. Esto último lo arma leyendo `log_auditoria` (`leerMembresias`,
`catalogo/adaptadores/sqlite/compras_anular.go`): es uno de los pocos lugares donde la auditoría se usa como dato. Si
el costo de hoy no se explica con esa historia, no lo toca.

## Trampas

- **Dos hermanos de grupo en la misma compra con costos distintos: gana el último renglón.** Está decidido así
  (ADR 0081) y las alertas ayudan a verlo.
- **`CambiarPrecios`, con mayúscula, no lo usa nadie** fuera de las pruebas. No tomarlo de ejemplo.
- **El precio de un pack vive en otra tabla** (`codigo_barra`) y no pasa por ninguna de las tres funciones: deja
  auditoría, no historial.
- **Costo 0 quiere decir «no se sabe»**, no «gratis». No pisa un costo cargado en una compra ni en una importación.
- **El margen que guarda el grupo es informativo.** Se recalcula con cada cambio; nada lo usa para fijar un precio.
- **Un cambio de costo puede apagar una oferta.** Cada camino que cambia precio o costo corre en `enTxConPrecios` y avisa a
  `ofertas` una vez, al final (ADR 0153). Un camino que se olvide del juntador igual avisa, pero en el momento y de a un
  producto, y puede apagar de más a mitad de una boleta.

## Pruebas que lo cuidan

En `backend/internal/`:

- `catalogo/servicio/productos_test.go`: qué deja un cambio y qué pasa si falla a la mitad.
- `catalogo/servicio/grupos_precio_test.go` y `grupos_precio_revision_test.go`: propagación, confirmaciones, permisos.
- `catalogo/servicio/aumento_test.go` y `catalogo/dominio/aumento_test.go`: la huella, los hermanos, el redondeo.
- `catalogo/servicio/compras_anular_test.go`: volver atrás un costo, con y sin grupo.
- `catalogo/servicio/costos_test.go`, `impuestos_test.go` y `precio_sugerido_test.go`.

El redondeo se prueba en `backend/internal/shared/dinero/`. En la pantalla: `AumentoMasivo.test.ts` y
`ModalesGrupoPrecio.test.ts` (`frontend/src/components/productos/`), y en `frontend/e2e/`, `productos-grupos.spec.ts` y
`costo-impuestos.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Otra operación que cambie precios | Una función nueva que llame a `cambiarPreciosTx` dentro de `enTxConPrecios` (avisa a `ofertas`) y, afuera de la transacción, a `despertarPLU` |
| Un origen nuevo | `catalogo/dominio/historial.go`, `motivoPorOrigen` (`etiquetas.go`) y una migración: la base controla los valores |
| Para dónde redondea, en todos lados o solo en el aumento | La receta [Cálculo de un precio](../recetas/calculo-de-precio.md) |
| Un filtro más en el aumento | `FiltroAumento` (`catalogo/dominio/aumento.go`), `catalogo/adaptadores/sqlite/aumento.go` y `frontend/src/lib/aumento.ts` |
| El cálculo de la ficha | El servidor; `frontend/src/lib/precioProducto.ts` solo pide y muestra |
| Por qué se decidió así | `docs/decisiones/0081-grupos-de-precio.md`, `0086-pendientes-de-productos.md`, `0110-redondeo-precio-al-mas-cercano.md` |

## Encargado y precios desde el celular (T-AND1-04, ADR 0147)

- `POST /api/celular/productos/{id}/precio` y `/precio-subido` sirven al Encargado. El piso de costo (nunca un precio bajo el costo cargado) corre también para él, que ya ve el costo.
- `GET /api/celular/productos/{id}/costos` suma `ultima_compra` por cotización y marca `vieja` cuando la lista tiene más de 30 días.
- El precio desde un costo se calcula también en el celular (`precioDesdeCosto`, `frontend/src/lib/dinero.ts`): si cambia `PrecioDesdeCosto`, cambia ahí (`testdata/dinero/precio_desde_costo.json`).
- Historial, `margen_estimado_pb` y ventas no salen: el Encargado no los recibe.
