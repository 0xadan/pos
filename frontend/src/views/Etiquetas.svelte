<script lang="ts">
  // «Etiquetas» (#/etiquetas, #/etiquetas/carteles y #/etiquetas/modelos; láminas P-Etiquetas, P-Carteles, P-Modelos;
  // RF-13, RF-15, RF-16, RN-15, RN-21). Tres pestañas: «Etiquetas · N» (la cola, para el Dueño y el Cajero),
  // «Carteles · N» (los que faltan imprimir) y «Mis modelos» (las dos últimas, solo el Dueño). Productos, Ofertas y
  // `Alt+E` de la caja llegan acá con lo que corresponde ya tildado (stores/eleccionEtiquetas). Lector (RN-15): en
  // «Etiquetas» el código se suma a la cola; en las demás pestañas se ignora con sonido de error, igual que con
  // un diálogo abierto encima.
  import { onMount, untrack } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCarteles } from '../lib/cartelesApi'
  import { crearClienteEtiquetas } from '../lib/etiquetasApi'
  import { hrefPestanaEtiquetas, pestanaEtiquetasPermitida, pestanasEtiquetasPara, textoPestanaConCuenta, type PestanaEtiquetas } from '../lib/etiquetasPantalla'
  import { crearClienteModelosCartel } from '../lib/modelosCartelApi'
  import { crearClienteModelosFijos } from '../lib/modelosFijosApi'
  import { crearClienteModelosEtiqueta } from '../lib/modelosEtiquetaApi'
  import { crearClienteProductos } from '../lib/productosApi'
  import { tomarOfertasPedidas, tomarProductosPedidos } from '../stores/eleccionEtiquetas.svelte'
  import { operador } from '../stores/operador.svelte'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Pestanas from '../components/base/Pestanas.svelte'
  import PanelEtiquetas from '../components/etiquetas/PestanaEtiquetas.svelte'
  import PanelCarteles from '../components/etiquetas/PestanaCarteles.svelte'
  import PanelModelos from '../components/etiquetas/PestanaModelos.svelte'

  const etiquetasApi = crearClienteEtiquetas(api)
  const modelosEtiquetaApi = crearClienteModelosEtiqueta(api)
  const productosApi = crearClienteProductos(api)
  const cartelesApi = crearClienteCarteles(api, globalThis.fetch.bind(globalThis))
  const modelosCartelApi = crearClienteModelosCartel(api)
  const modelosFijosApi = crearClienteModelosFijos(api)
  const audio = crearAudioWeb()

  // Lo que pidió otra pantalla se toma una sola vez, al montar (la ficha pide etiquetas; Ofertas y el asistente, carteles).
  const productosPedidos = tomarProductosPedidos()
  const ofertasPedidas = tomarOfertasPedidas()

  let nEtiquetas = $state(0)
  let nCarteles = $state(0)
  let carteles: { refrescar(): Promise<void> } | undefined = $state()
  let etiquetas: { agregarCodigo(c: string): Promise<void>; cargarModelos(): Promise<void> } | undefined = $state()

  const rol = $derived(operador.estado.rol)
  // Dueño cargado; si el operador no se pudo leer (sin conexión), se deja pasar y el backend decide.
  const esDueno = $derived(rol === 'DUENO' || (rol === null && operador.estado.carga === 'error'))
  const pestana = $derived(pestanaEtiquetasPermitida(ruta.partes, rol))
  const pestanas = $derived(
    pestanasEtiquetasPara(rol).map((p) => ({
      id: p.id,
      nombre: p.id === 'etiquetas' ? textoPestanaConCuenta(p.nombre, nEtiquetas) : p.id === 'carteles' ? textoPestanaConCuenta(p.nombre, nCarteles) : 'Mis modelos',
      testid: `pestanas-etiquetas-${p.id}`,
    })),
  )

  function elegir(id: PestanaEtiquetas): void {
    irA(hrefPestanaEtiquetas(id))
  }

  function hayDialogo(): boolean {
    return document.querySelector('[role="dialog"], [aria-modal="true"]') !== null
  }

  function alLeer(codigo: string): void {
    if (hayDialogo() || pestana !== 'etiquetas' || etiquetas === undefined) audio.error()
    else void etiquetas.agregarCodigo(codigo)
  }

  // Los modelos se suben y se dan de baja en «Mis modelos»: al volver a «Etiquetas» la lista se refresca.
  $effect(() => {
    if (pestana === 'etiquetas') untrack(() => void etiquetas?.cargarModelos())
  })

  // Al volver de «Mis modelos» a «Carteles» se vuelven a leer los modelos de cartel (pudo cambiar cuáles hay o cuál se usa siempre).
  let anterior: PestanaEtiquetas | null = null
  $effect(() => {
    if (pestana === 'carteles' && anterior === 'modelos') untrack(() => void carteles?.refrescar())
    anterior = pestana
  })

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer,
    })
  })
</script>

{#snippet barra()}
  <Pestanas {pestanas} elegida={pestana} etiqueta="Etiquetas, carteles o modelos" testid="pestanas-etiquetas" onElegir={elegir} />
{/snippet}

<EncabezadoPantalla titulo="Etiquetas" pestanas={pestanas.length > 1 ? barra : undefined} class="-mx-3 -mt-3" />
<div class={pestana === 'etiquetas' ? 'flex min-h-0 flex-1 flex-col' : 'hidden'}>
  <PanelEtiquetas bind:this={etiquetas} {etiquetasApi} modelosApi={modelosEtiquetaApi} {productosApi} {productosPedidos} bind:nPendientes={nEtiquetas} />
</div>
{#if esDueno}
  <div class={pestana === 'carteles' ? 'flex min-h-0 flex-1 flex-col' : 'hidden'}>
    <PanelCarteles bind:this={carteles} {cartelesApi} modelosApi={modelosCartelApi} {ofertasPedidas} bind:nPendientes={nCarteles} />
  </div>
  {#if pestana === 'modelos'}
    <PanelModelos {modelosEtiquetaApi} {modelosCartelApi} {modelosFijosApi} {cartelesApi} />
  {/if}
{/if}
