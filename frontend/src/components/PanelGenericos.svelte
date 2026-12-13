<script lang="ts">
  // Panel lateral derecho de genéricos, pesables y Más usados (RF-28, RF-63,
  // RNF-09, HU-02). Todas las pestañas y botones usan tabindex="-1" para no
  // robar el foco del campo de código. Preparado para fotos opcionales en PC-5.
  // Plan T-PC1-12.
  import { formatearPantalla, precioCada100g } from '../lib/dinero'
  import type { PanelLateral, ProductoPanel } from '../lib/panel'
  import { teclaDe, type MapaTeclas } from '../teclado/mapa'

  const ACCIONES_PESTANA = [
    'panel_pestana_1',
    'panel_pestana_2',
    'panel_pestana_3',
    'panel_pestana_4',
    'panel_pestana_5',
  ] as const

  let {
    datos,
    mapa = null,
    cargando = false,
    error = null,
    pestanaActiva = 0,
    enviando = false,
    fotosPorProducto,
    onSeleccionarPestana,
    onElegirProducto,
    onReintentar,
  }: {
    datos: PanelLateral | null
    mapa?: MapaTeclas | null
    cargando?: boolean
    error?: string | null
    pestanaActiva?: number
    enviando?: boolean
    fotosPorProducto?: ReadonlyMap<number, string>
    onSeleccionarPestana: (indice: number) => void
    onElegirProducto: (producto: ProductoPanel) => void
    onReintentar?: () => void
  } = $props()

  function atajoPestana(indice: number, fallback: string | null): string | null {
    const accion = ACCIONES_PESTANA[indice]
    if (accion === undefined) return null
    return mapa !== null ? teclaDe(mapa, accion) : fallback
  }

  const teclaMasUsados = $derived(atajoPestana(0, 'Alt+1'))

  const productosActivos = $derived.by(() => {
    if (!datos) return []
    if (pestanaActiva === 0) return datos.masUsados
    return datos.categorias[pestanaActiva - 1]?.productos ?? []
  })

  const tienePesables = $derived(productosActivos.some((p) => p.tipo === 'PESABLE'))

  function evitarFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

