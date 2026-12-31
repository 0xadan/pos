# Teclado y lector

Cómo llega una tecla o una lectura a lo que tiene que hacer. Leelo si vas a sumar o cambiar un atajo, si una tecla «no
anda» o se la come otra cosa, si una lectura del lector cae donde no debe o si el foco se pierde. Qué hace cada acción de
la caja está en [caja](caja.md). La regla es RN-15 (`.claude/rules/pantalla.md`).

El lector de códigos es, para la PC, un teclado muy rápido que termina en `Enter`. Todo lo de acá sale de esa idea.

## El camino de una tecla

El orden importa: cada paso ve la tecla antes que el siguiente. Los archivos son de `teclado/`.

1. **Bloqueo** (`instalar.ts`, `bloqueo.ts`). Se instala al arrancar. Evita que el navegador haga lo suyo con `F5`, `Alt`
   o `Ctrl+R`, pero deja pasar la tecla.
2. **Foco de la caja** (`focoCajaDom.ts`). Si el foco se perdió, lo lleva al campo «Código» antes de que la tecla se
   escriba. Por eso se instala antes que el lector.
3. **Lector** (`lectorDom.ts`, con la cuenta en `lector.ts`). Mide el tiempo entre teclas. Con 4 o más caracteres, todos
   a menos de `lector_umbral_ms` (50 de fábrica) y `Enter` al final, es una lectura: frena el `Enter`, borra lo que
   se escribió en el campo y entrega el código.
4. **La caja o la pantalla.** En la caja, `alTeclear` (`views/CajaPC.svelte`) pregunta a `accionCaja` (`caja.ts`) qué
   acción es y `crearDespachoCaja` (`despachoCaja.ts`) la ejecuta. En Gestión, cada componente escucha lo suyo.

La primera letra de una lectura no se puede adivinar: si coincide con un atajo, se ejecuta. Es un límite conocido (ADR
0013). Las siguientes ya se reconocen como ráfaga (`esDeRafaga`) y no disparan nada.

## Los tres modos de la caja

`modoDe` (`modos.ts`) decide entre **Escaneo** (las letras son comandos), **Búsqueda** (las letras escriben) y
**Modal** (hay una ventana abierta). El cartel de la cabecera muestra cuál es. Con un menú desplegado dice «Ventana
abierta» aunque el modo sea otro, y sin turno no se ve.

Las ventanas están en dos listas de `modalesCaja.ts`. `BANDERAS_MODAL` dice cuáles apagan los comandos, y `TABLA`, qué
hace cada una con `Esc`, `Enter` y una lectura. El orden de `TABLA` importa: actúa la primera que esté abierta. Algunas
no se ven y cuentan igual, como la bandera `pin` mientras se manda una acción con el Dueño ya verificado, o
`reabriendo` mientras se recarga un cobro mixto.

## Adónde va una lectura

En la caja, `decidirLectura` (`lecturaCaja.ts`) y `destinoLectura` (`modos.ts`):

| Qué hay abierto | Qué pasa con la lectura |
| :--- | :--- |
| Nada, o la búsqueda | Va al ticket |
| Producto nuevo o consultor de precios | Llena el campo de código |
| Cobro o una espera | Se ignora, con sonido y aviso |
| Otra ventana, o un menú desplegado | Se ignora, con sonido y aviso |
| Caja sin turno | Se ignora: «Primero abrí el turno.» |
| No se pudo leer el turno | Se ignora: «No se cargó la caja. Reintentá y escaneá de nuevo.» |
| El turno todavía se está leyendo | Espera en la cola y entra al ticket si el turno está abierto |

También se ignora, con «Esperá un momento…», mientras se manda o retoma un ticket en espera, mientras se guarda un
producto nuevo y con 20 lecturas en cola. La columna de cobros recibidos no cuenta como ventana: con ella abierta, la
lectura va al ticket.

El destino se fija cuando **empieza** la ráfaga, pero al terminar se mira otra vez qué hay abierto. Si la primera letra
abrió una ventana que ignora lecturas, se descarta con sonido. Si abrió el consultor, va al consultor, sin esa letra.

Las lecturas al ticket se hacen de a una (`lib/colaSerial.ts`). Abrir el cobro, cancelar el ticket, mandarlo a espera y
retomar otro aguardan a que esa cola termine.

