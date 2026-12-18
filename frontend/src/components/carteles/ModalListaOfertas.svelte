<script lang="ts">
  // «Lista de ofertas» desde la cabecera de Ofertas (T-PC5-03, RF-16; lienzo CartelLista): un ticket largo con
  // todas las ofertas vigentes. Sin modelo que elegir; se imprime sin `oferta_id` con la `version` de la lista.
  // La lista de las elegidas espera la propuesta 0052.
  import { onMount, tick } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import ContadorCopias from './ContadorCopias.svelte'
  import PieCartel from './PieCartel.svelte'
  import MoldeLista from './moldes/MoldeLista.svelte'
  import type { ClienteCarteles, LoteCarteles } from '../../lib/cartelesApi'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { medidasDeSvg, svgAPng } from '../../lib/cartelesImprimir'
  import { cargaConError, clasificarErrorImprimir, PIE_VACIO, pieDeCartel, type PieCartelEstado } from '../../lib/cartelesModal'
  import { tamanoDestino } from '../../lib/cartelesModelos'

  interface Props {
    api: ClienteCarteles
    alCerrar: () => void
  }
  let { api, alCerrar }: Props = $props()

  type Carga = { estado: 'cargando' } | { estado: 'listo'; lista: LoteCarteles } | { estado: 'error'; mensaje: string; reintentar: boolean }
  let carga = $state<Carga>({ estado: 'cargando' })
  let copias = $state(1)
  let estadoPie = $state<PieCartelEstado>(PIE_VACIO)
  let ocupado = $state(false)
  let apagado = $state(false)
  let vista = $state<HTMLDivElement>()
  let medidas = $state<{ anchoMm: number; altoMm: number } | null>(null)

  const lista = $derived(carga.estado === 'listo' ? carga.lista.carteles : [])
  const vacia = $derived(carga.estado === 'listo' && lista.length === 0)
  const tamano = $derived(medidas === null ? null : tamanoDestino({ tipo: 'epson', ...medidas, sinGirar: true }))
  const habilitado = $derived(carga.estado === 'listo' && !vacia && !ocupado && !apagado && tamano !== null && tamano.error === null)

  async function cargar(): Promise<void> {
    carga = { estado: 'cargando' }
    try {
      carga = { estado: 'listo', lista: await api.vigentes() }
    } catch (e) {
      const c = cargaConError(e)
      carga = c.estado === 'error' ? c : { estado: 'error', mensaje: 'Algo falló. Probá de nuevo.', reintentar: true }
    }
  }

  onMount(() => {
    void instalarLetrasPagina().catch(() => undefined)
    void cargar()
  })

  $effect(() => {
    void lista
    void tick().then(() => {
      const svg = vista?.querySelector('svg')
      medidas = svg ? medidasDeSvg(svg) : null
    })
  })

  async function imprimir(): Promise<void> {
    if (!habilitado || carga.estado !== 'listo' || tamano === null) return
    const svg = vista?.querySelector('svg')
    if (!svg) return
    const version = carga.lista.version
    if (version === undefined) {
      estadoPie = { tipo: 'error', mensaje: 'Algo falló. Probá de nuevo.' }
      return
    }
    ocupado = true
    estadoPie = PIE_VACIO
    try {
      const png = await svgAPng(svg, tamano)
      estadoPie = pieDeCartel(await api.imprimir(png, { copias, version }))
    } catch (e) {
      const r = clasificarErrorImprimir(e)
      estadoPie = { tipo: 'error', mensaje: r.mensaje }
      if (r.apagaImprimir) apagado = true
      if (r.rearmar) {
        await cargar().catch(() => undefined)
        // Si la recarga salió bien, el aviso sigue ahí: el cartel que se ve ya es el nuevo.
        if (carga.estado === 'listo') estadoPie = { tipo: 'error', mensaje: r.mensaje }
      }
    } finally {
      ocupado = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      if (!ocupado) alCerrar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo="Lista de ofertas"
  idTitulo="titulo-cartel-lista"
  onCerrar={alCerrar}
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  tamano="h-[43.75em] max-w-[40em]"
  claseCuerpo="flex min-h-0 flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
  alinearPie="libre"
  testid="modal-lista-ofertas"
>
  {#if carga.estado === 'error'}
    <div role="alert" data-testid="cartel-carga-error" class="flex h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo pl-[0.75em] pr-[0.25em] text-error-texto">
      <span aria-hidden="true" class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
      <span class="flex-1 text-[0.9375em]"><b>{carga.mensaje}</b></span>
      {#if carga.reintentar}
        <button
          type="button"
          tabindex="-1"
          data-testid="cartel-reintentar"
          class="h-[3.1429em] shrink-0 whitespace-nowrap rounded-[0.5em] border border-current bg-white px-[0.875em] text-[0.875em] font-bold"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => void cargar()}>Reintentar</button
        >
      {/if}
    </div>
  {:else}
    <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.875em] overflow-y-auto rounded-[0.875em] bg-superficie-2" data-testid="cartel-vista">
      {#if carga.estado === 'cargando'}
        <span data-testid="cartel-cargando" class="text-[1.0625em] font-semibold text-tinta-2">Cargando…</span>
      {:else if vacia}
        <span data-testid="cartel-lista-vacia" class="text-[1.0625em] font-semibold text-tinta-2">No hay ofertas vigentes.</span>
      {:else}
        <div bind:this={vista} class="mt-auto [&>svg]:h-auto [&>svg]:w-[13.5em]" data-testid="cartel-molde">
          <MoldeLista {lista} />
        </div>
        <div class="mb-auto">
          <ContadorCopias {copias} deshabilitado={ocupado} onCambiar={(n) => (copias = n)} />
        </div>
      {/if}
    </div>
  {/if}
  {#snippet pie()}
    <PieCartel pie={tamano?.error != null ? { tipo: 'error', mensaje: tamano.error } : estadoPie} />
    <button type="button" class="boton-primario boton-crema" data-testid="cartel-imprimir" disabled={!habilitado} onclick={() => void imprimir()}>Imprimir</button>
  {/snippet}
</MarcoModal>
