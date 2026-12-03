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

<aside class="rounded-xl bg-white p-4 shadow" data-testid="panel-lateral" aria-label="Panel rápido de productos">
  {#if error && !datos}
    <div class="rounded-lg bg-red-50 p-4 text-center text-red-800">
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
    <p class="py-8 text-center text-sm text-slate-500">Cargando panel…</p>
  {:else if datos}
    <div class="flex flex-wrap gap-1.5 border-b pb-3" role="tablist" aria-label="Categorías del panel">
      <button
        type="button"
        role="tab"
        aria-selected={pestanaActiva === 0 ? 'true' : 'false'}
        tabindex="-1"
        onmousedown={evitarFoco}
        onclick={() => onSeleccionarPestana(0)}
        class="flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-semibold transition {pestanaActiva === 0
          ? 'bg-slate-900 text-white'
          : 'bg-slate-100 text-slate-700 hover:bg-slate-200'}"
      >
        <span>Más usados</span>
        {#if teclaMasUsados}
          <kbd
            class="rounded px-1.5 py-0.5 font-mono text-xs {pestanaActiva === 0
              ? 'bg-slate-700 text-slate-100'
              : 'bg-white text-slate-600'}"
          >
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
          class="flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-semibold transition {activa
            ? 'bg-slate-900 text-white'
            : 'bg-slate-100 text-slate-700 hover:bg-slate-200'}"
        >
          <span>{cat.categoriaNombre}</span>
          {#if atajo}
            <kbd
              class="rounded px-1.5 py-0.5 font-mono text-xs {activa
                ? 'bg-slate-700 text-slate-100'
                : 'bg-white text-slate-600'}"
            >
              {atajo}
            </kbd>
          {/if}
        </button>
      {/each}
    </div>

    <div class="mt-3" role="tabpanel">
      {#if productosActivos.length === 0}
        <p class="rounded-lg bg-slate-50 px-4 py-6 text-center text-sm text-slate-500">
          Todavía no hay productos en esta pestaña.
        </p>
      {:else}
        <div class="grid grid-cols-2 gap-2.5">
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
              class="flex flex-col justify-between rounded-xl border border-slate-200 bg-slate-50 p-3 text-left transition hover:border-slate-400 hover:bg-slate-100 active:bg-slate-200 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {#if foto}
                <img src={foto} alt="" class="mb-2 h-16 w-full rounded-lg object-cover" />
              {/if}
              <div class="flex items-start justify-between gap-1.5">
                <span class="text-base font-semibold leading-tight text-slate-900">{prod.nombre}</span>
                {#if prod.tipo === 'PESABLE' && prod.plu !== null}
                  <span class="shrink-0 rounded bg-slate-200 px-1.5 py-0.5 font-mono text-xs font-medium text-slate-700">
                    PLU {prod.plu}
                  </span>
                {:else if prod.tipo === 'PRECIO_LIBRE' && prod.codigoGenerico !== null}
                  <span class="shrink-0 rounded bg-slate-200 px-1.5 py-0.5 font-mono text-xs font-medium text-slate-700">
                    {prod.codigoGenerico}
                  </span>
                {/if}
              </div>

              <div class="mt-2">
                {#if prod.tipo === 'PESABLE'}
                  {#if prod.precioKgCentavos !== null && prod.precioKgCentavos > 0}
                    <p class="text-sm font-bold text-slate-900">{formatearPantalla(prod.precioKgCentavos)}/kg</p>
                    {#if esFiambreria}
                      <p class="text-xs font-medium text-slate-600">
                        {formatearPantalla(precioCada100g(prod.precioKgCentavos))} / 100 g
                      </p>
                    {/if}
                  {:else}
                    <p class="text-xs font-medium text-amber-700">Sin precio/kg</p>
                  {/if}
                {:else if prod.tipo === 'PRECIO_LIBRE'}
                  <p class="text-xs font-medium text-slate-600">Importe libre</p>
                {:else if prod.precioVentaCentavos !== null}
                  <p class="text-sm font-bold text-slate-900">{formatearPantalla(prod.precioVentaCentavos)}</p>
                {/if}

                {#if !prod.activo}
                  <p class="mt-0.5 text-xs font-medium text-slate-500">Dado de baja</p>
                {/if}
              </div>
            </button>
          {/each}
        </div>

        {#if !tienePesables}
          <p class="mt-3 text-center text-xs text-slate-500">Esta pestaña todavía no tiene pesables cargados.</p>
        {/if}
      {/if}
    </div>
  {/if}
</aside>
