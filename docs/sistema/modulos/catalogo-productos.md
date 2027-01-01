# catalogo: productos y búsqueda

La ficha del producto, sus códigos, los rubros y categorías, los genéricos y cómo se encuentra algo escribiendo su
nombre. Leelo si vas a tocar Productos o el buscador de la caja. El precio y el costo están en
[Precios y costos](catalogo-precios.md), y las tablas en [Datos](../datos/productos-y-precios.md). El índice está en
[catalogo](catalogo.md). Las rutas cortas (`catalogo/…`) cuelgan de `backend/internal/`.

## Para qué está

Un producto se da de alta por cuatro caminos, y no todos piden lo mismo:

| Camino | Función | Particularidades |
| :--- | :--- | :--- |
| La ficha, en Productos | `CrearProducto` o `CrearProductoConGrupo` | Cualquier tipo |
| Un código desconocido en la caja | `CrearProductoConCodigoTx` | Solo `NORMAL` y con precio. El producto, su código y el renglón del ticket entran juntos |
| Un genérico, en Configuración | `Genericos.Alta` | Solo `PRECIO_LIBRE`, con PIN |
| El importador | `ImportarStarPOS` | Muchos de una vez, ver [Importador](catalogo-importador.md) |

Los dos primeros encolan la etiqueta del producto nuevo, si tiene precio fijo; los otros dos, no.

En el alta rápida de la caja, el Cajero carga nombre, categoría y precio. Elegir IVA o un grupo de precio es solo del
Dueño (`ErrExtrasSoloDueno`).

## Servicios principales

En `backend/internal/catalogo/servicio/`: `productos.go` (alta, cambio, baja), `codigos.go`, `rubros.go` y
`rubros_ajustes.go`, `genericos.go`, `busqueda.go`, `productos_busqueda.go`, `sinonimos.go`, `ficha.go`,
`para_revisar.go` y `desactualizados.go`.

## La ficha

`ModificarProducto` recibe **todos los datos de la ficha**, no lo que cambió, precio y costo incluidos. Si falta uno
de los principales, la API contesta «Falta el dato…». De los opcionales, el control de stock y el contenido neto se
conservan si no vienen, y el desglose de impuestos del costo se pierde. De ahí sale su trampa, al final. La foto, el
vencimiento, el grupo de precio y el stock no viajan ahí: cada uno tiene su propia ruta.

Dar de baja un producto lo saca de su grupo de precio y, si es pesable, rehace el archivo de la balanza. Reactivarlo
exige que su categoría esté activa y que nadie haya tomado su referencia o su PLU.

La ficha suma datos de solo lectura: lo vendido en el mes y el día de la última compra (`ResumenVentasProducto`). La del
Cajero agrega la oferta que rige hoy y no muestra costos (`ResumenFichaProducto`, en `ficha.go`). Una escalera no tiene un precio solo: la oferta lleva sus escalones (`oferta_vigente.escalones`, de menor a mayor cantidad), y así no sale a $0.

## Códigos de barras

Un producto `NORMAL` puede tener varios. Cada uno dice cuántas unidades trae y, si es un pack, puede tener su propio
precio. **El precio de un pack es independiente**: no lo mueve el aumento masivo ni el grupo de precio. Sin precio
propio, el pack vale la unidad por la cantidad.

Quitar un código lo borra de verdad. Modificarlo puede pasarlo a otro producto.

## Rubros y categorías

Una **categoría** pertenece a un **rubro** y tiene el margen con que se sugiere el precio. El rubro importa para
facturar: qué CUIT puede vender qué. Entonces mover una categoría de rubro cambia con qué cuentas se puede cobrar lo que
hay adentro.

- Cambiar el margen de una categoría **no cambia ningún precio**. Vale para los próximos cálculos y avisos.
- Dar de baja una categoría exige que no tenga productos activos.
- Un rubro sale de dos maneras. `BajaRubro` exige que no tenga categorías activas. `BorrarRubro`, el de la pantalla, se
  lleva también sus categorías vacías, pero frena si un CUIT o una cuenta de cobro activa lo usan.
- El color y «Botón en la caja» de un rubro se guardan aparte (`ModificarAjustesRubro`).

Las sugerencias de categoría con IA las arma `compras_ia`; aplicarlas es de acá (`AplicarCategorizacion`,
`categorizacion.go`). Un producto que cambió desde que se sugirió se saltea, y el resto se aplica igual.

## Genéricos

