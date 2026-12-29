# Módulo catalogo

Los productos: qué son, cuánto valen, cuántos hay, a quién se le compran y cómo se los encuentra. Es el módulo más
grande, así que este archivo es el índice y el detalle está en siete partes. No cubre las ofertas ni los renglones de
un ticket: eso es de [ofertas](ofertas.md) y de [pos](pos-ticket.md).

## Para qué está

| Quiero cambiar | Documento |
| :--- | :--- |
| La ficha, los códigos, los rubros, la búsqueda, los sinónimos, los genéricos | [Productos y búsqueda](catalogo-productos.md) |
| Un precio, un costo, un grupo de precio, el aumento masivo, los márgenes, los impuestos | [Precios y costos](catalogo-precios.md) |
| El stock, cargar o anular una compra, el cruce de una boleta | [Stock y compras](catalogo-stock-y-compras.md) |
| Proveedores, pedidos, reposición, «Se acabó», pagos pendientes, listas de precios | [Proveedores y pedidos](catalogo-proveedores.md) |
| Qué se busca en internet al leer un código, y las fotos | [Códigos y fotos](catalogo-codigos-y-fotos.md) |
| Las etiquetas de góndola, sus modelos y el archivo de la balanza | [Etiquetas y balanza](catalogo-etiquetas-y-balanza.md) |
| Traer los productos de StarPOS o de una planilla | [Importador](catalogo-importador.md) |

De punta a punta: [cambio de precio](../flujos/cambio-de-precio.md), con la lista de todo lo que escribe un precio o
un costo; [compra con boleta](../flujos/compra-con-boleta.md) y
[etiquetas y carteles](../flujos/etiquetas-y-carteles.md).

Palabras que se repiten. **Pesable** (`PESABLE`): se vende por kilo. **PLU**: el número de un pesable en la balanza.
**Genérico** (`PRECIO_LIBRE`): un botón de la caja, como «Pan», al que el cajero le tipea el precio. El resto son
`NORMAL`. **Grupo de precio**: productos que valen siempre lo mismo. **EAN**: el número del código de barras.
**Milésimas**: las cantidades se guardan en enteros, 1000 es una unidad o un kilo. **Dueño verificado**: ya puso su
PIN en esta sesión. **`run`**: la función que arma todo al arrancar. **La cola** (outbox): pedidos guardados en la
base que se atienden después de la transacción; no es la cola de etiquetas.

## Servicios principales

Las rutas cortas (`catalogo/servicio/…`) cuelgan de `backend/internal/`.

Hay un solo `Servicio` (`catalogo/servicio/servicio.go`), repartido en archivos por tema. Lo arma `run`
(`backend/cmd/server/main.go`) con `NuevoConConfig` y lo completa con métodos `Fijar…` y `Con…`. Los que dependen de
Configuración reciben una función, no un valor: así una llave cambiada vale sin reiniciar.

Aparte hay dos servicios chicos, porque lo suyo pide el PIN del Dueño: `Genericos` (`genericos.go`) y
`ConfigImpuestosCompra` (`impuestos_compra.go`).

Las cuentas puras están en `catalogo/dominio/`: redondeo de un aumento, cruce de costos, orden de la búsqueda, plan de
una importación. No abren la base.

## Puertos y adaptadores

| Puerto | Para qué | Adaptador real | Falso |
| :--- | :--- | :--- | :--- |
| `ConsultorEAN` | Preguntar por un código de barras | `openfoodfacts`, `preciosclaros`, `supermercados` | `falso`, con `POS_EAN` |
| `DescargadorFotoEAN` | Bajar la foto que sugirió una fuente | `openfoodfacts` (también baja las de `supermercados`) | `falso`, con `POS_EAN` |
| `ArchivosFoto` | Guardar y leer las fotos | `fotos` (`disco.go`) | Se usa el mismo, en una carpeta temporal |
| `ImpresoraEtiquetas` | Imprimir una etiqueta o una imagen | `impresora`, sobre la impresora de `hardware` | El de `hardware`, con `POS_IMPRESORA=falso` |
| `DestinoPLU` | Escribir el archivo para la balanza | `balanza` (`archivo.go`) | `falso` (`destino_plu.go`), en las pruebas |
| `PublicadorPLU` | Pedir esa escritura por la cola | El outbox | |
| `OfertasVigentes` | Mostrar en la ficha la oferta de hoy | `ofertas` | |
| `AutorizadorPIN` | Revisar el PIN del Dueño | `usuarios` (`pin.go`) | |

El resto son adaptadores comunes: `sqlite` (todas las tablas, detrás de la interfaz `Repositorio`) y `http` (las
rutas).

## Tablas propias

Son 25 y una vista: `grep '| catalogo |' docs/sistema/generado/tablas.md`. Qué guarda cada una y cuál manda cuando un
dato está en dos lados: [productos y precios](../datos/productos-y-precios.md), [stock y
compras](../datos/stock-y-compras.md) y [ofertas, carteles y etiquetas](../datos/ofertas-carteles-etiquetas.md).

## Rutas

