<script lang="ts">
  // Paso «elegir medio» del cobro: solo presentación, las acciones vienen por callbacks.
  interface Props {
    enviando: boolean
    fiadoEnabled: boolean
    cliente: { nombre: string } | null
    nTransferencia: number
    nQr: number
    nTarjeta: number
    onEfectivo: () => void
    onTransferencia: () => void
    onQr: () => void
    onTarjeta: () => void
    onFiado: () => void
    onCancelar: () => void
  }
  const { enviando, fiadoEnabled, cliente, nTransferencia, nQr, nTarjeta, onEfectivo, onTransferencia, onQr, onTarjeta, onFiado, onCancelar }: Props = $props()
</script>

<div class="mt-4 space-y-3" data-testid="cobro-selector">
  <p class="text-base text-slate-600">Elegí el medio de pago:</p>
  <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
    <button
      type="button"
      data-testid="medio-efectivo"
      tabindex="-1"
      disabled={enviando}
      onclick={onEfectivo}
      class="flex items-center justify-between rounded-lg border-2 border-slate-900 bg-slate-900 px-4 py-3 text-left text-lg font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
    >
      <span>1 · Efectivo</span>
      <span class="rounded bg-slate-700 px-2 py-0.5 text-sm font-mono">1</span>
    </button>

    <button
      type="button"
      data-testid="medio-transferencia"
      tabindex="-1"
      disabled={nTransferencia === 0 || enviando}
      onclick={onTransferencia}
      class="flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {nTransferencia > 0
        ? 'border-sky-700 bg-sky-50 text-sky-950 hover:bg-sky-100'
        : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-60"
    >
      <span>2 · Transferencia</span>
      {#if nTransferencia > 0}
        <span class="rounded bg-sky-200 px-2 py-0.5 text-sm font-mono text-sky-900">2</span>
      {:else}
        <span class="text-xs">Sin cuenta</span>
      {/if}
    </button>

    <button
      type="button"
      data-testid="medio-qr"
      tabindex="-1"
      disabled={nQr === 0 || enviando}
      onclick={onQr}
      class="flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {nQr > 0
        ? 'border-emerald-700 bg-emerald-50 text-emerald-950 hover:bg-emerald-100'
        : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-60"
    >
      <span>3 · QR</span>
      {#if nQr > 0}
        <span class="rounded bg-emerald-200 px-2 py-0.5 text-sm font-mono text-emerald-900">3</span>
      {:else}
        <span class="text-xs">Sin cuenta</span>
      {/if}
    </button>

    <button
      type="button"
      data-testid="medio-tarjeta"
      tabindex="-1"
      disabled={nTarjeta === 0 || enviando}
      onclick={onTarjeta}
      class="flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {nTarjeta > 0
        ? 'border-indigo-700 bg-indigo-50 text-indigo-950 hover:bg-indigo-100'
        : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-60"
    >
      <span>4 · Tarjeta</span>
      {#if nTarjeta > 0}
        <span class="rounded bg-indigo-200 px-2 py-0.5 text-sm font-mono text-indigo-900">4</span>
      {:else}
        <span class="text-xs">Sin cuenta</span>
      {/if}
    </button>

    <button
      type="button"
      data-testid="medio-fiado"
      tabindex="-1"
      disabled={!fiadoEnabled || enviando}
      onclick={onFiado}
      class="sm:col-span-2 flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {fiadoEnabled
        ? 'border-amber-600 bg-amber-50 text-amber-950 hover:bg-amber-100'
        : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-50"
    >
      <span>
        5 · Fiado
        {#if !fiadoEnabled}
          <span class="ml-2 text-sm font-normal">(Deshabilitado)</span>
        {:else if cliente}
          <span class="ml-2 text-sm font-normal text-amber-800">— {cliente.nombre}</span>
        {:else}
          <span class="ml-2 text-sm font-normal text-slate-500">(Sin cliente asignado)</span>
        {/if}
      </span>
      <span class="rounded bg-amber-200/70 px-2 py-0.5 text-sm font-mono text-amber-900">5</span>
    </button>
  </div>
</div>

<div class="mt-6 flex justify-end">
  <button
    type="button"
    class="rounded-lg px-4 py-2.5 text-lg text-slate-700 hover:bg-slate-100 disabled:opacity-60"
    tabindex="-1"
    disabled={enviando}
    onclick={onCancelar}
  >
    Cancelar (Esc)
  </button>
</div>
