# Gestión: Hoy, Informes y Asistente

Las pantallas que muestran cómo va el negocio y la que contesta preguntas. Leelo para sumar un número, un aviso o una
pestaña. De dónde sale cada cuenta está en [pos: devoluciones e informes](../modulos/pos-devoluciones-e-informes.md),
[contabilidad: la caja](../modulos/contabilidad-caja.md) y [el asistente](../modulos/compras_ia-asistente.md). El
resto, en [lo común](gestion-comun.md). Las rutas cortas cuelgan de `frontend/src/`.

Casi todas las cuentas vienen hechas del servidor. Hoy suma algunas en `lib/hoyVista.ts`, como lo que deben los
clientes y lo cobrado sin efectivo.

## Hoy (`#/hoy`, solo el Dueño)

Todo está en `views/Hoy.svelte`. Cada tarjeta es un **bloque** con su propio pedido (`PEDIDOS`): si uno falla, los
demás se ven igual. Relee todo al volver la conexión y con «Actualizar». Los textos están en `lib/hoyVista.ts`,
`hoyVencen.ts` y `hoyTerminan.ts`. Láminas: I-Hoy, I-Hoy-bloque-sin-cargar.

- **Para sumar un aviso:** si lo calcula el servidor, sale con los de salud, que son los del sistema: copias,
  certificados, facturas trabadas (`/api/salud/avisos`, `lib/salud.ts` y `saludVista.ts`), que también se ven en la
  caja y en el Cierre Z. Si es solo de Hoy, un bloque nuevo.
- **El efectivo del cajón no se pide solo.** Cada consulta queda en la auditoría, así que hay que tocar «Ver cuánto hay».
- **La fecha se fija al abrir la pantalla.** Si queda abierta de un día al otro, «Actualizar» sigue pidiendo el anterior
  ([HALLAZGOS.md](../HALLAZGOS.md)).

## Informes (`#/informes/…`)

`views/Informes.svelte` elige la pestaña y se queda con el lector: solo en Mermas le pasa el código leído a la baja. El
Cajero ve Ventas y Mermas. Las direcciones viejas `#/control…` llevan a `#/informes/control…`.

| Pestaña | Componente (`components/`) | Rutas | Lámina |
| :--- | :--- | :--- | :--- |
| `ventas` | `ModalInformeVentas` | `/api/informes/ventas…` | I-Ventas |
| `rentabilidad` («Ganancia») | `components/rentabilidad/ModalRentabilidad.svelte`, `CuerpoRentabilidad` | `/api/informes/rentabilidad…` | I-Ganancia |
| `mapa` | `components/rentabilidad/CuerpoMapa.svelte` | `/api/informes/mapa-productos` | I-Mapa-de-productos |
| `mermas` | `components/mermas/ModalMermas.svelte`, `ModalMermaBaja` | `/api/mermas…` | I-Mermas |
| `control` | `ModalInformeControl` | `/api/informes/control…` | I-Movimientos-de-caja |
| `control/auditoria` | `components/auditoria/PanelAuditoria.svelte` | `/api/auditoria…` | I-Auditoria |
| `control/precios` | `views/PanelControl.svelte`, `components/panelcontrol/TablaPrecios.svelte` | `/api/productos/desactualizados` | I-Precios-sin-cambiar |

El período elegido se comparte entre Ventas, Ganancia, Mermas y Movimientos de caja
(`stores/periodoInformes.svelte.ts`) y se pierde al recargar. Las otras llevan el suyo. Hasta que alguien elige, cada
una arranca con el suyo. Nada se relee solo.

Trampas:

- **Varios se llaman `Modal…` y no son ventanas.** Nacieron en la caja y pasaron a ser páginas. `ModalInformeVentas` es
  las dos cosas: con `enPagina` es la pestaña, sin eso es la ventana `Alt+Z`.
- **En Mermas el lector elige el producto**; en las demás pestañas suena error.
- **Una merma no lleva clave contra repetidos.** Si se perdió la respuesta, `crearBajaSinRepetir` (`lib/mermasVista.ts`)
  busca si ya quedó anotada antes de mandar otra.
- **En Auditoría, el texto y «Solo con PIN» filtran lo que ya se cargó.** Período, acción y usuario vuelven a pedir.
- **`PanelControl` trae todas las páginas** de precios sin cambiar, de a una, con `lib/preciosCarga.svelte.ts`.
- **El servidor no le manda costos al Cajero en Mermas.** `sinCostos` y `sinPlanilla` solo esconden lo que no le toca.

Para sumar un informe: su dirección en `lib/gestion.ts`, su pestaña en `components/gestion/InformesTabs.svelte`, el
caso en `views/Informes.svelte`, y dentro `SelectorPeriodo`, `Tarjeta` y `BotonesInforme` (`components/control/`). Si
lo ve el Cajero, va en dos lugares: `InformesTabs` muestra la pestaña y `pestanasInformesPara` (`lib/gestion.ts`) lo
deja entrar.

## Asistente (`#/asistente`, solo el Dueño)

El estado lo lleva `crearAsistente` (`lib/asistenteVista.ts`), una función sin pantalla. `views/Asistente.svelte` copia
lo que le avisa y dibuja con `components/asistente/`. Mientras responde, pregunta cada 2 s en qué paso va. Rutas:
`/api/asistente/…`. Láminas: H-Asistente, H-Asistente-estados, H-Boleta-y-respondiendo.

- **Salir de la pantalla no cancela la consulta**, que ya gastó del cupo. La cortan «Cancelar» o el servidor, a los 90
  segundos.
- **Las respuestas tardías se descartan** con dos contadores: uno para el envío y otro para la conversación elegida.
- **Si falla, lo escrito vuelve al campo**, salvo que haya llegado a dejar algún borrador.
- **Un borrador queda armado pero no se aplica solo:** la oferta sin activar, el pedido sin enviar, las etiquetas en la
  cola sin imprimir y la compra sin cargar. Cada uno tiene su tarjeta, que lleva a revisarlo.
- **Si el Dueño no está verificado, el PIN se pide acá mismo** y se verifica volviendo a elegir su usuario.
- `lib/usoIA.ts` dice si la IA está prendida y cuánto cupo queda. Lo usan también Compras y Configuración.

## Lo que se comparte

- `components/salud/ModalAvisos.svelte` es la misma lista en Hoy, la caja y el Cierre Z.
- `components/control/` (período, tarjeta, tabla y botones) es de todos los informes.
- `lib/hoyVista.ts` toma textos de Ofertas y de Clientes: un cambio allá se ve en Hoy.

## Pruebas que lo cuidan

- Vitest: `views/Hoy.test.ts`, `components/ModalInformeControl.test.ts`, `rentabilidad/`, `mermas/`, `auditoria/`,
  `asistente/`, `lib/preciosCarga.test.ts` y `lib/hoyTerminan.test.ts`.
- `frontend/e2e/`: `hoy-turno.spec.ts`, `sacar-cartel.spec.ts`, `informe-ventas.spec.ts`, `informes-gestion.spec.ts`,
  `rentabilidad.spec.ts`, `mermas*.spec.ts`, `informe-control.spec.ts`, `panel-control*.spec.ts`, `auditoria*.spec.ts` y
  `asistente*.spec.ts`.
