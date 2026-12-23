<script lang="ts" generics="T extends string">
  // Pestañas. `linea`: las del encabezado de pantalla (subrayado de 3 px). `llena`: las del panel de productos rápidos
  // (C-Venta), la elegida en azul. Con `href` son enlaces (`nav` + `aria-current`); sin él, `tablist`/`tab` y las
  // flechas mueven.
  import type { Snippet } from 'svelte'

  interface Pestana {
    id: T
    nombre: string
    href?: string
    atajo?: string
    testid?: string
  }
  interface Props {
    pestanas: readonly Pestana[]
    elegida: T | null
    onElegir?: (id: T) => void
    /** Nombre accesible del grupo. */
    etiqueta: string
    variante?: 'linea' | 'llena'
    sinFoco?: boolean
    testid?: string
    class?: string
    /** Algo después del nombre de cada pestaña (un contador). */
    extra?: Snippet<[T]>
  }
  let { pestanas, elegida, onElegir, etiqueta, variante = 'linea', sinFoco = false, testid, class: clase = '', extra }: Props = $props()

  const enlaces = $derived(pestanas.every((p) => p.href !== undefined))
  const enfocable = $derived(pestanas.some((p) => p.id === elegida) ? elegida : pestanas[0]?.id)

  function forma(si: boolean): string {
    return variante === 'linea'
      ? `h-13 border-0 border-b-3 border-solid bg-transparent px-0 text-control ${si ? 'border-azul font-bold text-tinta' : 'border-transparent font-medium text-tinta-suave hover:text-tinta'}`
      : `h-7.5 rounded-[0.3125rem] border-0 px-2.25 text-detalle font-semibold ${si ? 'kbd-clara bg-azul text-white' : 'bg-transparent text-tinta-suave hover:bg-azul-muy-claro'}`
  }
  const COMUN = 'inline-flex cursor-pointer items-center gap-1.5 whitespace-nowrap no-underline'
  const contenedor = $derived(variante === 'linea' ? 'gap-4.5' : 'flex-wrap gap-0.5')

  function alTeclear(ev: KeyboardEvent & { currentTarget: HTMLDivElement }): void {
    const paso = ev.key === 'ArrowRight' ? 1 : ev.key === 'ArrowLeft' ? -1 : 0
    if (paso === 0 || sinFoco) return
    const botones = [...ev.currentTarget.querySelectorAll<HTMLButtonElement>('[role="tab"]')]
    const i = botones.indexOf(document.activeElement as HTMLButtonElement)
    if (i < 0) return
    ev.preventDefault()
    const destino = botones[(i + paso + botones.length) % botones.length]
    destino.focus()
    destino.click()
  }
</script>

{#snippet contenido(p: Pestana)}
  {p.nombre}{#if extra}{@render extra(p.id)}{/if}{#if p.atajo}<kbd class="tecla-alt">{p.atajo}</kbd>{/if}
{/snippet}

{#if enlaces}
  <nav class="flex min-w-0 {contenedor} {clase}" aria-label={etiqueta} data-testid={testid}>
    {#each pestanas as p (p.id)}
      <a href={p.href} class="{COMUN} {forma(p.id === elegida)}" aria-current={p.id === elegida ? 'page' : undefined} data-testid={p.testid} onclick={() => onElegir?.(p.id)}>{@render contenido(p)}</a>
    {/each}
  </nav>
{:else}
  <!-- svelte-ignore a11y_interactive_supports_focus -->
  <div class="flex min-w-0 {contenedor} {clase}" role="tablist" aria-label={etiqueta} data-testid={testid} onkeydown={alTeclear}>
    {#each pestanas as p (p.id)}
      <button
        type="button"
        role="tab"
        aria-selected={p.id === elegida}
        tabindex={sinFoco || p.id !== enfocable ? -1 : 0}
        class="{COMUN} {forma(p.id === elegida)}"
        data-testid={p.testid}
        onmousedown={(ev) => {
          if (sinFoco) ev.preventDefault()
        }}
        onclick={() => onElegir?.(p.id)}>{@render contenido(p)}</button
      >
    {/each}
  </div>
{/if}
