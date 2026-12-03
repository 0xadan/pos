<script lang="ts">
  // Indicador del modo de teclado, siempre visible en el encabezado de la
  // caja (RF-27, sección 11). T-PC1-11.
  import type { ModoTeclado } from '../teclado/modos'

  let { modo }: { modo: ModoTeclado } = $props()

  const texto = $derived(modo === 'escaneo' ? 'ESCANEO' : modo === 'busqueda' ? 'BÚSQUEDA' : 'MODAL')
  const color = $derived(modo === 'escaneo' ? 'bg-emerald-700' : modo === 'busqueda' ? 'bg-sky-700' : 'bg-slate-700')
</script>

<span
  class="rounded-md px-3 py-1 text-base font-bold tracking-wider text-white {color}"
  data-testid="indicador-modo"
  aria-live="polite">{texto}</span
>
