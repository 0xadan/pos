<script lang="ts">
  // Simulador de la ficha de oferta (T-PC5-01 tanda 2; lienzos OfertaCantidad, OfertaPrecioAlerta, OfertaBajoPiso;
  // RF-85 b, RN-25, CP-58). Muestra solo lo que calcula el backend (`/simular` o la evaluación guardada): sin datos o con
  // un 400, «—». Con `cumple_piso` falso la tarjeta pasa a ámbar; con el 409 `bajo_piso` va arriba la caja roja con el
  // mensaje tal cual y «Guardar igual · PIN».
  import type { Snippet } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import type { EvaluacionOferta, TipoOferta } from '../../lib/ofertasApi'
  import { filasSimulador, textoMargenPb } from '../../lib/ofertasVista'

  interface Props {
    evaluacion: EvaluacionOferta | null
    tipo: TipoOferta
    /** Mensaje del 409 `bajo_piso`; null si no hay. */
    mensajeBajoPiso: string | null
    puedeForzar: boolean
    ocupado: boolean
    onGuardarIgual: () => void
    /** «Cómo le fue» (oferta activa o terminada): va debajo, separado por una línea. */
    pie?: Snippet
    /** «Tu margen mínimo» al pie (lienzo 00f4): el campo de la ficha, en %. */
    margenMinimo?: string
    errorMargen?: string | null
    margenCongelado?: boolean
  }
  let { evaluacion, tipo, mensajeBajoPiso, puedeForzar, ocupado, onGuardarIgual, pie, margenMinimo = $bindable(''), errorMargen = null, margenCongelado = false }: Props = $props()

  const bajoPiso = $derived(evaluacion !== null && !evaluacion.cumplePiso)
  const sim = $derived(evaluacion === null ? null : filasSimulador(evaluacion, tipo))
  const valor = (i: number): string => sim?.filas[i]?.valor ?? '—'
  /** Lo más bajo (o el descuento más grande) que aguanta: lo que dice el simulador, sin pedir nada nuevo. */
  const seguro = $derived(valor(5))
  const minimoTexto = $derived(margenMinimo.trim() !== '' ? `${margenMinimo.trim()} %` : 'tu margen')
  const masVentas = $derived(evaluacion?.ventasExtraCada100 ?? null)
  /** La oferta no baja el precio: lo que se gana es igual a lo que se ganaba sin ella. */
  const sinBaja = $derived(evaluacion !== null && (evaluacion.precioOfertaCentavos >= evaluacion.precioNormalCentavos || evaluacion.margenCentavos === evaluacion.margenSinOfertaCentavos))
  /** «por unidad» solo donde la oferta es de una unidad (un combo es «por combo»; en los demás tipos no se aclara). */
  const porUnidad = $derived(tipo === 'PRECIO' ? 'por unidad' : tipo === 'COMBO' ? 'por combo' : '')
</script>

