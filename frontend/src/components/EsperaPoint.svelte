<script lang="ts">
  import type { PagoParcialCobro, MedioPago } from '../lib/cobro'
  // Espera del pago con tarjeta en Mercado Pago Point (RF-53, RN-14, CP-22), láminas K-Espera-Point y 0127-1. Solo vista: los
  // botones salen del estado del intento. Terminada sin pago, elegir otro medio vuelve al cobro.
  import { onMount } from 'svelte'
  import { botonesDe, formatoCuenta, mensajeEspera, segundosRestantes, textoCuotasPoint, type BotonQR, type CobroQR } from '../lib/cobroQR'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { botonesEspera, estadoVisualEspera, textoBotonEspera, tituloBanda } from '../lib/estadoVisualEspera'
  import { etiquetaMedio } from '../lib/resumenMixto'
  import Icono from './base/Icono.svelte'
  import EstadoEspera from './cobro/EstadoEspera.svelte'
  import MarcoEspera from './cobro/MarcoEspera.svelte'
  import MediosEspera from './cobro/MediosEspera.svelte'
  // El espacio antes de un bloque se pierde al compilar: va como expresión.
  const ESPACIO = ' '

  let {
    cobro,
    restoCentavos = 0,
    anotado = '',
    pagados = [],
    cuenta = null,
    cuentas = [],
    enviando,
    error = null,
    onAccion,
    onOtroMedio,
  }: {
    cobro: CobroQR
    /** Lo que falta cobrar después de este tramo (cobro mixto). */
    restoCentavos?: number
    /** Los otros pagos ya cargados en el cobro. */
    anotado?: string
    /** Total del ticket (la franja muestra lo que se cobra en este pago). */
    totalCentavos?: number
    /** Pagos ya aprobados de este ticket. */
    pagados?: readonly PagoParcialCobro[]
    cuenta?: CuentaCobro | null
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
  const terminal = $derived((cuenta ?? cuentas.find((c) => c.id === cobro.cuentaCobroId))?.nombre ?? '')
  // Con recargo, la franja muestra de dónde sale lo que se le pide al cliente.
  const detalleBanda = $derived(
    cobro.recargoCentavos > 0
      ? [
          `${restoCentavos > 0 || pagado ? 'Este pago' : 'Ticket'} ${formatearPantalla(cobro.montoCentavos - cobro.recargoCentavos)}`,
          `+ recargo ${formatearPantalla(cobro.recargoCentavos)}`,
        ]
      : [],
  )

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
  subtitulo="Tarjeta con el Point"
  idTitulo="titulo-espera-point"
  testid="esperando-point"
  {enviando}
  {final}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
  banda={tituloBanda(cobro)}
  {detalleBanda}
  monto={formatearPantalla(cobro.montoCentavos)}
  idMonto="point-monto"
  {anotado}
  resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
  {pagado}
  falta={formatearPantalla(cobro.montoCentavos - cobro.recargoCentavos + restoCentavos)}
  botonesPie={reparto.pie.map(comoBoton)}
  onBoton={(id) => onAccion(id as BotonQR)}
>
  {#if final}<MediosEspera medio="tarjeta" {enviando} onElegir={otroMedio} />{/if}
  {#if !final && cobro.cuotas > 0}
    <!-- En grande: la terminal puede dejar elegir otra cantidad (con 1 cuota no va fijada; con más, si la tarjeta no la admite). -->
    <div class="flex shrink-0 flex-wrap items-center gap-x-3 rounded-bloque border-2 border-azul px-4 py-2" data-testid="point-cuotas">
      <Icono nombre="tarjeta" tamano={26} class="text-azul" />
      <span class="text-control font-bold">En la terminal</span>
      <span class="ml-auto text-cifra leading-[1.1] font-black tracking-[-0.02em]">{textoCuotasPoint(cobro.cuotas)}</span>
    </div>
  {/if}
  <EstadoEspera
    {visual}
    iconoMedio="tarjeta"
    deTiempo={cobro.limitado && !cobro.sinConexion}
    {mensaje}
    idMensaje="point-mensaje"
    mensajeRedundante={cobro.estado === 'Vencido' || cobro.estado === 'Rechazado'}
    {error}
    detalle={!final && terminal ? detalle : undefined}
    botones={reparto.cuerpo.map(comoBoton)}
    {enviando}
    onBoton={(id) => onAccion(id as BotonQR)}
    linea={final ? undefined : vence}
  />
</MarcoEspera>

{#snippet detalle()}
  <span data-testid="point-detalle">{terminal}.</span>{ESPACIO}
{/snippet}

{#snippet vence()}
  <span data-testid="espera-vence">Vence en <span class="tabular-nums" data-testid="point-cuenta-regresiva">{formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}</span></span>
{/snippet}
