# catalogo: etiquetas y balanza

Las etiquetas de góndola, los modelos que dibuja el Dueño y el archivo de productos para la balanza. Leelo si vas a
tocar la cola de etiquetas, un modelo o la exportación. Cómo se habla con la impresora es de [hardware](hardware.md), y
los carteles de oferta son de [ofertas](ofertas-carteles.md). El recorrido con la pantalla está en
[Etiquetas y carteles](../flujos/etiquetas-y-carteles.md). Las tablas están en
[Datos](../datos/ofertas-carteles-etiquetas.md). El índice está en [catalogo](catalogo.md). Las rutas cortas
(`catalogo/…`) cuelgan de `backend/internal/`.

## Para qué está

Cuando cambia un precio, el papel de la góndola queda viejo. La cola junta los que hay que reimprimir. **Nada se
imprime solo**: una persona elige cuáles y toca «Imprimir». La única que sale en el momento es la de un producto
nuevo, si se deja tildada la casilla al crearlo.

## La cola

`encolarTx` (`backend/internal/catalogo/servicio/etiquetas.go`) mete un producto en la cola, dentro de la transacción
que lo cambió. Entra por un cambio de precio, por un alta con precio fijo o a mano, desde la ficha, el grupo o la
pantalla Etiquetas. Qué cambios encolan está en [Cambio de precio](../flujos/cambio-de-precio.md).

- Hay **una pendiente por producto**. Diez cambios seguidos dejan una sola.
- La etiqueta **no guarda el precio**: sale el del momento de imprimir.
- Un `PRECIO_LIBRE` no lleva, porque no tiene precio.
- Con la casilla «Mandar las N etiquetas a la cola» sin tildar, el cambio no encola nada (`SinEtiquetas`). La ofrecen
  solo las ventanas de grupo.
- El asistente también encola (`EncolarEtiquetasAsistente`), por su cuenta y con motivo manual.

## Imprimir

Hay dos formas, y las dos terminan igual.

| | Clásica: `ImprimirEtiquetas` | Con modelo: `ImprimirConModelo` |
| :--- | :--- | :--- |
| Quién la dibuja | La impresora, con sus letras | La pantalla, que manda una imagen ya hecha |
| Cuántas por vez | Sin tope en el servidor | Hasta 20 |
| Si el precio cambió recién | Sale el nuevo | La rechaza: la imagen tiene el viejo |

Se imprime **fuera de toda transacción**, de a una. Cada etiqueta que sale se marca impresa enseguida. Si la impresora
falla, la tanda se corta ahí: lo impreso queda impreso y el resto sigue pendiente. Si se corta la luz entre imprimir y
marcar, esa sale otra vez.

A diferencia del ticket, una etiqueta que falló **no se reintenta sola** ni vence.

## Control de góndola

`backend/internal/catalogo/servicio/control_gondola.go` (RF-96). La respuesta del celular entra por `SubirAnotaciones` con el
tipo `CONTROL` y deja una fila en `control_gondola`. **No manda la etiqueta**: la pide o la imprime el celular aparte; si lo
hiciera el servidor, una que ya salió se pediría de nuevo. `ParaControlar` (`GET /api/celular/control-gondola`) da hasta 100
productos activos con precio fijo: primero los que nunca se miraron, después los que hace más tiempo.

## Los modelos

Un modelo es un dibujo SVG con marcas (`{{precio}}` y otras) que se reemplazan al imprimir. El recorrido:

1. el Dueño sube el archivo;
2. `ValidarSVGModelo` (`catalogo/dominio/svg_modelo.go`) lo revisa con una lista de lo permitido y **lo vuelve a
   escribir**. Se guarda esa versión, no el archivo original, para que no entre nada raro;
3. la pantalla reemplaza las marcas, dibuja la imagen de 576 puntos de ancho y la manda;
4. el servidor controla medidas y contenido, y la imprime.

La pantalla manda también una **versión**: un resumen de los textos con los que dibujó. Si el servidor calcula otra, el
precio o el nombre cambió y contesta `ErrEtiquetaDesactualizada`.

