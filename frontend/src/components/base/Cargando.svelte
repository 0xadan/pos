<script lang="ts">
  // Línea de «Cargando…» (F-114): un solo párrafo gris; el tamaño, el relleno y el centrado los pone el que la usa.
  // Los atributos (role, data-testid) pasan tal cual.
  import type { HTMLAttributes } from 'svelte/elements'

  type Props = HTMLAttributes<HTMLElement> & { texto?: string; como?: 'p' | 'span'; class?: string }
  let { texto = 'Cargando…', como = 'p', class: clase = '', ...resto }: Props = $props()
</script>

<svelte:element this={como} {...resto} class="text-tinta-suave {como === 'p' ? 'm-0' : ''} {clase}">{texto}</svelte:element>
