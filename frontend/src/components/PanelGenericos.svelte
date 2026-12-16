<script lang="ts">
  // Panel de productos: píldoras por rubro y grilla de 3 columnas (RF-28, RF-63, RNF-09, HU-02;
  // T-DIS-07, estilo Almacén). Todas las píldoras y botones usan tabindex="-1" para no robar el foco
  // del campo de código (RN-15). Las píldoras son rubros (lib/panelRubros).
  import type { PanelLateral, ProductoPanel } from '../lib/panel'
  import { clasesRubro } from '../lib/rubros'
  import { teclaDe, type MapaTeclas } from '../teclado/mapa'
  import type { Snippet } from 'svelte'
  import BotonProducto from './caja/BotonProducto.svelte'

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
    pie,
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
    /** Franja al pie del panel (lienzo Main: pagos que no pasaron por la caja). */
    pie?: Snippet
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

  function evitarFoco(ev: Event): void {
    ev.preventDefault()
  }

  const PILDORA = 'flex min-h-[3.4em] items-center gap-[0.5em] rounded-full border px-[1.1em] text-[0.875em] font-semibold transition'
</script>

<aside class="flex min-h-0 flex-1 flex-col" data-testid="panel-lateral" aria-label="Panel rápido de productos">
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
    <div class="flex shrink-0 flex-wrap gap-[0.5em]" role="tablist" aria-label="Rubros del panel">
      <button
        type="button"
        role="tab"
        aria-selected={pestanaActiva === 0 ? 'true' : 'false'}
        tabindex="-1"
        onmousedown={evitarFoco}
        onclick={() => onSeleccionarPestana(0)}
        class="{PILDORA} {pestanaActiva === 0 ? 'border-marca bg-marca text-white' : 'border-borde bg-superficie text-tinta hover:bg-superficie-2'}"
      >
        <span>Más usados</span>
        {#if teclaMasUsados}<kbd>{teclaMasUsados}</kbd>{/if}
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
          class="{PILDORA} {activa ? 'border-marca bg-marca text-white' : 'border-borde bg-superficie text-tinta hover:bg-superficie-2'}"
        >
          <span aria-hidden="true" class="inline-block h-[0.65em] w-[0.65em] flex-none rounded-[3px] {clasesRubro(cat.rubroNombre).punto}"></span>
          <span>{cat.categoriaNombre}</span>
          {#if atajo}<kbd>{atajo}</kbd>{/if}
        </button>
      {/each}
    </div>

    <div class="mt-[0.85em] min-h-0 flex-1 overflow-y-auto" role="tabpanel">
      {#if productosActivos.length === 0}
        <p class="rounded-[10px] bg-suave px-4 py-6 text-center text-sm text-tinta-3">
          Todavía no hay productos en esta pestaña.
        </p>
      {:else}
        <div class="grid grid-cols-[repeat(3,minmax(0,1fr))] auto-rows-[minmax(4.5em,7.8em)] content-start gap-[0.75em]">
          {#each productosActivos as prod (prod.productoId)}
            <BotonProducto
              producto={prod}
              foto={fotosPorProducto?.get(prod.productoId) ?? null}
              deshabilitado={!prod.activo || enviando}
              onElegir={onElegirProducto}
            />
          {/each}
        </div>
      {/if}
    </div>
  {/if}
  {#if pie}{@render pie()}{/if}
</aside>
