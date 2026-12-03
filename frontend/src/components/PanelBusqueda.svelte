<script lang="ts" module>
  export type TipoBusqueda = 'articulo' | 'nombre' | 'referencia'
</script>

<script lang="ts">
  // Modo Búsqueda (A, M, B; RF-27, RN-15, CP-25): las letras escriben en el
  // campo y no son comandos. Esc o Alt+V vuelven a Escaneo (lo resuelve la
  // caja con teclado/caja.ts). Una lectura del lector va al ticket y la
  // búsqueda sigue abierta. Los resultados llegan en T-PC1-13. T-PC1-11.
  import { onMount } from 'svelte'

  let { tipo, texto = $bindable('') }: { tipo: TipoBusqueda; texto: string } = $props()

  let campo: HTMLInputElement | undefined = $state()

  const titulo = $derived(
    tipo === 'articulo' ? 'Buscar artículo' : tipo === 'nombre' ? 'Buscar por nombre' : 'Buscar por código de referencia',
  )

  /** La caja devuelve el foco a Buscar (tras un modal, al tocar el ticket…; hallazgo 3). */
  export function enfocar(): void {
    campo?.focus()
  }

  onMount(() => {
    campo?.focus()
  })
</script>

<section class="mt-4 rounded-xl border-2 border-sky-600 bg-white p-4 shadow" data-testid="panel-busqueda">
  <div class="flex items-baseline justify-between gap-3">
    <h2 class="text-xl font-bold">{titulo}</h2>
    <span class="text-sm text-slate-500">Esc para volver</span>
  </div>
  <label class="mt-3 block text-sm font-medium text-slate-700" for="campo-busqueda">Buscar</label>
  <input
    id="campo-busqueda"
    bind:this={campo}
    bind:value={texto}
    class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-2xl"
    type="text"
    autocomplete="off"
    spellcheck="false"
  />
  <p class="mt-3 text-slate-600">Los resultados llegan en una próxima versión.</p>
</section>
