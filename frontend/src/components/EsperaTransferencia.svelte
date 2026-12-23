<script lang="ts">
  import type { PagoParcialCobro, MedioPago } from '../lib/cobro'
  // Espera de la transferencia (RF-08, RN-03, CP-06, RF-77), lámina K-Espera-transferencia. Solo vista: el cajero
  // elige la candidata con el mouse o con ↑/↓ y confirma con el botón o con Enter; nunca se elige sola entre varias.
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
  import { botonesEspera, estadoVisualEspera, textoBotonEspera, tituloBanda } from '../lib/estadoVisualEspera'
  import { etiquetaMedio } from '../lib/resumenMixto'
  import Boton from './base/Boton.svelte'
  import EstadoEspera from './cobro/EstadoEspera.svelte'
  import MarcoEspera from './cobro/MarcoEspera.svelte'
  import MediosEspera from './cobro/MediosEspera.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'

  let {
    cobro,
    restoCentavos = 0,
    pagados = [],
    cuenta = null,
    enviando,
    error = null,
    onAccion,
    onConfirmar,
    onOtroMedio,
  }: {
    cobro: CobroQR
    /** Lo que falta cobrar después de este tramo (cobro mixto). */
    restoCentavos?: number
    /** Total del ticket (la franja muestra lo que se cobra en este pago). */
    totalCentavos?: number
    /** Pagos ya aprobados de este ticket. */
    pagados?: readonly PagoParcialCobro[]
    cuenta?: CuentaCobro | null
    enviando: boolean
    error?: string | null
    onAccion: (b: BotonQR) => void
    onConfirmar: (pagoId: number) => void
    /** Después de «Elegir otro medio» (volver): abre el cobro de nuevo. */
    onOtroMedio?: (medio: MedioPago) => void
  } = $props()

  let ahora = $state(Date.now())
  let elegidaId = $state<number | null>(null)

  const botones = $derived(botonesDe(cobro))
  const final = $derived(botones.includes('volver'))
  const tarjetas = $derived(cobro.candidatas.map(tarjetaDeCandidata))
  const elegida = $derived(candidataElegida(tarjetas.map((t) => t.id), elegidaId))
  const visual = $derived(estadoVisualEspera(cobro, ahora, { alias: cuenta?.alias, cvu: cuenta?.cvu }))
  const reparto = $derived(botonesEspera(botones))
  const pagado = $derived(
    pagados.filter((p) => p.pasadoManual !== true).map((p) => `${etiquetaMedio(p.medio)} ${formatearPantalla(p.montoCentavos)}`).join(' · '),
  )
  const comoBoton = (b: BotonQR) => ({ id: b, texto: textoBotonEspera(cobro, b) })
  const terminada = $derived(ventanaTerminada(cobro, ahora))

  // Con transferencias encontradas y solo la ventana vencida no hay problema que avisar: lo dice el mensaje.
  const soloVentana = $derived(!cobro.sinConexion && !cobro.limitado && !cobro.revisarPago)
  const vista = $derived(tarjetas.length > 0 && soloVentana ? { ...visual, tono: 'espera' as const } : visual)
  const encabezado = $derived({
    titulo: `Encontramos ${tarjetas.length} ${tarjetas.length === 1 ? 'transferencia' : 'transferencias'} de ${formatearPantalla(cobro.montoCentavos)}`,
    texto: tarjetas.length === 1 ? 'Confirmá que es la de este cliente.' : 'Elegí cuál es la de este cliente. Nunca se elige sola.',
  })
  const destino = $derived(cuenta?.alias || cuenta?.cvu || cuenta?.nombre || '')

  const mensaje = $derived.by(() => {
    if (cobro.limitado || cobro.sinConexion || cobro.revisarPago) return mensajeEspera(cobro, ahora)
    if (terminada) {
      return tarjetas.length > 0
        ? 'La ventana de búsqueda terminó. Elegí la transferencia o cargala a mano.'
        : 'La ventana de búsqueda terminó. Podés revisar ahora, cancelar o cargarla a mano.'
    }
    return mensajeEspera(cobro, ahora)
  })

  function otroMedio(medio: MedioPago): void {
    onAccion('volver')
    onOtroMedio?.(medio)
  }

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
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoEspera
  subtitulo="Transferencia"
  idTitulo="titulo-espera-transf"
  testid="esperando-transferencia"
  {enviando}
  {final}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
  banda={tituloBanda(cobro)}
  detalleBanda={destino ? [destino] : []}
  monto={formatearPantalla(cobro.montoCentavos)}
  idMonto="transf-monto"
  resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
  {pagado}
  falta={formatearPantalla(cobro.montoCentavos + restoCentavos)}
  botonesPie={reparto.pie.map(comoBoton)}
  onBoton={(id) => onAccion(id as BotonQR)}
  principal={!final && tarjetas.length > 0 ? confirmar : undefined}
