<script lang="ts">
  // Estado vacío (S3): qué falta y cómo empezar. Sin dibujos.
  import type { Snippet } from 'svelte'
  import Icono from './Icono.svelte'
  import type { NombreIcono } from './iconos'

  interface Props {
    titulo: string
    texto?: string
    icono?: NombreIcono
    /** El botón para empezar. */
    accion?: Snippet
    testid?: string
    class?: string
  }
  let { titulo, texto, icono, accion, testid, class: clase = '' }: Props = $props()
</script>

<div class="flex flex-col items-center gap-2 rounded-control border border-dashed border-borde-control px-4 py-5.5 text-center {clase}" data-testid={testid}>
  {#if icono}<Icono nombre={icono} tamano={30} class="text-tinta-suave" />{/if}
  <b class="text-panel">{titulo}</b>
  {#if texto}<span class="text-control text-tinta-suave">{texto}</span>{/if}
  {#if accion}{@render accion()}{/if}
</div>
