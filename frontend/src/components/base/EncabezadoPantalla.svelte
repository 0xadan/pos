<script lang="ts">
  // Encabezado de cada pantalla (S4): 52 px con el borde incluido (pestañas y acciones pisan esa línea), blanco, `h1` 19/800, pestañas y las acciones a la derecha (la principal,
  // última). Va pegado arriba del contenido, de borde a borde. Con 5 pestañas o más y menos de 1280 px, las pestañas bajan
  // a un segundo renglón: así el título no se corta ni hay que desplazarlas de costado.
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

<header class="flex min-h-13 shrink-0 flex-wrap items-center gap-x-3 border-b border-linea bg-superficie px-4 {clase}" data-testid={testid}>
  <h1 id={idTitulo} class="m-0 text-pantalla font-extrabold tracking-[-0.01em] {pestanas ? 'shrink-0' : 'min-w-0 truncate'}">{titulo}</h1>
  {#if junto}{@render junto()}{/if}
  {#if pestanas}
    <div class="-mb-px ml-2 flex min-w-0 overflow-x-auto max-[1279px]:has-[nav>:nth-child(5)]:order-last max-[1279px]:has-[nav>:nth-child(5)]:ml-0 max-[1279px]:has-[nav>:nth-child(5)]:basis-full max-[1279px]:has-[nav>:nth-child(5)]:*:flex-wrap max-[1279px]:has-[nav>:nth-child(5)]:[&_a]:h-9">{@render pestanas()}</div>
  {/if}
  <span class="flex-1"></span>
  {#if acciones}<div class="-mb-px flex min-h-13 shrink-0 items-center justify-end gap-2">{@render acciones()}</div>{/if}
</header>
