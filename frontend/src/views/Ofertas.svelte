<script lang="ts">
  // Ofertas del Dueño (HU-11, RF-14, RF-85, RN-25, RN-21, RN-15; láminas P-Ofertas, P-Oferta, P-Ideas; T-CERO-05).
  // Subrutas: '#/ofertas' (lista), '#/ofertas/nueva' y '#/ofertas/<id>' (ficha), '#/ofertas/combos' (ideas).
  // '#/ofertas/difundir[/whatsapp]' (una pantalla vieja) lleva a '#/etiquetas/carteles'; «WhatsApp» es una ventana
  // (ModalPublicar). Las ofertas están vedadas al Cajero (RN-21): sin el Dueño cargado no se monta nada de ellas, así que no
  // se pide la API de ofertas (AD-12). El Cajero entra solo a Sorteos ('#/ofertas' y '#/ofertas/sorteos'); el resto vuelve a
  // la caja. El Dueño tiene los sorteos en '#/ofertas/sorteos', '/nuevo' y '/<id>' (RF-100).
  // Lector (RN-15): solo llena el buscador de productos de la ficha o del premio; en cualquier otro lado se ignora.
  import { onMount } from 'svelte'
  import Boton from '../components/base/Boton.svelte'
  import ListaElegir from '../components/base/ListaElegir.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Pestanas from '../components/base/Pestanas.svelte'
  import CombosSugeridos from '../components/ofertas/CombosSugeridos.svelte'
  import FichaOferta from '../components/ofertas/FichaOferta.svelte'
  import ListaOfertas from '../components/ofertas/ListaOfertas.svelte'
  import ModalPublicar from '../components/publicar/ModalPublicar.svelte'
  import ListaSorteos from '../components/sorteos/ListaSorteos.svelte'
  import SorteoCajero from '../components/sorteos/SorteoCajero.svelte'
  import VistaSorteo from '../components/sorteos/VistaSorteo.svelte'
  import { crearClienteProductos } from '../lib/productosApi'
  import { crearClienteSorteosApi } from '../lib/sorteosApi'
  import { hrefSorteos, pestanasOfertasPara } from '../lib/sorteosVista'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCombosApi } from '../lib/combosApi'
  import { hrefGestion } from '../lib/gestion'
  import type { Oferta } from '../lib/ofertasApi'
  import { vigentes } from '../lib/ofertasVista'
  import { pedirCartelesDeOfertas } from '../stores/eleccionEtiquetas.svelte'
  import { operador } from '../stores/operador.svelte'
  import { ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const combos = crearClienteCombosApi(api)
  const sorteos = crearClienteSorteosApi(api)
  const productosApi = crearClienteProductos(api)
  let vistaSorteo = $state<ReturnType<typeof VistaSorteo>>()
  let ficha = $state<ReturnType<typeof FichaOferta>>()
  let whatsapp = $state<number | null>(null)
  const audio = crearAudioWeb()
  let todas = $state.raw<Oferta[]>([])
  /** Período de las ideas (RF-85): 90 días salvo que se elija otro. */
  let diasIdeas = $state(90)
  const PERIODOS = [30, 90, 180, 365].map((n) => ({ id: n, nombre: `Últimos ${n} días` }))
  const idsVigentes = $derived(vigentes(todas, new Date()).map((o) => o.id))

  // Dueño cargado; si el operador no se pudo leer (sin conexión), se deja pasar y el backend decide.
  const habilitada = $derived(operador.estado.rol === 'DUENO' || (operador.estado.rol === null && operador.estado.carga === 'error'))

  const esCajero = $derived(operador.estado.rol === 'CAJERO')

  type Sub =
    | { tipo: 'lista' | 'combos' | 'difundir' }
    | { tipo: 'ficha'; id: number | null }
    /** `id` sin definir: la lista; null: sorteo nuevo. */
    | { tipo: 'sorteos'; id?: number | null }

  const sub = $derived.by<Sub>(() => {
    const p = ruta.partes[0]
    if (p === 'sorteos') {
      const s = ruta.partes[1]
      if (s === 'nuevo') return { tipo: 'sorteos', id: null }
      return s !== undefined && /^\d+$/.test(s) ? { tipo: 'sorteos', id: Number(s) } : { tipo: 'sorteos' }
    }
    if (p === 'difundir') return { tipo: 'difundir' }
    if (p === 'combos') return { tipo: 'combos' }
    if (p === 'nueva') return { tipo: 'ficha', id: null }
    return p !== undefined && /^\d+$/.test(p) ? { tipo: 'ficha', id: Number(p) } : { tipo: 'lista' }
  })

  // La pantalla vieja «Difundir ofertas» ya no existe: va a «Carteles de oferta».
  $effect(() => {
    if (!habilitada || sub.tipo !== 'difundir') return
    location.replace('#/etiquetas/carteles')
  })

  // Al Cajero, cualquier otra ruta de ofertas lo devuelve a la caja (RN-21).
  $effect(() => {
    if (esCajero && ruta.partes[0] !== undefined && ruta.partes[0] !== 'sorteos') location.replace('#/')
  })

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: (codigo) => {
        if (esCajero || sub.tipo === 'difundir' || whatsapp !== null) audio.error() // sin campo de código: error
        else if (sub.tipo === 'ficha') ficha?.leer(codigo)
        else if (sub.tipo === 'sorteos' && !vistaSorteo?.leer(codigo)) audio.error()
      },
    })
  })
