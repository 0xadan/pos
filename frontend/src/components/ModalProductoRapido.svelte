<script lang="ts">
  // Modal "Crear producto ahora" (CP-02, RF-01, RN-15). Código precargado,
  // Categoría "General" preseleccionada, Nombre, Precio (> $0) y opcionales
  // Marca y Costo. En modo Modal las letras van al campo sin disparar atajos.
  // Plan T-PC1-10. Desde T-PC1-11 (RN-15, CP-38) es el modal «campo_codigo»:
  // una lectura del lector reemplaza Código (vía bind:codigo desde la caja),
  // sin mover el foco ni confirmar; el campo con foco vuelve a su valor.
  import { onMount } from 'svelte'
  import { formatearPantalla, parsearCentavos } from '../lib/dinero'
  import type { CategoriaActiva } from '../lib/ticket'

  let {
    codigo = $bindable(''),
    nombre = $bindable(''),
    precioTexto = $bindable(''),
    categoriaId = $bindable<number | null>(null),
    marca = $bindable(''),
    costoTexto = $bindable(''),
    multiplicador = 1,
    categorias,
    cargandoCategorias = false,
    error,
    enviando,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
    codigo: string
    nombre: string
    precioTexto: string
    categoriaId: number | null
    marca: string
    costoTexto: string
    multiplicador?: number
    categorias: ReadonlyArray<CategoriaActiva>
    cargandoCategorias?: boolean
    error: string | null
    enviando: boolean
    onConfirmar: () => void
    onCancelar: () => void
    onEditar: () => void
  } = $props()

  let campoNombre: HTMLInputElement | undefined = $state()

  const precioCentavos = $derived(parsearCentavos(precioTexto))
  const vistaPreviaPrecio = $derived(precioCentavos === null ? '—' : formatearPantalla(precioCentavos))

  onMount(() => {
    campoNombre?.focus()
  })
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="w-full max-w-lg rounded-xl bg-white p-6 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-producto-rapido"
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-producto-rapido" class="text-2xl font-bold">Crear producto ahora</h2>
      {#if multiplicador > 1}
        <span class="rounded bg-slate-100 px-2 py-0.5 text-sm font-semibold text-slate-700">Se agrega ×{multiplicador}</span>
      {/if}
    </div>

    <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
      <div class="sm:col-span-2">
        <label class="block text-sm font-medium text-slate-700" for="rapido-codigo">Código</label>
        <input
          id="rapido-codigo"
          bind:value={codigo}
          oninput={onEditar}
          class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-lg"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          spellcheck="false"
        />
      </div>

      <div class="sm:col-span-2">
        <label class="block text-sm font-medium text-slate-700" for="rapido-nombre">Nombre</label>
        <input
          id="rapido-nombre"
          bind:this={campoNombre}
          bind:value={nombre}
          oninput={onEditar}
          class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-lg"
          type="text"
          autocomplete="off"
          spellcheck="false"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-slate-700" for="rapido-precio">Precio de venta</label>
        <input
          id="rapido-precio"
          bind:value={precioTexto}
          oninput={onEditar}
          class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-right text-lg"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          spellcheck="false"
        />
        <p class="mt-0.5 text-right text-sm font-semibold text-slate-600">{vistaPreviaPrecio}</p>
      </div>

      <div>
        <label class="block text-sm font-medium text-slate-700" for="rapido-categoria">Categoría</label>
        <select
          id="rapido-categoria"
          bind:value={categoriaId}
          onchange={onEditar}
          class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2 text-lg"
          disabled={cargandoCategorias && categorias.length === 0}
        >
          {#if categorias.length === 0}
            <option value={null}>Cargando…</option>
          {:else}
            {#each categorias as cat (cat.id)}
              <option value={cat.id}>{cat.nombre}</option>
            {/each}
          {/if}
        </select>
      </div>

      <div>
        <label class="block text-sm font-medium text-slate-700" for="rapido-marca">Marca (opcional)</label>
        <input
          id="rapido-marca"
          bind:value={marca}
          oninput={onEditar}
          class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-lg"
          type="text"
          autocomplete="off"
          spellcheck="false"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-slate-700" for="rapido-costo">Costo (opcional)</label>
        <input
          id="rapido-costo"
          bind:value={costoTexto}
          oninput={onEditar}
          class="mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 text-right text-lg"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          spellcheck="false"
        />
      </div>
    </div>

    {#if error}
      <p class="mt-3 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    <div class="mt-6 flex justify-end gap-3">
      <button type="button" class="rounded-lg px-4 py-3 text-lg disabled:opacity-60" tabindex="-1" disabled={enviando} onclick={onCancelar}>
        Cancelar (Esc)
      </button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-3 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={enviando || categorias.length === 0}
        onclick={onConfirmar}
      >
        Confirmar (Enter)
      </button>
    </div>
  </div>
</div>
