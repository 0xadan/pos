<script lang="ts">
  // «¿Conviene?» de la ficha de oferta (lámina P-Oferta; RF-85 b, RN-25, CP-58; T-PC5-01, T-CERO-05). Muestra solo lo que
  // calcula el backend (`/simular` o la evaluación guardada): sin datos o con un 400, el texto de ayuda.
  import { formatearPantalla } from '../../lib/dinero'
  import type { EvaluacionOferta, TipoOferta } from '../../lib/ofertasApi'
  import { filasSimulador, textoMargenPb } from '../../lib/ofertasVista'
  import Aviso from '../base/Aviso.svelte'
  import Panel from '../base/Panel.svelte'

  interface Props {
    evaluacion: EvaluacionOferta | null
    tipo: TipoOferta
  }
  let { evaluacion, tipo }: Props = $props()

  const bajoPiso = $derived(evaluacion !== null && !evaluacion.cumplePiso)
  const sim = $derived(evaluacion === null ? null : filasSimulador(evaluacion, tipo))
  const valor = (i: number): string => sim?.filas[i]?.valor ?? '—'
  const seguro = $derived(valor(5))
  /** La oferta no baja el precio: lo que se gana es igual a lo que se ganaba sin ella. */
  const sinBaja = $derived(evaluacion !== null && (evaluacion.precioOfertaCentavos >= evaluacion.precioNormalCentavos || evaluacion.margenCentavos === evaluacion.margenSinOfertaCentavos))
  const porCada = $derived(tipo === 'PRECIO' ? ' por unidad' : tipo === 'COMBO' ? ' por combo' : tipo === 'CANTIDAD' ? ' por lote' : '')
  /** «1,9»: cuántas veces más hay que vender para ganar lo mismo (el backend da las ventas extra cada 100). */
  const veces = $derived.by(() => {
    const x = evaluacion?.ventasExtraCada100 ?? null
    if (x === null || x <= 0) return null
    const d = Math.round((100 + x) / 10)
    return `${Math.floor(d / 10)},${d % 10}`
  })

  const FILA = 'flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-2.5 text-control last:border-b-0'
</script>

<Panel titulo="¿Conviene?" class="shrink-0" testid="simulador">
  {#if evaluacion === null}
    <p class="m-0 text-control text-tinta-suave" data-testid="sim-vacio">Agregá un producto y un precio para ver cuánto ganás.</p>
  {:else}
    <div class="rounded-control border border-linea px-3 py-2" data-testid="sim-margen" data-bajo-piso={bajoPiso ? 'true' : 'false'}>
      <div class="text-detalle font-bold text-tinta-suave">Ganás con la oferta</div>
      <div class="num text-precio font-black tracking-[-0.03em] {bajoPiso ? 'text-error' : ''}">{formatearPantalla(evaluacion.margenCentavos)}<span class="text-pantalla">{porCada}</span></div>
    </div>
    <dl class="m-0 overflow-hidden rounded-control border border-linea">
      {#if !sinBaja}
        <div class={FILA}><dt>Ganás sin la oferta</dt><dd class="num m-0 font-bold" data-testid="sim-margen-sin-oferta">{valor(3)}{porCada}</dd></div>
      {/if}
      {#if veces !== null}
        <div class={FILA}><dt>Para ganar lo mismo tenés que vender</dt><dd class="num m-0 font-bold" data-testid="sim-ventas-extra">{veces} veces más</dd></div>
      {/if}
      <div class={FILA}><dt>Margen sobre el costo</dt><dd class="num m-0 font-bold" data-testid="sim-margen-pct">{textoMargenPb(evaluacion.margenPb)}</dd></div>
      <div class={FILA}><dt>Precio normal</dt><dd class="num m-0 font-bold" data-testid="sim-precio-normal">{valor(0)}</dd></div>
      <div class={FILA}>
        <dt>{evaluacion.costoEstimado ? 'Costo estimado' : 'Costo'}</dt>
        <dd class="num m-0 font-bold" data-testid="sim-costo" data-estimado={evaluacion.costoEstimado ? 'true' : 'false'}>{valor(2)}</dd>
      </div>
    </dl>
    {#if bajoPiso}
      <Aviso tipo="error" titulo="No conviene." testid="sim-alerta">
        <span class="text-tinta-suave">Queda menos que tu margen mínimo.</span>
        {#if seguro !== '—'}
          <span class="text-tinta-suave" data-testid="sim-seguro-linea">{tipo === 'CRUZADA' ? 'No des más de' : 'No bajes de'} <b class="num text-tinta" data-testid="sim-seguro">{seguro}</b>{tipo === 'CRUZADA' ? ' de descuento' : ''}.</span>
        {/if}
      </Aviso>
    {:else if sinBaja}
      <Aviso tipo="atencion" titulo="Esta oferta no baja el precio." testid="sim-sin-baja" />
    {/if}
  {/if}
</Panel>
