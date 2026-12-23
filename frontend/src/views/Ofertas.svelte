<script lang="ts">
  // Ofertas del Dueño (T-PC5-01 tandas 1 y 2; HU-11, RF-14, RN-25, RN-21, RN-15). Subrutas: '#/ofertas' (lista),
  // '#/ofertas/nueva' y '#/ofertas/<id>' (ficha), '#/ofertas/combos'. '#/ofertas/difundir[/whatsapp]' (la vieja pantalla «Difundir ofertas») lleva a '#/etiquetas/carteles' con las ofertas
  // que ya estaban elegidas (hoy, ninguna); «WhatsApp» es una ventana (ModalWhatsApp). Vedada al Cajero (RN-21): sin el Dueño cargado no se monta nada, así que
  // no se pide la API de ofertas (AD-12); si la sesión pasa a Cajero con la ficha abierta, se desmonta. Lector (RN-15): solo
  // llena el buscador de productos de la ficha; en cualquier otro lado se ignora.
  import { onMount } from 'svelte'
  import CombosSugeridos from '../components/ofertas/CombosSugeridos.svelte'
  import ListaConPanel from '../components/gestion/ListaConPanel.svelte'
  import ResumenOfertasPanel from '../components/ofertas/ResumenOfertasPanel.svelte'
  import ModalWhatsApp from '../components/ofertas/ModalWhatsApp.svelte'
  import FichaOferta from '../components/ofertas/FichaOferta.svelte'
  import ListaOfertas from '../components/ofertas/ListaOfertas.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { hrefGestion } from '../lib/gestion'
  import type { Oferta } from '../lib/ofertasApi'
  import type { ChipOfertas } from '../lib/ofertasVista'
  import { crearClienteCombosApi } from '../lib/combosApi'
  import { ofertasAlertas } from '../stores/ofertasAlertas.svelte'
  import { operador } from '../stores/operador.svelte'
  import { pedirCartelesDeOfertas } from '../stores/eleccionEtiquetas.svelte'
  import { ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const combos = crearClienteCombosApi(api)
  let ficha = $state<ReturnType<typeof FichaOferta>>()
  let listaOf = $state<ReturnType<typeof ListaOfertas>>()
  let whatsapp = $state<number[] | null>(null)
  const audio = crearAudioWeb()
  let chip = $state<ChipOfertas>('todas')
  // La lista entera (la pide ListaOfertas sin filtro): el resumen del panel se cuenta sobre ella.
  let todas = $state<Oferta[]>([])
  let cargada = $state(false)

  // Dueño cargado; si el operador no se pudo leer (sin conexión), se deja pasar y el backend decide.
  const habilitada = $derived(operador.estado.rol === 'DUENO' || (operador.estado.rol === null && operador.estado.carga === 'error'))

  /** null = la lista; 'nueva' o el id de la ficha. */
  const sub = $derived.by<{ tipo: 'lista' } | { tipo: 'difundir' } | { tipo: 'ficha'; id: number | null }>(() => {
    const p = ruta.partes[0]
    if (p === undefined) return { tipo: 'lista' }
    if (p === 'difundir') return { tipo: 'difundir' }
    if (p === 'nueva') return { tipo: 'ficha', id: null }
    return /^\d+$/.test(p) ? { tipo: 'ficha', id: Number(p) } : { tipo: 'lista' }
  })

  // La pantalla vieja «Difundir ofertas» ya no existe: va a «Carteles de oferta» con las ofertas que estaban elegidas
  // (o las que otra pantalla ya había pedido en stores/eleccionEtiquetas).
  $effect(() => {
    if (!habilitada || sub.tipo !== 'difundir') return
    location.replace('#/etiquetas/carteles')
  })

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: (codigo) => {
        if (sub.tipo === 'difundir' || whatsapp !== null) audio.error() // sin campo de código: error
        else if (sub.tipo === 'ficha' && ficha) ficha.leer(codigo)
        else if (sub.tipo === 'lista' && listaOf) listaOf.leer(codigo)
      },
    })
  })
</script>

{#if habilitada && sub.tipo !== 'difundir'}
  <CabeceraGestion titulo="Ofertas">
    {#snippet acciones()}
      <a class="boton-gestion-primario" href={hrefGestion('ofertas', 'nueva')} data-testid="nueva-oferta">+ Nueva oferta</a>
    {/snippet}
  </CabeceraGestion>
  <ListaConPanel ancho="angosto" testid="ofertas-con-panel">
    {#snippet lista()}
      <ListaOfertas bind:this={listaOf} bind:chip alCargar={(l) => ((todas = l), (cargada = true))} elegidoId={sub.tipo === 'ficha' ? sub.id : null} hayNuevo={sub.tipo === 'ficha' && sub.id === null} />
    {/snippet}
    {#snippet panel()}
      {#if sub.tipo === 'ficha'}
        <FichaOferta bind:this={ficha} id={sub.id} alCambiar={() => void listaOf?.recargar()} alWhatsApp={(id) => (whatsapp = [id])} />
      {:else}
        {#if cargada}
          <ResumenOfertasPanel ofertas={todas} idsBajoMargen={ofertasAlertas.ids} ahora={new Date()} alFiltrar={(c) => (chip = c)} alCartel={pedirCartelesDeOfertas} alWhatsApp={(ids) => (whatsapp = ids)}>
            <CombosSugeridos cliente={combos} />
          </ResumenOfertasPanel>
        {:else}
          <CombosSugeridos cliente={combos} />
        {/if}
      {/if}
    {/snippet}
  </ListaConPanel>
  {#if whatsapp !== null}
    <ModalWhatsApp ofertas={whatsapp} onCerrar={() => (whatsapp = null)} />
  {/if}
{/if}