En Gestión no hay regla general. Cada vista llama a `instalarLector` y decide:

- **Va a un campo o a la lista:** Productos (lista, ficha y grupo), Compras (compra nueva, elegir o crear un producto y
  el borrador de un pedido), la ficha de una oferta, la primera pestaña de Etiquetas y Mermas. En lo demás de esas
  pantallas suena error, salvo en la lista de ofertas y en Ideas, donde se pierde sin aviso.
- **Se ignora con sonido:** Clientes, Cobros, Facturas, Conciliación, Lotes, Hoy, Asistente, el resto de Informes,
  Configuración (salvo la prueba del lector, en Diagnóstico), Emparejar y los primeros pasos.

Una vista nueva sin `instalarLector` deja que una lectura se escriba en el campo que tenga el foco y que su `Enter` lo
envíe.

## Campos que se protegen de una ráfaga

Con una ventana abierta, una lectura puede escribir por un instante en un monto o en el PIN. El lector restaura el
campo disparando otra vez sus eventos, y la ventana tiene que saber volver atrás todo su estado. Eso lo hace
`crearGuardaRafaga` (`lib/rafaga.ts`): saca una foto antes y la repone. La usan sobre todo las ventanas de plata y de
PIN; muchas otras, no. Buscá `crearGuardaRafaga` en la que vas a tocar: si está, un campo nuevo hay que sumarlo a
`capturar` **y** a `aplicar`.

## El mapa de atajos

Las teclas de fábrica están en `config/atajos.json`. El Dueño las cambia en Configuración, y eso se guarda en la copia
de `/var/lib/pos/config/`, no en el repo. La pantalla lo pide al servidor (`stores/teclado.svelte.ts`) y lo vuelve a
leer si cambia. Si no carga, sigue con el último que tenía; si nunca cargó, quedan las teclas fijas, `Alt+V` y los
medios del cobro (`Alt+1` a `Alt+5`).

La ayuda `H` y las teclas que aparecen al mantener `Alt` salen del mismo mapa. Solo las filas de las teclas fijas
(`Enter`, `Esc`, `N*`, elegir medio en el cobro, números en Tickets en espera) están escritas a mano, en `mapa.ts`.
Para mostrar la tecla de una acción se usa `teclaDe` (`mapa.ts`) y la propiedad `atajo` de `Boton`.

Para sumar una acción con su tecla, la receta es [Atajo](../recetas/atajo.md). Una PC ya instalada la recibe sola: el
servidor le pone la tecla de fábrica, u otra si estaba ocupada (`completar`, en
`backend/internal/shared/atajos/atajos.go`).

### Sumar una ventana a la caja

1. La bandera en `BANDERAS_MODAL` y su fila en `TABLA` (`teclado/modalesCaja.ts`), en el lugar que le toca para `Esc`.
2. El estado y cómo se abre y se cierra, en `stores/modalesCaja.svelte.ts`: la bandera va en su `estado`, o en
   `externas` si la maneja otro store.
3. En `views/CajaPC.svelte`: el montaje y su caso en `cancelarModalActivo` y `confirmarModalActivo`.

Si falta la fila de `TABLA`, `Esc` y `Enter` no hacen nada y una lectura suma productos detrás de la ventana. Si la
ventana tiene un campo de código que llenar con el lector, va también en `tipoModalCaja`, en `decidirLectura` y en
`alLeer` de `views/CajaPC.svelte`, que es quien lo llena.

## Enter, Esc y las flechas

- **En la caja** los resuelve `caja.ts`, no la ventana. `Ventana.svelte` mira `data-zona` y, si es `caja`, no atiende
  `Esc`. Una ventana de la caja expone `confirmar()` y, si tiene pasos, `volver()`.
- **En Gestión** cada ventana atiende su `Esc`. Si nadie lo usa, `MarcoGestion` va a la lista de esa sección o, si ya
  está ahí, a la caja (`hashAlVolver`). En Configuración, Conciliación e Informes va siempre a la caja. Dentro de un
  campo, el primer `Esc` solo suelta el foco.
- **`Enter` sobre un botón** al que se llegó con `Tab` aprieta ese botón, no el principal (`botonEnfocado.ts`). Los
  botones principales están exceptuados porque ya hacen lo mismo.
