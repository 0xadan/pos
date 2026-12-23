<script lang="ts">
  // Lista para elegir uno y ver su ficha al lado (S3). Los renglones son `ItemLista`.
  import type { Snippet } from 'svelte'
  import type { HTMLAttributes } from 'svelte/elements'

  type Props = Omit<HTMLAttributes<HTMLUListElement>, 'class'> & { etiqueta: string; class?: string; children: Snippet }
  let { etiqueta, class: clase = '', children, ...resto }: Props = $props()
</script>

<ul {...resto} aria-label={etiqueta} class="m-0 flex min-h-0 list-none flex-col p-0 {clase}">{@render children()}</ul>
