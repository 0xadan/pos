<script lang="ts" module>
  export interface ItemMenuCaja {
    id: string
    texto: string
    /** Atajo; se ve solo con Alt o con el botón «Teclas». */
    tecla?: string
    /** Enlace de navegación (Gestión). Sin href es un botón. */
    href?: string
    deshabilitado?: boolean
    onElegir?: () => void
  }
  export interface GrupoMenuCaja {
    titulo: string
    items: ItemMenuCaja[]
  }
</script>

<script lang="ts">
  // Menú desplegable de la cabecera de la caja (T-DIS-02, tanda 1). No toma el foco: el lector sigue
  // escribiendo en Código (RN-15). Cierra con Esc o tocando afuera. Solo presentación.
  let {
    etiqueta,
    testid,
    grupos,
    abierto,
    alineado = 'derecha',
    onAlternar,
    onCerrar,
  }: {
    etiqueta: string
    testid: string
    grupos: GrupoMenuCaja[]
    abierto: boolean
    alineado?: 'derecha' | 'izquierda'
    onAlternar: () => void
    /** `devolverFoco`: cerró por Esc o por tocar afuera (hay que devolver el foco a Código). */
    onCerrar: (devolverFoco: boolean) => void
  } = $props()

  let raiz: HTMLDivElement | undefined = $state()

  $effect(() => {
    if (!abierto) return
    const alTeclear = (ev: KeyboardEvent): void => {
      if (ev.key !== 'Escape') return
      ev.preventDefault()
      ev.stopPropagation()
      onCerrar(true)
    }
    const alTocar = (ev: Event): void => {
      if (raiz && ev.target instanceof Node && raiz.contains(ev.target)) return
      onCerrar(true)
    }
    window.addEventListener('keydown', alTeclear, true)
    window.addEventListener('pointerdown', alTocar, true)
    return () => {
      window.removeEventListener('keydown', alTeclear, true)
      window.removeEventListener('pointerdown', alTocar, true)
    }
  })

  const sinFoco = (ev: Event): void => ev.preventDefault()

  function elegir(item: ItemMenuCaja): void {
    if (item.deshabilitado) return
    onCerrar(false)
    item.onElegir?.()
  }

  const claseItem =
    'flex min-h-11 w-full items-center justify-between gap-4 rounded-boton px-3 py-2 text-left text-cuerpo font-medium text-tinta hover:bg-superficie-2 aria-disabled:cursor-not-allowed aria-disabled:text-tinta-3'
</script>

<div class="relative" bind:this={raiz}>
  <button
    type="button"
    tabindex="-1"
    aria-haspopup="true"
    aria-expanded={abierto}
    class="flex min-h-11 items-center gap-2 rounded-boton border border-borde-fuerte bg-superficie px-4 text-cuerpo font-semibold text-tinta hover:bg-superficie-2 {abierto
      ? 'bg-superficie-2'
      : ''}"
    onmousedown={sinFoco}
    onclick={onAlternar}
  >
    {etiqueta}
    <span aria-hidden="true" class="text-tinta-3">▾</span>
  </button>
  {#if abierto}
    <div
      data-testid={testid}
      class="absolute top-full z-30 mt-1 max-h-[80vh] w-72 overflow-y-auto rounded-panel border border-borde bg-superficie p-2 shadow-menu {alineado ===
      'derecha'
        ? 'right-0'
        : 'left-0'}"
    >
      {#each grupos as grupo (grupo.titulo)}
        <p class="px-3 pt-2 pb-1 text-etiqueta uppercase tracking-wide text-tinta-3">{grupo.titulo}</p>
        {#each grupo.items as item (item.id)}
          {#if item.href}
            <a
              href={item.href}
              tabindex="-1"
              data-testid="menu-item-{item.id}"
              class={claseItem}
              onmousedown={sinFoco}
              onclick={() => onCerrar(false)}
            >
              <span>{item.texto}</span>
            </a>
          {:else}
            <button
              type="button"
              tabindex="-1"
              data-testid="menu-item-{item.id}"
              class={claseItem}
              aria-disabled={item.deshabilitado ? 'true' : undefined}
              disabled={item.deshabilitado}
              onmousedown={sinFoco}
              onclick={() => elegir(item)}
            >
              <span>{item.texto}</span>
              {#if item.tecla}<kbd>{item.tecla}</kbd>{/if}
            </button>
          {/if}
        {/each}
      {/each}
    </div>
  {/if}
</div>
