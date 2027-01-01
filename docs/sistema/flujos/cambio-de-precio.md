# Cambio de precio

Cómo cambia un precio o un costo, desde donde se lo pida, y qué pasa después: historial, etiquetas, ofertas, balanza y
caja. Leelo antes de escribir cualquier código que toque un precio: acá está la **lista completa** de quién los
escribe. Cómo funcionan por dentro los grupos y el aumento está en [catalogo: precios y
costos](../modulos/catalogo-precios.md); las tablas, en [Datos](../datos/productos-y-precios.md).

## Qué hace

Guarda el precio nuevo en el producto y, si pertenece a un **grupo de precio** (productos que valen siempre lo mismo),
en todos sus hermanos. En la misma transacción anota quién lo cambió y encola las etiquetas para reimprimir. Si algo
falla, no cambió nada.

## Diagrama

```mermaid
sequenceDiagram
    actor D as Dueño
    participant P as Pantalla
    participant S as Servidor (catalogo)
    participant B as Base
    participant C as Cola

    D->>P: cambia el precio en la ficha
    P->>S: PUT /api/productos/{id}
    alt tiene grupo y falta confirmar
        S-->>P: 409 confirmar_grupo
        P->>D: ¿Cambiar el precio del grupo?
        D->>P: confirma
        P->>S: el mismo pedido, con confirmar_grupo
    end
    S->>B: en una transacción: precio, hermanos, historial, auditoría, etiquetas
    opt es pesable
        S->>B: pide rehacer el archivo de la balanza
    end
    S->>C: despierta la cola
    S-->>P: producto guardado
    C->>C: escribe el archivo de la balanza, si cambió
```

## Paso a paso

**1. Se elige el precio.** Hay cinco puertas con pantalla:

- **La ficha**, en Productos: `frontend/src/components/productos/FormProducto.svelte`. Es la misma en la página
  completa, en el panel lateral de la lista y en la ventana que se abre desde una compra. Al escribir el costo, la
  pantalla le pide al servidor el precio que saldría con el margen (`frontend/src/lib/precioProducto.ts`). En un
  producto ya guardado eso es una propuesta: el precio cambia solo si se toca «Usar $…».
- **La ficha del grupo**: `FichaGrupoPrecio.svelte`, al lado. También juntar varios productos o sumar uno a un grupo.
- **El aumento masivo**: `AumentoMasivo.svelte`, con vista previa obligatoria.
- **Una compra**: cambia el costo sola. El precio de venta, solo si después se toca «Aplicar N precios» en
  `frontend/src/components/compras/AlertasCosto.svelte`.
- **El importador**, si se marcó actualizar lo que ya existe.

El precio de un **pack** es otro dato: se edita en los códigos de barras de la ficha y tiene su propia ruta.

El panel de productos de la caja y la lista «Precios sin cambiar» de Informes **no cambian precios**: el primero vende y
la segunda lleva a la ficha.

**2. El servidor controla quién.** El aumento, los grupos, las compras y el importador son rutas del Dueño. La ruta de
la ficha figura abierta también al Cajero, pero en los hechos no lo es: exige el costo, y todo pedido de un Cajero que
traiga un costo se rechaza (`backend/internal/shared/permisos/permisos.go`). Ninguno pide PIN; todos quedan auditados.

**3. Si hay grupo, se confirma.** Sin `confirmar_grupo`, el servidor contesta 409 con el nombre del grupo y cuántos
productos son. La ventana ofrece también «Sacarlo del grupo y cambiar solo este».

**4. Se escribe.** Todos los caminos con historial terminan en `guardar`
(`backend/internal/catalogo/servicio/productos.go`), que por cada producto que de verdad cambió:

1. actualiza la fila; si cambió el precio, también `precio_actualizado_en`;
2. agrega un renglón a `historial_precio` y otro a `log_auditoria`, por separado para el precio y para el costo;
3. encola la etiqueta, si cambió el precio y el origen es a mano o aumento masivo;
4. pide rehacer el archivo de la balanza, si es un pesable y cambió algo que va en el archivo.

En un grupo, eso se repite por producto y al final se escribe la fila del grupo.

**5. La pantalla relee** el producto, su historial y la lista.

## Qué se mueve y qué no