<aside class="flex flex-col gap-[0.5em] rounded-[0.75em] border border-borde bg-suave p-[0.75em] leading-[normal]" data-testid="simulador" aria-label="¿Conviene?">
  <div class="etiqueta-campo !mb-0 uppercase">¿Conviene?</div>

  {#if mensajeBajoPiso !== null}
    <div class="flex flex-col gap-[0.625em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo p-[0.75em] text-[0.9375em] leading-[1.3333] text-aviso-texto" data-testid="sim-bajo-piso" role="alert">
      <span>{mensajeBajoPiso}</span>
      {#if puedeForzar}
        <button type="button" class="boton-fila w-full gap-[0.375em] border-current font-bold text-aviso-texto" disabled={ocupado} data-testid="sim-guardar-igual" aria-label="Guardar igual · PIN" onclick={onGuardarIgual}>
          <svg class="size-[1.125em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 11h12v9H6zM8 11V8a4 4 0 0 1 8 0v3" /></svg>Guardar igual
        </button>
      {/if}
    </div>
  {/if}

  {#if evaluacion === null}
    <p class="m-0 text-[0.9375em] leading-[1.35] text-tinta-2" data-testid="sim-vacio">Agregá un producto y un precio para ver cuánto ganás.</p>
  {:else}
    <div class="flex flex-col gap-[0.125em]">
      {#if sinBaja}
        <p class="m-0 px-[0.5em] py-[0.25em] font-semibold" data-testid="sim-sin-baja">Esta oferta no baja el precio.</p>
      {:else}
        <div class="flex flex-wrap items-baseline gap-x-[0.375em] rounded-[0.5em] px-[0.5em] py-[0.25em] {bajoPiso ? 'bg-aviso-fondo text-aviso-texto' : 'text-tinta'}" data-testid="sim-margen" data-bajo-piso={bajoPiso ? 'true' : 'false'}>
          <span class="text-[0.9375em] font-semibold">Ganás</span>
          <b class="text-[1.25em] tabular-nums">{formatearPantalla(evaluacion.margenCentavos)}</b>
          {#if porUnidad}<span class="text-[0.9375em] font-semibold">{porUnidad}</span>{/if}
          <span class="font-bold tabular-nums" data-testid="sim-margen-pct">({textoMargenPb(evaluacion.margenPb)})</span>
        </div>
      {/if}
      {#if bajoPiso}
        <p class="m-0 px-[0.5em] text-[0.875em] font-bold text-aviso-texto" data-testid="sim-alerta" role="status"><span aria-hidden="true">⚠ </span>Menos que tu mínimo de {minimoTexto}</p>
      {/if}
      {#if !sinBaja}
        <p class="m-0 px-[0.5em] py-[0.125em] text-[0.9375em] text-tinta-2">Sin oferta ganabas <b class="text-tinta tabular-nums" data-testid="sim-margen-sin-oferta">{valor(3)}</b></p>
      {/if}
    </div>

    <div class="border-t border-borde pt-[0.5em] text-[0.875em] leading-[1.4] text-tinta-2">
      <span>Normal <b class="text-tinta tabular-nums" data-testid="sim-precio-normal">{valor(0)}</b> · {evaluacion.costoEstimado ? 'Costo estimado' : 'Costo'} <b class="text-tinta tabular-nums" data-testid="sim-costo" data-estimado={evaluacion.costoEstimado ? 'true' : 'false'}>{valor(2)}</b></span>
      {#if seguro !== '—' && bajoPiso}
        <p class="m-0 mt-[0.25em]" data-testid="sim-seguro-linea">{tipo === 'CRUZADA' ? 'No des más de' : 'No bajes de'} <b class="text-tinta tabular-nums" data-testid="sim-seguro">{seguro}</b> {tipo === 'CRUZADA' ? 'de descuento' : ''} para ganar tu {minimoTexto}</p>
      {/if}
    </div>

    {#if masVentas !== null && masVentas > 0}
      <p class="m-0 text-[0.875em] leading-[1.3571] text-tinta-2" data-testid="sim-ventas-extra">Para ganar lo mismo que sin oferta, tenés que vender <b class="text-tinta">{masVentas} % más</b>.</p>
    {/if}
  {/if}

  <label class="flex items-center justify-between gap-[0.5em] text-[0.875em] text-tinta-2" for="oferta-margen-minimo">
    Tu margen mínimo
    <span class="campo-gestion buscador-gestion flex !h-[2.75em] !w-[5.5em] flex-none items-center !px-[0.5em] {margenCongelado ? 'bg-superficie-2 text-tinta-3' : ''}">
      <input id="oferta-margen-minimo" data-testid="oferta-margen-minimo" class="sin-aro num min-w-0 flex-1 border-0 bg-transparent p-0 text-right outline-none" type="text" inputmode="decimal" autocomplete="off" bind:value={margenMinimo} disabled={margenCongelado} aria-invalid={errorMargen ? 'true' : undefined} />
      <span aria-hidden="true" class="num pl-[0.25em]">%</span>
    </span>
  </label>
  {#if errorMargen}<p class="m-0 text-[0.875em] font-semibold text-error" data-testid="oferta-margen-minimo-error">{errorMargen}</p>{/if}

  {#if pie}
    <div class="border-t border-borde pt-[0.75em]">{@render pie()}</div>
  {/if}
</aside>
