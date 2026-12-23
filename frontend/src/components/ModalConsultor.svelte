<script lang="ts">
  // Consultor de precios V (RF-30, RN-15, RN-20, RF-34, RF-63) como el lienzo Precio (T-DIS-04 carril D): 760×432
  // sin pie, campo «Código o nombre» y recuadro centrado con el precio grande. Muestra el precio sin sumarlo al
  // ticket y anda sin turno. Enter consulta lo tecleado (un código por GET /api/caja/consultor/{codigo}; un texto,
  // por nombre con ?q=) y una lectura del lector llena el campo y consulta sola (RN-15); ambas las resuelve la caja.
  // Con varios productos por nombre, la lista para elegir (stores/consultorNombre). Para un pesable el precio es
  // por kilo y para un pack se ve el del pack y el de la unidad: nunca un precio a secas que engañe.
  import { productoDeFila, textoPack, type FilaBusqueda, type ProductoConsultado } from '../lib/busqueda'
  import { formatearPantalla, precioCada100g } from '../lib/dinero'
  import { consultarFichaExtra, type FichaExtraConsultor } from '../lib/consultorFichaApi'
  import { consultorNombre } from '../stores/consultorNombre.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'

  let {
    codigo = $bindable(''),
    producto,
    error,
    cargando,
    respuesta,
    puedeAgregar = false,
    onAgregar = () => {},
    onCerrar,
  }: {
    codigo: string
    producto: ProductoConsultado | null
    error: string | null
    cargando: boolean
    /** Código de la última consulta respondida (ficha o error) y una marca por respuesta. */
    respuesta: { codigo: string; marca: number } | null
    /** Hay turno abierto: sin turno el ticket no admite productos. */
    puedeAgregar?: boolean
    /** «Agregar al ticket»: suma el producto consultado (por su código) y cierra. */
    onAgregar?: (codigo: string) => void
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

  // Stock, grupo y oferta: el backend todavía no los manda; el aviso va en ámbar (BACKEND-PENDIENTE).
  let extra = $state<FichaExtraConsultor | null>(null)
  let avisoExtra = $state<string | null>(null)
  $effect(() => {
    const cod = ficha?.codigo
    extra = null
    avisoExtra = null
    if (!cod) return
    consultarFichaExtra(cod).then(
      (e) => (extra = e),
      (e: unknown) => (avisoExtra = e instanceof Error ? e.message : 'Todavía no está disponible.'),
    )
  })
  // Pesables y precio libre piden peso o importe: se agregan desde el panel o con el código.
  const agregable = $derived(ficha !== null && puedeAgregar && ficha.tipo !== 'PESABLE' && ficha.tipo !== 'PRECIO_LIBRE')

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

  const CLASE_PRECIO = 'num text-[3em] leading-[1.1] font-extrabold tracking-[-0.02em]'
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="contents" onmousedown={retenerFoco} onpointerdown={retenerFoco}>
  <MarcoModal titulo="Consultar precio" idTitulo="titulo-consultor" {onCerrar} tamano="h-[29.5em] max-w-[47.5em]" altoPie="h-[5em]" testid="modal-consultor">
    <div>
      <label class="etiqueta-campo" for="campo-consultor">Código o nombre</label>
      <input
        id="campo-consultor"
        bind:this={campo}
        bind:value={codigo}
        class="num h-[3.5em] w-full rounded-[0.625em] border-[2.5px] border-foco bg-white px-[1em] text-[1.0625em] text-tinta shadow-[0_0_0_4px_var(--color-foco-halo)]"
        type="text"
        autocomplete="off"
        spellcheck="false"
      />
    </div>

    <div
      class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.375em] rounded-[0.75em] bg-suave px-[1.25em] text-center {ficha ? 'items-stretch text-left' : ''}"
      data-testid="ficha-consultor"
      aria-live="polite"
    >
      {#if error}
        <p class="text-[1.25em] font-bold text-error"><span aria-hidden="true">✕ </span><span role="alert">{error}</span></p>
        <p class="text-[0.9375em] text-tinta-2">Probá con otro código o con el nombre.</p>
      {:else if ficha}
        <div class="flex items-center gap-[1.25em] py-[1em]">
          <span aria-hidden="true" class="flex size-[4.5em] flex-none items-center justify-center rounded-[14px] bg-rubro-bebidas-tinte text-rubro-bebidas">
            <svg width="38" height="38" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 3h4v3l2 3v11a1 1 0 0 1-1 1H9a1 1 0 0 1-1-1V9l2-3zM8 13h8"></path></svg>
          </span>
          <div class="min-w-0 flex-1">
        <p class="text-[1.25em] font-bold">{ficha.nombre}</p>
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
        {#if avisoExtra}
          <p class="text-[0.875em] font-semibold text-aviso-texto" data-testid="consultor-extra-aviso">Stock, grupo y oferta: {avisoExtra}</p>
        {:else if extra}
          <p class="flex flex-wrap gap-[0.5em] text-[0.9375em] text-tinta-2 tabular-nums">
            {#if extra.stock !== null}<span>Stock {extra.stock}</span>{/if}
            {#if extra.stock !== null && extra.grupo !== null}<span>·</span>{/if}
            {#if extra.grupo !== null}<span>Grupo {extra.grupo}</span>{/if}
          </p>
          {#if extra.oferta !== null}
            <p class="inline-flex w-fit rounded-full border border-aviso-borde-suave bg-aviso-fondo px-[0.7em] py-[0.25em] text-[0.875em] font-bold text-aviso-texto tabular-nums">Oferta: {extra.oferta}</p>
          {/if}
        {/if}
          </div>
        </div>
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
    {#snippet pie()}
      <span class="flex-1 text-[0.9375em] text-tinta-2">Consultar no lo suma al ticket.</span>
      <button
        type="button"
        tabindex="-1"
        data-testid="consultor-agregar"
        class="boton-secundario"
        disabled={!agregable}
        onclick={() => ficha && onAgregar(ficha.codigo)}>Agregar al ticket</button
      >
    {/snippet}
  </MarcoModal>
</div>