El modelo clásico no se puede sacar. Los que vienen con el sistema se sacan y se vuelven a poner. Uno subido se da de
baja para siempre, y hay hasta 20 activos.

Los modelos de **cartel** (`modelos_cartel.go`) usan el mismo control con otras marcas. Están acá porque comparten el
validador; la cola de carteles es de [ofertas](ofertas-carteles.md).

## La balanza

El sistema no habla con la balanza. Escribe un archivo con los pesables (número, nombre y precio por kilo), y el
programa del fabricante lo levanta. Al revés, la balanza imprime una etiqueta con código de barras que la caja sabe
leer: eso es de [pos](pos-ticket.md).

1. Cambia algo que va en el archivo: `cambiaPLU` (`catalogo/servicio/balanza.go`) mira tipo, número, nombre, precio y
   si está activo.
2. En la misma transacción se publica `PLUBalanzaExportacionPedida`. Si ya hay uno esperando, no se agrega otro: un
   aumento de 200 pesables reescribe el archivo una vez.
3. La cola llama a `ExportarPLU`, que **escribe la lista entera** con lo que hay en ese momento. Por eso repetirlo no
   hace daño.
4. Si el archivo quedaría igual, no lo toca. La fecha que muestra la pantalla es la del último cambio real.

Se reintenta sin límite, porque la carpeta puede ser de red y estar apagada. También se exporta al arrancar y al
cambiar la carpeta. La ruta y el formato están en `config/balanza.json`; vacía, va a `balanza/plu.csv` en la carpeta
de datos. No se acepta una carpeta de secretos o de configuración (`verificarRutaBalanza`,
`backend/cmd/server/balanza.go`).

## Trampas

- **Un pesable sin precio no sale en el archivo**, y la balanza sigue con el que tenía. La pantalla los lista.
- **Una etiqueta ya impresa no se imprime otra vez**: hay que mandar el producto a la cola de nuevo, y es otra fila.
- **La pantalla dibuja la etiqueta, pero los textos los arma el servidor** (`catalogo/dominio/textos_etiqueta.go`). No
  darles formato otra vez en el frontend.

## Pruebas que lo cuidan

En `backend/internal/`:

- `catalogo/servicio/etiquetas_test.go` y `etiqueta_producto_nuevo_test.go`.
- `catalogo/servicio/modelos_etiqueta_test.go` y `modelos_cartel_test.go`; el control del SVG, en
  `catalogo/dominio/svg_modelo_test.go`.
- `catalogo/servicio/balanza_test.go`, `balanza_reinicio_test.go` y `aumento_balanza_test.go`; el archivo, en
  `catalogo/adaptadores/balanza/archivo_test.go`.

Además `backend/cmd/server/balanza_test.go`, y en `frontend/e2e/`: `productos-etiquetas.spec.ts`,
`etiquetas-modelos.spec.ts` y `productos-balanza.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué dice la etiqueta clásica | `datosEtiqueta` arma los datos; el dibujo es de `backend/internal/hardware/` |
| Una marca nueva para los modelos | `reglasEtiqueta` (`catalogo/dominio/svg_modelo.go`), `catalogo/dominio/textos_etiqueta.go` y `frontend/src/lib/etiquetaModelo.ts` |
| Otro formato de archivo para la balanza | `ArchivoPLU` (`catalogo/dominio/balanza.go`). Hoy hay uno solo, `generico-1`, y la función no mira cuál se eligió |
| Un dato más en el archivo de la balanza | Lo anterior **y** `cambiaPLU`: si no, el cambio no dispara la exportación |
| La pantalla | `frontend/src/components/etiquetas/` y `frontend/src/components/productos/ExportarPLU.svelte` |
| Por qué se decidió así | `docs/decisiones/0021-ean-aumento-etiquetas.md`, `0050-balanza-etiquetas-plu.md`, `0077-modelos-etiqueta.md` y `0082-modelos-del-sistema-eliminables.md` |
