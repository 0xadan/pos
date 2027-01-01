# ofertas: carteles

Los carteles que se cuelgan en el local: qué dicen, cómo se imprimen, qué pasa si la impresora falla y el aviso de
sacarlos. Leelo si vas a tocar un modelo, la cola de carteles o el PDF. Las etiquetas de góndola son otra cosa y están
en [catalogo](catalogo-etiquetas-y-balanza.md). El recorrido con la pantalla está en
[Etiquetas y carteles](../flujos/etiquetas-y-carteles.md); las tablas, en
[Datos](../datos/ofertas-carteles-etiquetas.md). El índice está en [ofertas](ofertas.md). Las rutas cortas cuelgan de
`backend/internal/`.

## Para qué está

Hay cuatro lugares donde poner un cartel: Góndola, Mostrador y Estante salen por la Epson, y Vidriera, en hojas A4 como
PDF. **El servidor calcula qué dice y la pantalla lo dibuja.** El dibujo vuelve como una imagen de blanco y negro puro, y
el servidor la manda a la impresora o la mete en el PDF.

Se hace así para que el cartel se vea igual en la vista previa y en el papel, sin que la pantalla haga ninguna cuenta de
plata.

## Servicios principales

### Las partes y la versión

`ArmarPartes` (`ofertas/dominio/partes.go`) devuelve todo lo que puede decir el cartel: precio, antes, ahorro,
porcentaje, precio por kilo, vigencia y **qué modelos le sirven**. Lo que no corresponde va vacío: sin ahorro, por
ejemplo, no hay «antes» ni porcentaje.

También devuelve una **versión**, un resumen de lo que dice el cartel (los modelos no entran). La pantalla la manda
junto con la imagen. Si el servidor calcula otra al imprimir, es que cambió la oferta o el precio de un producto, y
contesta `cartel_desactualizado`: así no sale un cartel con un precio viejo. Con una oferta que terminó o venció,
contesta `oferta_no_imprimible`.

### La cola

Es una cola para no perder lo que no salió, no una que trabaje sola. **Imprimir es en el momento**, y nada se reintenta
sin que alguien lo pida. `EncolarEImprimirConModelo` (`ofertas/servicio/cola_cartel.go`):

1. revisa la imagen (576 puntos de ancho, hasta 4000 de alto) y la versión;
2. la guarda como pendiente, en una transacción;
3. manda las copias de a una, cada una fuera de toda transacción. Entre copia y copia puede entrar un ticket;
4. la marca impresa y borra la imagen.

Si la impresora falla en la segunda copia, el cartel queda pendiente con el aviso de que puede haber salido algo. Al
reintentar salen **todas las copias otra vez**. Es a propósito: un cartel de más se tira; uno que falta no se nota.

Dos defensas contra el doble clic: la misma imagen no entra dos veces en la cola, y si se imprimió hace menos de 10
segundos devuelve esa misma sin imprimir.

### El PDF

`CartelesPDF` junta hasta 20 carteles en hojas de 1, 2 o 4. No pasa por la cola ni por la impresora: devuelve el archivo.
No acepta los modelos que subió el Dueño, que son del ancho de la Epson.

### Sacar el cartel

Cuando una oferta termina, la caja vuelve sola al precio normal, pero el papel sigue colgado. `CartelesColgados`
(`ofertas/servicio/cartel_colgado.go`) busca ofertas terminadas o vencidas con un cartel impreso que nadie marcó como
sacado, y la pantalla Hoy avisa «Sacá el cartel de…». El aviso se calcula al leer; no hay ninguna tarea que corra sola.

Cuenta como impreso cuando sale entera la primera copia, o cuando se arma el PDF, aunque después nadie lo imprima.
Imprimirlo de nuevo borra la marca de «Ya lo saqué».

Una oferta **apagada sola por costo** (RN-25, T-NUE-157) también sale acá, tenga o no cartel impreso, como aviso de tipo
`APAGADA`: dice cuánto costó y cuál era el precio. Si tiene las dos cosas, gana la apagada. «Ya lo saqué» cierra el
apagado y el cartel juntos, así no vuelve a aparecer cuando la oferta vence. Una apagada no se imprime ni entra en las
vigentes de la cola.

### Los modelos

- **Del sistema:** 16, dibujados en la pantalla. El servidor solo sabe sus nombres, cuáles sirven a cada oferta y cuáles
  sacó el Dueño (`ofertas/dominio/modelos_fijos.go`). Algunos no se pueden sacar, porque dejarían a un tipo de oferta sin
  ningún cartel.
- **Subidos por el Dueño:** un SVG con marcas. Los guarda y controla `catalogo`; acá solo se pregunta si existen y cuánto
  miden.
- **La escalera** tiene un solo modelo, `escalera` (vertical de 80 mm), que no sale de la lista de fijos: no se puede sacar,
  ni se predetermina, ni admite uno subido (da «Esta oferta usa su propio cartel.»). Lleva un renglón por escalón, «2 o más
  $1.750 c/u», y «Llevando 1: $X» (pregunta abierta en la [propuesta 0194](../../propuestas/0194-oferta-por-escalera-rn-25-rn-31-y-rf-95.md)).
  La versión del cartel suma los escalones solo en este tipo. El texto de WhatsApp lista los escalones en orden, con el precio
  entre `*` para la negrita.
