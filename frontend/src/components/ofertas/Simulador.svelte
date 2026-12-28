<script lang="ts">
  // «¿Conviene?» de la ficha de oferta (lámina P-Oferta; RF-85 b, RN-25, CP-58; T-PC5-01, T-CERO-05). Muestra solo lo que
  // calcula el backend (`/simular` o la evaluación guardada): sin datos o con un 400, el texto de ayuda.
  import type { EvaluacionOferta, Ritmo, TipoOferta } from '../../lib/ofertasApi'
  import { textoCantidadCorta } from '../../lib/ofertasVista'
  import { gananciaVisible } from '../../lib/precioProducto'
  import Aviso from '../base/Aviso.svelte'
  import Panel from '../base/Panel.svelte'

  interface Props {
    evaluacion: EvaluacionOferta | null
    tipo: TipoOferta
    ritmo?: Ritmo | null
    pesable?: boolean
    /** Lo que se viene vendiendo por día con la oferta (milésimas); null si todavía no se vendió. */
    vendePorDia?: number | null
    /** Lo que falta completar para poder calcular («el título», «la fecha «Hasta»»). */
    falta?: string[]
    /** Con todo completo, lo que contestó el servidor si no pudo calcular. */
    errorSimular?: string | null
    calculando?: boolean
    /** Oferta terminada: queda lo que dio, sin consejos sobre si conviene (U-061). */
    terminada?: boolean
  }
  let { evaluacion, tipo, ritmo = null, pesable = false, vendePorDia = null, falta = [], errorSimular = null, calculando = false, terminada = false }: Props = $props()

  const enLista = (x: string[]): string => (x.length < 2 ? x.join('') : `${x.slice(0, -1).join(', ')} y ${x[x.length - 1]}`)
  const sinDatos = $derived(
    falta.length > 0 ? `Para ver cuánto ganás, completá ${enLista(falta)}.` : (errorSimular ?? (calculando ? 'Calculando…' : 'No hay datos para calcular.')),
  )

  const corta = (m: number): string => textoCantidadCorta(m, pesable)
  const necesita = $derived(ritmo?.necesitaPorDia ?? null)

  const bajoPiso = $derived(evaluacion !== null && !evaluacion.cumplePiso)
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
    <p class="m-0 text-control text-tinta-suave" data-testid="sim-vacio">{sinDatos}</p>
  {:else}
    <div class="rounded-control border border-linea px-3 py-2" data-testid="sim-margen" data-bajo-piso={bajoPiso ? 'true' : 'false'}>
      <div class="text-detalle font-bold text-tinta-suave">{gananciaVisible(evaluacion.margenCentavos).verbo} con la oferta</div>
      <div class="num text-precio font-black tracking-[-0.03em] ">{gananciaVisible(evaluacion.margenCentavos).importe}{porCada}</div>
    </div>
    <dl class="m-0 overflow-hidden rounded-control border border-linea">
      {#if !sinBaja}
        <div class={FILA}><dt>{gananciaVisible(evaluacion.margenSinOfertaCentavos).verbo} sin la oferta</dt><dd class="num m-0 font-bold" data-testid="sim-margen-sin-oferta">{gananciaVisible(evaluacion.margenSinOfertaCentavos).importe}{porCada}</dd></div>
      {/if}
      {#if veces !== null}
        <div class={FILA}><dt>Para ganar lo mismo tenés que vender</dt><dd class="num m-0 font-bold" data-testid="sim-ventas-extra">{veces} veces más</dd></div>
      {/if}
      <div class={FILA}><dt>Venías vendiendo</dt><dd class="num m-0 font-bold" data-testid="sim-ritmo">{ritmo === null ? '—' : `${corta(ritmo.vendiaPorDia)}${pesable ? '' : ' u.'} por día`}</dd></div>
    </dl>
    {#if terminada}
      <!-- Ya no hay nada que decidir. -->
    {:else if bajoPiso}
      <!-- El aviso de la izquierda ya dice lo del margen mínimo: acá, cuánto más habría que vender. -->
      <Aviso tipo="error" titulo="No conviene." texto={veces !== null ? `Tendrías que vender ${veces} veces más para ganar lo mismo.` : necesita !== null ? `Tendrías que vender ${corta(necesita)} por día.` : 'Queda menos que tu margen mínimo.'} testid="sim-alerta" />
    {:else if sinBaja}
      <Aviso tipo="atencion" titulo="Esta oferta no baja el precio." testid="sim-sin-baja" />
    {:else if necesita !== null && vendePorDia !== null && vendePorDia < necesita}
      <Aviso tipo="atencion" titulo="Hoy no conviene: vendés {corta(vendePorDia)} por día y necesitás {textoCantidadCorta(necesita)}." testid="sim-ritmo-aviso" />
    {:else if necesita !== null && vendePorDia === null}
      <Aviso tipo="info" texto="Para ganar lo mismo necesitás vender {corta(necesita)} por día." testid="sim-ritmo-aviso" />
    {/if}
  {/if}
</Panel>
