<script lang="ts">
  // Panel de productos: píldoras por rubro y grilla de 3 columnas (4 o más cuando la pantalla es ancha: cada botón mide al menos 14 em) (RF-28, RF-63, RNF-09, HU-02;
  // T-DIS-07, estilo Almacén). Todas las píldoras y botones usan tabindex="-1" para no robar el foco
  // del campo de código (RN-15). Las píldoras son rubros (lib/panelRubros).
  import type { PanelLateral, ProductoPanel } from '../lib/panel'
  import { clasesRubro } from '../lib/rubros'
  import { teclaDe, type MapaTeclas } from '../teclado/mapa'
  import { pestanaConFotos } from '../lib/panelFotos'
  import BotonProducto from './caja/BotonProducto.svelte'
  import IconoRubro from './caja/IconoRubro.svelte'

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
    return mapa !== null ? teclaDe(mapa, accion) : fallback
  }

  const teclaMasUsados = $derived(atajoPestana(0, 'Alt+1'))

  const productosActivos = $derived.by(() => {
    if (!datos) return []
    if (pestanaActiva === 0) return datos.masUsados
    return datos.categorias[pestanaActiva - 1]?.productos ?? []
  })

  // Con alguna foto en la pestaña, todos los botones van de la misma altura (dibujo CajaPesablesFoto):
  // filas de 6,2em a 7,8em que se comprimen con el alto de la pestaña y, pasado el mínimo, hacen scroll como sin fotos.
  const conFotos = $derived(pestanaConFotos(productosActivos))

  function evitarFoco(ev: Event): void {
    ev.preventDefault()
  }

  const PILDORA = 'flex min-h-[3.4em] items-center whitespace-nowrap gap-[0.5em] rounded-full border px-[1.1em] text-[0.875em] font-semibold transition'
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
    <div class="rubros-panel flex shrink-0 flex-wrap gap-[0.5em]" role="tablist" aria-label="Rubros del panel">
      <button
        type="button"
        role="tab"
        aria-selected={pestanaActiva === 0 ? 'true' : 'false'}
        tabindex="-1"
        onmousedown={evitarFoco}
        onclick={() => onSeleccionarPestana(0)}
        class="{PILDORA} {pestanaActiva === 0 ? 'border-marca bg-marca text-white' : 'border-borde bg-superficie text-tinta hover:bg-superficie-2'}"
      >
        <span class="flex {pestanaActiva === 0 ? 'text-white' : 'text-marca'}"><IconoRubro rubro="mas" clasePunto="bg-marca" /></span>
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
          <span class="flex {activa ? 'text-white' : clasesRubro(cat.rubroNombre).icono}"><IconoRubro rubro={cat.rubroNombre} clasePunto={clasesRubro(cat.rubroNombre).punto} /></span>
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
        <div
          class="grid grid-cols-[repeat(auto-fill,minmax(14em,1fr))] content-start gap-[0.75em] {conFotos ? 'h-full auto-rows-[minmax(6.2em,7.8em)]' : 'auto-rows-[minmax(4.75em,6.6em)]'}"
        >
          {#each productosActivos as prod (prod.productoId)}
            <BotonProducto
              producto={prod}
              {conFotos}
              deshabilitado={!prod.activo || enviando}
              onElegir={onElegirProducto}
            />
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</aside>
