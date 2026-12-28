<script lang="ts">
  // Ofertas del Dueño (HU-11, RF-14, RF-85, RN-25, RN-21, RN-15; láminas P-Ofertas, P-Oferta, P-Ideas; T-CERO-05).
  // Subrutas: '#/ofertas' (lista), '#/ofertas/nueva' y '#/ofertas/<id>' (ficha), '#/ofertas/combos' (ideas).
  // '#/ofertas/difundir[/whatsapp]' (una pantalla vieja) lleva a '#/etiquetas/carteles'; «WhatsApp» es una ventana
  // (ModalPublicar). Vedada al Cajero (RN-21): sin el Dueño cargado no se monta nada, así que no se pide la API de ofertas
  // (AD-12). Lector (RN-15): solo llena el buscador de productos de la ficha; en cualquier otro lado se ignora.
  import { onMount } from 'svelte'
  import Boton from '../components/base/Boton.svelte'
  import ListaElegir from '../components/base/ListaElegir.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Pestanas from '../components/base/Pestanas.svelte'
  import CombosSugeridos from '../components/ofertas/CombosSugeridos.svelte'
  import FichaOferta from '../components/ofertas/FichaOferta.svelte'
  import ListaOfertas from '../components/ofertas/ListaOfertas.svelte'
  import ModalPublicar from '../components/publicar/ModalPublicar.svelte'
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

  const sub = $derived.by<{ tipo: 'lista' | 'combos' | 'difundir' } | { tipo: 'ficha'; id: number | null }>(() => {
    const p = ruta.partes[0]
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

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: (codigo) => {
        if (sub.tipo === 'difundir' || whatsapp !== null) audio.error() // sin campo de código: error
        else if (sub.tipo === 'ficha') ficha?.leer(codigo)
      },
    })
  })
</script>

{#if habilitada && sub.tipo !== 'difundir'}
  <EncabezadoPantalla titulo="Ofertas" class="-mx-3 -mt-3">
    {#snippet pestanas()}
      <Pestanas
        etiqueta="Ofertas"
        pestanas={[
          { id: 'ofertas', nombre: 'Ofertas', href: hrefGestion('ofertas'), testid: 'ofertas-pestana' },
          { id: 'combos', nombre: 'Ideas: se llevan juntos', href: `${hrefGestion('ofertas')}/combos`, testid: 'ofertas-combos' },
        ]}
        elegida={sub.tipo === 'combos' ? 'combos' : 'ofertas'}
      />
    {/snippet}
    {#snippet acciones()}
      {#if sub.tipo === 'combos'}
        <div class="w-53"><ListaElegir etiqueta="Período de las ideas" data-testid="combos-periodo" bind:value={diasIdeas} opciones={PERIODOS} /></div>
      {:else if sub.tipo === 'ficha'}
        <Boton tamano="encabezado" href={hrefGestion('ofertas')} data-testid="oferta-cerrar">Volver a la lista</Boton>
      {:else if sub.tipo === 'lista'}
        <Boton tamano="encabezado" icono="impresora" disabled={idsVigentes.length === 0} data-testid="ofertas-carteles" onclick={() => pedirCartelesDeOfertas(idsVigentes)}>Imprimir carteles de las vigentes</Boton>
        <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefGestion('ofertas', 'nueva')} data-testid="nueva-oferta">Oferta nueva</Boton>
      {/if}
    {/snippet}
  </EncabezadoPantalla>

  {#if sub.tipo === 'ficha'}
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
