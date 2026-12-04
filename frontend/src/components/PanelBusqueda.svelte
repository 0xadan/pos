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
  import type { EstadoBusquedaDatos } from '../stores/busqueda.svelte'

  let {
    estado,
    onEscribir,
    onElegir,
  }: {
    estado: EstadoBusquedaDatos
    onEscribir: (texto: string) => void
    onElegir: (indice: number) => void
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

  /** El clic no se lleva el foco de Buscar. */
  function retenerFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

<section class="mt-4 rounded-xl border-2 border-sky-600 bg-white p-4 shadow" data-testid="panel-busqueda">
  <div class="flex items-baseline justify-between gap-3">
    <h2 class="text-xl font-bold">{titulo}</h2>
    <span class="text-sm text-slate-500">↑ ↓ elegir · Enter agregar · Esc para volver</span>
  </div>
  <label class="mt-3 block text-sm font-medium text-slate-700" for="campo-busqueda">Buscar</label>
  <input
    id="campo-busqueda"
    bind:this={campo}
    value={estado.texto}
    oninput={(ev) => onEscribir(ev.currentTarget.value)}
    class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-2xl"
    type="text"
    autocomplete="off"
    spellcheck="false"
    role="combobox"
    aria-expanded={estado.resultados.length > 0}
    aria-controls="lista-busqueda"
    aria-activedescendant={estado.seleccion >= 0 ? `resultado-busqueda-${estado.seleccion}` : undefined}
  />

  {#if estado.error}
    <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700">{estado.error}</p>
  {:else if sinResultados}
    <p class="mt-3 text-lg text-slate-600">No hay resultados</p>
  {/if}

  {#if estado.resultados.length > 0}
    <ul
      id="lista-busqueda"
      bind:this={lista}
      class="mt-3 max-h-96 overflow-y-auto rounded-lg border border-slate-200"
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
          class="flex cursor-pointer items-baseline justify-between gap-4 border-b border-slate-100 px-4 py-2.5 last:border-b-0 {elegida
            ? 'bg-sky-100 font-semibold'
            : 'hover:bg-slate-50'}"
          onmousedown={retenerFoco}
          onclick={() => onElegir(i)}
          onkeydown={() => {}}
        >
          <div class="min-w-0">
            <p class="truncate text-lg">
              {f.nombre}
              {#if f.marca}<span class="ml-1 text-base font-normal text-slate-500">· {f.marca}</span>{/if}
            </p>
            <p class="text-sm font-normal text-slate-500">
              {#if f.referencia}<span>Ref. {f.referencia}</span>{/if}
              {#if f.codigo}<span class="ml-2 font-mono">{f.codigo}</span>{/if}
              {#if f.plu !== null}<span class="ml-2">PLU {f.plu}</span>{/if}
              {#if f.codigoGenerico}<span class="ml-2">Código {f.codigoGenerico}</span>{/if}
            </p>
          </div>
          <p class="shrink-0 text-lg font-bold">{precio(f)}</p>
        </li>
      {/each}
    </ul>
  {/if}

  {#if estado.hayMas}
    <p class="mt-2 text-sm text-slate-600">Hay más resultados: escribí más</p>
  {/if}
</section>
