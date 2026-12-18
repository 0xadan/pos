<script lang="ts">
  // Vista de un modelo de cartel subido por el Dueño con los datos de la oferta (RF-16, T-DIS-14, ADR 0078). Como la
  // de etiquetas (ADR 0077, D12): el SVG se completa con `completarSvgModelo` y se muestra solo como <img> (data URL);
  // nunca entra al DOM ni con {@html}.
  import { completarSvgModelo, type RellenoModelo } from '../../lib/etiquetaModeloRaster'

  interface Props {
    svg: string
    alto: number
    relleno: RellenoModelo
    alt?: string
    testid?: string
  }
  let { svg, alto, relleno, alt = 'Así sale el cartel', testid = 'vista-modelo-cartel' }: Props = $props()

  let url = $state<string | null>(null)
  let fallo = $state(false)
  let vuelta = 0

  $effect(() => {
    const s = svg
    const a = alto
    const r = relleno
    const mia = ++vuelta
    url = null
    fallo = false
    void completarSvgModelo(s, a, r).then(
      (x) => {
        if (mia === vuelta) url = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(x)}`
      },
      () => {
        if (mia === vuelta) fallo = true
      },
    )
  })
</script>

{#if url !== null}
  <img src={url} {alt} data-testid={testid} class="block w-full bg-white shadow-papel" />
{:else}
  <div class="flex h-[6em] w-full items-center justify-center bg-white px-[0.5em] text-center text-[0.875em] text-tinta-2" data-testid={testid}>
    {fallo ? 'No se pudo mostrar este modelo.' : 'Armando la vista…'}
  </div>
{/if}
