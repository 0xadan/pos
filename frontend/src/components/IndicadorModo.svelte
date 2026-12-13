<script lang="ts">
  // Indicador del modo de teclado, siempre presente en la cabecera de la caja (RF-27, sección 11).
  // T-PC1-11. T-DIS-02: en Modal no se ve (decisión 6) pero el elemento sigue en el DOM, solo para
  // lectores de pantalla y pruebas.
  import type { ModoTeclado } from '../teclado/modos'

  let { modo }: { modo: ModoTeclado } = $props()

  const texto = $derived(modo === 'escaneo' ? 'ESCANEO' : modo === 'busqueda' ? 'BÚSQUEDA' : 'MODAL')
  const color = $derived(modo === 'escaneo' ? 'bg-cobrar text-white' : 'bg-info-fondo text-info-texto')
</script>

<span
  class={modo === 'modal' ? 'sr-only' : `rounded-boton px-3 py-1 text-etiqueta font-bold tracking-wider ${color}`}
  data-testid="indicador-modo"
  data-modo={modo}
  aria-live="polite">{texto}</span
>
