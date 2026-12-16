<script lang="ts">
  // Caja sin turno: botón para abrirlo y, si hay cuentas con cobros monitoreados, su panel. Solo presentación.
  import type { ComponentProps } from 'svelte'
  import PanelCobrosRecibidos from '../PanelCobrosRecibidos.svelte'

  type PropsPanel = ComponentProps<typeof PanelCobrosRecibidos>
  let {
    mostrarCobros,
    cobros,
    cuentas,
    resaltados,
    cargando,
    actualizando,
    error,
    onAbrirTurno,
    onActualizar,
  }: {
    mostrarCobros: boolean
    cobros: PropsPanel['cobros']
    cuentas: PropsPanel['cuentas']
    resaltados: PropsPanel['resaltados']
    cargando: boolean
    actualizando: boolean
    error: string | null
    onAbrirTurno: () => void
    onActualizar: () => void
  } = $props()
</script>

<div
  class="mx-auto mt-[2.5em] flex w-full max-w-[28em] flex-col items-center gap-[1em] rounded-[12px] border border-borde bg-superficie px-[1.5em] py-[2em] text-center"
  data-testid="caja-sin-turno"
>
  <svg class="text-tinta-3" width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="6" width="18" height="12" rx="2"></rect><circle cx="12" cy="12" r="2.5"></circle><path d="M6 9v.01M18 15v.01"></path></svg>
  <p class="text-[1.5em] font-bold text-tinta">Sin turno abierto</p>
  <button
    type="button"
    class="min-h-[56px] min-w-[16em] rounded-[12px] bg-marca px-[1.5em] py-[0.75em] text-[1.25em] font-semibold text-white hover:opacity-90"
    tabindex="-1"
    onmousedown={(ev) => ev.preventDefault()}
    onclick={onAbrirTurno}
  >
    Abrir turno (F)
  </button>
</div>
{#if mostrarCobros}
  <div class="mx-auto mt-8 max-w-md text-left">
    <PanelCobrosRecibidos
      {cobros}
      {cuentas}
      {resaltados}
      {cargando}
      {actualizando}
      {error}
      {onActualizar}
    />
  </div>
{/if}
