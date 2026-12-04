<script lang="ts">
  // Consultor de precios V (RF-30, RN-15, RN-20, RF-34, RF-63): muestra el
  // precio sin sumarlo al ticket; anda sin turno. Enter consulta lo tecleado
  // (origen teclado) y una lectura del lector llena el campo y consulta sola
  // (origen lector); ambas las resuelve CajaPC.svelte. Queda abierto hasta Esc
  // y no tiene botón para agregar. Plan T-PC1-13.
  import { textoPack, type ProductoConsultado } from '../lib/busqueda'
  import { formatearPantalla, precioCada100g } from '../lib/dinero'

  let {
    codigo = $bindable(''),
    producto,
    error,
    cargando,
    respuesta,
    onConsultar,
    onCerrar,
  }: {
    codigo: string
    producto: ProductoConsultado | null
    error: string | null
    cargando: boolean
    /** Código de la última consulta respondida (ficha o error) y una marca por respuesta. */
    respuesta: { codigo: string; marca: number } | null
    onConsultar: () => void
    onCerrar: () => void
  } = $props()

  let campo: HTMLInputElement | undefined = $state()

  const esFiambreria = $derived(producto !== null && producto.rubroNombre.toLowerCase() === 'fiambrería')
  const precioKg = $derived(
    producto !== null && producto.precioKgCentavos !== null && producto.precioKgCentavos > 0 ? producto.precioKgCentavos : null,
  )
  const pack = $derived(producto !== null ? textoPack(producto) : null)

  $effect(() => {
    campo?.focus()
  })

  // Al llegar la ficha o el error, el campo queda seleccionado: el próximo
  // código tecleado lo reemplaza. Si el cajero ya escribió otra cosa mientras
  // esperaba, no se le pisa.
  $effect(() => {
    const r = respuesta
    if (r === null || !campo) return
    campo.focus()
    if (campo.value.trim() === r.codigo.trim()) campo.select()
  })

  function retenerFoco(ev: Event): void {
    if (ev.target !== campo) ev.preventDefault()
  }
</script>

<div
  class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50"
  role="presentation"
  onmousedown={retenerFoco}
  onpointerdown={retenerFoco}
>
  <div class="w-full max-w-lg rounded-xl bg-white p-8 shadow-xl" role="dialog" aria-modal="true" aria-labelledby="titulo-consultor">
    <h2 id="titulo-consultor" class="text-2xl font-bold">Consultar precio</h2>
    <p class="mt-1 text-sm text-slate-500">Escaneá o escribí el código. No se suma al ticket.</p>
    <label class="mt-5 block text-lg font-medium" for="campo-consultor">Código</label>
    <input
      id="campo-consultor"
      bind:this={campo}
      bind:value={codigo}
      class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-2xl tracking-wide"
      type="text"
      inputmode="numeric"
      autocomplete="off"
      spellcheck="false"
    />

    <div class="mt-5 min-h-28 rounded-lg bg-slate-50 px-5 py-4" data-testid="ficha-consultor" aria-live="polite">
      {#if error}
        <p class="text-lg font-medium text-red-700" role="alert">{error}</p>
      {:else if producto}
        <p class="text-2xl font-bold">{producto.nombre}</p>
        <p class="text-sm text-slate-500">{producto.rubroNombre} · {producto.categoriaNombre} · {producto.codigo}</p>
        {#if producto.tipo === 'PRECIO_LIBRE'}
          <p class="mt-2 text-3xl font-extrabold">Precio libre</p>
        {:else if producto.tipo === 'PESABLE'}
          {#if precioKg !== null}
            <p class="mt-2 text-3xl font-extrabold">{formatearPantalla(precioKg)}/kg</p>
            {#if esFiambreria}
              <p class="text-xl font-semibold text-slate-700">{formatearPantalla(precioCada100g(precioKg))} / 100 g</p>
            {/if}
          {:else}
            <p class="mt-2 text-2xl font-bold text-amber-800">Sin precio por kilo</p>
          {/if}
        {:else if pack !== null && producto.precioVentaCentavos !== null}
          <p class="mt-2 text-3xl font-extrabold">{pack}</p>
          <p class="text-xl font-semibold text-slate-700">Unidad: {formatearPantalla(producto.precioVentaCentavos)}</p>
        {:else if producto.precioVentaCentavos !== null}
          <p class="mt-2 text-3xl font-extrabold">{formatearPantalla(producto.precioVentaCentavos)}</p>
        {:else}
          <p class="mt-2 text-2xl font-bold text-amber-800">Sin precio</p>
        {/if}
      {:else if cargando}
        <p class="text-lg text-slate-500">Consultando…</p>
      {:else}
        <p class="text-lg text-slate-500">Todavía no consultaste ningún código.</p>
      {/if}
    </div>

    <div class="mt-6 flex justify-end gap-3">
      <button type="button" class="rounded-lg px-4 py-3 text-lg" tabindex="-1" onclick={onCerrar}>Cerrar (Esc)</button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-3 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={cargando}
        onclick={onConsultar}
      >
        Consultar (Enter)
      </button>
    </div>
  </div>
</div>
