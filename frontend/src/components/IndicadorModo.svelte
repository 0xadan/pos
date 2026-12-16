<script lang="ts">
  // Indicador del modo de teclado, siempre presente en la cabecera de la caja (RF-27, sección 11).
  // T-PC1-11. T-DIS-02: en Modal no se ve (decisión 6) pero el elemento sigue en el DOM, solo para
  // lectores de pantalla y pruebas.
  import type { ModoTeclado } from '../teclado/modos'

  let { modo }: { modo: ModoTeclado } = $props()

  const texto = $derived(modo === 'escaneo' ? 'ESCANEO' : modo === 'busqueda' ? 'BÚSQUEDA' : 'MODAL')
  // Diseño Almacén: Escaneo blanco sobre la cabecera `marca`, Búsqueda en ámbar sólido. Relleno e ícono en em de la píldora y el
  // texto a 0,8 em, como el lienzo (relevamiento completo).
  const color = $derived(modo === 'busqueda' ? 'bg-aviso text-white' : 'bg-superficie text-marca')
</script>

<span
  class={modo === 'modal'
    ? 'sr-only'
    : `inline-flex h-[1.75em] items-center gap-[0.4em] rounded-full px-[0.65em] ${color}`}
  data-testid="indicador-modo"
  data-modo={modo}
  aria-live="polite"
  title="Modo de teclado"
>
  {#if modo !== 'modal'}
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M3 5v14M7 5v14M11 5v14M14 5v14M18 5v14M21 5v14"></path></svg>
  {/if}<span class={modo === 'modal' ? '' : 'text-[0.8em] font-extrabold tracking-[0.06em]'}>{texto}</span></span
>
