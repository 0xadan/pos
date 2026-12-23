<script lang="ts">
  // Bloque de una ficha (P-Productos): título 12,5/700 azul sobre una línea (no banda azul) y todo a la vista.
  import type { Snippet } from 'svelte'

  interface Props {
    titulo: string
    /** A la derecha del título (un botón chico, un filtro). */
    acciones?: Snippet
    children: Snippet
    testid?: string
    class?: string
  }
  let { titulo, acciones, children, testid, class: clase = '' }: Props = $props()
  const id = $props.id()
</script>

<section class="flex min-w-0 flex-col gap-2.5 {clase}" aria-labelledby={id} data-testid={testid}>
  <div class="flex min-h-6 items-end justify-between gap-2 border-b border-linea pb-1">
    <h3 {id} class="m-0 text-detalle font-bold text-azul">{titulo}</h3>
    {#if acciones}<div class="flex items-center gap-2">{@render acciones()}</div>{/if}
  </div>
  {@render children()}
</section>
