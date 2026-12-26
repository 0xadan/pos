<script lang="ts">
  // Productos rápidos de la caja (C-Venta): pestañas por rubro y grilla de 3 columnas (2 en pantallas angostas)
  // (RF-28, RF-63, RNF-09, HU-02). Todas las pestañas y botones usan tabindex="-1" para no robar el foco
  // del campo de código (RN-15). Las pestañas son rubros (lib/panelRubros).
  import type { PanelLateral, ProductoPanel } from '../lib/panel'
  import { teclaDe, type MapaTeclas } from '../teclado/mapa'
  import { pestanaConFotos } from '../lib/panelFotos'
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
    onSeleccionarPestana: (indice: number) => void
    onElegirProducto: (producto: ProductoPanel) => void
    onReintentar?: () => void
  } = $props()

  function atajoPestana(indice: number, fallback: string | null): string | null {
    const accion = ACCIONES_PESTANA[indice]
    if (accion === undefined) return null
    // Con Alt mantenido alcanza con el número.
    return (mapa !== null ? teclaDe(mapa, accion) : fallback)?.replace(/^Alt\+/, '') ?? null
  }

  const teclaMasUsados = $derived(atajoPestana(0, 'Alt+1'))

  const productosActivos = $derived.by(() => {
    if (!datos) return []
    if (pestanaActiva === 0) return datos.masUsados
    return datos.categorias[pestanaActiva - 1]?.productos ?? []
  })

  // Con alguna foto en la pestaña, todos los botones llevan miniatura o hueco (dibujo CajaPesablesFoto).
  const conFotos = $derived(pestanaConFotos(productosActivos))

  function evitarFoco(ev: Event): void {
    ev.preventDefault()
  }

  const PESTANA = 'inline-flex h-7.5 cursor-pointer items-center gap-1.5 rounded-control border-0 px-2.25 text-detalle font-semibold whitespace-nowrap'
  const claseDe = (activa: boolean): string => `${PESTANA} ${activa ? 'bg-azul text-white' : 'bg-transparent text-tinta-suave hover:bg-azul-muy-claro'}`
</script>

<aside class="flex min-h-0 flex-1 flex-col" data-testid="panel-lateral" aria-label="Panel rápido de productos">
  {#if error && !datos}
    <div class="m-2 rounded-control bg-error-fondo p-3 text-center text-error">
      <p class="m-0 text-control font-medium">{error}</p>
      {#if onReintentar}
        <button type="button" class="mt-1 cursor-pointer border-0 bg-transparent px-3 py-1.5 text-control font-semibold text-error underline" tabindex="-1" onmousedown={evitarFoco} onclick={onReintentar}>
          Reintentar
        </button>
      {/if}
    </div>
  {:else if cargando && !datos}
    <p class="py-8 text-center text-control text-tinta-suave">Cargando panel…</p>
  {:else if datos}
    <div class="flex shrink-0 flex-wrap gap-0.5 border-b border-linea px-2 pt-2 pb-1.5" role="tablist" aria-label="Rubros del panel">
      <button type="button" role="tab" aria-selected={pestanaActiva === 0 ? 'true' : 'false'} tabindex="-1" onmousedown={evitarFoco} onclick={() => onSeleccionarPestana(0)} class={claseDe(pestanaActiva === 0)}>
        Más usados
        {#if teclaMasUsados}<kbd class="tecla-alt">{teclaMasUsados}</kbd>{/if}
      </button>

      {#each datos.categorias as cat, idx (cat.categoriaId)}
        {@const indice = idx + 1}
        {@const activa = pestanaActiva === indice}
        {@const atajo = atajoPestana(indice, cat.atajo)}
        <button type="button" role="tab" aria-selected={activa ? 'true' : 'false'} tabindex="-1" onmousedown={evitarFoco} onclick={() => onSeleccionarPestana(indice)} class={claseDe(activa)}>
          {cat.categoriaNombre}
          {#if atajo}<kbd class="tecla-alt">{atajo}</kbd>{/if}
        </button>
      {/each}
    </div>

    <div class="min-h-0 flex-1 overflow-y-auto p-2" role="tabpanel">
      {#if productosActivos.length === 0}
        <p class="px-4 py-6 text-center text-control text-tinta-suave">Todavía no hay productos en esta pestaña.</p>
      {:else}
        <div class="grid auto-rows-[minmax(3.875rem,auto)] grid-cols-2 content-start gap-1.5 xl:grid-cols-3">
          {#each productosActivos as prod (prod.productoId)}
            <BotonProducto producto={prod} {conFotos} deshabilitado={!prod.activo || enviando} onElegir={onElegirProducto} />
          {/each}
        </div>
      {/if}
    </div>
    <p class="m-0 shrink-0 px-3 pb-2 text-minimo text-tinta-suave">El número gris es el código del producto: escribilo y apretá Enter.</p>
  {/if}
</aside>