`grep '| catalogo |' docs/sistema/generado/rutas.md`. Son solo del Dueño, entre otras: compras, pedidos, proveedores,
grupos, aumento masivo, importador, impuestos y ajustes de stock.

**Un tercio está abierto también al Cajero, pero una ruta abierta no alcanza para poder.** Todo pedido suyo que traiga
un costo o un margen se rechaza con `sin_permiso_costos` (`backend/internal/shared/permisos/permisos.go`). Como la
ficha del producto y la de la categoría llevan esos datos sí o sí, **no puede crear ni modificar ninguna de las dos**.
Tampoco puede dar de baja ni reactivar una categoría o un rubro, reactivar un producto, ni cambiar la categoría de
varios productos juntos: esas rutas son solo del Dueño y el servicio lo controla de nuevo (`soloDueno`,
`catalogo/servicio/rubros.go`; lo cuida `catalogo/adaptadores/http/categorias_cajero_test.go`).
Sí puede cambiar códigos de barras (sin precio de pack), crear y renombrar rubros, dar de baja un producto y usar el
alta rápida de la caja. La pantalla de Productos es para él de solo lectura (`soloLectura`,
`frontend/src/views/Productos.svelte`).

El servicio tiene además frenos propios: el precio o el costo de un producto con grupo, el precio de un pack
(`auditarPack`: también sacar o mover un código que lo tiene), el IVA y el grupo en el alta rápida, y cambiar si
algo controla stock, que pide al Dueño verificado. Las respuestas al Cajero salen sin las claves de costo; lo cuida
`catalogo/adaptadores/http/costos_cajero_test.go`.

## Eventos

Publica uno solo en la cola: `PLUBalanzaExportacionPedida`, que reescribe el archivo de la balanza, y lo atiende él
mismo. **No manda avisos por WebSocket**: un cambio de precio o de stock no refresca las pantallas abiertas. La caja
igual cobra el precio nuevo, porque le pregunta al servidor en cada lectura.

## Quién depende de él

- **`pos`** lo usa por `pos/adaptadores/catalogo/`: `adaptador.go` (buscar, leer un código, alta rápida) y `stock.go`
  (descontar y reponer).
- **`ofertas`** lo usa por `ofertas/adaptadores/catalogo/`: precio y costo de hoy, grupos, fotos y modelos de cartel.
- **`compras_ia`** lo usa para cruzar y guardar boletas y listas, reemplazar fotos y darle datos al asistente.
- **La merma** (`contabilidad`) descuenta stock con una función que conecta `run`.
- **Varios leen sus tablas por SQL**, sin pasar por acá: `contabilidad`, `pos`, `pagos`, `fiscal`, `ofertas` y
  `shared`. Ninguno las escribe. Antes de cambiar una columna, buscar la tabla en todo `backend/internal/`.

`catalogo` no importa a `pos`. Un error suyo llega a la caja traducido por `pos/adaptadores/catalogo/`.

## Reglas que no se rompen

`.claude/rules/dinero.md` (centavos, redondeo, grupos de precio), `.claude/rules/consultas-externas.md` (qué se le
puede mandar a cada fuente), `.claude/rules/impresion.md` (etiquetas) y `.claude/rules/seguridad.md` (qué pide PIN).

## Trampas

- **Modificar un producto pisa todos sus datos**, precio incluido. Ver
  [Productos](catalogo-productos.md#trampas).
- **Todo cambio corre con una sola conexión de escritura.** Por eso nada que salga a internet o a la impresora va
  adentro de una transacción.
- **Sin una persona identificada en el pedido (el operador), los controles de rol no frenan.** Es a propósito, para el
  arranque y los trabajos de fondo. Una función nueva que se llame desde ahí no está protegida por el servicio.
- **La baja es lógica.** Un producto de baja sigue en sus ventas y sus compras, y sigue ocupando su código de barras.

## Pruebas que lo cuidan

Cada parte cita las suyas. En general: `catalogo/dominio/*_test.go` (las cuentas),
`catalogo/servicio/*_test.go` (con una base temporal), `catalogo/adaptadores/http/*_test.go` (permisos y respuestas),
`catalogo/adaptadores/sqlite/reglas_base_test.go` (lo que impide la base) y `backend/cmd/server/catalogo_test.go` (todo
armado).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un dato nuevo del producto | Una migración, `catalogo/dominio/producto.go`, los lugares de `catalogo/adaptadores/sqlite/productos.go` que lista [Datos](../datos/productos-y-precios.md), `catalogo/adaptadores/http/productos.go` y la ficha (`frontend/src/components/productos/FormProducto.svelte`). Paso a paso: la receta [Campo de producto](../recetas/campo-de-producto.md) |
| Una ruta nueva | `catalogo/adaptadores/http/rutas.go` y su permiso en `backend/internal/shared/permisos/rutas.go` |
| Una llave de Configuración que lea el catálogo | Un método `Con…` en `catalogo/servicio/` y su conexión en `run` |
| Un error nuevo | `catalogo/dominio/errores.go`; si puede llegar a la caja, también `pos/adaptadores/catalogo/` |
