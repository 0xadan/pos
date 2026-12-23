<script lang="ts">
  // Caja sin turno: botón para abrirlo, lo pendiente que ya está cargado (notas, facturas sin CAE, pagos por vencer;
  // propuesta 0059) y, si hay cuentas con cobros monitoreados, su panel. Solo presentación: los conteos vienen de
  // los stores, sin consultas nuevas. Ningún control toma el foco (RN-15): el lector sigue escribiendo en Código.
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
    notasPendientes = 0,
    facturasPendientes = 0,
    pagosPorVencer = 0,
    onAbrirNotas = () => {},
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
    /** Notas del turno sin marcar (RF-91). */
    notasPendientes?: number
    /** Facturas pendientes de CAE (las que marcan alerta en Facturación pendiente). */
    facturasPendientes?: number
    /** Pagos a proveedores por vencer (RF-43): 0 para el Cajero, que no pide esa ruta. */
    pagosPorVencer?: number
    onAbrirNotas?: () => void
  } = $props()

  const plural = (n: number, uno: string, varios: string): string => `${n} ${n === 1 ? uno : varios}`
  const hayPendientes = $derived(notasPendientes > 0 || facturasPendientes > 0 || pagosPorVencer > 0)
  const FILA =
    'flex min-h-[44px] w-full items-center justify-between gap-[1em] rounded-[8px] border border-borde bg-superficie px-[0.9em] py-[0.5em] text-left text-[0.9375em] font-semibold text-tinta hover:bg-superficie-2'
</script>

<div
  class="mx-auto mt-[2.5em] flex w-full max-w-[31.125em] flex-col items-center gap-[1em] rounded-[12px] border border-borde bg-superficie px-[1.5em] py-[2em] text-center"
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
    Abrir turno <kbd>F</kbd>
  </button>
  {#if hayPendientes}
    <ul class="m-0 flex w-full list-none flex-col gap-[0.5em] border-t border-borde p-0 pt-[1em]" data-testid="sin-turno-pendientes" aria-label="Pendientes">
      {#if notasPendientes > 0}
        <li>
          <button type="button" class={FILA} tabindex="-1" data-testid="pendiente-notas" onmousedown={(ev) => ev.preventDefault()} onclick={onAbrirNotas}>
            <span>{plural(notasPendientes, 'nota pendiente', 'notas pendientes')}</span>
            <span class="text-tinta-2">Ver</span>
          </button>
        </li>
      {/if}
      {#if facturasPendientes > 0}
        <li>
          <a class={FILA} href="#/facturacion-pendiente" tabindex="-1" data-testid="pendiente-facturas" onmousedown={(ev) => ev.preventDefault()}>
            <span>{plural(facturasPendientes, 'factura sin CAE', 'facturas sin CAE')}</span>
            <span class="text-tinta-2">Ver</span>
          </a>
        </li>
      {/if}
      {#if pagosPorVencer > 0}
        <li>
          <a class={FILA} href="#/compras" tabindex="-1" data-testid="pendiente-pagos" onmousedown={(ev) => ev.preventDefault()}>
            <span>{plural(pagosPorVencer, 'pago a proveedor por vencer', 'pagos a proveedores por vencer')}</span>
            <span class="text-tinta-2">Ver</span>
          </a>
        </li>
      {/if}
    </ul>
  {/if}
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
