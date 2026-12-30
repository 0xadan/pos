<script lang="ts">
  import type { PagoParcialCobro, MedioPago } from '../lib/cobro'
  // Espera de la transferencia (RF-08, RN-03, CP-06, RF-77), lámina K-Espera-transferencia. Solo vista: el cajero
  // elige la candidata con el mouse o con ↑/↓ y confirma con el botón o con Enter; nunca se elige sola entre varias.
  import { onMount } from 'svelte'
  import {
    botonesDe,
    horaVentana,
    mensajeEspera,
    puedeAtenderAOtro,
    candidataElegida,
    diaHoraCandidata,
    teclaEspera,
    tarjetaDeCandidata,
    ventanaTerminada,
    type BotonQR,
    type CobroQR,
  } from '../lib/cobroQR'
  import type { CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla, miles } from '../lib/dinero'
  import { botonesEspera, estadoVisualEspera, textoBotonEspera, tituloBanda } from '../lib/estadoVisualEspera'
  import { etiquetaMedio } from '../lib/resumenMixto'
  import Boton from './base/Boton.svelte'
  import Icono from './base/Icono.svelte'
  import Tecla from './base/Tecla.svelte'
  import EstadoEspera from './cobro/EstadoEspera.svelte'
  import MarcoEspera from './cobro/MarcoEspera.svelte'
  import MediosEspera from './cobro/MediosEspera.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'

  let {
    cobro,
    restoCentavos = 0,
    anotado = '',
    pagados = [],
    cuenta = null,
    enviando,
    tapada = false,
    error = null,
    onAccion,
    onConfirmar,
    onOtroMedio,
    onAtenderAOtro,
    teclaAtender = 'F3',
    avisa = false,
  }: {
    cobro: CobroQR
    /** Lo que falta cobrar después de este tramo (cobro mixto). */
    restoCentavos?: number
    /** Los otros pagos ya cargados en el cobro. */
    anotado?: string
    /** Total del ticket (la franja muestra lo que se cobra en este pago). */
    /** Pagos ya aprobados de este ticket. */
    pagados?: readonly PagoParcialCobro[]
    cuenta?: CuentaCobro | null
    enviando: boolean
    /** Hay otra ventana encima: las teclas de la espera no actúan. */
    tapada?: boolean
    error?: string | null
    onAccion: (b: BotonQR) => void
    onConfirmar: (pagoId: number) => void
    /** Después de «Elegir otro medio» (volver): abre el cobro de nuevo. */
    onOtroMedio?: (medio: MedioPago) => void
    /** «Atender a otro mientras llega» (RF-08, propuesta 0128): se ofrece solo si está y todavía no apareció ninguna. */
    onAtenderAOtro?: () => void
    teclaAtender?: string
    /** La cuenta tiene «Ver cobros»: la caja avisa cuando llega. */
    avisa?: boolean
  } = $props()

  let ahora = $state(Date.now())
  let elegidaId = $state<number | null>(null)

  const botones = $derived(botonesDe(cobro))
  const final = $derived(botones.includes('volver'))
  const tarjetas = $derived(cobro.candidatas.map(tarjetaDeCandidata))
  const elegida = $derived(candidataElegida(tarjetas.map((t) => t.id), elegidaId))
  // Las del mismo monto que ya cerraron otra venta se ven en la lista, sin poder elegirlas (T-NUE-16).
  const usadas = $derived(cobro.usadas ?? [])
  const filas = $derived(
    [
      ...cobro.candidatas.map((c) => ({ t: tarjetaDeCandidata(c), creado: c.creado, nombre: c.nombrePagador ?? '', facturada: c.facturada === true, usada: null as string | null })),
      ...usadas.map((u) => ({
        t: tarjetaDeCandidata(u),
        creado: u.creado,
        nombre: '',
        facturada: false,
        usada: u.ventaNumeroTicket === null ? 'Ya usada en un cobro de cuenta' : `Ya usada en la venta ${miles(u.ventaNumeroTicket)}`,
      })),
    ].sort((a, b) => Date.parse(b.creado) - Date.parse(a.creado)),
  )
  const visual = $derived(estadoVisualEspera(cobro, ahora, { alias: cuenta?.alias, cvu: cuenta?.cvu }))
  const reparto = $derived(botonesEspera(botones))
  const pagado = $derived(
    pagados.filter((p) => p.pasadoManual !== true).map((p) => `${etiquetaMedio(p.medio)} ${formatearPantalla(p.montoCentavos)}`).join(' · '),
  )
  const comoBoton = (b: BotonQR) => ({ id: b, texto: textoBotonEspera(cobro, b) })
  const terminada = $derived(ventanaTerminada(cobro, ahora))

  // Con transferencias encontradas y solo la ventana vencida no hay problema que avisar: lo dice el mensaje.
  const soloVentana = $derived(!cobro.sinConexion && !cobro.limitado && !cobro.revisarPago)
  // «No apareció»: el aviso ya lo dice todo; no se repite el mensaje ni hay «Buscamos hasta».
  const noAparecio = $derived(!final && terminada && soloVentana && tarjetas.length === 0)
  const vista = $derived(tarjetas.length > 0 && soloVentana ? { ...visual, tono: 'espera' as const } : visual)
  const encabezado = $derived({
    titulo: `Encontramos ${tarjetas.length} ${tarjetas.length === 1 ? 'transferencia' : 'transferencias'} de ${formatearPantalla(cobro.montoCentavos)}`,
    texto: tarjetas.length === 1 ? 'Confirmá que es la de este cliente.' : 'Elegí cuál es la de este cliente. Nunca se elige sola.',
  })
  const ofreceAtender = $derived(onAtenderAOtro !== undefined && puedeAtenderAOtro(cobro, restoCentavos, pagados))
  const destino = $derived(cuenta?.alias || cuenta?.cvu || cuenta?.nombre || '')

  const mensaje = $derived.by(() => {
    if (cobro.limitado || cobro.sinConexion || cobro.revisarPago) return mensajeEspera(cobro, ahora)
    if (terminada) {
      return tarjetas.length > 0
        ? 'Dejamos de buscar. Elegí la transferencia o cargala a mano.'
        : 'No apareció. Podés revisar ahora, cancelar o cargarla a mano.'
    }
    return mensajeEspera(cobro, ahora)
  })

  function otroMedio(medio: MedioPago): void {
    onAccion('volver')
    onOtroMedio?.(medio)
  }

  function alTeclear(ev: KeyboardEvent): void {
    const a = teclaEspera(
      { key: ev.key, repeat: ev.repeat, alt: ev.altKey, ctrl: ev.ctrlKey, meta: ev.metaKey, rafaga: esDeRafaga(ev), enviando: enviando || tapada },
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
  idTitulo="titulo-espera-transf"
  testid="esperando-transferencia"
  {enviando}
  {final}
  onCerrar={() => onAccion(final ? 'volver' : 'cancelar')}
  banda={tituloBanda(cobro)}
  detalleBanda={visual.destacado ? (cuenta?.nombre ? [cuenta.nombre] : []) : destino ? [destino] : []}
  monto={formatearPantalla(cobro.montoCentavos)}
  idMonto="transf-monto"
  {anotado}
  resto={restoCentavos > 0 ? formatearPantalla(restoCentavos) : ''}
  {pagado}
  falta={formatearPantalla(cobro.montoCentavos + restoCentavos)}
  botonesPie={reparto.pie.map(comoBoton)}
  onBoton={(id) => onAccion(id as BotonQR)}
  principal={!final && tarjetas.length > 0 ? confirmar : ofreceAtender ? atender : undefined}
>
  {#if final}<MediosEspera medio="transferencia" {enviando} onElegir={otroMedio} />{/if}
  <EstadoEspera
    visual={vista}
    iconoMedio="transferencia"
    deTiempo={soloVentana ? terminada : cobro.limitado && !cobro.sinConexion}
    idDestacado="transf-cuenta"
    {mensaje}
    idMensaje="transf-mensaje"
    mensajeRedundante={noAparecio}
    {error}
    lista={filas.length > 0 ? lista : undefined}
    {encabezado}
    botones={reparto.cuerpo.map(comoBoton)}
    accionesAbajo
    {enviando}
    onBoton={(id) => onAccion(id as BotonQR)}
    linea={cobro.ventanaHasta && !final && !noAparecio ? ventana : undefined}
  />
  <!-- Lo que hace lo dice el botón; acá solo lo que agrega: el aviso. -->
  {#if ofreceAtender && avisa}
    <p class="m-0 text-detalle text-tinta-suave" data-testid="transf-atender-nota">
      Si atendés a otro, te avisamos cuando llegue la transferencia.
    </p>
  {/if}
</MarcoEspera>

{#snippet ventana()}
  <span data-testid="transf-ventana">Buscamos hasta las {horaVentana(cobro.ventanaHasta ?? '')}</span>
{/snippet}

<!-- El final del código que el cliente ve en su comprobante (ADR 0002): distingue dos transferencias iguales. -->
{#snippet terminaEn(fin: string)}
  <!-- eslint-disable-next-line svelte/no-useless-mustaches -- como texto, el espacio se pierde al compilar -->
  {#if fin}{' · '}<span class="whitespace-nowrap">termina en <b class="text-tinta" data-testid="transf-tarjeta-coelsa">{fin}</b></span>{/if}
{/snippet}

{#snippet lista()}
  <div class="shrink-0 overflow-hidden rounded-control border border-linea" role="radiogroup" aria-label="Transferencias encontradas">
    {#each filas as f (f.t.id)}
      {@const t = f.t}
      {@const si = t.id === elegida}
      {#if f.usada !== null}
        <div
          class="flex min-h-11.5 w-full items-center gap-3 border-b border-linea-renglon bg-superficie px-3 py-1 text-tinta-suave last:border-b-0"
          data-testid="transf-usada"
        >
          <span aria-hidden="true" class="size-4 shrink-0"></span>
          <b class="w-27.5 shrink-0 text-panel text-tinta tabular-nums">{t.monto}</b>
          <span class="min-w-0 flex-1 text-control tabular-nums">{diaHoraCandidata(f.creado)} · operación {t.operacion}{@render terminaEn(t.coelsa)}</span>
          <span class="flex shrink-0 items-center justify-end gap-1.5 text-control font-bold text-atencion"><Icono nombre="atencion" tamano={15} />{f.usada}</span>
        </div>
      {:else}
      <button
        type="button"
        role="radio"
        aria-checked={si}
        aria-label="Transferencia de {t.monto}{f.nombre ? ` de ${f.nombre}` : ''} a las {t.hora}, operación {t.operacion}{t.coelsa ? `, termina en ${t.coelsa}` : ''}{f.facturada ? ', ya facturada' : ''}"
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
          <!-- eslint-disable-next-line svelte/no-useless-mustaches -- como texto, el espacio se pierde al compilar -->
          {#if f.nombre}<b class="text-tinta" data-testid="transf-tarjeta-nombre">{f.nombre}</b>{' · '}{/if}<span data-testid="transf-tarjeta-hora">{diaHoraCandidata(f.creado)}</span> · operación <span data-testid="transf-tarjeta-operacion">{t.operacion}</span>{@render terminaEn(t.coelsa)}
        </span>
        {#if f.facturada}
          <span class="flex shrink-0 items-center gap-1 text-control font-bold text-listo" data-testid="transf-ya-facturada"><Icono nombre="listo" tamano={15} />Ya facturada</span>
        {/if}
      </button>
      {/if}
    {/each}
  </div>
{/snippet}

<!-- La tecla se ve siempre: en esta ventana es la única salida que deja atender a otro. -->
{#snippet atender()}
  <Boton
    tamano="grande"
    class="px-3! text-control! font-semibold!"
    icono="reloj"
    sinFoco
    disabled={enviando}
    data-testid="transf-atender-otro"
    onclick={() => onAtenderAOtro?.()}>Atender a otro mientras llega <span class="con-teclas inline-flex"><Tecla tecla={teclaAtender} /></span></Boton
  >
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
