<script lang="ts">
  import type { PagoParcialCobro, MedioPago } from '../lib/cobro'
  // Espera del pago con QR (RF-08, CP-36, RF-77), lámina K-Espera-QR. Solo vista: los botones salen del estado del
  // intento. Terminada sin pago, elegir otro medio cierra la espera y vuelve al cobro.
  import { onMount } from 'svelte'
  import { botonesDe, formatoCuenta, mensajeEspera, segundosRestantes, type BotonQR, type CobroQR } from '../lib/cobroQR'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { botonesEspera, estadoVisualEspera, textoBotonEspera, tituloBanda } from '../lib/estadoVisualEspera'
  import { etiquetaMedio } from '../lib/resumenMixto'
  import EstadoEspera from './cobro/EstadoEspera.svelte'
  import MarcoEspera from './cobro/MarcoEspera.svelte'
  import MediosEspera from './cobro/MediosEspera.svelte'

  let {
    cobro,
    restoCentavos = 0,
    pagados = [],
    cuentas = [],
    enviando,
    error = null,
    onAccion,
    onOtroMedio,
  }: {
    cobro: CobroQR
    restoCentavos?: number
    /** Total del ticket (la franja muestra lo que se cobra en este pago). */
    totalCentavos?: number
    /** Pagos ya aprobados de este ticket. */
    pagados?: readonly PagoParcialCobro[]
    /** Las cuentas de cobro, para nombrar la del intento. */
    cuentas?: CuentaCobro[]
    enviando: boolean
    error?: string | null
    onAccion: (b: BotonQR) => void
    /** Después de «Elegir otro medio» (volver): abre el cobro de nuevo. */
    onOtroMedio?: (medio: MedioPago) => void
  } = $props()

  let ahora = $state(Date.now())

  const botones = $derived(botonesDe(cobro))
  const final = $derived(botones.includes('volver'))
  const visual = $derived(estadoVisualEspera(cobro, ahora))
  const reparto = $derived(botonesEspera(botones))
  const pagado = $derived(
    pagados.filter((p) => p.pasadoManual !== true).map((p) => `${etiquetaMedio(p.medio)} ${formatearPantalla(p.montoCentavos)}`).join(' · '),
  )
  const comoBoton = (b: BotonQR) => ({ id: b, texto: textoBotonEspera(cobro, b) })
  const mensaje = $derived(mensajeEspera(cobro, ahora))
  const cuenta = $derived(cuentas.find((c) => c.id === cobro.cuentaCobroId)?.nombre ?? '')

  function otroMedio(medio: MedioPago): void {
    onAccion('volver')
    onOtroMedio?.(medio)
  }

  onMount(() => {
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<MarcoEspera
  subtitulo="QR"
  idTitulo="titulo-espera-qr"
  testid="esperando-qr"
  {enviando}
  {final}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
  banda={tituloBanda(cobro)}
  detalleBanda={cuenta ? [cuenta] : []}
  monto={formatearPantalla(cobro.montoCentavos)}
  idMonto="qr-monto"
  resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
  {pagado}
  falta={formatearPantalla(cobro.montoCentavos + restoCentavos)}
  botonesPie={reparto.pie.map(comoBoton)}
  onBoton={(id) => onAccion(id as BotonQR)}
>
  {#if final}<MediosEspera medio="qr" {enviando} onElegir={otroMedio} />{/if}
  <EstadoEspera
    {visual}
    iconoMedio="qr"
    deTiempo={cobro.limitado && !cobro.sinConexion}
    {mensaje}
    idMensaje="qr-mensaje"
    {error}
    mensajeRedundante={cobro.estado === 'Vencido'}
    botones={reparto.cuerpo.map(comoBoton)}
    {enviando}
    onBoton={(id) => onAccion(id as BotonQR)}
    linea={final ? undefined : vence}
  />
  {#if !final}
    <p class="m-0 text-detalle text-tinta-suave">
      Mientras espera no se puede cambiar de medio ni sumar productos. Si el cliente se arrepiente, «Cancelar el cobro» deja el ticket como estaba.
    </p>
  {/if}
</MarcoEspera>

{#snippet vence()}
  <span data-testid="espera-vence">Vence en <span class="tabular-nums" data-testid="qr-cuenta-regresiva">{formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}</span></span>
{/snippet}
