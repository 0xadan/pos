<script lang="ts">
  import type { PagoParcialCobro } from '../lib/cobro'
  // Espera de la transferencia (RF-08, RN-03, CP-06, RF-77), dibujada como el cobro del lienzo (T-DIS-05,
  // tanda 5). Solo vista: el cajero elige la candidata con el mouse o con ↑/↓ + Enter; nunca se elige sola.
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
  import { botonesEspera, estadoVisualEspera, pieEspera, textoBotonEspera } from '../lib/estadoVisualEspera'
  import EstadoEspera from './cobro/EstadoEspera.svelte'
  import MarcoEspera from './cobro/MarcoEspera.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'

  let {
    cobro,
    restoCentavos = 0,
    totalCentavos = 0,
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
    /** Total del ticket y pagos ya aprobados: la tarjeta del total de la franja verde. */
    totalCentavos?: number
    pagados?: readonly PagoParcialCobro[]
    cuenta?: CuentaCobro | null
    enviando: boolean
    error?: string | null
    onAccion: (b: BotonQR) => void
    onConfirmar: (pagoId: number) => void
    /** Después de «Elegir otro medio» (volver): abre el cobro de nuevo. */
    onOtroMedio?: () => void
  } = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  let ahora = $state(Date.now())
  let elegidaId = $state<number | null>(null)

  const botones = $derived(botonesDe(cobro))
  const final = $derived(botones.includes('volver'))
  const tarjetas = $derived(cobro.candidatas.map(tarjetaDeCandidata))
  const elegida = $derived(candidataElegida(tarjetas.map((t) => t.id), elegidaId))
  const visual = $derived(estadoVisualEspera(cobro, ahora, { alias: cuenta?.alias, cvu: cuenta?.cvu }))
  const reparto = $derived(botonesEspera(cobro, botones))
  const terminada = $derived(ventanaTerminada(cobro, ahora))

  // Sin el «Buscando la transferencia…» de antes: el título ya lo dice (lienzo).
  const mensaje = $derived.by(() => {
    if (cobro.limitado || cobro.sinConexion || cobro.revisarPago) return mensajeEspera(cobro, ahora)
    if (terminada) {
      return tarjetas.length > 0
        ? 'La ventana de búsqueda terminó. Elegí la transferencia o cargala a mano.'
        : 'La ventana de búsqueda terminó. Podés revisar ahora, cancelar o cargarla a mano.'
    }
    return mensajeEspera(cobro, ahora) || (tarjetas.length > 0 ? 'Elegí la transferencia del cliente.' : '')
  })

  function accion(b: BotonQR): void {
    onAccion(b)
    if (b === 'volver') onOtroMedio?.()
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
    dialogo?.focus()
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoEspera
  medio="transferencia"
  idTitulo="titulo-espera-transf"
  testid="esperando-transferencia"
  bind:dialogo
  {enviando}
  subtitulo="Transferencia con Mercado Pago"
  monto={formatearPantalla(cobro.montoCentavos)}
  montoCentavos={cobro.montoCentavos}
  {totalCentavos}
  {pagados}
  {restoCentavos}
  idMonto="transf-monto"
  resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
  estadoPie={pieEspera(botones)}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
>
  <EstadoEspera
    {visual}
    idDestacado="transf-cuenta"
    {mensaje}
    idMensaje="transf-mensaje"
    {error}
    lista={tarjetas.length > 0 ? lista : undefined}
    botones={reparto.principales.map((b) => ({ id: b, texto: textoBotonEspera(cobro, b) }))}
    secundario={reparto.secundario ? { id: reparto.secundario, texto: textoBotonEspera(cobro, reparto.secundario) } : null}
    {enviando}
    onBoton={(id) => accion(id as BotonQR)}
    linea={cobro.ventanaHasta && !final ? ventana : undefined}
  />
</MarcoEspera>

{#snippet ventana()}
  <span data-testid="transf-ventana">Buscamos hasta {horaVentana(cobro.ventanaHasta ?? '')}</span>
{/snippet}

{#snippet lista()}
  <ul class="w-full max-w-[34em] space-y-[0.5em] text-left" aria-label="Transferencias encontradas">
    {#each tarjetas as t (t.id)}
      <li
        class="flex items-center justify-between gap-[0.75em] rounded-[0.75em] border-2 px-[1em] py-[0.625em] {t.id === elegida
          ? 'border-exito-texto bg-exito-fondo'
          : 'border-borde bg-white'}"
        aria-current={t.id === elegida ? 'true' : undefined}
        data-testid="transf-tarjeta"
      >
        <div>
          <p class="text-[1.375em] font-extrabold tabular-nums text-tinta" data-testid="transf-tarjeta-monto">{t.monto}</p>
          <p class="text-[0.875em] text-tinta-2">
            <span data-testid="transf-tarjeta-hora">{t.hora}</span> · COELSA
            <span class="font-mono" data-testid="transf-tarjeta-coelsa">{t.coelsa}</span> · Operación
            <span class="font-mono" data-testid="transf-tarjeta-operacion">{t.operacion}</span>
          </p>
        </div>
        <button
          type="button"
          tabindex="-1"
          class="h-[3em] rounded-[0.625em] bg-cobrar px-[1.25em] text-[1em] font-semibold text-white hover:bg-cobrar-oscuro disabled:opacity-60"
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
  <p class="text-[0.875em] text-tinta-2">{tarjetas.length > 1 ? 'Elegí con ↑ ↓ y Enter, o tocá Confirmar.' : 'Enter o tocá Confirmar.'}</p>
{/snippet}
