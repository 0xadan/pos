<script lang="ts">
  // «¿Conviene?» de la ficha de oferta (lámina P-Oferta; RF-85 b, RN-25, CP-58; T-PC5-01, T-CERO-05). Muestra solo lo que
  // calcula el backend (`/simular` o la evaluación guardada): sin datos o con un 400, el texto de ayuda.
  import type { EvaluacionOferta, Ritmo, TipoOferta } from '../../lib/ofertasApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { rotuloEscalon, textoCantidadCorta, textoVeces } from '../../lib/ofertasVista'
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
    /** Escalera: por qué no hay nada que mostrar («completá un escalón»), en lugar de la evaluación. */
    motivo?: string | null
    /** Escalera con ventas: lo que ganó, lo que habría ganado sin ella y cuánto se vende por día. */
    vendido?: { ganadoCentavos: number; sinOfertaCentavos: number; porDia: number } | null
  }
  let { motivo = null, vendido = null, evaluacion, tipo, ritmo = null, pesable = false, vendePorDia = null, falta = [], errorSimular = null, calculando = false, terminada = false }: Props = $props()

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

  const escalones = $derived(tipo === 'ESCALERA' ? (evaluacion?.escalones ?? []) : [])
  /** El escalón que hay que arreglar: el más barato de los que no llegan. */
  const malo = $derived(escalones.filter((e) => !e.cumplePiso).at(-1) ?? null)
  const barato = $derived(escalones.at(-1) ?? null)
  const vecesDeMalo = $derived(malo === null || malo.vecesDecimas === null ? null : textoVeces(malo.vecesDecimas))

  const FILA = 'flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-2.5 text-control last:border-b-0'
</script>

<Panel titulo="¿Conviene?" class="shrink-0" testid="simulador">
  {#if motivo !== null}
    <p class="m-0 text-control text-tinta-suave" data-testid="sim-vacio">{motivo}</p>
  {:else if evaluacion === null || (tipo === 'ESCALERA' && barato === null)}
    <p class="m-0 text-control text-tinta-suave" data-testid="sim-vacio">{sinDatos}</p>
  {:else if tipo === 'ESCALERA' && barato !== null}
    {@const base = evaluacion.margenSinOfertaCentavos}
    <div class="rounded-control border border-linea px-3 py-2" data-testid="sim-margen" data-bajo-piso={malo === null ? 'false' : 'true'}>
      <div class="text-detalle font-bold text-tinta-suave">{gananciaVisible(barato.margenCentavos).verbo} en el escalón más barato</div>
      <div class="num text-precio font-black tracking-[-0.03em]">{gananciaVisible(barato.margenCentavos).importe} por unidad</div>
    </div>
    <div class="shrink-0 overflow-hidden rounded-control border border-linea text-control" role="table" aria-label="Escalón por escalón">
      <div role="row" class="sobre-azul flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white">
        <span role="columnheader" class="min-w-0 flex-1">Llevando</span>
        <span role="columnheader" class="w-32.5 shrink-0 text-right">Ganás por unidad</span>
        <span role="columnheader" class="w-47.5 shrink-0 text-right">Para ganar lo mismo vendé</span>
      </div>
      {#each [{ rotulo: '1', ganas: base, veces: '—' }, ...escalones.map((e, i) => ({ rotulo: rotuloEscalon(e.cantidadDesde, i === escalones.length - 1), ganas: e.margenCentavos, veces: textoVeces(e.vecesDecimas) }))] as f (f.rotulo)}
        <div role="row" class="flex min-h-8 items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0" data-testid="sim-escalon">
          <span role="cell" class="min-w-0 flex-1">{f.rotulo}</span>
          <span role="cell" class="num w-32.5 shrink-0 text-right font-bold {f.ganas < 0 ? 'text-error' : ''}">{formatearPantalla(f.ganas)}</span>
          <span role="cell" class="num w-47.5 shrink-0 text-right">{f.veces}</span>
        </div>
      {/each}
    </div>
    <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea">
      <div class={FILA}><dt>Venías vendiendo</dt><dd class="num m-0 font-bold" data-testid="sim-ritmo">{ritmo === null ? '—' : `${corta(ritmo.vendiaPorDia)} u. por día`}</dd></div>
    </dl>
    {#if terminada}
      <!-- Ya no hay nada que decidir. -->
    {:else if malo !== null}
      <Aviso
        tipo="error"
        titulo="El escalón de {malo.cantidadDesde} no conviene."
        texto={malo.margenCentavos < 0 ? `Con ese precio perdés ${formatearPantalla(-malo.margenCentavos)} por unidad.` : vecesDeMalo !== null ? `Tendrías que vender ${vecesDeMalo}.` : 'Queda menos que tu margen mínimo.'}
        testid="sim-alerta"
        class="shrink-0"
      />
    {:else if vendido !== null && vendido.ganadoCentavos >= vendido.sinOfertaCentavos}
      <Aviso tipo="listo" titulo="Conviene." texto="Vendés {textoCantidadCorta(vendido.porDia)} por día." testid="sim-conviene" class="shrink-0" />
    {:else if vendido !== null}
      <Aviso tipo="atencion" titulo="No conviene." texto="Con la oferta ganaste menos que sin ella." testid="sim-no-conviene" class="shrink-0" />
    {/if}
    {#if evaluacion.costoEstimado}<p class="m-0 text-detalle text-tinta-suave">Con el costo estimado.</p>{/if}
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
