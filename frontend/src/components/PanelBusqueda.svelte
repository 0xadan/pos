<script lang="ts">
  // Modo Búsqueda (A, M, B; RF-01, RF-27, RN-15, CP-25): las letras escriben
  // en el campo y no son comandos. Los resultados llegan mientras se escribe
  // (stores/busqueda.svelte.ts); ↑/↓ y Enter los resuelve la caja con
  // teclado/caja.ts; un clic o toque en una fila la agrega. Esc o Alt+V
  // vuelven a Escaneo. Una lectura del lector va al ticket y la búsqueda sigue
  // abierta. T-PC1-11 / T-PC1-13.
  import { onMount } from 'svelte'
  import { textoPack, type FilaBusqueda } from '../lib/busqueda'
  import { formatearPantalla } from '../lib/dinero'
  import { formatearStock } from '../lib/stock'
  import type { EstadoBusquedaDatos } from '../stores/busqueda.svelte'

  let {
    estado,
    onEscribir,
    onElegir,
    verStock = false,
    onAlternarStock = () => {},
  }: {
    estado: EstadoBusquedaDatos
    onEscribir: (texto: string) => void
    onElegir: (indice: number) => void
    /** RF-19: «Stock» apretado (Alt+S); lo guarda la caja y se apaga al cerrar la búsqueda. */
    verStock?: boolean
    onAlternarStock?: () => void
  } = $props()

  let campo: HTMLInputElement | undefined = $state()
  let lista: HTMLUListElement | undefined = $state()

  const titulo = $derived(
    estado.tipo === 'articulo'
      ? 'Buscar artículo'
      : estado.tipo === 'nombre'
        ? 'Buscar por nombre'
        : 'Buscar por código de referencia',
  )

  // Rótulo del campo: «Nombre» (A y M buscan por nombre, marca, referencia o código) o «Referencia» (B).
  const rotulo = $derived(estado.tipo === 'referencia' ? 'Referencia' : 'Nombre')

  const sinResultados = $derived(
    estado.buscado && !estado.cargando && estado.error === null && estado.resultados.length === 0,
  )

  /** La caja devuelve el foco a Buscar (tras un modal, al tocar el ticket…; hallazgo 3). */
  export function enfocar(): void {
    campo?.focus()
  }

  onMount(() => {
    campo?.focus()
  })

  // La fila resaltada siempre a la vista.
  $effect(() => {
    const i = estado.seleccion
    if (i < 0 || !lista) return
    const el = lista.children[i] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function precio(f: FilaBusqueda): string {
    if (f.tipo === 'PRECIO_LIBRE') return 'Precio libre'
    if (f.tipo === 'PESABLE') {
      return f.precioKgCentavos !== null && f.precioKgCentavos > 0
        ? `${formatearPantalla(f.precioKgCentavos)}/kg`
        : 'Sin precio por kilo'
    }
    // Con el código exacto de un pack se agrega el pack (RF-34).
    const pack = f.codigoExacto ? textoPack(f) : null
    if (pack !== null) return pack
    return f.precioVentaCentavos !== null ? formatearPantalla(f.precioVentaCentavos) : 'Sin precio'
  }

  // El botón «Stock» solo existe si el elegido controla stock (RF-19); sin control la búsqueda queda igual.
  const filaElegida = $derived(estado.seleccion >= 0 ? (estado.resultados[estado.seleccion] ?? null) : null)
  const hayBotonStock = $derived(filaElegida !== null && filaElegida.controlaStockEfectivo && filaElegida.stockMilesimas !== null)

  /** El clic no se lleva el foco de Buscar. */
  function retenerFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

<!--
  T-DIS-05 (lienzo CajaBusqueda): el campo principal pasa a «Nombre» (fondo crema, borde ámbar) y la lista flota
  debajo, sobre el ticket. Este panel se superpone a la celda del campo Código de la fila (subcuadrícula de las
  dos columnas: campo y «Buscar») y no atrapa toques fuera del campo y la lista.
-->
<section class="pointer-events-none relative z-20 col-span-2 col-start-1 row-start-1 grid grid-cols-subgrid" data-testid="panel-busqueda">
  <h2 class="sr-only">{titulo}</h2>
  <div
    class="pointer-events-auto flex min-w-0 items-center gap-[0.75em] rounded-[12px] border-[2.5px] border-aviso bg-busqueda-fondo px-[1em] shadow-[0_0_0_4px_var(--color-aviso-halo)]"
    data-testid="campo-busqueda-caja"
  >
    <span class="text-[0.8em] font-bold uppercase tracking-[0.05em] text-tinta-2" aria-hidden="true">{rotulo}</span>
    <label class="sr-only" for="campo-busqueda">Buscar</label>
    <input
      id="campo-busqueda"
      bind:this={campo}
      value={estado.texto}
      oninput={(ev) => onEscribir(ev.currentTarget.value)}
      class="sin-aro h-[2.4em] min-w-0 flex-1 border-0 bg-transparent text-[1.5em] outline-none focus:outline-none"
      type="text"
      autocomplete="off"
      spellcheck="false"
      role="combobox"
      aria-expanded={estado.resultados.length > 0}
      aria-controls="lista-busqueda"
      aria-activedescendant={estado.seleccion >= 0 ? `resultado-busqueda-${estado.seleccion}` : undefined}
    />
  </div>

  {#if estado.error || sinResultados || estado.resultados.length > 0}
    <div
      class="pointer-events-auto absolute inset-x-0 top-[calc(100%+0.5em)] rounded-[12px] border border-borde bg-superficie p-[0.4em] shadow-[0_8px_24px_rgba(27,29,31,0.18)]"
      data-testid="lista-busqueda"
    >
      {#if estado.error}
        <p class="rounded-[8px] bg-error-fondo px-[0.75em] py-[0.4em] font-medium text-error-texto">{estado.error}</p>
      {:else if sinResultados}
        <p class="px-[0.75em] py-[0.4em] text-[1.125em] text-tinta-2">No hay resultados</p>
      {/if}

      {#if estado.resultados.length > 0}
        <ul
          id="lista-busqueda"
          bind:this={lista}
          class="max-h-[45vh] overflow-y-auto"
          role="listbox"
          aria-label="Resultados"
        >
          {#each estado.resultados as f, i (`${f.productoId}-${f.codigo ?? ''}`)}
            {@const elegida = i === estado.seleccion}
            <li
              id="resultado-busqueda-{i}"
              data-testid="resultado-busqueda"
              role="option"
              aria-selected={elegida}
              tabindex="-1"
              class="flex min-h-[3em] cursor-pointer items-center justify-between gap-[1em] rounded-[8px] px-[0.75em] py-[0.3em] text-[1.0625em] {elegida
                ? 'bg-aviso-fondo font-bold'
                : 'hover:bg-suave'}"
              onmousedown={retenerFoco}
              onclick={() => onElegir(i)}
              onkeydown={() => {}}
            >
              <p class="min-w-0 truncate">
                {f.nombre}
                {#if f.marca}<span class="ml-1 font-normal text-tinta-2">· {f.marca}</span>{/if}
              </p>
              {#if elegida && verStock && f.controlaStockEfectivo && f.stockMilesimas !== null}
                <span
                  class="ml-auto shrink-0 rounded-[8px] bg-superficie-2 px-[0.6em] py-[0.25em] text-[0.8235em] font-bold tabular-nums text-tinta"
                  data-testid="insignia-stock"
                >Stock {formatearStock(f.stockMilesimas, f.tipo === 'PESABLE')}</span>
              {/if}
              <p class="min-w-[5.75em] shrink-0 text-right tabular-nums {elegida ? 'font-bold' : ''}">{precio(f)}</p>
            </li>
          {/each}
        </ul>
      {/if}

      {#if estado.hayMas}
        <p class="px-[0.75em] pt-[0.4em] text-[0.875em] text-tinta-2">Hay más resultados: escribí más</p>
      {/if}
      <!-- Lienzo 00f4: el pie lleva una línea divisoria y ningún texto fijo. -->
      <div class="mt-[0.4em] flex items-center justify-end gap-[0.75em] border-t border-borde pt-[0.4em]">
        {#if hayBotonStock}
          <button
            type="button"
            data-testid="boton-stock"
            aria-pressed={verStock}
            onmousedown={retenerFoco}
            onclick={onAlternarStock}
            class="flex h-[3.15em] shrink-0 items-center gap-[0.45em] rounded-[8px] border px-[0.9em] text-[0.875em] font-semibold text-tinta {verStock
              ? 'border-borde-fuerte bg-suave shadow-[inset_0_2px_4px_rgba(27,29,31,0.15)]'
              : 'border-borde bg-superficie hover:bg-suave'}"
          >Stock <kbd>Alt+S</kbd></button>
        {/if}
      </div>
    </div>
  {/if}
</section>
