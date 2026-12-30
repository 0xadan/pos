# Gestión: ofertas, etiquetas y carteles

Las pantallas `#/ofertas` y `#/etiquetas`, los carteles y el mensaje para WhatsApp. Leelo para cambiar cómo se arman, se
imprimen o se publican. Las reglas de una oferta están en [ofertas](../flujos/ofertas.md) y el camino de lo impreso en
[etiquetas y carteles](../flujos/etiquetas-y-carteles.md). El PIN y los cambios sin guardar, en
[lo común](gestion-comun.md). Las rutas cortas cuelgan de `frontend/src/`.

## Quién manda

Cada pantalla guarda su estado en el componente. Tres stores cruzan entre pantallas:

| Store | Para qué |
| :--- | :--- |
| `ofertasAlertas` | Cuántas ofertas quedaron con poco margen. Lo muestra el menú; hay que releerlo tras guardar |
| `eleccionEtiquetas` | Otra pantalla deja productos u ofertas ya tildados y navega a Etiquetas |
| `ofertaPrecargada` | «Armar oferta» y «Repetir» dejan una oferta con datos ya puestos |

Los dos últimos se entregan **una sola vez**: quien los lee los vacía.

## Ofertas (solo el Dueño)

La vista es `views/Ofertas.svelte`; los componentes, de `components/ofertas/`.

| Dirección | Componentes | `lib/` | Lámina |
| :--- | :--- | :--- | :--- |
| `#/ofertas` | `ListaOfertas` | `ofertasApi`, `ofertasVista` | P-Ofertas |
| `/nueva`, `/<id>` | `FichaOferta`, `ProductosOferta`, `BuscarProductoOferta`, `Simulador`, `PanelResultado` | `margenOferta`, `resultadoOferta` | P-Oferta, P-Oferta-bajo-margen, P-Oferta-con-ventas |
| `/combos` | `CombosSugeridos` | `combosApi`, `combos` | P-Ideas |
| Una ventana, sin dirección | `components/publicar/ModalPublicar.svelte` | `lib/publicar/`, `publicacionApi`, `difundirApi` | P-WhatsApp |

`/difundir` es una dirección vieja: lleva a los carteles. Rutas: `/api/ofertas…`.

## Etiquetas y carteles

La vista es `views/Etiquetas.svelte`. El Cajero ve solo la primera pestaña (`lib/etiquetasPantalla.ts`).

| Dirección | Componentes | `lib/` | Lámina |
| :--- | :--- | :--- | :--- |
| `#/etiquetas` | `components/etiquetas/PestanaEtiquetas.svelte` | `etiquetasApi`, `modelosEtiquetaApi`, `etiquetaModeloRaster` | P-Etiquetas, P-Etiquetas-falla |
| `/carteles` | `components/etiquetas/PestanaCarteles.svelte`, `components/carteles/PanelCartel.svelte` | `cartelesApi`, `colaCarteles`, `cartelesModelos`, `cartelesRaster` | P-Carteles |
| `/modelos` | `components/etiquetas/PestanaModelos.svelte` y las ventanas de subir y probar | `modelosCartelApi`, `modelosFijosApi` | P-Modelos, P-Modelo-subir |

Rutas: `/api/etiquetas…`, `/api/carteles…` y `/api/ofertas/…`.

**La pantalla dibuja el cartel; el servidor lo imprime.** Los moldes son SVG (`components/carteles/moldes/`) con letras
propias. `lib/cartelesRaster.ts` lo pasa a una imagen de blanco y negro puro y eso es lo que viaja. Los importes los
manda el servidor en centavos; la pantalla no calcula, solo los escribe (`lib/cartelesTextos.ts`). Las etiquetas con
modelo también las dibuja la pantalla; solo la clásica la arma el servidor.

Las pestañas Etiquetas y Carteles quedan montadas y escondidas, para no perder lo tildado al pasar de una a otra. Por
eso no se arman de nuevo al volver: la vista llama a `cargarModelos` al entrar a Etiquetas y a `refrescar` solo si se
pasa directo de Modelos a Carteles.

## Lo que se comparte

- `lib/ofertasVista.ts` lo usan también Hoy, el Asistente, Mermas y la caja. Hoy y el Asistente toman textos o estados;
  las otras dos, solo funciones de fecha.
- Los modelos de etiqueta se suben con ventanas que están en `components/productos/` (`SubirModeloEtiqueta`,
  `ProbarModeloEtiqueta`), no en `etiquetas/`.
- El buscador de Etiquetas usa el mismo código que el de la caja (`crearEstadoBusqueda`), con un estado propio: lo
  buscado no se mezcla.
- Un cartel se pide desde la lista de Ofertas o desde la ficha de una oferta, y siempre termina en esta pantalla. Hoy
  solo avisa cuáles hay que sacar.

## Trampas

- **En un borrador ya guardado, «Guardar y activar» son dos pedidos.** Si falla el segundo, queda en borrador. Una
  oferta nueva va en uno solo. Si se pierde la respuesta del alta, `altaIncierta` busca si ya se creó antes de
  repetirla.
- **Una oferta activa se abre bloqueada** hasta saber si tuvo ventas: con ventas solo se cambia el título o se acorta la
  fecha de fin.
- **El PIN aparece en la ficha solo por el margen bajo**, y con el Dueño verificado ni eso.
- **`BuscarProductoOferta` se queda con `Esc`** mientras haya texto escrito.
- **Leer un código mientras Etiquetas trabaja** no se pierde: espera en `enEspera`. Con una ventana abierta, sí.
- **Las etiquetas con modelo salen en tandas de 20.** Si una tanda falla, las anteriores ya salieron.
- **El PDF abre la ventana antes de esperar al servidor.** Después, el navegador la bloquea. «Abrir WhatsApp Web» es un
  enlace común.
- **La lista de lo que falta imprimir tiene errores conocidos** con los carteles A4 y los modelos propios: están en
  [HALLAZGOS.md](../HALLAZGOS.md).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un molde o tamaño de cartel | `components/carteles/moldes/` y `lib/cartelesModelos.ts`. Uno nuevo, además, `EN` en `lib/modelosFijosApi.ts` y, en el servidor, `ModelosFijos` y `modelosPartes` (`backend/internal/ofertas/dominio/`), que deciden a qué oferta se le ofrece |
| Qué oferta figura como pendiente | `estadoCartel`, en `lib/colaCarteles.ts` |
| Las cuentas de margen de la ficha | `lib/margenOferta.ts` (el servidor vuelve a controlarlas) |
| La imagen para WhatsApp | `lib/publicar/lienzo.ts` |

## Pruebas que lo cuidan

- Vitest: `lib/ofertasVista.test.ts`, `lib/margenOferta.test.ts`, `lib/colaCarteles.test.ts`,
  `lib/etiquetasPantalla.test.ts`; `components/ofertas/`, `components/carteles/`,
  `components/etiquetas/etiquetas.test.ts` y `components/publicar/ModalPublicar.test.ts`.
- `frontend/e2e/`: `ofertas.spec.ts`, `ofertas-kilo.spec.ts`, `combos.spec.ts`, `publicar.spec.ts`,
  `etiquetas-y-carteles.spec.ts`, `etiquetas-modelos.spec.ts`, `carteles*.spec.ts` y `sacar-cartel.spec.ts`.

## Ofertas armadas desde el celular (T-AND1-04, ADR 0147)

Un borrador armado por otra persona muestra «La armó <nombre>» en la lista y en la ficha, para que el Dueño sepa qué revisar. Activar y mandar siguen en la PC. Las ofertas del asistente siguen con «La armó el asistente».
