<script lang="ts">
  // Encabezado de cada pantalla (S4): 52 px, blanco, `h1` 19/800, pestañas y las acciones a la derecha (la principal,
  // última). Va pegado arriba del contenido, de borde a borde.
  import type { Snippet } from 'svelte'

  interface Props {
    titulo: string
    idTitulo?: string
    /** Junto al título (modo del teclado, estado, miga, ayuda). */
    junto?: Snippet
    /** Pestañas de la pantalla (`Pestanas`). */
    pestanas?: Snippet
    acciones?: Snippet
    testid?: string
    class?: string
  }
  let { titulo, idTitulo, junto, pestanas, acciones, testid, class: clase = '' }: Props = $props()
</script>

<header class="flex min-h-13 shrink-0 items-center gap-3 border-b border-linea bg-superficie px-4 {clase}" data-testid={testid}>
  <h1 id={idTitulo} class="m-0 min-w-0 truncate text-pantalla font-extrabold tracking-[-0.01em]">{titulo}</h1>
  {#if junto}{@render junto()}{/if}
  {#if pestanas}<div class="ml-2 flex min-w-0 overflow-x-auto">{@render pestanas()}</div>{/if}
  <span class="flex-1"></span>
  {#if acciones}<div class="flex shrink-0 items-center justify-end gap-2">{@render acciones()}</div>{/if}
</header>
