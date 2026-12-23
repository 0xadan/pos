<script lang="ts">
  // Fila de ajuste del lienzo 00f4 (ConfFiado, ConfPreciosStock, ConfAsistenteIA…): título 16/600 y renglón de detalle 14
  // tinta-2 a la izquierda; el control (interruptor, número o selector) a la derecha. 72 de alto mínimo, relleno 12 × 18 y línea
  // inferior salvo la última de la tarjeta. `error`: «✕ …» en ámbar bajo el detalle (el campo lleva el borde ámbar).
  import type { Snippet } from 'svelte'

  interface Props {
    titulo: string
    detalle?: string
    error?: string
    idError?: string
    ultima?: boolean
    testid?: string
    /** Lienzo 64be (Cuentas, Fiado, Precios y stock): 60 de alto y relleno 8, sin renglón de ayuda. */
    compacta?: boolean
    /** Para que el título y el control queden asociados cuando el control es un campo (`for`). */
    para?: string
    children: Snippet
    extra?: Snippet
  }
  let { titulo, detalle, error, idError, ultima = false, testid, compacta = false, para, children, extra }: Props = $props()
</script>

<div class="g-ajuste flex items-center gap-[1em] px-[1.125em] leading-[normal] {compacta ? 'min-h-[3.75em] py-[0.5em]' : 'min-h-[4.5em] py-[0.75em]'} {ultima ? '' : 'border-b border-superficie-2'}" data-testid={testid}>
  <span class="min-w-0 flex-1">
    {#if para}<label for={para} class="block text-[1em] font-semibold">{titulo}</label>{:else}<b class="block text-[1em] font-semibold">{titulo}</b>{/if}
    {#if detalle}<span class="mt-[0.125em] block text-[0.875em] text-tinta-2">{detalle}</span>{/if}
    {#if error}<span id={idError} role="alert" class="mt-[0.25em] block text-[0.875em] font-bold text-aviso-texto">✕ {error}</span>{/if}
    {#if extra}{@render extra()}{/if}
  </span>
  <span class="flex flex-none items-center gap-[0.5em] text-[1em] text-tinta-2">{@render children()}</span>
</div>
