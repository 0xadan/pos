<script lang="ts">
  import type { PagoParcialCobro } from '../lib/cobro'
  // Espera del pago con tarjeta en Mercado Pago Point (RF-53, RN-14, CP-22), dibujada como el cobro del
  // lienzo (T-DIS-05, tanda 5). Solo vista: los botones salen del estado del intento; «Elegir otro medio»
  // cierra la espera y vuelve al cobro.
  import { onMount } from 'svelte'
  import { botonesDe, formatoCuenta, mensajeEspera, segundosRestantes, type BotonQR, type CobroQR } from '../lib/cobroQR'
  import { cuentasParaMedio } from '../lib/cobro'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { botonesEspera, estadoVisualEspera, pieEspera, textoBotonEspera } from '../lib/estadoVisualEspera'
  import CampoCuentaCobro from './cobro/CampoCuentaCobro.svelte'
  import EstadoEspera from './cobro/EstadoEspera.svelte'
  import MarcoEspera from './cobro/MarcoEspera.svelte'

  let {
    cobro,
    restoCentavos = 0,
    totalCentavos = 0,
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
    /** Total del ticket y pagos ya aprobados: la tarjeta del total de la franja verde. */
    totalCentavos?: number
    pagados?: readonly PagoParcialCobro[]
    cuenta?: CuentaCobro | null
    /** Las cuentas de cobro: la terminal del intento se ve marcada (chips bloqueados, como el lienzo). */
    cuentas?: CuentaCobro[]
    enviando: boolean
    error?: string | null
    onAccion: (b: BotonQR) => void
    /** Después de «Elegir otro medio» (volver): abre el cobro de nuevo. */
    onOtroMedio?: () => void
  } = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  let ahora = $state(Date.now())

  const botones = $derived(botonesDe(cobro))
  const final = $derived(botones.includes('volver'))
  const visual = $derived(estadoVisualEspera(cobro, ahora))
  const reparto = $derived(botonesEspera(cobro, botones))
  const mensaje = $derived(mensajeEspera(cobro, ahora))
  const terminales = $derived(cuentasParaMedio(cuentas, 'TARJETA'))
  const conCuentas = $derived(!final && !cobro.sinConexion && terminales.some((c) => c.id === cobro.cuentaCobroId))

  function accion(b: BotonQR): void {
    onAccion(b)
    if (b === 'volver') onOtroMedio?.()
  }

  onMount(() => {
    dialogo?.focus()
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<MarcoEspera
  medio="tarjeta"
  idTitulo="titulo-espera-point"
  testid="esperando-point"
  bind:dialogo
  {enviando}
  subtitulo="Tarjeta con Mercado Pago Point"
  monto={formatearPantalla(cobro.montoCentavos)}
  montoCentavos={cobro.montoCentavos}
  {totalCentavos}
  {pagados}
  {restoCentavos}
  idMonto="point-monto"
  resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
  estadoPie={pieEspera(botones)}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
>
  {#snippet cabecera()}
    {#if conCuentas}
      <CampoCuentaCobro
        id="espera-cuenta-point"
        titulo="Terminal"
        cuentas={terminales}
        cuentaId={cobro.cuentaCobroId}
        elegida={null}
        conTerminal
        sinDetalle
        enviando
        bloqueado
        onElegir={() => {}}
      />
    {/if}
  {/snippet}
  <EstadoEspera
    {visual}
    {mensaje}
    idMensaje="point-mensaje"
    mensajeRedundante={cobro.estado === 'Vencido' || cobro.estado === 'Rechazado'}
    {error}
    detalle={!final && (cuenta?.terminalId || cobro.cuotas > 0) ? detalle : undefined}
    botones={reparto.principales.map((b) => ({ id: b, texto: textoBotonEspera(cobro, b) }))}
    secundario={reparto.secundario ? { id: reparto.secundario, texto: textoBotonEspera(cobro, reparto.secundario) } : null}
    {enviando}
    onBoton={(id) => accion(id as BotonQR)}
    linea={final ? undefined : vence}
  />
</MarcoEspera>

{#snippet detalle()}
  <p class="text-[0.875em] text-tinta-2" data-testid="point-detalle">
    {#if cuenta?.terminalId}Terminal <span class="font-semibold text-tinta">{cuenta.terminalId}</span>{/if}
    {#if cuenta?.terminalId && cobro.cuotas > 0} · {/if}
    {#if cobro.cuotas > 0}
      {cobro.cuotas === 1 ? '1 cuota' : `${cobro.cuotas} cuotas`}
      {#if cobro.recargoCentavos > 0}
        (incluye {formatearPantalla(cobro.recargoCentavos)} de recargo)
      {/if}
    {/if}
  </p>
{/snippet}

{#snippet vence()}
  <span data-testid="espera-vence">Vence en <span class="tabular-nums" data-testid="point-cuenta-regresiva">{formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}</span></span>
{/snippet}
