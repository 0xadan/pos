<script lang="ts">
  // Espera del pago con QR (RF-08, CP-36, RF-77). Solo vista: los botones salen
  // del estado del intento. T-PC2-03.
  import { onMount } from 'svelte'
  import { botonesDe, formatoCuenta, mensajeEspera, segundosRestantes, type BotonQR, type CobroQR } from '../lib/cobroQR'
  import { formatearPantalla } from '../lib/dinero'

  let {
    cobro,
    restoCentavos = 0,
    enviando,
    error = null,
    onAccion,
  }: { cobro: CobroQR; restoCentavos?: number; enviando: boolean; error?: string | null; onAccion: (b: BotonQR) => void } = $props()

  const TEXTOS: Record<BotonQR, string> = {
    cancelar: 'Cancelar cobro (Esc)',
    verificar: 'Verificar ahora',
    manual: 'Pasar a Manual',
    otro: 'Generar otro QR',
    volver: 'Volver (Esc)',
  }

  let dialogo: HTMLDivElement | undefined = $state()
  let ahora = $state(Date.now())

  const botones = $derived(botonesDe(cobro))
  const final = $derived(botones.includes('volver'))
  const titulo = $derived(
    cobro.estado === 'Vencido' ? 'El QR venció' : cobro.estado === 'Rechazado' ? 'Cobro rechazado' : 'Esperando el pago',
  )

  const mensaje = $derived(mensajeEspera(cobro, ahora))

  onMount(() => {
    dialogo?.focus()
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    bind:this={dialogo}
    class="w-full max-w-lg rounded-xl bg-white p-6 text-center shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-espera-qr"
    tabindex="-1"
    data-testid="esperando-qr"
  >
    <h2 id="titulo-espera-qr" class="text-2xl font-bold text-slate-900">{titulo}</h2>
    <p class="mt-3 text-5xl font-extrabold text-slate-900" data-testid="qr-monto">{formatearPantalla(cobro.montoCentavos)}</p>
    {#if restoCentavos > 0}
      <p class="mt-1 text-base font-medium text-slate-600" data-testid="espera-resto">Después falta cobrar {formatearPantalla(restoCentavos)}</p>
    {/if}
    {#if !final}
      <p class="mt-2 text-lg text-slate-600">Que el cliente escanee el QR de la caja.</p>
      <p class="mt-2 text-3xl font-bold text-emerald-800" data-testid="qr-cuenta-regresiva">
        {formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}
      </p>
    {/if}
    <p class="mt-2 min-h-6 font-medium text-amber-800" role="status" data-testid="qr-mensaje">
      {mensaje}
    </p>
    {#if error && error !== mensaje}
      <p class="mt-2 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}
    <div class="mt-5 flex flex-wrap justify-center gap-3">
      {#each botones as b (b)}
        <button
          type="button"
          tabindex="-1"
          class="rounded-lg border border-slate-300 px-4 py-3 text-lg font-semibold text-slate-800 hover:bg-slate-100 disabled:opacity-60"
          disabled={enviando}
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => onAccion(b)}
        >
          {TEXTOS[b]}
        </button>
      {/each}
    </div>
  </div>
</div>