<aside class="flex min-h-0 flex-1 flex-col rounded-[14px] border border-borde bg-superficie p-[0.75em] shadow-[0_1px_2px_rgba(27,29,31,0.08)]" data-testid="panel-lateral" aria-label="Panel rápido de productos">
  {#if error && !datos}
    <div class="rounded-[10px] bg-error-fondo p-4 text-center text-error-texto">
      <p class="text-sm font-medium">{error}</p>
      {#if onReintentar}
        <button
          type="button"
          class="mt-2 rounded-lg px-3 py-1.5 text-sm font-semibold underline"
          tabindex="-1"
          onmousedown={evitarFoco}
          onclick={onReintentar}
        >
          Reintentar
        </button>
      {/if}
    </div>
  {:else if cargando && !datos}
    <p class="py-8 text-center text-sm text-tinta-3">Cargando panel…</p>
  {:else if datos}
    <div class="flex shrink-0 flex-wrap gap-[0.4em] border-b border-borde pb-[0.6em]" role="tablist" aria-label="Categorías del panel">
      <button
        type="button"
        role="tab"
        aria-selected={pestanaActiva === 0 ? 'true' : 'false'}
        tabindex="-1"
        onmousedown={evitarFoco}
        onclick={() => onSeleccionarPestana(0)}
        class="flex min-h-[2.75em] items-center gap-1.5 rounded-[8px] px-[0.9em] text-[0.9375em] font-semibold transition {pestanaActiva === 0
          ? 'bg-tinta text-white'
          : 'bg-superficie-2 text-tinta hover:bg-borde'}"
      >
        <span>Más usados</span>
        {#if teclaMasUsados}
          <kbd>
            {teclaMasUsados}
          </kbd>
        {/if}
      </button>

      {#each datos.categorias as cat, idx (cat.categoriaId)}
        {@const indice = idx + 1}
        {@const activa = pestanaActiva === indice}
        {@const atajo = atajoPestana(indice, cat.atajo)}
        <button
          type="button"
          role="tab"
          aria-selected={activa ? 'true' : 'false'}
          tabindex="-1"
          onmousedown={evitarFoco}
          onclick={() => onSeleccionarPestana(indice)}
          class="flex min-h-[2.75em] items-center gap-1.5 rounded-[8px] px-[0.9em] text-[0.9375em] font-semibold transition {activa
            ? 'bg-tinta text-white'
            : 'bg-superficie-2 text-tinta hover:bg-borde'}"
        >
          <span>{cat.categoriaNombre}</span>
          {#if atajo}
            <kbd>
              {atajo}
            </kbd>
          {/if}
        </button>
      {/each}
    </div>

    <div class="mt-[0.6em] min-h-0 flex-1 overflow-y-auto" role="tabpanel">
      {#if productosActivos.length === 0}
        <p class="rounded-[10px] bg-suave px-4 py-6 text-center text-sm text-tinta-3">
          Todavía no hay productos en esta pestaña.
        </p>
      {:else}
        <div class="grid grid-cols-2 gap-[0.6em] min-[1600px]:grid-cols-3">
          {#each productosActivos as prod (prod.productoId)}
            {@const foto = fotosPorProducto?.get(prod.productoId) ?? null}
            {@const esFiambreria = prod.rubroNombre.toLowerCase() === 'fiambrería'}
            <button
              type="button"
              data-testid="boton-panel"
              tabindex="-1"
              disabled={!prod.activo || enviando}
              onmousedown={evitarFoco}
              onclick={() => onElegirProducto(prod)}
              class="flex min-h-[5em] flex-col justify-between rounded-[12px] border border-borde bg-suave p-[0.7em] text-left transition hover:border-borde-fuerte hover:bg-superficie-2 active:bg-borde disabled:cursor-not-allowed disabled:opacity-50"
            >
              {#if foto}
                <img src={foto} alt="" class="mb-2 h-16 w-full rounded-lg object-cover" />
              {/if}
              <div class="flex items-start justify-between gap-1.5">
                <span class="text-[1em] font-semibold leading-tight text-tinta">{prod.nombre}</span>
                {#if prod.tipo === 'PESABLE' && prod.plu !== null}
                  <span class="shrink-0 rounded bg-superficie-2 px-1.5 py-0.5 font-mono text-xs font-medium text-tinta-2">
                    PLU {prod.plu}
                  </span>
                {:else if prod.tipo === 'PRECIO_LIBRE' && prod.codigoGenerico !== null}
                  <span class="shrink-0 rounded bg-superficie-2 px-1.5 py-0.5 font-mono text-xs font-medium text-tinta-2">
                    {prod.codigoGenerico}
                  </span>
                {/if}
              </div>

              <div class="mt-2">
                {#if prod.tipo === 'PESABLE'}
                  {#if prod.precioKgCentavos !== null && prod.precioKgCentavos > 0}
                    <p class="text-sm font-bold text-tinta">{formatearPantalla(prod.precioKgCentavos)}/kg</p>
                    {#if esFiambreria}
                      <p class="text-xs font-medium text-tinta-2">
                        {formatearPantalla(precioCada100g(prod.precioKgCentavos))} / 100 g
                      </p>
                    {/if}
                  {:else}
                    <p class="text-xs font-medium text-amber-700">Sin precio/kg</p>
                  {/if}
                {:else if prod.tipo === 'PRECIO_LIBRE'}
                  <p class="text-xs font-medium text-tinta-2">Importe libre</p>
                {:else if prod.precioVentaCentavos !== null}
                  <p class="text-sm font-bold text-tinta">{formatearPantalla(prod.precioVentaCentavos)}</p>
                {/if}

                {#if !prod.activo}
                  <p class="mt-0.5 text-xs font-medium text-tinta-3">Dado de baja</p>
                {/if}
              </div>
            </button>
          {/each}
        </div>

        {#if !tienePesables}
          <p class="mt-3 text-center text-xs text-tinta-3">Esta pestaña todavía no tiene pesables cargados.</p>
        {/if}
      {/if}
    </div>
  {/if}
</aside>
