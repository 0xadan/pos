<script lang="ts">
  // Renglón de lista (S3, P-Productos): nombre y un detalle, importe a la derecha. El elegido lleva fondo azul claro,
  // barra azul de 4 px y negrita. Enlace con `href`, botón con `onclick`.
  import type { Snippet } from 'svelte'

  interface Props {
    titulo: string
    detalle?: string
    importe?: string
    elegido?: boolean
    href?: string
    onclick?: (ev: MouseEvent) => void
    /** A la izquierda (cuadrado de rubro, casilla). */
    inicio?: Snippet
    /** A la derecha, en lugar del importe o además (Estado, Contador). */
    fin?: Snippet
    testid?: string
    class?: string
  }
  let { titulo, detalle, importe, elegido = false, href, onclick, inicio, fin, testid, class: clase = '' }: Props = $props()

  const clases = $derived(
    `flex min-h-11.5 w-full cursor-pointer items-center gap-2 border-0 border-b border-solid border-linea-renglon px-2.5 py-1 text-left text-texto text-tinta no-underline ${elegido ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]' : 'bg-transparent hover:bg-azul-muy-claro'} ${clase}`,
  )
</script>

{#snippet contenido()}
  {#if inicio}{@render inicio()}{/if}
  <span class="min-w-0 flex-1">
    <span class="block truncate {elegido ? 'font-bold' : 'font-semibold'}">{titulo}</span>
    {#if detalle}<span class="block truncate text-minimo text-tinta-suave">{detalle}</span>{/if}
  </span>
  {#if importe !== undefined}<b class="shrink-0">{importe}</b>{/if}
  {#if fin}{@render fin()}{/if}
{/snippet}

<li class="flex">
  {#if href !== undefined}
    <a {href} class={clases} aria-current={elegido ? 'true' : undefined} data-testid={testid} {onclick}>{@render contenido()}</a>
  {:else}
    <button type="button" class={clases} aria-current={elegido ? 'true' : undefined} data-testid={testid} {onclick}>{@render contenido()}</button>
  {/if}
</li>