- **Quien usa una tecla lo marca** con `preventDefault` o `usarTecla` (`volver.ts`). Sin eso, el mismo `Esc` cierra la
  ventana y además sale de la pantalla.
- **Las flechas** (`teclado/flechas.ts`). `flechaOcupada` dice si la flecha es del elemento con foco: el cursor de un
  texto, un radio o una fila que ya la usa. Si no lo es, `←` `→` quedan libres: en el cobro cambian de medio (`↑` `↓`
  también; `caja.ts`), y en Escaneo con turno abierto cambian el rubro de los botones rápidos. Una fila de botones
  (`FilaBotones`) las usa con las props `flechas` (`←` `→` también desde un campo) y `conTab` (se llega con Tab aunque
  esté `sinFoco`).
- **En un campo con texto**, `←` `→` mueven el cursor. Solo cambian de medio en la punta del texto, o si el campo está
  vacío o con todo seleccionado. Una flecha nunca borra lo cargado.
- **En el cobro**, con el foco en «Cambiar la cuenta» (`CuentaCobro`) o en la fila de cuotas, `←` `→` cambian de medio.
  La cuenta se abre con `Espacio` o clic; las cuotas se eligen con clic o escribiendo el número (abre «Otra» con ese
  número). Con el foco en un botón de cuotas, en cambio, `←` `→` mueven esa cuota.
- **`P` y `Alt+P` reimprimen** el último ticket en Escaneo (`caja.ts`). Si el mapa asigna `P` a otra acción, gana el
  mapa. Con el turno cerrado no reimprime nada.

## Foco

- En la caja sin ventanas, el foco vive en «Código» o en el buscador. Los botones de la caja no lo toman, para que el
  lector siga andando después de un toque con el mouse.
- `Ventana` pone el foco inicial (en `data-foco-inicial` si existe), no deja que `Tab` salga y al cerrar lo devuelve si
  quedó suelto. Con `cuidaFoco="gestion"`, en la caja solo respeta `data-foco-inicial`.
- Un botón que se apaga mientras guarda pierde el foco. Las pantallas que lo cuidan lo devuelven a mano después de
  `tick()`.

## Trampas

- **Teclas apretadas al arrancar.** Mientras no se sabe si hay turno, se guarda la última de `F`, `Alt+T`, `Alt+E`,
  `Alt+Z` y `U`, hasta 3 segundos, y después se ejecuta (`teclaEnEspera.ts`). Otra tecla, una lectura o un clic la
  descartan. Las demás teclas se pierden.
- **Números en Tickets en espera.** Elegir con un número espera 150 ms (o más, si el umbral del lector es alto), porque
  podría ser el comienzo de una lectura (`teclasListaEspera.ts`).
- **El punto del teclado numérico es la coma decimal** (`comaNumerica.ts`). Un punto común separa miles, salvo en un
  porcentaje, donde también es la coma.
- **La bandera `etiquetas` está siempre apagada.** Quedó de cuando era una ventana; hoy `Alt+E` va a `#/etiquetas`.
- **`ACCIONES_IMPLEMENTADAS` no frena todo.** La ayuda muestra apagada la acción que falta ahí, pero si tiene su caso
  en `accionCaja` se ejecuta igual.
- **Diagnóstico y `#/prueba-teclas` se quedan con casi todas las teclas**, porque para eso están.

## Pruebas que lo cuidan

- Vitest, en `frontend/src/teclado/`: `lector`, `modos`, `lecturaCaja`, `modalesCaja`, `despachoCaja`,
  `despachoCaja.cobertura` (ninguna acción sin manejador), `teclasVerificar` (el mapa contra el catálogo), `focoCaja`,
  `volver` y `teclaEnEspera` (todos `.test.ts`).
- `frontend/e2e/`: `caracterizacion-lectura.spec.ts`, `caracterizacion-atajos.spec.ts`, `caracterizacion-modales.spec.ts`
  y `caracterizacion-rafaga.spec.ts` fijan el comportamiento entero; `caja-foco.spec.ts`, `teclas.spec.ts`,
  `lector-pin.spec.ts`, `tecla-antes-del-turno.spec.ts` y `mercaderia-teclado.spec.ts`, casos puntuales.
- En el servidor, `backend/internal/shared/atajos/`.
