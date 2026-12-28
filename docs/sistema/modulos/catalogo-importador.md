# catalogo: importar productos

Cómo entran los productos desde un archivo: el que exporta StarPOS, el programa anterior, o una planilla propia. Leelo
si vas a tocar el importador o no entendés por qué una fila entró distinta. Cómo se guarda un producto está en
[Productos y búsqueda](catalogo-productos.md). El índice está en [catalogo](catalogo.md). Las rutas cortas
(`catalogo/…`) cuelgan de `backend/internal/`.

## Para qué está

Para no cargar miles de productos a mano, y para poder **repetir la importación** mientras los dos programas conviven
sin duplicar nada ni pisar lo que ya se corrigió en el POS.

Solo lee archivos CSV, y es solo del Dueño. No pide PIN.

## Dónde está cada cosa

| Archivo | Qué hace |
| :--- | :--- |
| `catalogo/dominio/importador.go` | Todas las decisiones, sin base de datos: lee el archivo y arma el plan |
| `catalogo/servicio/importador.go` | Junta lo que hay cargado, pide el plan y lo escribe |
| `catalogo/adaptadores/http/importador.go` | Recibe el archivo, hasta 10 MB |

`config/importador_starpos.json` guarda lo que se puede ajustar: equivalencias, si se suma el IVA al costo y desde qué
número se renumera.

## El recorrido

1. **Analizar** (`AnalizarCSVStarPOS`): detecta el separador y la codificación (cómo están guardados los acentos), y
   propone qué columna es cada dato. El Dueño lo confirma.
2. **Previsualizar** (`PrevisualizarImportacionStarPOS`): arma el plan y muestra qué pasaría con cada fila. No escribe
   nada.
3. **Importar** (`ImportarStarPOS`): **vuelve a armar el plan** con lo que hay en ese momento y lo escribe en una sola
   transacción. Si falla algo de la base, no queda nada a medias.
4. **Exportar el resumen** (`ExportarResumenStarPOSCSV`): para revisar en una planilla.

Una fila con problemas no frena a las demás. Cada una termina importada, actualizada, omitida, descartada, duplicada o
con error, y con un mensaje.

## Qué decide el plan

`PlanificarImportacion` recorre el archivo dos veces. En la primera aparta lo que no sirve y anota qué números ya
están usados; en la segunda decide cada fila. Hace falta así para que un número nuevo no caiga sobre uno que aparece
más abajo.

- **Los genéricos de StarPOS no entran** («Verdulería varios»): el POS ya tiene los suyos. Cuáles son sale de las
  equivalencias.
- **Todo entra como producto `NORMAL`**, también los que en StarPOS eran de balanza o de precio libre. Esos llevan una
  advertencia para que alguien les cambie el tipo.
- **Un número que acá está reservado se cambia** por uno desde 50000. El original queda en `importacion_mapeo`, y así la
  próxima importación lo reconoce.
- **Un código de barras inválido o reservado se descarta**, y el producto entra sin él.
- **El costo se guarda con IVA**, porque StarPOS lo exporta sin.
- **Una categoría que no existe se crea** en el rubro Almacén, con 30 % de margen.

## Cómo reconoce un producto ya cargado

Prueba en este orden: el número de referencia, el mapeo de una importación anterior y el código de barras. El de un
pack no sirve, porque el pack no es el producto suelto. Si el archivo no trae la columna de referencia, prueba al
final con el código y el nombre juntos.

Una referencia o un código que se repite dentro del archivo entra la primera vez; las siguientes quedan «Duplicado».
En cambio, si dos códigos distintos llevan al mismo producto ya cargado, quedan **todas** «Duplicado» y no se cambia
nada: no hay cómo saber cuál precio vale. También queda «Duplicado» si el código es de un producto distinto del que se
reconoció.

Un producto reconocido **se saltea**, salvo que se tilde «actualizar». En ese caso cambian solo el precio y el costo,
y se suma el código de barras si es nuevo. El nombre, la categoría y el tipo no se tocan nunca.

Las actualizaciones pasan por la función común de precios: quedan en el historial y se copian al grupo. No encolan
etiquetas. Ver [Cambio de precio](../flujos/cambio-de-precio.md).

## La planilla propia

`SubirListaProductos` es la opción de la guía del primer uso: un CSV con las columnas `nombre` y `precio`, y las demás
si se quiere. Usa el mismo importador, pero **nunca actualiza** y también reconoce por nombre, para que subirla dos
veces no duplique. Un nombre repetido con precios distintos, sin número ni código que los separe, es un error. Un
Excel se rechaza con un mensaje que pide guardarlo como CSV.

## Trampas

- **El costo 0 del archivo quiere decir «no lo sé»**: no pisa el que ya está.
- **La vista previa no reserva nada.** Si se cargan productos entre medio, el resultado puede ser distinto.
- **Un producto inactivo en el archivo no da de baja** el que está activo acá.
- **Que un número coincida no alcanza** si acá ese número lo puso el importador: es de otro producto.
- **El resumen exportado se abre en una planilla.** Todo texto pasa por `csvseguro.Celda`, que evita que un nombre que
  empieza con `=` se ejecute como fórmula. No saltearlo al agregar una columna.
- **El archivo de prueba tiene los defectos reales** (`testdata/starpos/`): acentos en Windows-1252, dos separadores y
  números reservados. No «limpiarlo».

## Pruebas que lo cuidan

- `backend/internal/catalogo/dominio/importador_test.go`: cada regla del plan.
- `backend/internal/catalogo/servicio/importador_test.go`: importar, repetir y actualizar.
- `backend/internal/catalogo/servicio/importador_primeruso_test.go`: lo que queda anotado para la guía.
- `backend/internal/catalogo/adaptadores/http/importador_test.go` y `subir_lista_test.go`.
- `frontend/src/components/productos/importador/Importador.test.ts` y `frontend/e2e/productos-importar.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Otro nombre de columna que se reconozca solo | `nombresDeColumna` (`catalogo/dominio/importador.go`) |
| Otro genérico de StarPOS para descartar | `equivalencias`, en `config/importador_starpos.json` |
| Qué se actualiza en uno ya cargado | `PlanificarImportacion`, y revisar que el cambio siga pasando por `cambiarPreciosTx` |
| La pantalla | `frontend/src/components/productos/importador/` |
| Por qué se decidió así | `docs/decisiones/0008-importador-starpos.md`, con sus actualizaciones |
