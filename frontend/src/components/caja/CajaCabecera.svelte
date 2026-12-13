<script lang="ts">
  // Cabecera de la caja (T-DIS-02, tanda 1): título y modo, resumen del turno, avisos de red y
  // facturación, botón «Teclas» y los menús «Caja y cierres» y «Gestión». Ningún control toma el
  // foco (RN-15): el lector sigue escribiendo en Código. Solo presentación.
  import type { ComponentProps } from 'svelte'
  import type { Turno } from '../../lib/turno'
  import IndicadorConexion from '../IndicadorConexion.svelte'
  import IndicadorFacturacion from '../IndicadorFacturacion.svelte'
  import IndicadorModo from '../IndicadorModo.svelte'
  import CajaResumenTurno from './CajaResumenTurno.svelte'
  import MenuCaja, { type GrupoMenuCaja } from './MenuCaja.svelte'

  let {
    nombre,
    modo,
    turno,
    cantidadEspera,
    teclaEspera,
    conexion,
    teclasFijas,
    gruposCaja,
    gruposGestion,
    onAbrirEspera,
    onAlternarTeclas,
    onMenuCerrado,
  }: {
    nombre: string
    modo: ComponentProps<typeof IndicadorModo>['modo']
    /** Turno abierto, o null (sin turno, cargando o con error): no hay resumen. */
    turno: Turno | null
    /** 0 oculta el botón (sin turno abierto o sin tickets en espera). */
    cantidadEspera: number
    teclaEspera: string
    conexion: ComponentProps<typeof IndicadorConexion>['estado']
    /** Teclas fijadas con el botón (aria-pressed). */
    teclasFijas: boolean
    gruposCaja: GrupoMenuCaja[]
    gruposGestion: GrupoMenuCaja[]
    onAbrirEspera: () => void
    onAlternarTeclas: () => void
    /** Se cerró un menú por Esc o por tocar afuera: devolver el foco a Código. */
    onMenuCerrado: () => void
  } = $props()

  let menu = $state<'caja' | 'gestion' | null>(null)

  function alternar(cual: 'caja' | 'gestion'): void {
    menu = menu === cual ? null : cual
    if (menu === null) onMenuCerrado()
  }
  function cerrar(devolverFoco: boolean): void {
    menu = null
    if (devolverFoco) onMenuCerrado()
  }
  const sinFoco = (ev: Event): void => ev.preventDefault()
</script>

<header class="relative flex h-[3.25em] shrink-0 items-center justify-between gap-4 border-b border-borde bg-superficie px-4">
  <div class="flex min-w-0 items-center gap-3">
    <h1 class="text-titulo font-bold text-tinta">Caja</h1>
    <IndicadorModo {modo} />
    {#if nombre}<span class="truncate text-etiqueta text-tinta-3">{nombre}</span>{/if}
    {#if turno}<CajaResumenTurno {turno} />{/if}
  </div>
  <div class="flex items-center gap-3">
    <IndicadorConexion estado={conexion} />
    <IndicadorFacturacion />
    {#if cantidadEspera > 0}
      <button
        type="button"
        class="min-h-11 rounded-boton border border-aviso-borde bg-aviso-fondo px-3 text-cuerpo font-semibold text-aviso-texto hover:brightness-95"
        tabindex="-1"
        data-testid="indicador-espera"
        onmousedown={sinFoco}
        onclick={onAbrirEspera}
      >
        En espera: {cantidadEspera} ({teclaEspera})
      </button>
    {/if}
    <button
      type="button"
      tabindex="-1"
      data-testid="boton-teclas"
      aria-pressed={teclasFijas}
      class="min-h-11 rounded-boton border border-borde-fuerte px-4 text-cuerpo font-semibold text-tinta hover:bg-superficie-2 {teclasFijas
        ? 'bg-tecla-fondo'
        : 'bg-superficie'}"
      onmousedown={sinFoco}
      onclick={onAlternarTeclas}
    >
      Teclas
    </button>
    <MenuCaja
      etiqueta="Caja y cierres"
      testid="menu-caja-y-cierres"
      grupos={gruposCaja}
      abierto={menu === 'caja'}
      onAlternar={() => alternar('caja')}
      onCerrar={cerrar}
    />
    <MenuCaja
      etiqueta="Gestión"
      testid="menu-gestion"
      grupos={gruposGestion}
      abierto={menu === 'gestion'}
      onAlternar={() => alternar('gestion')}
      onCerrar={cerrar}
    />
  </div>
</header>
