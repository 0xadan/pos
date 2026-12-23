<script lang="ts">
  // Renglón de ajuste dentro de un panel: nombre y detalle a la izquierda, el control a la derecha y una línea entre
  // renglones. `error`: texto rojo con ícono bajo el detalle.
  import type { Snippet } from 'svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    titulo: string
    detalle?: string
    error?: string
    idError?: string
    ultima?: boolean
    testid?: string
    compacta?: boolean
    /** Para que el título y el control queden asociados cuando el control es un campo (`for`). */
    para?: string
    children: Snippet
    extra?: Snippet
  }
  let { titulo, detalle, error, idError, ultima = false, testid, compacta = false, para, children, extra }: Props = $props()
</script>

<div class="flex items-center gap-3 px-3 {compacta ? 'min-h-11 py-1.5' : 'min-h-14 py-2'} {ultima ? '' : 'border-b border-linea-renglon'}" data-testid={testid}>
  <span class="min-w-0 flex-1">
    {#if para}<label for={para} class="block text-control font-bold">{titulo}</label>{:else}<b class="block text-control">{titulo}</b>{/if}
    {#if detalle}<span class="block text-detalle text-tinta-suave">{detalle}</span>{/if}
    {#if error}<span id={idError} role="alert" class="flex items-center gap-1 text-detalle font-semibold text-error"><Icono nombre="atencion" tamano={14} />{error}</span>{/if}
    {#if extra}{@render extra()}{/if}
  </span>
  <span class="flex flex-none items-center gap-2 text-control text-tinta-suave">{@render children()}</span>
</div>