</script>

{#if esCajero}
  {#if ruta.partes[0] === undefined || ruta.partes[0] === 'sorteos'}
    <EncabezadoPantalla titulo="Ofertas" class="-mx-3 -mt-3">
      {#snippet pestanas()}<Pestanas etiqueta="Ofertas" pestanas={pestanasOfertasPara('CAJERO')} elegida="sorteos" />{/snippet}
    </EncabezadoPantalla>
    <SorteoCajero cliente={sorteos} />
  {/if}
{:else if habilitada && sub.tipo !== 'difundir'}
  <EncabezadoPantalla titulo="Ofertas" class="-mx-3 -mt-3">
    {#snippet pestanas()}
      <Pestanas
        etiqueta="Ofertas"
        pestanas={pestanasOfertasPara('DUENO')}
        elegida={sub.tipo === 'combos' ? 'combos' : sub.tipo === 'sorteos' ? 'sorteos' : 'ofertas'}
      />
    {/snippet}
    {#snippet acciones()}
      {#if sub.tipo === 'sorteos'}
        {#if sub.id === undefined}
          <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefSorteos('nuevo')} data-testid="sorteos-nuevo">Sorteo nuevo</Boton>
        {:else}
          <Boton tamano="encabezado" href={hrefSorteos()} data-testid="sorteo-cerrar">Volver a la lista</Boton>
        {/if}
      {:else if sub.tipo === 'combos'}
        <div class="w-53"><ListaElegir etiqueta="Período de las ideas" data-testid="combos-periodo" bind:value={diasIdeas} opciones={PERIODOS} /></div>
      {:else if sub.tipo === 'ficha'}
        <Boton tamano="encabezado" href={hrefGestion('ofertas')} data-testid="oferta-cerrar">Volver a la lista</Boton>
      {:else if sub.tipo === 'lista'}
        <Boton tamano="encabezado" icono="impresora" disabled={idsVigentes.length === 0} data-testid="ofertas-carteles" onclick={() => pedirCartelesDeOfertas(idsVigentes)}>Imprimir carteles de las vigentes</Boton>
        <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefGestion('ofertas', 'nueva')} data-testid="nueva-oferta">Oferta nueva</Boton>
      {/if}
    {/snippet}
  </EncabezadoPantalla>

  {#if sub.tipo === 'sorteos'}
    {#if sub.id === undefined}
      <ListaSorteos cliente={sorteos} />
    {:else}
      {#key sub.id}
        <VistaSorteo bind:this={vistaSorteo} cliente={sorteos} {productosApi} id={sub.id} />
      {/key}
    {/if}
  {:else if sub.tipo === 'ficha'}
    <FichaOferta bind:this={ficha} id={sub.id} alCambiar={() => {}} alWhatsApp={(id) => (whatsapp = id)} />
  {:else if sub.tipo === 'combos'}
    <CombosSugeridos cliente={combos} dias={diasIdeas} />
  {:else}
    <ListaOfertas alCargar={(l) => (todas = l)} alWhatsApp={(id) => (whatsapp = id)} />
  {/if}

  {#if whatsapp !== null}
    <ModalPublicar ofertaId={whatsapp} onCerrar={() => (whatsapp = null)} />
  {/if}
{/if}
