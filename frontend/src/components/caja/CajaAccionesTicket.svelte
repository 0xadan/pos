<script lang="ts">
  // Botones del ticket: factura C, cobrar, seña/envase, cliente, cobro de cuenta y consultar ventas. Solo presentación.
  import { puedeAbrirCobro, type VentaTicket } from '../../lib/ticket'
  import type { ModoModalSenaEnvase } from '../ModalSenaEnvase.svelte'

  let {
    venta,
    enviando,
    fiadoHabilitado,
    teclaCliente,
    teclaCobroCC,
    teclaConsultarVentas,
    onAlternarFactura,
    onCobrar,
    onSenaEnvase,
    onAsignarCliente,
    onCobroCC,
    onConsultarVentas,
  }: {
    venta: VentaTicket | null
    enviando: boolean
    fiadoHabilitado: boolean
    teclaCliente: string
    teclaCobroCC: string
    teclaConsultarVentas: string
    onAlternarFactura: () => void
    onCobrar: () => void
    onSenaEnvase: (modo: ModoModalSenaEnvase) => void
    onAsignarCliente: () => void
    onCobroCC: () => void
    onConsultarVentas: () => void
  } = $props()
</script>

<div class="mt-3 flex items-center gap-3">
  <button
    type="button"
    data-testid="boton-factura"
    tabindex="-1"
    aria-pressed={venta?.facturarManual === true}
    class="min-h-11 rounded-xl border px-4 py-2 text-lg font-semibold disabled:opacity-50 {venta?.facturarManual === true
      ? 'border-violet-700 bg-violet-700 text-white hover:bg-violet-800'
      : 'border-slate-300 bg-white text-slate-800 hover:bg-slate-50'}"
    disabled={venta === null || enviando}
    onclick={onAlternarFactura}
  >
    Ticket / Factura (C)
  </button>
  {#if venta?.facturarManual === true}
    <span
      class="rounded-lg bg-violet-100 px-3 py-1.5 text-lg font-bold text-violet-900"
      data-testid="ticket-factura-marca"
    >
      Factura
    </span>
  {/if}
</div>

<button
  type="button"
  data-testid="boton-cobrar"
  tabindex="-1"
  class="mt-3 w-full rounded-xl bg-emerald-700 px-5 py-4 text-2xl font-bold text-white hover:bg-emerald-800 disabled:opacity-50"
  disabled={!puedeAbrirCobro(venta) || enviando}
  onclick={onCobrar}
>
  Cobrar (Espacio)
</button>

<div class="mt-3 flex flex-wrap items-center gap-2">
  <button
    type="button"
    data-testid="btn-rapido-sena"
    tabindex="-1"
    class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
    disabled={enviando}
    onclick={() => onSenaEnvase('agregar_sena')}
  >
    + Seña
  </button>
  <button
    type="button"
    data-testid="btn-rapido-envase"
    tabindex="-1"
    class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
    disabled={enviando}
    onclick={() => onSenaEnvase('agregar_envase')}
  >
    + Envase
  </button>
  <button
    type="button"
    data-testid="btn-devolver-sena-envase"
    tabindex="-1"
    class="rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-sm font-semibold text-amber-900 hover:bg-amber-100 disabled:opacity-60"
    disabled={enviando}
    onclick={() => onSenaEnvase('devolver')}
  >
    Devolver seña/envase
  </button>
</div>

<!-- Corrección C2 de PC-3 (ADR 0028): entradas táctiles a W (sin cliente previo), Alt+W y Alt+T. -->
<div class="mt-3 flex flex-wrap items-center gap-2">
  {#if fiadoHabilitado && !venta?.cliente}
    <button
      type="button"
      data-testid="boton-asignar-cliente"
      tabindex="-1"
      class="min-h-11 rounded-lg border border-slate-300 bg-white px-4 py-2 text-base font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
      disabled={enviando}
      onclick={onAsignarCliente}
    >
      Asignar cliente ({teclaCliente})
    </button>
  {/if}
  {#if fiadoHabilitado}
    <button
      type="button"
      data-testid="boton-cobro-cc"
      tabindex="-1"
      class="min-h-11 rounded-lg border border-slate-300 bg-white px-4 py-2 text-base font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
      disabled={enviando}
      onclick={onCobroCC}
    >
      Cobro de cuenta ({teclaCobroCC})
    </button>
  {/if}
  <button
    type="button"
    data-testid="boton-consultar-ventas"
    tabindex="-1"
    class="min-h-11 rounded-lg border border-slate-300 bg-white px-4 py-2 text-base font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
    disabled={enviando}
    onclick={onConsultarVentas}
  >
    Consultar ventas ({teclaConsultarVentas})
  </button>
</div>

<p class="mt-3 text-center text-sm text-slate-500">
  ↑ ↓ seleccionar línea · Supr borrar unidad · N* multiplicar · E recargo · D descuento · Espacio cobrar · C factura · F11 cancelar · Alt+T ventas · G cajón · Esc limpiar
</p>