Son los botones 01 a 09. Desde Configuración se cambia nombre, categoría y margen, con PIN; el número no cambia. El
costo de lo vendido se estima con el margen: por eso el margen es obligatorio y el precio no existe.

## La búsqueda

`BuscarProductos` (`busqueda.go`) atiende a la caja. La lista de Productos usa las mismas reglas para comparar, con su
propia entrada (`productos_busqueda.go`), y encuentra también los que están de baja si se lo pide el filtro.

| Tecla | Busca en |
| :--- | :--- |
| `A` | Nombre, marca, referencia y código de barras |
| `M` | Nombre y marca |
| `B` | Referencia, completa o el comienzo |

Cómo se arma el resultado:

1. Se normaliza el texto: minúsculas, sin acentos, la ñ como n.
2. Con la búsqueda tolerante prendida, se traen todos los vendibles y se comparan en Go, aceptando sinónimos y errores
   de tipeo: uno en palabras de 4 a 7 letras, dos en las más largas, ninguno en las cortas o con números. Apagada,
   cada palabra tiene que aparecer tal cual.
3. Se ordena: código exacto, comienzo de código, nombre bien escrito, nombre con error. A igual coincidencia, primero
   lo más vendido.
4. Se muestran 50 y se avisa si había más.

**«Lo más vendido» se calcula una vez por turno** y vence a la hora, porque contarlo en cada tecla es caro. Lo deja
listo `PrecalentarBusqueda` al arrancar y al abrir el turno. Si no llegó, lo calcula la primera búsqueda.

Un **sinónimo** une dos palabras, o una palabra con una categoría. Se apaga (se puede volver a prender) o se quita. La
llave y la ventana de días están en `busqueda`, en `config/features.json`.

## Listas para revisar

- «Para revisar» (`para_revisar.go`) cuenta lo que vence pronto, lo que no tiene costo, el precio que nadie tocó en
  mucho tiempo y lo que no tiene foto. Es solo del Dueño, salvo `revisar=por_vencer`: un Cajero lo lee desde el celular, sin
  costos (`esCajeroDeCelular`, `catalogo/adaptadores/http/productos.go`).
- «Precios sin cambiar» (`desactualizados.go`, en Informes) mira `precio_actualizado_en`. El plazo por defecto son 30
  días (`precio_desactualizado_dias`). Confirmar el mismo precio no lo renueva.

## De dónde salió el último precio

`GET /api/productos` y `GET` y `PUT /api/productos/{id}` traen `precio_origen`: el origen del último cambio de precio del
historial (`MANUAL`, `IMPORTACION`…), o `null` si no cambió desde el alta. El costo no cuenta. Con él la lista y la ficha
no marcan «Cambió hoy» lo que cambió por la importación. Lo lee `OrigenesDePrecio`
(`catalogo/adaptadores/sqlite/historial.go`), una consulta por página, por el índice `historial_precio_producto`; la ficha
usa la misma (`OrigenDePrecio`, en el servicio). Si esa lectura falla en la ficha, va `null` y el resto sigue.

## Lo que avisa a las ofertas (T-NUE-159)

