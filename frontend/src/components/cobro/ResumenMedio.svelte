<script lang="ts">
  // Recuadro gris del medio digital antes de mandar el cobro (T-DIS-05, tanda 5): el lienzo no dibuja este
  // paso (elegir cuenta, cuotas o datos de la tarjeta), así que usa el recuadro de la espera con el nombre
  // del medio (integrado o Manual) y lo que el cajero tiene que saber. Solo presentación.
  import type { Snippet } from 'svelte'

  interface Props {
    titulo: string
    /** Texto bajo el título; `destacado` (alias o CVU) va pegado al final, en negrita. */
    texto?: string
    destacado?: string
    /** Centrado como la espera (transferencia, QR) o alineado a la izquierda con campos (tarjeta). */
    centrado?: boolean
    /** Llena el alto de la columna, como el recuadro de la espera (sin mixto). */
    llenar?: boolean
    children?: Snippet
  }
  const { titulo, texto = '', destacado = '', centrado = true, llenar = false, children }: Props = $props()
</script>

<div class="flex flex-col gap-[0.625em] rounded-[0.875em] bg-fondo px-[1.5em] {centrado ? 'items-center py-[1.5em] text-center' : 'py-[1.25em]'} {llenar ? 'flex-1' : ''} {llenar && centrado ? 'justify-center' : ''}">
  {#if titulo}
    <h3 class="text-[1.5em] leading-[1.2] font-bold text-tinta">{titulo}</h3>
  {/if}
  {#if texto || destacado}
    <p class="text-[1em] text-[#3a3d40]">{texto}{#if destacado}<span class="font-semibold text-tinta">{destacado}</span>{/if}</p>
  {/if}
  {@render children?.()}
</div>
