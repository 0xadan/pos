<script lang="ts">
  // Espera del pago con tarjeta en Mercado Pago Point (RF-53, RN-14, CP-22).
  // Solo vista: los botones salen del estado del intento. T-PC2-06.
  import { onMount } from 'svelte'
  import { botonesDe, formatoCuenta, mensajeEspera, segundosRestantes, type BotonQR, type CobroQR } from '../lib/cobroQR'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { estadoVisualEspera } from '../lib/estadoVisualEspera'
  import EstadoEspera from './cobro/EstadoEspera.svelte'
  import MarcoCobro from './cobro/MarcoCobro.svelte'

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
  const visual = $derived(estadoVisualEspera(cobro, ahora))

  const mensaje = $derived(mensajeEspera(cobro, ahora))

  onMount(() => {
    dialogo?.focus()
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<MarcoCobro
  titulo="Cobro con tarjeta"
  idTitulo="titulo-espera-point"
  tamano="max-w-[40em]"
  testid="esperando-point"
  bind:dialogo
  cerrarDeshabilitado={enviando}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
>
  <EstadoEspera
    {visual}
    monto={formatearPantalla(cobro.montoCentavos)}
    idMonto="point-monto"
    resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
    texto={final
      ? ''
      : cobro.cancelacionPendiente
        ? 'Confirmando la cancelación con Mercado Pago…'
        : 'Que el cliente apoye o inserte la tarjeta en la terminal.'}
    {mensaje}
    idMensaje="point-mensaje"
    {error}
    botones={botones.map((b) => ({ id: b, texto: TEXTOS[b] }))}
    {enviando}
    onBoton={(id) => onAccion(id as BotonQR)}
  >
    {#snippet detalle()}
      {#if cuenta?.terminalId || cobro.cuotas > 0}
        <p class="text-[1em] text-tinta-2" data-testid="point-detalle">
          {#if cuenta?.terminalId}Terminal <span class="font-semibold text-tinta">{cuenta.terminalId}</span>{/if}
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
        <p class="text-[1.75em] font-bold tabular-nums text-info-texto" data-testid="point-cuenta-regresiva">
          {formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}
        </p>
      {/if}
    {/snippet}
  </EstadoEspera>
</MarcoCobro>
