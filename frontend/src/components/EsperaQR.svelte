<script lang="ts">
  // Espera del pago con QR (RF-08, CP-36, RF-77). Solo vista: los botones salen
  // del estado del intento. T-PC2-03.
  import { onMount } from 'svelte'
  import { botonesDe, formatoCuenta, mensajeEspera, segundosRestantes, type BotonQR, type CobroQR } from '../lib/cobroQR'
  import { formatearPantalla } from '../lib/dinero'
  import { estadoVisualEspera } from '../lib/estadoVisualEspera'
  import EstadoEspera from './cobro/EstadoEspera.svelte'
  import MarcoCobro from './cobro/MarcoCobro.svelte'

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
  const visual = $derived(estadoVisualEspera(cobro, ahora))

  const mensaje = $derived(mensajeEspera(cobro, ahora))

  onMount(() => {
    dialogo?.focus()
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<MarcoCobro
  titulo="Cobro con QR"
  idTitulo="titulo-espera-qr"
  tamano="max-w-[40em]"
  testid="esperando-qr"
  bind:dialogo
  cerrarDeshabilitado={enviando}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
>
    <EstadoEspera
      {visual}
      monto={formatearPantalla(cobro.montoCentavos)}
      idMonto="qr-monto"
      resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
      texto={final ? '' : 'Que el cliente escanee el QR de la caja.'}
      {mensaje}
      idMensaje="qr-mensaje"
      {error}
      botones={botones.map((b) => ({ id: b, texto: TEXTOS[b] }))}
      {enviando}
      onBoton={(id) => onAccion(id as BotonQR)}
    >
      {#snippet detalle()}
        {#if !final}
          <p class="text-[1.75em] font-bold tabular-nums text-exito-texto" data-testid="qr-cuenta-regresiva">
            {formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}
          </p>
        {/if}
      {/snippet}
    </EstadoEspera>
</MarcoCobro>