- Cambiar el costo o el precio, cambiar la categoría o dar de baja un producto avisa a `ofertas` dentro de la misma
  transacción (`anotarCambio`, `cambios_precio.go`). Así una oferta por categoría saca al producto que ya no cumple
  ([Oferta por categoría](ofertas-categoria.md#cuándo-se-fija-y-cuándo-sale)).
- Para leer muchos productos de una vez, `ActivosPorID` da los activos de esos ids en una sola consulta, sin códigos ni
  fotos; `ActivosDeCategoria` da una categoría entera. Las usa el adaptador de `ofertas` (`ProductosPorID`).

## Trampas

- **Una ficha vieja pisa lo nuevo.** Si la ficha quedó abierta y mientras tanto otro camino cambió el precio, guardar
  cualquier otro dato vuelve a poner el precio viejo, y en el historial figura como un cambio a mano. Con un grupo de
  por medio, la confirmación obligatoria lo hace visible. Es algo aceptado (ADR 0007). El celular sí controla el
  «precio visto» (`precio_cambio`): un cambio desde un celular no pisa un precio que cambió mientras tanto (ADR 0144).
- **El celular también cambia precios y da de alta productos**, con su propia transacción (`catalogo/servicio/celular.go`)
  y su clave de pedido. Ver [cambio de precio](../flujos/cambio-de-precio.md#desde-un-celular-t-and1-02).
- **El vencimiento es una sola fecha por producto**, la que vence primero. No hay lotes.
- **Cambiar un producto `NORMAL` a otro tipo** exige quitarle antes los códigos de barras.
- **Un pesable no lleva código de barras cargado**: se encuentra por PLU o por la etiqueta de la balanza.
- **La búsqueda tolerante no mira precios ni stock.** Solo decide qué coincide y en qué orden.

## Pruebas que lo cuidan

En `backend/internal/`:

- `catalogo/servicio/productos_test.go`, `codigos_test.go`, `rubros_test.go`, `genericos_test.go` y
  `genericos_pin_test.go`.
- `catalogo/servicio/alta_rapida_permisos_test.go`: qué puede hacer el Cajero desde la caja.
- `catalogo/servicio/busqueda_test.go`, `busqueda_tolerante_test.go`, `busqueda_precalentado_test.go` y
  `productos_busqueda_test.go`; el orden y la tolerancia, en `catalogo/dominio/busqueda_tolerante_test.go`.
- `catalogo/servicio/categorizacion_test.go` y `desactualizados_test.go`.
- `catalogo/adaptadores/http/lista_origen_test.go` y `catalogo/adaptadores/sqlite/historial_internal_test.go`: el
  origen del último precio en la lista y que use el índice.

En la pantalla: `frontend/src/components/productos/FormProducto.test.ts`, `RubrosCategorias.test.ts`, y en
`frontend/e2e/`, `productos-ficha-correcciones.spec.ts`, `productos-categorias-varios.spec.ts` y `sinonimos.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué se exige en un producto | `ValidarProducto` (`backend/internal/catalogo/dominio/producto.go`) |
| Un dato de la ficha | `frontend/src/components/productos/FormProducto.svelte` y `CamposPanelProducto.svelte`; en el servidor, la fila «Un dato nuevo» del [índice](catalogo.md#dónde-tocar) |
| El alta desde la caja | `CrearProductoConCodigoTx` y `pos/adaptadores/catalogo/adaptador.go`, en `backend/internal/` |
| Qué coincide y en qué orden | `catalogo/dominio/busqueda.go` y sus vecinos; no el SQL |
| Que el alta no se duplique si se corta la respuesta | `frontend/src/lib/altaProducto.ts` repite con la misma `clave_solicitud`; `CrearProductoUnaVez` (`catalogo/servicio/productos.go`) devuelve el ya creado |
| Por qué se decidió así | `docs/decisiones/0007-modulo-catalogo.md` y `0086-pendientes-de-productos.md` |

## Alta con costo desde el celular (T-AND1-04, ADR 0147)

- `POST /api/celular/productos` acepta `costo_centavos` y `costo_iva_pb` (0, 1050 o 2100; 0 = ya es el final) y `costo_otros_impuestos_pb`, que se guardan en porcentajes. El Encargado puede cargar IVA e impuestos; el grupo de precio sigue solo del Dueño (`ErrExtrasSoloDueno`).
- `vence_el` («AAAA-MM-DD», RF-36) es opcional, para los tres roles, y se guarda en la misma transacción. Entra en la huella de la clave: repetir el pedido con otra fecha da 409 `clave_repetida`.
- Con el costo final resuelto, si el costo supera el precio, 409 `precio_bajo_costo` y se hace rollback. Vale también para el Dueño en el celular.
- El cajero que manda costo recibe 403 `sin_permiso_costos`, como antes.
- `POST /api/catalogo/costo-con-impuestos` queda abierta a Dueño y Encargado: es la cuenta del costo del alta (RF-92); el celular no redondea plata.

## Copia para el celular (T-AND2-01, ADR 0148)

- `GET /api/celular/copia/catalogo?desde=<cursor>` (`catalogo/servicio/copia.go`, `catalogo/adaptadores/sqlite/copia.go`): los productos con `updated_at` del producto o de un código desde el cursor, los dados de baja en `borrados` y un `control` para comprobar que quedó igual. Sin cursor, todo.
- El costo va solo al Dueño; el proveedor, al Dueño y al Encargado.
- **Un cambio que se ve en la ficha tiene que marcar `updated_at`**: si no, el celular no se entera hasta la copia entera del día. Quitar o mover un código marca al producto del que salió (`MarcarCambioProducto`).
- Pruebas: `backend/cmd/server/celulares_copia_test.go`.
