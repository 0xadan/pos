<script lang="ts">
  // «Imprimir lista de ofertas» de «Carteles de oferta» (T-DIS-18, propuesta 0061; antes el modal «Lista de ofertas»,
  // T-PC5-03, RF-16, lienzo CartelLista): un ticket largo con todas las ofertas vigentes. Sin modelo que elegir: se pide la
  // lista al apretar, se dibuja fuera de pantalla y se imprime sin `oferta_id`, con la `version` de la lista.
  import { onMount, tick } from 'svelte'
  import PieCartel from './PieCartel.svelte'
  import MoldeLista from './moldes/MoldeLista.svelte'
  import type { Partes, ClienteCarteles } from '../../lib/cartelesApi'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { medidasDeSvg, svgAPng } from '../../lib/cartelesImprimir'
  import { clasificarErrorImprimir, PIE_VACIO, pieDeCartel, type PieCartelEstado } from '../../lib/cartelesModal'
  import { tamanoDestino } from '../../lib/cartelesModelos'

  interface Props {
    api: ClienteCarteles
    alImprimir?: () => void
  }
  let { api, alImprimir }: Props = $props()

  let lista = $state<Partes[]>([])
  let estadoPie = $state<PieCartelEstado>(PIE_VACIO)
  let ocupado = $state(false)
  let apagado = $state(false)
  let oculto = $state<HTMLDivElement>()

  onMount(() => {
    void instalarLetrasPagina().catch(() => undefined)
  })

  async function imprimir(): Promise<void> {
    if (ocupado || apagado) return
    ocupado = true
    estadoPie = PIE_VACIO
    try {
      const l = await api.vigentes()
      if (l.carteles.length === 0) {
        estadoPie = { tipo: 'error', mensaje: 'No hay ofertas vigentes.' }
        return
      }
      if (l.version === undefined) {
        estadoPie = { tipo: 'error', mensaje: 'Algo falló. Probá de nuevo.' }
        return
      }
      lista = l.carteles
      await tick()
      const svg = oculto?.querySelector('svg')
      if (!svg) throw new Error('No se dibujó la lista.')
      const tamano = tamanoDestino({ tipo: 'epson', ...medidasDeSvg(svg), sinGirar: true })
      if (tamano.error !== null) {
        estadoPie = { tipo: 'error', mensaje: tamano.error }
        return
      }
      const png = await svgAPng(svg, tamano)
      estadoPie = pieDeCartel(await api.imprimir(png, { copias: 1, version: l.version }))
      alImprimir?.()
    } catch (e) {
      const r = clasificarErrorImprimir(e)
      estadoPie = { tipo: 'error', mensaje: r.mensaje }
      if (r.apagaImprimir) apagado = true
    } finally {
      ocupado = false
      lista = []
    }
  }
</script>

<button type="button" class="boton-secundario h-[3.25em] w-full shrink-0 font-bold" data-testid="lista-de-ofertas" disabled={ocupado || apagado} onclick={() => void imprimir()}>Imprimir lista de ofertas</button>
<div bind:this={oculto} aria-hidden="true" class="pointer-events-none fixed -left-[9999px] top-0 [&>svg]:h-auto [&>svg]:w-[13.5em]">
  {#if lista.length > 0}
    <MoldeLista {lista} />
  {/if}
</div>
<div data-testid="lista-pie"><PieCartel pie={estadoPie} /></div>
