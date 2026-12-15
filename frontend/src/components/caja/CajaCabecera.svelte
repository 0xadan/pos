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
    conexion,
    teclasFijas,
    teclasVisibles,
    gruposCaja,
    gruposGestion,
    onAlternarTeclas,
    onMenuCerrado,
  }: {
    nombre: string
    modo: ComponentProps<typeof IndicadorModo>['modo']
    /** Turno abierto, o null (sin turno, cargando o con error): no hay resumen. */
    turno: Turno | null
    conexion: ComponentProps<typeof IndicadorConexion>['estado']
    /** Teclas fijadas con el botón (aria-pressed). */
    teclasFijas: boolean
    /** Teclas a la vista (fijas o con Alt): el botón se pinta amarillo, como el lienzo. */
    teclasVisibles: boolean
    gruposCaja: GrupoMenuCaja[]
    gruposGestion: GrupoMenuCaja[]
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

<!-- El lienzo mide 3,25 em más el borde (53 px). -->
<header class="relative flex h-[calc(3.25em+1px)] shrink-0 items-center gap-[0.75em] border-b border-borde bg-superficie px-[0.75em]">
  <div class="flex min-w-0 items-center gap-[0.6em]">
    <h1 class="text-[1.25em] font-bold tracking-[-0.01em] text-tinta">Caja</h1>
    <IndicadorModo {modo} />
    <!-- El lienzo no los dibuja: quedan para lectores de pantalla (T-DIS-05, decisión 1). -->
    {#if nombre}<span class="sr-only">{nombre}</span>{/if}
    {#if turno}<CajaResumenTurno {turno} />{/if}
  </div>
  <div class="flex-1"></div>
  <div class="flex items-center gap-[0.4em]">
    <IndicadorConexion estado={conexion} />
    <IndicadorFacturacion />
    <button
      type="button"
      tabindex="-1"
      data-testid="boton-teclas"
      aria-pressed={teclasFijas}
      title="Ver teclas (mantené Alt)"
      class="flex size-[2.75em] items-center justify-center rounded-[8px] border border-borde text-tinta hover:brightness-95 {teclasVisibles
        ? 'bg-tecla-fondo'
        : 'bg-superficie'}"
      onmousedown={sinFoco}
      onclick={onAlternarTeclas}
    >
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><rect x="2" y="6" width="20" height="12" rx="2"></rect><path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M7 14h10"></path></svg>
      <span class="sr-only">Teclas</span>
    </button>
    <MenuCaja
      etiqueta="Caja y cierres"
      icono="lineas"
      testid="menu-caja-y-cierres"
      grupos={gruposCaja}
      abierto={menu === 'caja'}
      onAlternar={() => alternar('caja')}
      onCerrar={cerrar}
    />
    <MenuCaja
      etiqueta="Gestión"
      icono="cuadros"
      testid="menu-gestion"
      grupos={gruposGestion}
      abierto={menu === 'gestion'}
      onAlternar={() => alternar('gestion')}
      onCerrar={cerrar}
    />
  </div>
</header>
