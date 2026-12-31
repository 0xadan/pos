# catalogo: códigos de internet y fotos

Qué se averigua en internet al leer un código que no está cargado, y cómo se guardan las fotos. Leelo si vas a tocar
una fuente, la caché o las fotos. Los códigos ya cargados en un producto están en [Productos y
búsqueda](catalogo-productos.md). El índice está en [catalogo](catalogo.md). Las rutas cortas (`catalogo/…`) cuelgan
de `backend/internal/`.

## Para qué está

Cuando se da de alta un producto, el sistema intenta completar solo el nombre, la marca y la foto a partir del código
de barras (el **EAN**). Es una ayuda: **si no hay internet o ninguna fuente lo conoce, el alta sigue a mano.** Nunca
se busca durante una venta de algo ya cargado.

## Las fuentes

| Fuente | Qué da | Carpeta en `backend/internal/catalogo/adaptadores/` |
| :--- | :--- | :--- |
| Open Food Facts y sus tres bases hermanas | Nombre, marca, contenido y foto | `openfoodfacts/` |
| Precios Claros | Nombre, marca y contenido | `preciosclaros/` |
| Carrefour y Jumbo | Solo la foto | `supermercados/` |

A cada una se le manda **solo el código**. Qué más se puede mandar y cuándo está en
`.claude/rules/consultas-externas.md`. Cada fuente se prende o apaga en Configuración (`fuentes_codigos`), y vale
desde la consulta siguiente.

`POS_EAN` elige entre las reales, una falsa y ninguna. Lo resuelven `fuentesEANDe` y `fuentesFotoDe`
(`backend/cmd/server/main.go`). `make dev` y las pruebas usan la falsa.

## Cómo se consulta un código

`ConsultarEAN` (`backend/internal/catalogo/servicio/ean.go`):

1. Si el código ya es de un producto, lo dice y termina (`existe_producto`).
2. Si no tiene 8 o 13 números con el último correcto (es un dígito de control), no sale a internet (`no_consultable`).
3. Mira la caché. Lo que se encontró no vence; un «no lo conozco» vale 30 días.
4. Pregunta a las fuentes **en orden**, y a la segunda solo si la primera falló, no lo encontró o trajo un nombre
   pobre (de una palabra o de menos de 6 letras). Que falte la marca o la foto no alcanza. Al mismo tiempo pide las
   fotos de los supermercados. Cada fuente tiene 3 segundos y la cadena entera, 5.
5. Junta lo que contestaron: el nombre, la marca y el contenido salen de Precios Claros si los tiene, y si no de la
   otra.

**Una falla no es un «no lo conozco».** Si una fuente no contesta, no se guarda nada de ella, así la próxima vez se
vuelve a preguntar. Si ninguna encontró y alguna falló, el estado es `sin_conexion`.

La consulta sigue aunque la pantalla deje de esperar: lo que llegue tarde queda en la caché para la próxima.

## Las fotos

Las sube una persona, se sacan con la cámara o se toman de internet. **Una foto de internet nunca se guarda sola**: el
servidor la baja recién cuando el Dueño la mira o la elige, desde una lista cerrada de direcciones
(`catalogo/adaptadores/openfoodfacts/fotos.go`), y queda junto con su atribución: de dónde salió.

`fijarFoto` (`catalogo/servicio/fotos.go`) valida, vuelve a codificar la imagen, escribe el archivo y al final anota
el nombre en el producto. El nombre sale del producto y del contenido (`p<id>-<16 letras>.jpg` o `.png`): la misma
foto da el mismo archivo.

**Los archivos no se borran**, ni al cambiar la foto ni al quitarla. Por eso se puede volver a la anterior
(`VolverAFoto`), que es lo que hace «deshacer» después de quitar el fondo con IA. Ese recorte lo hace `compras_ia` y
entra por `ReemplazarFotoSi`, que rechaza el cambio si mientras tanto alguien puso otra foto (`ErrFotoCambio`).

Desde el celular la foto entra por `GuardarFotoCelular` (`catalogo/servicio/fotos_celular.go`): guarda la clave de lo anotado
en la misma transacción que la foto, así que un envío repetido no pisa una más nueva (RN-29).

