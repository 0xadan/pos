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
    /** Pestañas de la ficha: reemplazan el rótulo «Simulador». */
    cabecera?: Snippet
  }
  let { evaluacion, tipo, mensajeBajoPiso, puedeForzar, ocupado, onGuardarIgual, cabecera }: Props = $props()

  const IDS = ['sim-precio-normal', 'sim-con-oferta', 'sim-costo', 'sim-margen-sin-oferta', 'sim-margen-minimo', 'sim-seguro']
  const bajoPiso = $derived(evaluacion !== null && !evaluacion.cumplePiso)
  const sim = $derived(evaluacion === null ? null : filasSimulador(evaluacion, tipo))
  const filasVacias = $derived(['Precio normal', 'Con la oferta', 'Costo real', 'Margen sin oferta', 'Margen mínimo', tipo === 'CRUZADA' ? 'Descuento máximo seguro' : 'Precio mínimo seguro'])
  const filas = $derived(sim === null ? filasVacias.map((rotulo) => ({ rotulo, valor: '—' })) : sim.filas)
</script>

<aside class="flex min-h-0 flex-col gap-[0.875em] overflow-y-auto rounded-[0.75em] border border-borde bg-superficie p-[1.25em] leading-[normal]" data-testid="simulador" aria-label="Simulador">
  {#if cabecera}
    {@render cabecera()}
  {:else}
    <div class="etiqueta-campo !mb-0">Simulador</div>
  {/if}

  {#if mensajeBajoPiso !== null}
    <div class="flex flex-col gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo p-[1em] text-error-texto" data-testid="sim-bajo-piso" role="alert">
      <b class="text-[0.9375em] font-bold">{mensajeBajoPiso}</b>
      {#if puedeForzar}
        <button
          type="button"
          class="boton-fila w-full border-current font-bold text-error-texto"
          disabled={ocupado}
          data-testid="sim-guardar-igual"
          onclick={onGuardarIgual}>Guardar igual · PIN</button
        >
      {/if}
    </div>
  {/if}

  <div class="flex flex-col gap-[0.25em] rounded-[0.75em] px-[1.125em] py-[0.875em] {bajoPiso ? 'bg-aviso-fondo text-aviso-texto' : 'bg-suave'}" data-testid="sim-margen" data-bajo-piso={bajoPiso ? 'true' : 'false'}>
    <div class="flex justify-between gap-[0.5em] text-[0.875em]">
      <span class="opacity-85">Margen con la oferta</span>
      {#if bajoPiso}<b data-testid="sim-alerta">! Bajo el piso</b>{/if}
    </div>
    <div class="flex items-baseline justify-between gap-[0.5em]">
      <span class="text-[1.75em] leading-[1.2] font-extrabold tabular-nums">{evaluacion === null ? '—' : formatearPantalla(evaluacion.margenCentavos)}</span>
      <span class="text-[1.125em] font-bold tabular-nums" data-testid="sim-margen-pct">{evaluacion === null ? '—' : textoMargenPb(evaluacion.margenPb)}</span>
    </div>
  </div>

  <div class="flex flex-col">
    {#each filas as f, i (i)}
      <div class="flex items-center justify-between border-b border-superficie-2 py-[0.6em] text-[0.9375em]">
        <span class="text-tinta-2">{f.rotulo}</span>
        <b class="tabular-nums" data-testid={IDS[i]} data-estimado={i === 2 ? (evaluacion?.costoEstimado ? 'true' : 'false') : undefined}>{f.valor}</b>
      </div>
    {/each}
  </div>

  {#if sim?.pie}
    <div class="rounded-[0.75em] bg-suave p-[0.875em] text-[0.875em]" data-testid="sim-ventas-extra">
      <div class="text-tinta-2">Para ganar lo mismo</div>
      <b class="text-[1.0714em]">{sim.pie.replace('Para ganar lo mismo: ', '')}</b>
    </div>
  {/if}
</aside>
