<script lang="ts">
  // Espera del pago con tarjeta en Mercado Pago Point (RF-53, RN-14, CP-22).
  // Solo vista: los botones salen del estado del intento. T-PC2-06.
  import { onMount } from 'svelte'
  import { botonesDe, formatoCuenta, mensajeEspera, segundosRestantes, type BotonQR, type CobroQR } from '../lib/cobroQR'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'

  let {
    cobro,
    restoCentavos = 0,
    cuenta = null,
    enviando,
    error = null,
    onAccion,
  }: {
    cobro: CobroQR
    /** Lo que falta cobrar después de este tramo (cobro mixto). */
    restoCentavos?: number
    cuenta?: CuentaCobro | null
    enviando: boolean
    error?: string | null
    onAccion: (b: BotonQR) => void
  } = $props()

  const TEXTOS: Record<BotonQR, string> = {
    cancelar: 'Cancelar cobro (Esc)',
    verificar: 'Verificar ahora',
    manual: 'Pasar a Manual',
    otro: 'Reintentar en terminal',
    volver: 'Volver (Esc)',
  }

  let dialogo: HTMLDivElement | undefined = $state()
  let ahora = $state(Date.now())

  const botones = $derived(botonesDe(cobro))
  const final = $derived(botones.includes('volver'))
  const titulo = $derived(
    cobro.estado === 'Vencido'
      ? 'El cobro venció'
      : cobro.estado === 'Rechazado'
        ? 'Cobro rechazado en terminal'
        : cobro.cancelacionPendiente
          ? 'Cancelando en la terminal'
          : 'Esperando la terminal Point',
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
    aria-labelledby="titulo-espera-point"
    tabindex="-1"
    data-testid="esperando-point"
  >
    <h2 id="titulo-espera-point" class="text-2xl font-bold text-slate-900">{titulo}</h2>
    <p class="mt-3 text-5xl font-extrabold text-slate-900" data-testid="point-monto">{formatearPantalla(cobro.montoCentavos)}</p>
    {#if restoCentavos > 0}
      <p class="mt-1 text-base font-medium text-slate-600" data-testid="espera-resto">Después falta cobrar {formatearPantalla(restoCentavos)}</p>
    {/if}
    {#if cuenta?.terminalId || cobro.cuotas > 0}
      <p class="mt-2 text-base text-slate-700" data-testid="point-detalle">
        {#if cuenta?.terminalId}Terminal <span class="font-semibold">{cuenta.terminalId}</span>{/if}
        {#if cuenta?.terminalId && cobro.cuotas > 0} · {/if}
        {#if cobro.cuotas > 0}
          {cobro.cuotas === 1 ? '1 cuota' : `${cobro.cuotas} cuotas`}
          {#if cobro.recargoCentavos > 0}
            (incluye {formatearPantalla(cobro.recargoCentavos)} de recargo)
          {/if}
        {/if}
      </p>
    {/if}
    {#if !final}
      <p class="mt-2 text-lg text-slate-600">
        {cobro.cancelacionPendiente
          ? 'Confirmando la cancelación con Mercado Pago…'
          : 'Que el cliente apoye o inserte la tarjeta en la terminal.'}
      </p>
      <p class="mt-2 text-3xl font-bold text-indigo-800" data-testid="point-cuenta-regresiva">
        {formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}
      </p>
    {/if}
    <p class="mt-2 min-h-6 font-medium text-amber-800" role="status" data-testid="point-mensaje">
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