>
  {#if final}<MediosEspera medio="transferencia" {enviando} onElegir={otroMedio} />{/if}
  <EstadoEspera
    visual={vista}
    iconoMedio="transferencia"
    deTiempo={soloVentana ? terminada : cobro.limitado && !cobro.sinConexion}
    idDestacado="transf-cuenta"
    {mensaje}
    idMensaje="transf-mensaje"
    {error}
    lista={tarjetas.length > 0 ? lista : undefined}
    {encabezado}
    botones={reparto.cuerpo.map(comoBoton)}
    {enviando}
    onBoton={(id) => onAccion(id as BotonQR)}
    linea={cobro.ventanaHasta && !final ? ventana : undefined}
  />
</MarcoEspera>

{#snippet ventana()}
  <span data-testid="transf-ventana">Buscamos hasta las {horaVentana(cobro.ventanaHasta ?? '')}</span>
{/snippet}

{#snippet lista()}
  <div class="shrink-0 overflow-hidden rounded-control border border-linea" role="radiogroup" aria-label="Transferencias encontradas">
    {#each tarjetas as t (t.id)}
      {@const si = t.id === elegida}
      <button
        type="button"
        role="radio"
        aria-checked={si}
        aria-label="Transferencia de {t.monto} a las {t.hora}, operación {t.operacion}"
        tabindex="-1"
        disabled={enviando}
        data-testid="transf-tarjeta"
        class="flex min-h-11.5 w-full cursor-pointer items-center gap-3 border-0 border-b border-linea-renglon px-3 py-1 text-left last:border-b-0 disabled:cursor-default {si
          ? 'bg-azul-claro shadow-[inset_0.25rem_0_0_var(--color-azul)]'
          : 'bg-superficie enabled:hover:bg-azul-muy-claro'}"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => (elegidaId = t.id)}
      >
        <span aria-hidden="true" class="size-4 shrink-0 rounded-full {si ? 'border-[0.3125rem] border-azul' : 'border-[1.5px] border-borde-control'}"></span>
        <b class="w-27.5 shrink-0 text-panel tabular-nums" data-testid="transf-tarjeta-monto">{t.monto}</b>
        <span class="min-w-0 flex-1 text-control text-tinta-suave tabular-nums">
          <span data-testid="transf-tarjeta-hora">{t.hora}</span> · operación <span data-testid="transf-tarjeta-operacion">{t.operacion}</span>
          · COELSA <span data-testid="transf-tarjeta-coelsa">{t.coelsa}</span>
        </span>
      </button>
    {/each}
  </div>
{/snippet}

{#snippet confirmar()}
  <Boton
    variante="principal"
    tamano="grande"
    class="w-62.5"
    sinFoco
    disabled={enviando || elegida === null}
    onclick={() => elegida !== null && onConfirmar(elegida)}>Confirmar esta transferencia</Boton
  >
{/snippet}
