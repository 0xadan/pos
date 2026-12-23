<script lang="ts">
  // Dibujo chico de un modelo de etiqueta de fábrica (lienzo 00f4, ProdEtiquetas): la miniatura de la columna y la vista previa
  // cuando se elige. Solo presentación, con el producto de muestra del lienzo.
  import type { ClaveFabrica } from '../../lib/etiquetasFabricaApi'

  interface Props {
    clave: ClaveFabrica
    /** Vista previa grande (la miniatura se arma con `text-[0.45em]` desde afuera). */
    grande?: boolean
    /** Tamaño de la tarjeta de «Mis modelos». */
    media?: boolean
  }
  let { clave, grande = false, media = false }: Props = $props()
</script>

<span class="pointer-events-none flex flex-col bg-white px-[0.5em] py-[0.375em] leading-[1.15] text-tinta shadow-[0_0_0_1px_rgb(0_0_0/0.08)] {grande ? 'w-[17em] text-[1.0625em]' : media ? 'w-[14em] text-[0.875em]' : 'w-[10em] text-[0.625em]'}" data-testid="mini-etiqueta-{clave}" aria-hidden="true">
  {#if clave === 'precio-grande'}
    <b class="text-[0.7em]">FIDEOS MATARAZZO 500 g</b>
    <b class="text-center text-[2.4em] leading-none font-black">$1.300</b>
    <span class="text-center text-[0.6em]">Precio por kilo $2.600</span>
  {:else if clave === 'oferta'}
    <b class="bg-black text-center text-[0.7em] tracking-[0.3em] text-white">OFERTA</b>
    <b class="text-[0.7em]">FIDEOS MATARAZZO 500 g</b>
    <span class="flex items-end justify-between"><span class="text-[0.55em]">Antes <s>$1.300</s><br />Hasta el 23/12</span><b class="text-[1.8em] leading-none font-black">$1.090</b></span>
  {:else if clave === 'fiambre'}
    <b class="text-[0.75em]">JAMÓN COCIDO</b>
    <b class="text-right text-[1.9em] leading-none font-black">$1.200</b>
    <span class="text-right text-[0.55em]">cada 100 g<br /><b>$12.000 el kilo</b></span>
  {:else}
    <b class="text-[0.55em]">FIDEOS MATARAZZO 500 g</b>
    <b class="text-right text-[1.4em] leading-none font-black">$1.300</b>
  {/if}
</span>
