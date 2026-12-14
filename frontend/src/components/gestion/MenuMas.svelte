<script lang="ts">
  // Menú «Más» de una cabecera de gestión (guía §3.11; relevamiento c.3: «Categorías y rubros» y «Exportar a la
  // balanza» en Productos). Botón secundario de 48 que abre un menú flotante (radio 14, sombra de modal, relleno 8)
  // con ítems de 56, 17/600; el de peligro último, en rojo claro. Cierra con Esc, al elegir o tocando afuera.
  export interface ItemMenuMas {
    id: string
    texto: string
    /** Enlace (subpantalla) o acción. */
    href?: string
    onElegir?: () => void
    deshabilitado?: boolean
    peligro?: boolean
  }

  interface Props {
    items: readonly ItemMenuMas[]
    texto?: string
    testid?: string
  }
  let { items, texto = 'Más', testid = 'menu-mas' }: Props = $props()

  let abierto = $state(false)
  let raiz: HTMLDivElement | undefined = $state()
  let boton: HTMLButtonElement | undefined = $state()

  function cerrar(devolverFoco: boolean): void {
    abierto = false
    if (devolverFoco) boton?.focus()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (abierto && ev.key === 'Escape') {
      ev.preventDefault()
      cerrar(true)
    }
  }

  function alTocar(ev: PointerEvent): void {
    if (abierto && raiz && !raiz.contains(ev.target as Node)) cerrar(false)
  }

  const CLASE_ITEM = 'flex h-[3.2941em] w-full items-center rounded-[0.5882em] px-[0.8235em] text-left text-[1.0625em] font-semibold no-underline'
</script>

<svelte:window onkeydown={alTeclear} onpointerdown={alTocar} />

<div class="relative" bind:this={raiz}>
  <button
    bind:this={boton}
    type="button"
    class="boton-gestion"
    aria-haspopup="menu"
    aria-expanded={abierto}
    data-testid={testid}
    onclick={() => (abierto = !abierto)}
  >
    {texto}
    <svg class="size-[1.0667em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg>
  </button>
  {#if abierto}
    <div
      role="menu"
      aria-label={texto}
      data-testid="{testid}-lista"
      class="absolute top-[calc(100%+0.5em)] right-0 z-20 flex min-w-[16em] flex-col gap-[0.25em] rounded-[0.875em] bg-superficie p-[0.5em] shadow-modal"
    >
      {#each items as it (it.id)}
        {#if it.href && !it.deshabilitado}
          <a role="menuitem" href={it.href} class="{CLASE_ITEM} text-tinta hover:bg-fondo" onclick={() => cerrar(false)}>{it.texto}</a>
        {:else}
          <button
            type="button"
            role="menuitem"
            disabled={it.deshabilitado}
            class="{CLASE_ITEM} {it.peligro ? 'bg-error-fondo text-error' : 'text-tinta hover:bg-fondo'} disabled:text-tinta-3"
            onclick={() => {
              cerrar(false)
              it.onElegir?.()
            }}>{it.texto}</button
          >
        {/if}
      {/each}
    </div>
  {/if}
</div>
