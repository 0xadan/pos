<script lang="ts">
  // Espera de la transferencia (RF-08, RN-03, CP-06, RF-77). Solo vista: el cajero
  // elige la candidata con el mouse o con ↑/↓ + Enter; nunca se elige sola. T-PC2-05.
  import { onMount } from 'svelte'
  import {
    botonesDe,
    horaVentana,
    mensajeEspera,
    candidataElegida,
    teclaEspera,
    tarjetaDeCandidata,
    ventanaTerminada,
    type BotonQR,
    type CobroQR,
  } from '../lib/cobroQR'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { esDeRafaga } from '../teclado/lectorDom'

  let {
    cobro,
    restoCentavos = 0,
    cuenta = null,
    enviando,
    error = null,
    onAccion,
    onConfirmar,
  }: {
    cobro: CobroQR
    /** Lo que falta cobrar después de este tramo (cobro mixto). */
    restoCentavos?: number
    cuenta?: CuentaCobro | null
    enviando: boolean
    error?: string | null
    onAccion: (b: BotonQR) => void
    onConfirmar: (pagoId: number) => void
  } = $props()

  const TEXTOS: Partial<Record<BotonQR, string>> = {
    cancelar: 'Cancelar cobro (Esc)',
    verificar: 'Revisar ahora',
    manual: 'Pasar a Manual',
  }

  let dialogo: HTMLDivElement | undefined = $state()
  let ahora = $state(Date.now())
  let elegidaId = $state<number | null>(null)

  const botones = $derived(botonesDe(cobro))
  const tarjetas = $derived(cobro.candidatas.map(tarjetaDeCandidata))
  const elegida = $derived(candidataElegida(tarjetas.map((t) => t.id), elegidaId))
  const terminada = $derived(ventanaTerminada(cobro, ahora))

  const mensaje = $derived.by(() => {
    if (cobro.limitado || cobro.sinConexion || cobro.revisarPago) return mensajeEspera(cobro, ahora)
    if (terminada) {
      return tarjetas.length > 0
        ? 'La ventana de búsqueda terminó. Elegí la transferencia o pasá a Manual.'
        : 'La ventana de búsqueda terminó. Podés revisar ahora, cancelar o pasar a Manual.'
    }
    return mensajeEspera(cobro, ahora) || (tarjetas.length > 0 ? 'Elegí la transferencia del cliente.' : 'Buscando la transferencia…')
  })

  function alTeclear(ev: KeyboardEvent): void {
    const a = teclaEspera(
      { key: ev.key, repeat: ev.repeat, alt: ev.altKey, ctrl: ev.ctrlKey, meta: ev.metaKey, rafaga: esDeRafaga(ev), enviando },
      tarjetas.map((t) => t.id),
      elegida,
    )
    if (a.tipo === 'nada') return
    ev.preventDefault()
    if (a.tipo === 'elegir') elegidaId = a.id
    else onConfirmar(a.id)
  }

  onMount(() => {
    dialogo?.focus()
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<svelte:window onkeydown={alTeclear} />

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    bind:this={dialogo}
    class="w-full max-w-xl rounded-xl bg-white p-6 text-center shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-espera-transf"
    tabindex="-1"
    data-testid="esperando-transferencia"
  >
    <h2 id="titulo-espera-transf" class="text-2xl font-bold text-slate-900">Esperando la transferencia</h2>
    <p class="mt-3 text-5xl font-extrabold text-slate-900" data-testid="transf-monto">{formatearPantalla(cobro.montoCentavos)}</p>
    {#if restoCentavos > 0}
      <p class="mt-1 text-base font-medium text-slate-600" data-testid="espera-resto">Después falta cobrar {formatearPantalla(restoCentavos)}</p>
    {/if}
    {#if cuenta?.alias || cuenta?.cvu}
      <p class="mt-2 text-lg text-slate-700">
        Que transfiera a <span class="font-bold" data-testid="transf-cuenta">{cuenta.alias ?? cuenta.cvu}</span>
      </p>
    {/if}
    {#if cobro.ventanaHasta}
      <p class="mt-1 text-base text-slate-600" data-testid="transf-ventana">Buscamos hasta {horaVentana(cobro.ventanaHasta)}</p>
    {/if}
    <p class="mt-2 min-h-6 font-medium text-amber-800" role="status" data-testid="transf-mensaje">{mensaje}</p>

    {#if tarjetas.length > 0}
      <ul class="mt-3 space-y-2 text-left" aria-label="Transferencias encontradas">
        {#each tarjetas as t (t.id)}
          <li
            class="flex items-center justify-between gap-3 rounded-lg border-2 px-4 py-3 {t.id === elegida
              ? 'border-emerald-600 bg-emerald-50'
              : 'border-slate-200'}"
            aria-current={t.id === elegida ? 'true' : undefined}
            data-testid="transf-tarjeta"
          >
            <div>
              <p class="text-2xl font-extrabold text-slate-900" data-testid="transf-tarjeta-monto">{t.monto}</p>
              <p class="text-sm text-slate-700">
                <span data-testid="transf-tarjeta-hora">{t.hora}</span> · COELSA
                <span class="font-mono" data-testid="transf-tarjeta-coelsa">{t.coelsa}</span> · Operación
                <span class="font-mono" data-testid="transf-tarjeta-operacion">{t.operacion}</span>
              </p>
            </div>
            <button
              type="button"
              tabindex="-1"
              class="rounded-lg bg-emerald-700 px-5 py-3 text-lg font-semibold text-white hover:bg-emerald-800 disabled:opacity-60"
              disabled={enviando}
              aria-label="Confirmar transferencia de {t.monto} a las {t.hora}"
              onmousedown={(ev) => ev.preventDefault()}
              onclick={() => onConfirmar(t.id)}
            >
              Confirmar
            </button>
          </li>
        {/each}
      </ul>
      {#if tarjetas.length > 1}
        <p class="mt-2 text-sm text-slate-500">Elegí con ↑ ↓ y Enter, o tocá Confirmar.</p>
      {:else}
        <p class="mt-2 text-sm text-slate-500">Enter o tocá Confirmar.</p>
      {/if}
    {/if}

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
