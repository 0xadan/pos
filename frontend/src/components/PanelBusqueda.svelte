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

<!-- T-DIS-02: lista flotante pegada bajo el campo Código (el contenedor es `relative`); no empuja el ticket ni el Total. -->
<section
  class="absolute inset-x-0 top-full z-20 mt-[0.5em] rounded-[12px] border border-borde bg-superficie p-[0.4em] shadow-[0_8px_24px_rgba(27,29,31,0.18)]"
  data-testid="panel-busqueda"
>
  <div class="flex items-baseline justify-between gap-3 px-[0.35em]">
    <h2 class="text-[0.8em] font-bold uppercase tracking-[0.05em] text-tinta-2">{titulo}</h2>
    <span class="text-[0.8125em] text-tinta-2">↑ ↓ elegir · Enter agregar · Esc para volver</span>
  </div>
  <label class="mt-[0.35em] block px-[0.35em] text-[0.8em] font-bold uppercase tracking-[0.05em] text-tinta-2" for="campo-busqueda">Buscar</label>
  <input
    id="campo-busqueda"
    bind:this={campo}
    value={estado.texto}
    oninput={(ev) => onEscribir(ev.currentTarget.value)}
    class="mt-[0.25em] w-full rounded-[10px] border-2 border-aviso bg-[#fff8ec] px-[0.75em] py-[0.35em] text-[1.5em]"
    type="text"
    autocomplete="off"
    spellcheck="false"
    role="combobox"
    aria-expanded={estado.resultados.length > 0}
    aria-controls="lista-busqueda"
    aria-activedescendant={estado.seleccion >= 0 ? `resultado-busqueda-${estado.seleccion}` : undefined}
  />

  {#if estado.error}
    <p class="mt-[0.5em] rounded-[8px] bg-error-fondo px-[0.75em] py-[0.4em] font-medium text-error-texto">{estado.error}</p>
  {:else if sinResultados}
    <p class="mt-[0.5em] text-[1.125em] text-tinta-2">No hay resultados</p>
  {/if}

  {#if estado.resultados.length > 0}
    <ul
      id="lista-busqueda"
      bind:this={lista}
      class="mt-[0.4em] max-h-[45vh] overflow-y-auto"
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
          class="flex min-h-[3em] cursor-pointer items-center justify-between gap-[1em] rounded-[8px] px-[0.75em] py-[0.3em] {elegida
            ? 'bg-aviso-fondo font-bold'
            : 'hover:bg-suave'}"
          onmousedown={retenerFoco}
          onclick={() => onElegir(i)}
          onkeydown={() => {}}
        >
          <div class="min-w-0">
            <p class="truncate text-[1.0625em]">
              {f.nombre}
              {#if f.marca}<span class="ml-1 text-[0.9em] font-normal text-tinta-3">· {f.marca}</span>{/if}
            </p>
            <p class="text-[0.8em] font-normal text-tinta-2">
              {#if f.referencia}<span>Ref. {f.referencia}</span>{/if}
              {#if f.codigo}<span class="ml-2 font-mono">{f.codigo}</span>{/if}
              {#if f.plu !== null}<span class="ml-2">PLU {f.plu}</span>{/if}
              {#if f.codigoGenerico}<span class="ml-2">Código {f.codigoGenerico}</span>{/if}
            </p>
          </div>
          <p class="shrink-0 text-[1.0625em] font-bold tabular-nums">{precio(f)}</p>
        </li>
      {/each}
    </ul>
  {/if}

  {#if estado.hayMas}
    <p class="mt-[0.4em] text-[0.875em] text-tinta-2">Hay más resultados: escribí más</p>
  {/if}
</section>
