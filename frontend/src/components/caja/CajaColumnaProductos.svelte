<script lang="ts">
  // Columna izquierda de la caja (T-DIS-07, estilo Almacén): código y «Buscar» con los avisos arriba
  // (snippet `cabecera`), píldoras por rubro y grilla de productos, y al pie la franja de pagos que no
  // pasaron por la caja. Solo arma el lugar: ningún control toma el foco (RN-15).
  import type { Snippet } from 'svelte'
  import type { PanelLateral, ProductoPanel } from '../../lib/panel'
  import { textoCobrosNuevos } from '../../lib/cobrosRecibidos'
  import type { MapaTeclas } from '../../teclado/mapa'
  import PanelGenericos from '../PanelGenericos.svelte'

  let {
    datos,
    mapa = null,
    cargando = false,
    error = null,
    pestanaActiva = 0,
    enviando = false,
    mostrarCobros,
    cobrosPendientes,
    cobrosDeshabilitado,
    onSeleccionarPestana,
    onElegirProducto,
    onReintentar,
    onAbrirCobros,
    cabecera,
  }: {
    datos: PanelLateral | null
    mapa?: MapaTeclas | null
    cargando?: boolean
    error?: string | null
    pestanaActiva?: number
    enviando?: boolean
    mostrarCobros: boolean
    cobrosPendientes: number
    cobrosDeshabilitado: boolean
    onSeleccionarPestana: (indice: number) => void
    onElegirProducto: (producto: ProductoPanel) => void
    onReintentar: () => void
    onAbrirCobros: () => void
    cabecera: Snippet
  } = $props()
</script>

{#snippet pieCobros()}
  <button
    type="button"
    tabindex="-1"
    class="mt-[0.75em] flex h-[3em] min-h-[44px] shrink-0 items-center justify-between gap-[0.75em] rounded-[10px] border border-borde bg-superficie px-[0.9em] text-[0.9375em] font-semibold text-tinta hover:bg-superficie-2 disabled:opacity-50"
    data-testid="boton-cobros-recibidos"
    disabled={cobrosDeshabilitado}
    onmousedown={(ev) => ev.preventDefault()}
    onclick={onAbrirCobros}
  >
    <span>Cobros recibidos sin venta</span>
    {#if cobrosPendientes > 0}
      <span class="rounded-full bg-info-fondo px-[0.55em] py-[0.1em] text-[0.85em] leading-[normal] text-info-texto tabular-nums" data-testid="contador-cobros-recibidos">{textoCobrosNuevos(cobrosPendientes)}</span>
    {/if}
  </button>
{/snippet}

<div class="flex min-h-0 min-w-0 flex-col gap-[0.85em]">
  {@render cabecera()}
  <PanelGenericos
    {datos}
    {mapa}
    {cargando}
    {error}
    {pestanaActiva}
    {enviando}
    {onSeleccionarPestana}
    {onElegirProducto}
    {onReintentar}
    pie={mostrarCobros ? pieCobros : undefined}
  />
</div>