| Cosa | Qué le pasa |
| :--- | :--- |
| **La caja** | Cobra el precio nuevo desde la próxima lectura, porque pregunta al servidor cada vez. **No hay aviso por WebSocket**: el botón del panel puede mostrar el precio viejo hasta que se recargue, pero se cobra el nuevo |
| **Un ticket ya abierto** | No cambia. Cada renglón guardó su precio; volver a pasar el producto arma otro renglón |
| **Las etiquetas** | Quedan en la cola, una por producto, y salen con el precio del momento de imprimir. Nada se imprime solo |
| **El precio del pack** | No cambia. Es otro precio, cargado en el código de barras |
| **Las ofertas** | Su precio no se recalcula. Si el costo de un producto pasa el precio de la oferta, se apaga sola en la misma transacción (RN-25) |
| **La balanza** | El archivo se rehace solo; pasarlo a la balanza lo hace una persona |

**Una oferta y un precio que baja.** La caja aplica una oferta solo si conviene contra el precio de hoy
(`backend/internal/pos/dominio/ofertas.go`). Si el precio normal baja hasta el de la oferta, deja de aplicarse, sin
aviso. **Y un costo que sube** puede dejar una oferta con poca ganancia. Eso se calcula al preguntarlo (`Alertas`,
`backend/internal/ofertas/servicio/ofertas.go`) y se ve en Ofertas y al terminar de guardar una compra. No la frena.
Si el costo pasa el precio de la oferta, en cambio, **la oferta se apaga sola** (RN-25): `catalogo` avisa a `ofertas`
una sola vez, al final de la misma transacción y con todos los productos juntos (puerto `AlCambiarPrecios`,
`backend/internal/catalogo/servicio/cambios_precio.go`). Un camino nuevo que cambia un precio o un costo corre dentro de
`enTxConPrecios`; si no, el aviso no sale una sola vez (ADR 0153).

## La lista completa: quién escribe un precio o un costo

Ningún SQL fuera de `backend/internal/catalogo/adaptadores/sqlite/` escribe un precio, y adentro son estas funciones:
`InsertarProducto`, `ActualizarProducto`, `ActualizarGrupoPrecio`, y las de `codigo_barra` para el pack. Un grupo
nuevo nace vacío, sin precio. `FijarCostoNeto` escribe solo el desglose de impuestos. Las funciones de abajo están en
`backend/internal/catalogo/servicio/`.

**Por `cambiarPreciosTx`** (o su gemela `cambiarPreciosContandoTx`, que además cuenta):

| Función | Qué cambia | Origen | Etiqueta |
| :--- | :--- | :--- | :--- |
| `AplicarAumento` | Precio y, si se pidió, costo | `AUMENTO_MASIVO` | Sí |
| `RegistrarCompraConAlertas` | Costo | `COMPRA` o `BOLETA_IA` | No |
| `AplicarPreciosCompra` | Precio | `MANUAL` | Sí |
| `AnularCompra` | Costo, al que tendría hoy sin esa compra | `COMPRA` | No |
| `ImportarStarPOS`, sobre lo que ya existe | Precio y costo | `IMPORTACION` | No |
| `CambiarPrecios` | | | Nadie la llama, solo las pruebas |

**Sin pasar por ahí, con historial.** Llaman directo a `guardar` o a `cambiarPreciosGrupoTx`, siempre con origen
`MANUAL` y con etiqueta si cambió el precio, salvo que en una ventana de grupo se destilde la casilla:

| Función | Cuándo |
| :--- | :--- |
| `ModificarProducto` | La ficha de un producto suelto |
| `modificarAgrupadoTx` | La ficha de un producto con grupo |
| `ModificarGrupo` | La ficha del grupo |
| `sumarAGrupoTx` | Un producto entra a un grupo que vale distinto |
| `JuntarEnGrupo` | Varios sueltos pasan a ser un grupo |
| `Genericos.Modificar` | Un genérico. Pasa por `guardar`, pero no tiene precio que cambiar: solo el margen |

**Sin historial**, porque es un alta o porque el precio del producto no cambia:

| Función | Qué escribe |
| :--- | :--- |
| `crearProducto`, `CrearProductoConCodigoTx`, `ImportarStarPOS` (altas) | El primer precio y costo. Las dos primeras encolan la etiqueta de producto nuevo, si tiene precio fijo |
| `Genericos.Alta` | Un genérico: sin precio y con costo 0 |
| `tomarDelProductoTx` | El grupo vacío copia los del primer producto |
| `sacarDeGrupoTx` | El grupo que quedó vacío pierde los suyos |
| `AplicarCategorizacion` | Reescribe la fila con los mismos precios |
| `AgregarCodigo`, `ModificarCodigo`, `QuitarCodigo` | El precio de un pack. Queda en la auditoría como `PRECIO_PACK_CAMBIADO` |