- **La oferta por categoría** tiene el modelo `categoria` (vertical de 80 mm y A4), con la misma regla que la escalera: no se
  puede sacar, no se predetermina y no admite uno subido (`CartelPropio`, `ofertas/dominio/partes.go`). Ver
  [Oferta por categoría](ofertas-categoria.md#carteles-y-whatsapp).
- **Predeterminado:** uno solo, que se usa siempre que le sirva a la oferta. Si no, la pantalla propone el último usado
  para ese tipo de oferta y ese lugar.

## Puertos y adaptadores

`ImpresoraCarteles` imprime una copia; por detrás está [hardware](hardware.md). `ModelosCartel` y `RepositorioCartel`
completan la lista de [ofertas](ofertas.md#puertos-y-adaptadores).

## Tablas propias

`cola_cartel`, `oferta_cartel`, `modelo_cartel_fijo` y `modelo_cartel_predeterminado`.

## Rutas

`grep '/api/.*cartel' docs/sistema/generado/rutas.md`. Las de modelos subidos, y todas las de prueba, son de `catalogo`.

## Eventos

Ninguno. Los carteles no usan el outbox ni la ventana corta de los tickets.

## Quién depende de él

Solo la pantalla: Etiquetas (pestaña Carteles), la lista de Ofertas y Hoy.

## Reglas que no se rompen

`.claude/rules/impresion.md`. Las divisiones de plata del cartel (cada una, porcentaje, por 100 g) se hacen en
`backend/internal/shared/dinero/cartel.go` y en ningún otro lado.

## Trampas

- **Un cartel hecho solo en A4 sigue figurando «Sin imprimir».** Ese estado sale de la cola de la Epson; el aviso de
  sacarlo sí cuenta el PDF.
- **Un cartel hecho con un modelo del Dueño figura siempre como si la oferta hubiera cambiado** (está en
  `docs/sistema/HALLAZGOS.md`).
- **El candado de la cola es solo entre carteles.** Mientras uno imprime, otro espera; un ticket no.
- **Un cartel desactualizado no se arregla reintentando.** La imagen guardada tiene el precio viejo: hay que quitarlo e
  imprimir de nuevo.
- **Una venta cruzada solo tiene modelos de Vidriera.**
- **Cambiar el orden de lo que entra en la versión** deja viejos, de golpe, todos los carteles ya impresos.
- **El nombre del local que va en el cartel se lee al arrancar.** Cambiarlo en Configuración no lo toca hasta reiniciar
  (está en `docs/sistema/HALLAZGOS.md`).

## Pruebas que lo cuidan

En `backend/internal/ofertas/`: `ofertas/dominio/partes_test.go`, `cartel_test.go` y `cartel_colgado_test.go`;
`ofertas/servicio/cola_cartel_test.go`, `cola_cartel_modelo_test.go`, `cartel_colgado_test.go`, `carteles_test.go` y
`modelos_fijos_test.go`; `ofertas/adaptadores/http/carteles_test.go`.

En `frontend/e2e/`: `carteles.spec.ts`, `carteles-cola.spec.ts`, `carteles-modelos.spec.ts`, `carteles-raster.spec.ts` y
`sacar-cartel.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un dato más en el cartel | `PartesCartel`, `ArmarPartes` y `Version` (`ofertas/dominio/partes.go`), y el molde en `frontend/src/components/carteles/moldes/` |
| Un modelo del sistema nuevo | `ModelosFijos` y `modelosPartes`, una migración que rehaga las dos tablas de modelos y agregue su fila (como `backend/migrations/0113_modelo_cartel_estante.sql`), `frontend/src/lib/cartelesModelos.ts` y su molde |
| Copias, tamaño o tope de la cola | Las constantes de `ofertas/servicio/cola_cartel.go`, una migración (la tabla `cola_cartel` tiene los mismos topes) y, por el tamaño, `frontend/src/lib/cartelesModelos.ts` |
| Cuándo avisa que hay que sacarlo | `Aviso` (`ofertas/dominio/cartel_colgado.go`) |
| Por qué se decidió así | `docs/decisiones/0061-escritor-pdf-propio.md`, `0068-carteles-como-imagen.md`, `0078-modelos-cartel.md`, `0082-modelos-del-sistema-eliminables.md` y `0119-sacar-el-cartel-y-tira-estante.md` |

## Encargado: carteles (T-AND1-04, ADR 0147)

- `GET /api/ofertas/carteles`, `POST /api/carteles/imprimir`, `/{id}/imprimir` y `/{id}/descartar` pasan a `DuenoOEncargado`. Los modelos (`/api/carteles/modelos*`) y `GET /api/ofertas/{id}/cartel` siguen solo del Dueño.
- Para un encargado: `GET /api/ofertas/carteles` solo con `vigentes=1` (con `ids`, 403); imprimir pide `oferta_id`, sin `modelo_id`, con la oferta ACTIVA y dentro de la vigencia. Reintentar revisa lo mismo sobre la fila guardada. Fuera de eso, 403 `sin_permiso` «Solo se imprimen carteles de ofertas activas.».
- El servidor controla oferta, versión y tamaño; el dibujo del cartel lo arma el celular, como hoy con el Dueño.
