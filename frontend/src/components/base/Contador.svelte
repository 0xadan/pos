<script lang="ts">
  // Contador («2 nuevos»). 'claro' para fondo azul (menú).
  import type { Snippet } from 'svelte'

  interface Props {
    tono?: 'azul' | 'claro'
    children: Snippet
    testid?: string
    class?: string
  }
  let { tono = 'azul', children, testid, class: clase = '' }: Props = $props()
</script>

<span class="inline-flex shrink-0 items-center rounded-full px-2 py-px text-minimo font-bold whitespace-nowrap {tono === 'azul' ? 'bg-azul text-white' : 'bg-white text-azul'} {clase}" data-testid={testid}
  >{@render children()}</span
>
