<script lang="ts">
  // Miniatura o vista previa de un modelo de etiqueta con los datos de un producto (RF-15, T-PC6-21 tanda 4, D12).
  // El SVG del modelo se completa con `completarSvg` y se muestra solo como <img> (data URL, que la CSP deja pasar):
  // nunca entra al DOM ni con {@html}. La clásica (sin SVG) se dibuja con marcado propio.
  import { completarSvg } from '../../lib/etiquetaModeloRaster'
  import type { DatosEtiqueta } from '../../lib/modelosEtiquetaApi'

  interface Props {
    svg: string | null
    alto: number | null
    datos: DatosEtiqueta
    /** Texto alternativo de la imagen. */
    alt?: string
    testid?: string
  }
  let { svg, alto, datos, alt = 'Así sale la etiqueta', testid = 'vista-etiqueta-modelo' }: Props = $props()

  let url = $state<string | null>(null)
  let fallo = $state(false)
  let vuelta = 0

  $effect(() => {
    const s = svg
    const a = alto
    const d = datos
    const mia = ++vuelta
    url = null
    fallo = false
    if (s === null || a === null) return
    void completarSvg(s, a, d).then(
      (x) => {
        if (mia === vuelta) url = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(x)}`
      },
      () => {
        if (mia === vuelta) fallo = true
      },
    )
  })
</script>

{#if svg === null}
  <!-- El papel de la etiqueta es deliberadamente blanco y negro (así sale en la térmica): no usa los tokens de color. -->
  <div
    class="w-full max-w-[17em] bg-white px-[0.875em] py-[0.75em] font-[Arial,'Liberation_Sans',sans-serif] text-black"
    data-testid={testid}
    role="img"
    aria-label={alt}
  >
    <div class="num text-[1.0625em] leading-[1.1] font-bold">{datos.textos.nombre}</div>
    <div class="mt-[0.5em] flex items-center justify-between gap-[0.5em]">
      {#if datos.codigo_barras}
        <div class="w-[5.75em] flex-none">
          <div class="h-[2.75em] bg-[repeating-linear-gradient(90deg,black_0_2px,white_2px_4px,black_4px_5px,white_5px_8px,black_8px_11px,white_11px_13px)]"></div>
          <div class="num mt-[2px] text-center text-[0.6875em] leading-[1.1]">{datos.codigo_barras}</div>
        </div>
      {/if}
      <div class="num flex-1 text-right text-[2.5em] leading-[1.1] font-black tracking-[-0.03em]">{datos.textos.precio}</div>
    </div>
    {#if datos.textos.por_medida}<div class="num mt-[0.125em] text-right text-[0.875em] leading-[1.1]" data-testid="etiqueta-por-medida">{datos.textos.por_medida}</div>{/if}
    <div class="mt-[0.375em] flex justify-between">
      <div class="num text-[0.875em] leading-[1.1]">
        {#if datos.textos.precio_100g}cada 100 g {datos.textos.precio_100g}{:else if datos.textos.precio_kilo}Precio por kilo {datos.textos.precio_kilo}{/if}
      </div>
      <div class="num text-[0.75em] leading-[1.1]">{datos.textos.fecha}</div>
    </div>
  </div>
{:else if url !== null}
  <img src={url} {alt} data-testid={testid} class="block w-full max-w-[17em] bg-white" />
{:else}
  <div class="flex h-[6em] w-full max-w-[17em] items-center justify-center bg-white px-[0.5em] text-center text-[0.875em] text-tinta-suave" data-testid={testid}>
    {fallo ? 'No se pudo mostrar este modelo.' : 'Armando la vista…'}
  </div>
{/if}
