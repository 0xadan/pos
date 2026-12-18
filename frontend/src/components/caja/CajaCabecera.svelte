<script lang="ts">
  // Cabecera de la caja (T-DIS-02, tanda 1; T-DIS-07 tanda 3: `marca`): título y modo, resumen del turno, avisos de red y
  // facturación, botón «Teclas» y el menú «Caja y cierres» y el botón «Gestión» (entra directo a la última pantalla). Ningún control toma el
  // foco (RN-15): el lector sigue escribiendo en Código. Solo presentación.
  import type { ComponentProps } from 'svelte'
  import type { Operador } from '../../lib/operador'
  import type { Turno } from '../../lib/turno'
  import IndicadorConexion from '../IndicadorConexion.svelte'
  import IndicadorFacturacion from '../IndicadorFacturacion.svelte'
  import IndicadorModo from '../IndicadorModo.svelte'
  import BotonNotas from './BotonNotas.svelte'
  import CajaResumenTurno from './CajaResumenTurno.svelte'
  import IndicadorOperador from './IndicadorOperador.svelte'
  import MenuCaja, { type GrupoMenuCaja } from './MenuCaja.svelte'

  let {
    nombre,
    modo,
    turno,
    conexion,
    teclasFijas,
    teclasVisibles,
    gruposCaja,
    operador = null,
    teclaOperador = 'U',
    notas = 0,
    onAbrirNotas,
    onCambiarOperador,
    onSalirOperador,
    onAlternarTeclas,
    onIrAGestion,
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
    /** Quién opera (RF-32); null mientras no cargó: no se dibuja el indicador. */
    operador?: Operador | null
    teclaOperador?: string
    /** Notas del turno que van en el botón azul (T-PC4-08); 0 = sin botón (la nota está en la banda o no hay). */
    notas?: number
    onAbrirNotas?: () => void
    onCambiarOperador: () => void
    onSalirOperador: () => void
    onAlternarTeclas: () => void
    /** Entra directo a la última pantalla de Gestión visitada (T-DIS-15). */
    onIrAGestion: () => void
    /** Se cerró un menú por Esc o por tocar afuera: devolver el foco a Código. */
    onMenuCerrado: () => void
  } = $props()

  let menu = $state<'caja' | null>(null)

  function alternar(): void {
    menu = menu === 'caja' ? null : 'caja'
    if (menu === null) onMenuCerrado()
  }
  function cerrar(devolverFoco: boolean): void {
    menu = null
    if (devolverFoco) onMenuCerrado()
  }
  const sinFoco = (ev: Event): void => ev.preventDefault()
</script>

<!-- Cabecera `marca` de 3,75 em (lienzo Almacén). -->
<header class="relative flex h-[3.75em] shrink-0 items-center gap-[0.75em] bg-marca px-[1em] text-white">
  <div class="flex min-w-0 items-center gap-[0.6em]">
    <h1 class="text-[1.25em] font-bold tracking-[-0.01em]">Caja</h1>
    <IndicadorModo {modo} />
    {#if operador}
      <IndicadorOperador {operador} tecla={teclaOperador} onCambiar={onCambiarOperador} onSalir={onSalirOperador} />
    {/if}
    <!-- El lienzo no los dibuja: quedan para lectores de pantalla (T-DIS-05, decisión 1). -->
    {#if nombre}<span class="sr-only">{nombre}</span>{/if}
    {#if turno}<CajaResumenTurno {turno} />{/if}
  </div>
  <div class="flex-1"></div>
  <div class="flex items-center gap-[0.4em]">
    <IndicadorConexion estado={conexion} />
    {#if notas > 0}<BotonNotas cantidad={notas} onAbrir={() => onAbrirNotas?.()} />{/if}
    <IndicadorFacturacion />
    <button
      type="button"
      tabindex="-1"
      data-testid="boton-teclas"
      aria-pressed={teclasFijas}
      aria-label="Ver teclas"
      title="Ver teclas (mantené Alt)"
      class="flex size-[2.75em] min-h-[44px] min-w-[44px] items-center justify-center rounded-[8px] border {teclasVisibles
        ? 'border-borde bg-tecla-fondo text-tinta'
        : 'border-marca-borde bg-transparent text-white hover:bg-white/10'}"
      onmousedown={sinFoco}
      onclick={onAlternarTeclas}
    >
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><rect x="2" y="6" width="20" height="12" rx="2"></rect><path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M7 14h10"></path></svg>
    </button>
    <MenuCaja
      etiqueta="Caja y cierres"
      icono="lineas"
      testid="menu-caja-y-cierres"
      grupos={gruposCaja}
      abierto={menu === 'caja'}
      onAlternar={alternar}
      onCerrar={cerrar}
    />
    <button
      type="button"
      tabindex="-1"
      data-testid="boton-gestion"
      class="flex h-[3.15em] min-h-[44px] items-center gap-[0.45em] rounded-[8px] border border-marca-borde bg-transparent px-[0.9em] text-[0.875em] font-semibold text-white hover:bg-white/10"
      onmousedown={sinFoco}
      onclick={onIrAGestion}
    >
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><rect x="3" y="3" width="7" height="7" rx="1"></rect><rect x="14" y="3" width="7" height="7" rx="1"></rect><rect x="3" y="14" width="7" height="7" rx="1"></rect><rect x="14" y="14" width="7" height="7" rx="1"></rect></svg>
      Gestión
    </button>
  </div>
</header>