### Buscar las fotos que faltan

`EmpezarBusquedaFotos` (`catalogo/servicio/fotos_internet.go`) recorre de fondo los productos sin foto, uno cada 3
segundos, y deja lo que encuentra para revisar. No guarda ninguna foto en un producto. En Productos se entra con
«Buscar las fotos en internet», que aparece al elegir «Sin foto» en «Para revisar».

- Pregunta primero a los supermercados y, si no la tienen, a Open Food Facts.
- Se corta sola a las 5 fallas seguidas, y se puede detener.
- El avance está en memoria: si se reinicia el servidor hay que empezarla otra vez, y saltea lo que ya está en la caché.
- Descartar las fotos de un producto las saca de la revisión para siempre; la foto se puede elegir igual desde su ficha.

## Trampas

- **Las fotos no entran en la copia de seguridad.** En otra PC, `foto_path` apunta a un archivo que no está: se ve
  como «sin foto» (`ErrSinFoto`), no como un error.
- **`openfoodfacts.NuevoDescargador` baja también las fotos de los supermercados.** Para una fuente nueva con foto hay
  que sumar su dirección a la lista en `fuentesEANDe`, o se rechaza.
- **Lo guardado de una fuente que ya no existe no molesta.** `cache_ean` tiene una fila por código, con lo que contestó
  cada fuente adentro de `respuesta_json`. Al leer se miran solo las fuentes prendidas: lo de una eliminada se ignora, sin
  error. No hace falta borrar filas ni una migración.
- **Las fuentes tienen tope de pedidos por minuto** en el propio cliente. La búsqueda de fondo lo comparte con el
  alta.
- **El plazo de la pantalla es más corto que el del servidor.** Que la pantalla diga que no hubo respuesta no quiere
  decir que no haya quedado en la caché.

## Pruebas que lo cuidan

- `backend/internal/catalogo/servicio/ean_test.go` y `ean_fuentes_test.go`: orden, caché y qué pasa si una falla.
- `backend/cmd/server/celulares_foto_test.go` (la foto desde el celular).
- `backend/internal/catalogo/servicio/fotos_test.go` y `fotos_internet_test.go`.
- `cliente_test.go` y `red_test.go`, en la carpeta de cada fuente: contra un servidor de prueba, nunca contra el real.
- `backend/internal/catalogo/adaptadores/fotos/disco_test.go`.
- `backend/cmd/server/sin_ean_real_test.go`: que las pruebas no salgan a internet.
- `frontend/e2e/productos-foto.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una fuente nueva | Un adaptador que cumpla `ConsultorEAN`, su lugar en `fuentesEANDe` o `fuentesFotoDe`, su llave en `fuenteEANPrendida` y una decisión: suma una salida a internet |
| Qué dato gana cuando dos difieren | `CombinarEAN` (`catalogo/dominio/ean.go`) |
| Los plazos y vencimientos | `catalogo/dominio/ean.go`; el de cada fuente, en su `cliente.go` |
| Tamaño o formato de las fotos | `ValidarFoto` (`catalogo/dominio/foto.go`) |
| Sacar una fuente | [Eliminar](../recetas/eliminar.md) por la llave, y todo lo de «Una fuente nueva». Precios Claros está además por nombre en `CombinarEAN` y en `fuentesAltaConFoto` (`catalogo/servicio/fotos_internet.go`) |
| Dónde se prenden | «Dónde se buscan los códigos nuevos», en Configuración › Fiado, precios y stock: `PreciosStock.svelte` y `flagsComun.ts` (`frontend/src/components/configuracion/`); los nombres, en `frontend/src/lib/ean.ts` |
| La pantalla | `EstadoEAN.svelte`, `FuentesEAN.svelte`, `FotoProducto.svelte` y `FotosInternet.svelte`, en `frontend/src/components/productos/` |
| Por qué se decidió así | `docs/decisiones/0080-fuentes-de-codigos.md`, `0095-foto-sugerida-de-un-producto-guardado.md` y `0135-fotos-de-internet.md` |
