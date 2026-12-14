<script lang="ts">
  // Consultor de precios V (RF-30, RN-15, RN-20, RF-34, RF-63) como el lienzo Precio (T-DIS-04 carril D): 760×432
  // sin pie, campo «Código o nombre» y recuadro centrado con el precio grande. Muestra el precio sin sumarlo al
  // ticket y anda sin turno. Enter consulta lo tecleado (un código por GET /api/caja/consultor/{codigo}; un texto,
  // por nombre con ?q=) y una lectura del lector llena el campo y consulta sola (RN-15); ambas las resuelve la caja.
  // Con varios productos por nombre, la lista para elegir (stores/consultorNombre). Para un pesable el precio es
  // por kilo y para un pack se ve el del pack y el de la unidad: nunca un precio a secas que engañe.
  import { productoDeFila, textoPack, type FilaBusqueda, type ProductoConsultado } from '../lib/busqueda'
  import { formatearPantalla, precioCada100g } from '../lib/dinero'
  import { consultorNombre } from '../stores/consultorNombre.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'

  let {
    codigo = $bindable(''),
    producto,
    error,
    cargando,
    respuesta,
    onCerrar,
  }: {
    codigo: string
    producto: ProductoConsultado | null
    error: string | null
    cargando: boolean
    /** Código de la última consulta respondida (ficha o error) y una marca por respuesta. */
    respuesta: { codigo: string; marca: number } | null
    /** Consultar lo escrito (Enter lo resuelve la caja). */
    onConsultar?: () => void
    onCerrar: () => void
  } = $props()

  let campo: HTMLInputElement | undefined = $state()
  // Fila elegida de la lista por nombre (se olvida con cada respuesta nueva).
  let elegida = $state<FilaBusqueda | null>(null)

  const ficha = $derived(elegida !== null ? productoDeFila(elegida) : producto)
  const lista = $derived(elegida === null && producto === null && !error ? consultorNombre.resultados : [])
  const esFiambreria = $derived(ficha !== null && ficha.rubroNombre.toLowerCase() === 'fiambrería')
  const precioKg = $derived(ficha !== null && ficha.precioKgCentavos !== null && ficha.precioKgCentavos > 0 ? ficha.precioKgCentavos : null)
  const pack = $derived(ficha !== null ? textoPack(ficha) : null)

  $effect(() => {
    campo?.focus()
  })

  // Al llegar la ficha o el error, el campo queda seleccionado: el próximo código tecleado lo reemplaza. Si el
  // cajero ya escribió otra cosa mientras esperaba, no se le pisa.
  $effect(() => {
    const r = respuesta
    elegida = null
    if (r === null || !campo) return
    campo.focus()
    if (campo.value.trim() === r.codigo.trim()) campo.select()
  })

  function retenerFoco(ev: Event): void {
    if (ev.target !== campo) ev.preventDefault()
  }

  function precioFila(f: FilaBusqueda): string {
    if (f.tipo === 'PRECIO_LIBRE') return 'Precio libre'
    if (f.tipo === 'PESABLE') return f.precioKgCentavos !== null ? `${formatearPantalla(f.precioKgCentavos)}/kg` : 'Sin precio'
    return f.precioVentaCentavos !== null ? formatearPantalla(f.precioVentaCentavos) : 'Sin precio'
  }

  const CLASE_PRECIO = 'num text-[4em] leading-[1.1] font-extrabold tracking-[-0.02em]'
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="contents" onmousedown={retenerFoco} onpointerdown={retenerFoco}>
  <MarcoModal titulo="Consultar precio" idTitulo="titulo-consultor" {onCerrar} tamano="h-[27em] max-w-[47.5em]" testid="modal-consultor">
    <div>
      <label class="etiqueta-campo" for="campo-consultor">Código o nombre</label>
      <input
        id="campo-consultor"
        bind:this={campo}
        bind:value={codigo}
        class="num h-[2.5417em] w-full rounded-[0.5em] border border-borde-fuerte bg-white px-[0.75em] text-[1.5em] text-tinta"
        type="text"
        autocomplete="off"
        spellcheck="false"
      />
    </div>

    <div
      class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.375em] rounded-[0.875em] bg-fondo px-[1.25em] text-center"
      data-testid="ficha-consultor"
      aria-live="polite"
    >
      {#if error}
        <p class="text-[1.25em] font-bold text-error"><span aria-hidden="true">✕ </span><span role="alert">{error}</span></p>
        <p class="text-[0.9375em] text-tinta-2">Probá con otro código o con el nombre.</p>
      {:else if ficha}
        <p class="text-[1.375em] font-bold">{ficha.nombre}</p>
        {#if ficha.tipo === 'PRECIO_LIBRE'}
          <p class={CLASE_PRECIO}>Precio libre</p>
        {:else if ficha.tipo === 'PESABLE'}
          {#if precioKg !== null}
            <p class={CLASE_PRECIO}>{formatearPantalla(precioKg)}<span class="text-[0.4em] font-bold tracking-normal">/kg</span></p>
            <p class="text-[1.125em] font-semibold text-tinta-suave">
              el kilo{#if esFiambreria}<span> · {formatearPantalla(precioCada100g(precioKg))} / 100 g</span>{/if}
            </p>
          {:else}
            <p class="text-[1.5em] font-bold text-aviso-texto">Sin precio por kilo</p>
          {/if}
        {:else if pack !== null && ficha.precioVentaCentavos !== null}
          <p class={CLASE_PRECIO}>{pack.replace(/^.*: /, '')}</p>
          <p class="text-[1.125em] font-semibold text-tinta-suave">{pack} · Unidad: {formatearPantalla(ficha.precioVentaCentavos)}</p>
        {:else if ficha.precioVentaCentavos !== null}
          <p class={CLASE_PRECIO}>{formatearPantalla(ficha.precioVentaCentavos)}</p>
        {:else}
          <p class="text-[1.5em] font-bold text-aviso-texto">Sin precio</p>
        {/if}
        <p class="text-[0.9375em] text-tinta-2">No se suma al ticket.</p>
      {:else if lista.length > 0}
        <ul class="max-h-[calc(9.75em+3px)] w-full shrink-0 self-stretch overflow-y-auto text-[1.0625em]" aria-label="Productos encontrados" data-testid="consultor-lista">
          {#each lista as f (f.productoId)}
            <li>
              <button
                type="button"
                tabindex="-1"
                data-testid="consultor-opcion"
                class="flex h-[3.25em] w-full items-center justify-between gap-[1em] border-b border-superficie-2 px-[0.5em] text-left hover:bg-white"
                onmousedown={(ev) => ev.preventDefault()}
                onclick={() => (elegida = f)}
              >
                <span class="truncate">{f.nombre}</span>
                <span class="num shrink-0 font-bold">{precioFila(f)}</span>
              </button>
            </li>
          {/each}
        </ul>
        {#if consultorNombre.hayMas}
          <p class="text-[0.875em] text-tinta-2" data-testid="consultor-hay-mas">Hay más: escribí un poco más del nombre.</p>
        {:else if lista.length > 3}
          <p class="text-[0.875em] text-tinta-2" data-testid="consultor-hay-mas">{lista.length} productos: deslizá para ver los {lista.length - 3} que faltan.</p>
        {/if}
      {:else if cargando}
        <p class="text-[1.125em] text-tinta-2">Consultando…</p>
      {:else}
        <p class="text-[1.125em] text-tinta-2">Escaneá o escribí un producto.</p>
        <p class="text-[0.9375em] text-tinta-2">No se suma al ticket.</p>
      {/if}
    </div>
  </MarcoModal>
</div>