Si se agrega un camino, usar `cambiarPreciosTx` dentro de `enTxConPrecios` (así avisa a `ofertas`) y sumarlo a esta lista.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el Dueño |
| :--- | :--- | :--- |
| **Sin internet** | Nada distinto: todo es local | Nada |
| **No llega la respuesta** | Pudo haber entrado. Repetir el mismo precio no deja otro historial | En la ficha, un error. En el aumento, «No llegó la respuesta: el aumento pudo haber entrado…» |
| **Se repite el aumento** | La huella ya no coincide: no se aplica dos veces | Que vuelva a mirar la vista previa |
| **Se corta la luz** | Quedó todo o nada, grupo incluido. El archivo de la balanza se rehace al arrancar | El precio nuevo o el viejo en todos |
| **«Sacarlo del grupo y cambiar solo este» falla en el segundo pedido** | Son dos pedidos: quedó fuera del grupo con el precio viejo | El error. Alcanza con guardar otra vez |
| **La ficha estaba abierta desde antes** | Guardar pisa el precio con el que tenía cargado, aunque otro lo haya cambiado | Nada: queda en el historial como un cambio a mano |
| **La carpeta de la balanza no está** | El precio cambió igual. La cola reintenta el archivo sin límite | Nada al guardar. En Productos › Balanza se ve que la lista quedó vieja |

## Desde un celular (T-AND1-02)

`POST /api/celular/productos/{id}/precio` (`catalogo/servicio/celular.go`, `CambiarPrecioDesdeCelular`) es el segundo camino
de escritura de precio que la lista de arriba no muestra. Lo usa el Cajero y el Dueño, con origen manual y auditado a nombre
de quien lo cambió:

- Lleva `precio_visto_centavos`: si el precio ya no es el visto, 409 `precio_cambio` con quién lo cambió y cuándo.
- Lleva `clave_solicitud`: la misma clave con los mismos datos devuelve lo guardado; con otros datos, 409 `clave_repetida`.
  La tabla es `solicitud_celular` (migración 0134).
- Un producto de grupo lo cambia solo el Dueño; el Cajero recibe `sin_permiso`.
- El Cajero no baja del costo cargado: no se guarda (409 `precio_muy_bajo`, sin nombrar el costo) y se audita
  `PRECIO_BAJO_RECHAZADO` en una transacción aparte. El Dueño sí puede quedar por debajo.
- Los botones de subir un precio piden `precio-subido`: el servidor calcula con el múltiplo y no guarda.

Decisión: ADR 0144, punto 2. Para el Cajero, la ficha no muestra el costo.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué se anota en cada cambio | `guardar`: vale para todos los caminos con historial |
| Cuándo se encola una etiqueta | `motivoPorOrigen` (`etiquetas.go`) y el final de `guardar` |
| «Mandar las N etiquetas a la cola» | `conEtiquetas` (`catalogo/adaptadores/http/grupos_precio.go`). Solo la ofrecen las ventanas de grupo |
| Qué se pregunta antes de cambiar un grupo | `frontend/src/components/productos/ModalConfirmarGrupo.svelte` y `lib/grupoPrecio.ts` |
| Que la caja se entere al instante | No existe: habría que sumar un aviso en `shared/tiemporeal` y escucharlo en la caja |

## Pruebas que lo cuidan

- `backend/internal/catalogo/servicio/productos_test.go`, `grupos_precio_test.go`, `aumento_test.go` y
  `compras_anular_test.go`; `etiqueta_producto_nuevo_test.go`, al lado, para las altas.
- `backend/internal/catalogo/adaptadores/http/etiquetas_precio_test.go`: la casilla de las etiquetas.
- `frontend/src/lib/precioProducto.test.ts`, y `BloquePrecioProducto.test.ts` y `ModalesGrupoPrecio.test.ts` en
  `frontend/src/components/productos/`.
- En `frontend/e2e/`: `productos-precio-propuesto.spec.ts`, `productos-grupos.spec.ts` y `compras-alertas.spec.ts`.
