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
    /** Importe grande y centrado en el recuadro (lienzo 64be, CobroQR): reemplaza al texto. */
    grande?: string
    children?: Snippet
  }
  const { titulo, texto = '', destacado = '', centrado = true, llenar = false, grande = '', children }: Props = $props()
</script>

<div class="flex flex-col gap-[0.625em] rounded-[0.875em] bg-fondo px-[1.5em] py-[1.25em] {centrado ? 'items-center text-center' : ''} {llenar ? 'flex-1' : ''} {llenar && centrado ? 'justify-center' : ''}">
  {#if titulo}
    <h3 class="text-[1.5em] leading-[1.2] font-bold text-tinta">{titulo}</h3>
  {/if}
  {#if grande}
    <div class="flex flex-1 items-center justify-center text-center">
      <span class="text-[4em] leading-none font-extrabold tracking-[-0.03em] tabular-nums text-tinta" data-testid="qr-importe-grande">{grande}</span>
    </div>
  {:else if texto || destacado}
    <p class="text-[1em] text-tinta-suave">{texto}{#if destacado}<span class="font-semibold text-tinta">{destacado}</span>{/if}</p>
  {/if}
  {@render children?.()}
</div>
