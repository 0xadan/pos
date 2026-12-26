<script lang="ts">
  // «¿Conviene?» de la ficha de oferta (lámina P-Oferta; RF-85 b, RN-25, CP-58; T-PC5-01, T-CERO-05). Muestra solo lo que
  // calcula el backend (`/simular` o la evaluación guardada): sin datos o con un 400, el texto de ayuda.
  import { formatearPantalla } from '../../lib/dinero'
  import type { EvaluacionOferta, Ritmo, TipoOferta } from '../../lib/ofertasApi'
  import { filasSimulador, textoCantidadCorta } from '../../lib/ofertasVista'
  import Aviso from '../base/Aviso.svelte'
  import Panel from '../base/Panel.svelte'

  interface Props {
    evaluacion: EvaluacionOferta | null
    tipo: TipoOferta
    ritmo?: Ritmo | null
    pesable?: boolean
    /** Lo que se viene vendiendo por día con la oferta (milésimas); null si todavía no se vendió. */
    vendePorDia?: number | null
    sinProductos?: boolean
  }
  let { evaluacion, tipo, ritmo = null, pesable = false, vendePorDia = null, sinProductos = true }: Props = $props()

  const corta = (m: number): string => textoCantidadCorta(m, pesable)
  const necesita = $derived(ritmo?.necesitaPorDia ?? null)

  const bajoPiso = $derived(evaluacion !== null && !evaluacion.cumplePiso)
  const sim = $derived(evaluacion === null ? null : filasSimulador(evaluacion, tipo))
  const valor = (i: number): string => sim?.filas[i]?.valor ?? '—'
  /** La oferta no baja el precio: lo que se gana es igual a lo que se ganaba sin ella. */
  const sinBaja = $derived(evaluacion !== null && (evaluacion.precioOfertaCentavos >= evaluacion.precioNormalCentavos || evaluacion.margenCentavos === evaluacion.margenSinOfertaCentavos))
  const porCada = $derived(tipo === 'PRECIO' ? (pesable ? ' por kilo' : ' por unidad') : tipo === 'COMBO' ? ' por combo' : tipo === 'CANTIDAD' ? ' por lote' : '')
  /** «1,9»: cuántas veces más hay que vender para ganar lo mismo (el backend da las ventas extra cada 100). */
  const veces = $derived.by(() => {
    const x = evaluacion?.ventasExtraCada100 ?? null
    if (x === null || x <= 0) return null
    const d = Math.round((100 + x) / 10)
    return d % 10 === 0 ? String(d / 10) : `${Math.floor(d / 10)},${d % 10}`
  })

  const FILA = 'flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-2.5 text-control last:border-b-0'
</script>

<Panel titulo="¿Conviene?" class="shrink-0" testid="simulador">
  {#if evaluacion === null}
    <p class="m-0 text-control text-tinta-suave" data-testid="sim-vacio">{sinProductos ? 'Agregá un producto y un precio para ver cuánto ganás.' : 'Poné el precio para ver cuánto ganás.'}</p>
  {:else}
    <div class="rounded-control border border-linea px-3 py-2" data-testid="sim-margen" data-bajo-piso={bajoPiso ? 'true' : 'false'}>
      <div class="text-detalle font-bold text-tinta-suave">Ganás con la oferta</div>
      <div class="num text-precio font-black tracking-[-0.03em] ">{formatearPantalla(evaluacion.margenCentavos)}{porCada}</div>
    </div>
    <dl class="m-0 overflow-hidden rounded-control border border-linea">
      {#if !sinBaja}
        <div class={FILA}><dt>Ganás sin la oferta</dt><dd class="num m-0 font-bold" data-testid="sim-margen-sin-oferta">{valor(3)}{porCada}</dd></div>
      {/if}
      {#if veces !== null}
        <div class={FILA}><dt>Para ganar lo mismo tenés que vender</dt><dd class="num m-0 font-bold" data-testid="sim-ventas-extra">{veces} veces más</dd></div>
      {/if}
      <div class={FILA}><dt>Venías vendiendo</dt><dd class="num m-0 font-bold" data-testid="sim-ritmo">{ritmo === null ? '—' : `${corta(ritmo.vendiaPorDia)}${pesable ? '' : ' u.'} por día`}</dd></div>
    </dl>
    {#if bajoPiso}
      <Aviso tipo="error" titulo="No conviene." texto={necesita === null ? 'Queda menos que tu margen mínimo.' : `Tendrías que vender ${corta(necesita)} por día.`} testid="sim-alerta" />
    {:else if sinBaja}
      <Aviso tipo="atencion" titulo="Esta oferta no baja el precio." testid="sim-sin-baja" />
    {:else if necesita !== null && vendePorDia !== null && vendePorDia < necesita}
      <Aviso tipo="atencion" titulo="Hoy no conviene: vendés {corta(vendePorDia)} por día y necesitás {textoCantidadCorta(necesita)}." testid="sim-ritmo-aviso" />
    {:else if necesita !== null && vendePorDia === null}
      <Aviso tipo="info" texto="Para ganar lo mismo necesitás vender {corta(necesita)} por día." testid="sim-ritmo-aviso" />
    {/if}
  {/if}
</Panel>
