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
  class="absolute inset-x-0 top-full z-20 mt-[0.5em] rounded-[14px] border-2 border-aviso bg-superficie p-[0.9em] shadow-menu"
  data-testid="panel-busqueda"
>
  <div class="flex items-baseline justify-between gap-3">
    <h2 class="text-[1.25em] font-bold text-tinta">{titulo}</h2>
    <span class="text-[0.875em] text-tinta-3">↑ ↓ elegir · Enter agregar · Esc para volver</span>
  </div>
  <label class="mt-[0.5em] block text-[0.875em] font-medium text-tinta-2" for="campo-busqueda">Buscar</label>
  <input
    id="campo-busqueda"
    bind:this={campo}
    value={estado.texto}
    oninput={(ev) => onEscribir(ev.currentTarget.value)}
    class="mt-1 w-full rounded-[10px] border border-borde-fuerte bg-superficie px-[0.75em] py-[0.5em] text-[1.5em]"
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
      class="mt-[0.5em] max-h-[45vh] overflow-y-auto rounded-[10px] border border-borde"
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
          class="flex min-h-[3.5em] cursor-pointer items-center justify-between gap-[1em] border-b border-borde px-[0.9em] py-[0.4em] last:border-b-0 {elegida
            ? 'bg-seleccion font-semibold'
            : 'hover:bg-suave'}"
          onmousedown={retenerFoco}
          onclick={() => onElegir(i)}
          onkeydown={() => {}}
        >
          <div class="min-w-0">
            <p class="truncate text-[1.125em]">
              {f.nombre}
              {#if f.marca}<span class="ml-1 text-[0.9em] font-normal text-tinta-3">· {f.marca}</span>{/if}
            </p>
            <p class="text-[0.8125em] font-normal text-tinta-3">
              {#if f.referencia}<span>Ref. {f.referencia}</span>{/if}
              {#if f.codigo}<span class="ml-2 font-mono">{f.codigo}</span>{/if}
              {#if f.plu !== null}<span class="ml-2">PLU {f.plu}</span>{/if}
              {#if f.codigoGenerico}<span class="ml-2">Código {f.codigoGenerico}</span>{/if}
            </p>
          </div>
          <p class="shrink-0 text-[1.125em] font-bold">{precio(f)}</p>
        </li>
      {/each}
    </ul>
  {/if}

  {#if estado.hayMas}
    <p class="mt-[0.4em] text-[0.875em] text-tinta-2">Hay más resultados: escribí más</p>
  {/if}
</section>
