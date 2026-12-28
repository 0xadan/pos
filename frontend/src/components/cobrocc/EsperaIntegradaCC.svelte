<script lang="ts">
  // La espera de un cobro de deuda con QR (láminas 0131-2 y 0131-5; T-NUE-124): la misma de una venta, adentro de la ventana
  // del cobro de cuenta. Terminada sin cobrar, el motivo y cuánto sigue debiendo. Solo vista; el pie lo pone ModalCobroCC.
  import { onMount } from 'svelte'
  import { cierreSinCobro, cobroCCAbierto, comoCobroCaja, botonesCobroCC, notaEsperaCC, visualCobroCC, type CobroIntegradoCC } from '../../lib/cobroIntegradoCC'
  import { formatoCuenta, mensajeEspera, segundosRestantes, type BotonQR } from '../../lib/cobroQR'
  import { formatearPantalla } from '../../lib/dinero'
  import { botonesEspera, textoBotonEspera, tituloBanda } from '../../lib/estadoVisualEspera'
  import Aviso from '../base/Aviso.svelte'
  import BandaEspera from '../cobro/BandaEspera.svelte'
  import EstadoEspera from '../cobro/EstadoEspera.svelte'

  interface Props {
    cobro: CobroIntegradoCC
    /** Nombre de la cuenta que recibe. */
    cuenta: string
    enviando: boolean
    error?: string | null
    onAccion: (b: BotonQR) => void
  }
  const { cobro, cuenta, enviando, error = null, onAccion }: Props = $props()

  let ahora = $state(Date.now())
  const abierto = $derived(cobroCCAbierto(cobro))
  const caja = $derived(comoCobroCaja(cobro))
  const cierre = $derived(cierreSinCobro(cobro))
  const enCuenta = $derived(cuenta === '' ? [] : [cuenta])

  onMount(() => {
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<div class="flex min-w-0 flex-col gap-3" data-testid="cc-cobro-integrado" data-estado={cobro.estado}>
  <BandaEspera
    banda={abierto ? `Esperando el pago de ${cobro.clienteNombre}` : tituloBanda({ ...caja, estado: 'Vencido' })}
    detalle={abierto ? [['QR', ...enCuenta].join(' · ')] : enCuenta}
    monto={formatearPantalla(cobro.montoCentavos)}
    idMonto="cc-integrado-monto"
  />
  {#if abierto}
    <EstadoEspera
      visual={visualCobroCC(cobro, ahora)}
      iconoMedio="qr"
      deTiempo={cobro.limitado && !cobro.sinConexion}
      mensaje={mensajeEspera(caja, ahora)}
      idMensaje="cc-integrado-mensaje"
      {error}
      botones={botonesEspera(botonesCobroCC(cobro)).cuerpo.map((b) => ({ id: b, texto: textoBotonEspera(caja, b) }))}
      {enviando}
      onBoton={(id) => onAccion(id as BotonQR)}
      linea={vence}
    />
    {#if notaEsperaCC(cobro)}<p class="m-0 text-detalle text-tinta-suave tabular-nums">{notaEsperaCC(cobro)}</p>{/if}
  {:else}
    <Aviso tipo="error" rol="alert" titulo={cierre.titulo} texto={cierre.texto} testid="cc-integrado-cierre" />
    {#if error}<Aviso tipo="error" rol="alert" titulo={error} />{/if}
  {/if}
</div>

{#snippet vence()}
  <span>Vence en <span class="tabular-nums" data-testid="cc-integrado-vence">{formatoCuenta(segundosRestantes(cobro.venceEn, ahora))}</span></span>
{/snippet}
