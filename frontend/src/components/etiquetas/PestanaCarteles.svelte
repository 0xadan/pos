<script lang="ts">
  // Pestaña «Carteles de oferta» de «Etiquetas y carteles» (T-DIS-18, propuesta 0061, RF-16, ADR 0068; boceto 04).
  // Solo el Dueño. Izquierda: buscador, «N elegidas», los carteles pendientes de la cola arriba (con «Reintentar» y
  // «Descartar») y las ofertas vigentes con casillas. Derecha: con una oferta, el cartel como el modal «Cartel» de antes
  // (PanelCartelUno); con varias, el lote (PanelCartelesLote); y siempre «Imprimir lista de ofertas». Sin plata propia:
  // los textos, los precios y las versiones vienen del backend. Sin campo de código: la lectura se ignora (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import type { ClienteCarteles } from '../../lib/cartelesApi'
  import { textoPestanaConCuenta } from '../../lib/etiquetasPantalla'
  import { formatearPantalla } from '../../lib/dinero'
  import { crearClienteModelosCartel, type ClienteModelosCartel, type ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import type { Oferta } from '../../lib/ofertasApi'
  import { alternar, conservar, enOrdenDeLista, textoElegidas } from '../../lib/ofertasSeleccion'
  import { subtitulo } from '../../lib/ofertasVista'
  import { clienteOfertas } from '../../stores/ofertasAlertas.svelte'
  import { api } from '../../stores/sesion.svelte'
  import ColaCarteles from '../carteles/ColaCarteles.svelte'
  import ImprimirListaOfertas from '../carteles/ImprimirListaOfertas.svelte'
  import PanelCartelesLote from '../carteles/PanelCartelesLote.svelte'
  import PanelCartelUno from '../carteles/PanelCartelUno.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import FilaElegible from './FilaElegible.svelte'

  interface Props {
    cartelesApi: ClienteCarteles
    modelosApi?: ClienteModelosCartel
    ofertasApi?: { listar(): Promise<Oferta[]> }
    /** Ofertas que otra pantalla pidió tildar («Cartel» de una oferta o la selección de Ofertas). */
    ofertasPedidas?: readonly number[]
    /** Cantidad de carteles pendientes en la cola (el contador de la pestaña). */
    nPendientes?: number
  }
  let { cartelesApi, modelosApi: modelosApiProp, ofertasApi = clienteOfertas, ofertasPedidas = [], nPendientes = $bindable(0) }: Props = $props()

  // svelte-ignore state_referenced_locally
  const modelosApi = modelosApiProp ?? crearClienteModelosCartel(api)
  const audio = crearAudioWeb()

  let ofertas = $state<Oferta[]>([])
  let elegidas = $state<number[]>([])
  let texto = $state('')
  let cargando = $state(true)
  let error = $state(false)
  let subidos = $state<ModeloCartelConSvg[]>([])
  let cola = $state<{ recargar(): Promise<void> }>()
  let errorCola = $state(false)
  // svelte-ignore state_referenced_locally
  const pedidas = [...ofertasPedidas]

  const buscado = $derived(texto.trim().toLocaleLowerCase('es'))
  const visibles = $derived(
    ofertas.filter(
      (o) => (o.vigente || pedidas.includes(o.id)) && (buscado === '' || o.titulo.toLocaleLowerCase('es').includes(buscado) || o.items.some((i) => i.nombre.toLocaleLowerCase('es').includes(buscado))),
    ),
  )
  const idsEnOrden = $derived(enOrdenDeLista(elegidas, ofertas.map((o) => o.id)))

  async function cargar(): Promise<void> {
    error = false
    try {
      ofertas = await ofertasApi.listar()
      elegidas = pedidas.length > 0 && elegidas.length === 0 ? pedidas.filter((id) => ofertas.some((o) => o.id === id)) : conservar(elegidas, ofertas.map((o) => o.id))
    } catch {
      error = true
    } finally {
      cargando = false
    }
  }

  /** Los modelos subidos, con su SVG (uno que no se puede leer no se muestra; sin permiso, ninguno). */
  export async function cargarSubidos(): Promise<void> {
    try {
      const lista = await modelosApi.listar()
      const con = await Promise.all(lista.map((m) => modelosApi.ver(m.id).catch(() => null)))
      subidos = con.filter((m): m is ModeloCartelConSvg => m !== null)
    } catch {
      subidos = []
    }
  }

  function alImprimir(): void {
    void cola?.recargar()
  }

  onMount(() => {
    void cargar()
    void cargarSubidos()
  })

  /** La lectura del lector no tiene destino acá (RN-15): se ignora con sonido de error. */
  export function leer(_codigo: string): void {
    audio.error()
  }
</script>

<div class="grid min-h-0 flex-1 grid-cols-[1fr_1.03fr] gap-[1em]" data-testid="pestana-carteles">
  <section class="flex min-h-0 flex-col overflow-hidden rounded-[1em] border border-borde bg-superficie" aria-label="Ofertas">
    <div class="shrink-0 p-[0.875em]">
      <Buscador bind:valor={texto} indicacion="Nombre de la oferta o código" etiqueta="Buscar una oferta" testid="carteles-buscar" />
    </div>
    <div class="flex shrink-0 items-center gap-[0.75em] border-y border-superficie-2 px-[1em] py-[0.375em]">
      <span class="min-h-[2.5em] flex-1 content-center font-bold" data-testid="carteles-elegidas">{textoElegidas(elegidas.length)}</span>
      <button type="button" class="boton-secundario font-bold" disabled={elegidas.length === 0} data-testid="carteles-quitar" onclick={() => (elegidas = [])}>Quitar de la lista</button>
    </div>
    <div class="min-h-0 flex-1 overflow-y-auto">
      <div class={nPendientes > 0 || errorCola ? 'block border-b border-superficie-2' : 'hidden'} data-testid="carteles-pendientes">
        <div class="bg-suave px-[1em] py-[0.5em] text-[0.75em] font-bold tracking-[0.08em] text-tinta-2 uppercase">{textoPestanaConCuenta('Pendientes de imprimir', nPendientes)}</div>
        <div class="flex max-h-[18em] min-h-[10em] flex-col p-[0.75em]">
          <ColaCarteles bind:this={cola} {cartelesApi} alCambiar={(n) => (nPendientes = n)} alError={(b) => (errorCola = b)} />
        </div>
      </div>
      {#if error}
        <div class="flex items-center gap-[0.75em] px-[1em] py-[0.75em] text-error-texto" role="alert" data-testid="carteles-ofertas-error">
          No se pudieron cargar las ofertas.
          <button type="button" class="boton-secundario" onclick={() => void cargar()}>Reintentar</button>
        </div>
      {:else}
        <ul aria-label="Ofertas vigentes" data-testid="carteles-lista">
          {#if visibles.length > 0}
            <li class="bg-suave px-[1em] py-[0.5em] text-[0.75em] font-bold tracking-[0.08em] text-tinta-2 uppercase">Ofertas vigentes</li>
          {/if}
          {#each visibles as o (o.id)}
            <FilaElegible
              tildada={elegidas.includes(o.id)}
              onAlternar={() => (elegidas = alternar(elegidas, o.id))}
              titulo={o.titulo}
              detalle={subtitulo(o)}
              precio={o.precioCentavos != null ? formatearPantalla(o.precioCentavos) : ''}
              deshabilitada={!elegidas.includes(o.id) && elegidas.length >= 20}
              testid="cartel-oferta"
              datos={{ 'data-id': String(o.id) }}
            />
          {:else}
            <li class="px-[1em] py-[1.25em] text-tinta-2" data-testid="carteles-vacio">{cargando ? 'Cargando…' : buscado === '' ? 'No hay ofertas vigentes.' : 'No hay ofertas con ese nombre.'}</li>
          {/each}
        </ul>
      {/if}
    </div>
  </section>

  <section class="flex min-h-0 flex-col gap-[0.625em] rounded-[1em] border border-borde bg-superficie p-[1em]" aria-label="Cartel">
    {#if idsEnOrden.length === 0}
      <div class="flex min-h-0 flex-1 items-center justify-center rounded-[0.875em] bg-superficie-2 text-tinta-2" data-testid="carteles-sin-elegir">Elegí una oferta para ver su cartel.</div>
    {:else if idsEnOrden.length === 1}
      {#key idsEnOrden[0]}
        <PanelCartelUno api={cartelesApi} ofertaId={idsEnOrden[0]} {subidos} recargarSubidos={cargarSubidos} {alImprimir} />
      {/key}
    {:else}
      <PanelCartelesLote api={cartelesApi} ids={idsEnOrden} {subidos} {alImprimir} />
    {/if}
    <ImprimirListaOfertas api={cartelesApi} {alImprimir} />
  </section>
</div>
