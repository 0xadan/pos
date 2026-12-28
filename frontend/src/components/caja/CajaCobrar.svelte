<script lang="ts">
  // Pie amarillo del ticket (C-Venta): total (el único amarillo de la pantalla), «Pedir factura» y «Cobrar». Sin venta
  // queda gris. Cobrar hace lo mismo que la tecla. Solo presentación: ningún control toma el foco (RN-15).
  import { formatearKg, formatearPantalla } from '../../lib/dinero'
  import { puedeAbrirCobro, type VentaTicket } from '../../lib/ticket'
  import { resumenArticulos } from '../../lib/ticketResumen'
  import Icono from '../base/Icono.svelte'

  let {
    venta,
    enviando,
    teclaCobrar,
    teclaFactura = 'C',
    sinCuit = false,
    onCobrar,
    onAlternarFactura = () => {},
  }: {
    venta: VentaTicket | null
    enviando: boolean
    teclaCobrar: string
    teclaFactura?: string
    /** No hay ningún CUIT listo para facturar (auditoría U-090). */
    sinCuit?: boolean
    onCobrar: () => void
    onAlternarFactura?: () => void
  } = $props()

  const items = $derived(venta?.items ?? [])
  const activo = $derived(items.length > 0)
  const conFactura = $derived(venta?.facturarManual === true)
  // Ya marcada se puede sacar siempre.
  const facturaApagada = $derived(sinCuit && !conFactura)
  const hayParcial = $derived(
    venta !== null && (venta.pagosParciales ?? []).some((p) => p.pasadoManual !== true) && (venta.restanteCentavos ?? 0) > 0,
  )
  // «N artículos» cuenta las unidades que dice el backend (RF-68); los kilos, lo pesado.
  const resumen = $derived.by(() => {
    const n = venta?.unidades ?? 0
    const kg = resumenArticulos(items).kgMilesimas
    return `${n} ${n === 1 ? 'artículo' : 'artículos'}${kg === null ? '' : ` · ${formatearKg(kg)}`}`
  })
</script>

<div
  class="flex shrink-0 items-center gap-4 border-t px-3.5 py-3 {activo ? 'border-amarillo bg-amarillo text-azul-oscuro' : 'border-linea bg-fondo text-apagado'}"
  data-testid="ticket-total-tarjeta"
>
  <div class="min-w-0 flex-1">
    <div class="flex flex-wrap items-center gap-x-2.5 text-detalle font-bold {activo ? 'min-h-6' : ''}">
      <span>Total{#if activo}&nbsp;·&nbsp;<span data-testid="ticket-resumen">{resumen}</span>{/if}</span>
      {#if activo}
        <button
          type="button"
          tabindex="-1"
          aria-pressed={conFactura}
          disabled={enviando || facturaApagada}
          class="inline-flex h-6 shrink-0 cursor-pointer items-center gap-1 rounded-[5px] border-[1.5px] border-azul-oscuro px-2.25 text-minimo font-bold whitespace-nowrap disabled:opacity-45 {conFactura
            ? 'kbd-clara bg-azul-oscuro text-white'
            : 'bg-transparent text-azul-oscuro'}"
          data-testid="boton-factura"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={onAlternarFactura}
        >
          {#if conFactura}<Icono nombre="listo" tamano={13} /><span data-testid="ticket-factura-marca">Pedir factura</span>{:else}Pedir factura{/if}
          <kbd class="tecla-alt">{teclaFactura}</kbd>
        </button>
        {#if facturaApagada}<span class="font-semibold" data-testid="factura-motivo">No hay un CUIT listo</span>{/if}
      {/if}
    </div>
    <div class="flex flex-wrap items-baseline gap-x-4">
      <span class="text-total leading-[1.05] font-black tracking-[-0.03em] tabular-nums" data-testid="ticket-total">{formatearPantalla(venta?.totalFinalCentavos ?? 0)}</span>
      {#if hayParcial}
        <span class="text-texto font-bold">Falta cobrar <b class="text-titular font-black tabular-nums" data-testid="ticket-restante">{formatearPantalla(venta?.restanteCentavos ?? 0)}</b></span>
      {/if}
    </div>
  </div>
  <button
    type="button"
    data-testid="boton-cobrar"
    aria-label="Cobrar {formatearPantalla(venta?.totalFinalCentavos ?? 0)}"
    tabindex="-1"
    class="kbd-clara inline-flex h-16 shrink-0 cursor-pointer items-center gap-2 rounded-bloque border-0 bg-azul px-7 text-titular font-extrabold text-white enabled:hover:bg-azul-encima disabled:cursor-default disabled:bg-apagado-borde disabled:text-apagado"
    disabled={!puedeAbrirCobro(venta) || enviando}
    onmousedown={(ev) => ev.preventDefault()}
    onclick={onCobrar}
  >
    Cobrar <kbd class="tecla-alt">{teclaCobrar}</kbd>
  </button>
</div>
