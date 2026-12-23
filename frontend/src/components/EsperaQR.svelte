<script lang="ts">
  import type { PagoParcialCobro } from '../lib/cobro'
  // Espera del pago con QR (RF-08, CP-36, RF-77), dibujada como el cobro del lienzo (T-DIS-05, tanda 5).
  // Solo vista: los botones salen del estado del intento; «Elegir otro medio» cierra la espera y vuelve al cobro.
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
    cuentas = [],
    enviando,
    error = null,
    onAccion,
    onOtroMedio,
  }: {
    cobro: CobroQR
    restoCentavos?: number
    /** Total del ticket y pagos ya aprobados: la tarjeta del total de la franja verde. */
    totalCentavos?: number
    pagados?: readonly PagoParcialCobro[]
    /** Las cuentas de cobro: la del intento se ve marcada (chips bloqueados, como el lienzo). */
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
  const cuentasQR = $derived(cuentasParaMedio(cuentas, 'QR'))
  const conCuentas = $derived(!final && !cobro.sinConexion && cuentasQR.some((c) => c.id === cobro.cuentaCobroId))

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
  medio="qr"
  idTitulo="titulo-espera-qr"
  testid="esperando-qr"
  bind:dialogo
  {enviando}
  subtitulo="QR de Mercado Pago"
  monto={formatearPantalla(cobro.montoCentavos)}
  montoCentavos={cobro.montoCentavos}
  {totalCentavos}
  {pagados}
  {restoCentavos}
  idMonto="qr-monto"
  resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
  estadoPie={pieEspera(botones)}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
>
  {#snippet cabecera()}
    {#if conCuentas}
      <CampoCuentaCobro
        id="espera-cuenta-qr"
        titulo="Cuenta que cobra"
        cuentas={cuentasQR}
        cuentaId={cobro.cuentaCobroId}
        elegida={null}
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
    idMensaje="qr-mensaje"
    {error}
    mensajeRedundante={cobro.estado === 'Vencido'}
    botones={reparto.principales.map((b) => ({ id: b, texto: textoBotonEspera(cobro, b) }))}
    secundario={reparto.secundario ? { id: reparto.secundario, texto: textoBotonEspera(cobro, reparto.secundario) } : null}
    {enviando}
    onBoton={(id) => accion(id as BotonQR)}
    linea={final ? undefined : vence}
  />
</MarcoEspera>

{#snippet vence()}
  <span data-testid="espera-vence">Vence en <span class="tabular-nums" data-testid="qr-cuenta-regresiva">{formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}</span></span>
{/snippet}
