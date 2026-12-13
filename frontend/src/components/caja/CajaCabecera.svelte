<script lang="ts">
  // Cabecera de la caja: nombre de la pantalla, modo, atajos de navegación y estado. Solo presentación.
  import type { ComponentProps } from 'svelte'
  import IndicadorConexion from '../IndicadorConexion.svelte'
  import IndicadorFacturacion from '../IndicadorFacturacion.svelte'
  import IndicadorModo from '../IndicadorModo.svelte'

  let {
    nombre,
    modo,
    cantidadEspera,
    teclaEspera,
    conexion,
    onAbrirEspera,
  }: {
    nombre: string
    modo: ComponentProps<typeof IndicadorModo>['modo']
    /** 0 oculta el botón (sin turno abierto o sin tickets en espera). */
    cantidadEspera: number
    teclaEspera: string
    conexion: ComponentProps<typeof IndicadorConexion>['estado']
    onAbrirEspera: () => void
  } = $props()
</script>

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <div class="flex items-center gap-4">
    <span class="text-lg font-semibold">{nombre}</span>
    <IndicadorModo {modo} />
    <a
      class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50"
      href="#/clientes"
      tabindex="-1"
    >
      Clientes
    </a>
    <a
      class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50"
      href="#/productos"
      tabindex="-1"
    >
      Productos
    </a>
    <a
      class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50"
      href="#/compras"
      tabindex="-1"
    >
      Compras
    </a>
    <a
      class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50"
      href="#/configuracion"
      tabindex="-1"
    >
      Configuración
    </a>
  </div>
  <div class="flex items-center gap-4">
    <IndicadorFacturacion />
    {#if cantidadEspera > 0}
      <button
        type="button"
        class="rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-sm font-semibold text-amber-900 hover:bg-amber-100"
        tabindex="-1"
        data-testid="indicador-espera"
        onclick={onAbrirEspera}
      >
        En espera: {cantidadEspera} ({teclaEspera})
      </button>
    {/if}
    <IndicadorConexion estado={conexion} />
  </div>
</header>
