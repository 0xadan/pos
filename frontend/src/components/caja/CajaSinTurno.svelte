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

<div class="mt-10 text-center">
  <p class="text-2xl">Sin turno abierto</p>
  <button
    type="button"
    class="mt-6 rounded-lg bg-slate-900 px-6 py-4 text-xl font-semibold text-white"
    tabindex="-1"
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
