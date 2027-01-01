<script lang="ts">
  // «¿Conviene?» de una oferta por monto (láminas P-Oferta-monto-*; RF-14, T-NUE-160): lo que dejaría el último ticket
  // que llegó al importe. Solo muestra lo que calculó el backend.
  import { formatearConMenos, formatearPantalla } from '../../lib/dinero'
  import { descripcionEjemplo, renglonesEjemplo, textoMotivoEjemplo, textoSinEjemplo, tituloEjemplo } from '../../lib/ofertaMonto'
  import type { EjemploMonto, Participantes } from '../../lib/ofertasApi'
  import { textoMargenPb } from '../../lib/ofertasVista'
  import Panel from '../base/Panel.svelte'

  interface Props {
    participantes: Participantes | null
    ejemplo: EjemploMonto | null
    descuentoPb: number
    montoCentavos: number
    /** Por qué no hay nada que mostrar; en lugar de la cuenta. */
    motivo: string | null
  }
  let { participantes, ejemplo, descuentoPb, montoCentavos, motivo }: Props = $props()

  const renglones = $derived(ejemplo === null || participantes === null ? [] : renglonesEjemplo(ejemplo, participantes.comision, descuentoPb))
</script>

<Panel titulo="¿Conviene?" class="shrink-0" testid="simulador">
  {#if motivo !== null || participantes === null}
    <p class="m-0 text-control text-tinta-suave" data-testid="sim-vacio">{motivo ?? 'Calculando…'}</p>
  {:else if ejemplo === null}
    <p class="m-0 text-control text-tinta-suave" data-testid="sim-ejemplo">{textoSinEjemplo(montoCentavos)}</p>
  {:else}
    <div class="flex flex-col gap-2.5" data-testid="sim-ejemplo">
      <div class="rounded-control border border-linea px-3 py-2" data-testid="sim-margen">
        <div class="text-detalle font-bold text-tinta-suave">{tituloEjemplo(ejemplo)}</div>
        <div class="num text-precio font-black tracking-[-0.03em]">{formatearConMenos(ejemplo.ganaCentavos)}</div>
      </div>
      <div class="shrink-0 overflow-hidden rounded-control border border-linea text-control" role="table" aria-label="Ticket de ejemplo">
        <div role="row" class="sobre-azul flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white">
          <span role="columnheader" class="min-w-0 flex-1 truncate">Producto</span>
          <span role="columnheader" class="w-17.5 shrink-0 text-right">Importe</span>
          <span role="columnheader" class="w-33.5 shrink-0 text-right">{textoMargenPb(descuentoPb)}</span>
          <span role="columnheader" class="w-20 shrink-0 text-right">Ganás</span>
        </div>
        {#each ejemplo.lineas as l, i (i)}
          <div role="row" class="flex min-h-7 items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0">
            <span role="cell" class="min-w-0 flex-1 truncate" title={descripcionEjemplo(l)}>{descripcionEjemplo(l)}</span>
            <span role="cell" class="num w-17.5 shrink-0 text-right">{formatearPantalla(l.importeCentavos)}</span>
            {#if l.motivo === null}
              <span role="cell" class="num w-33.5 shrink-0 text-right">{formatearConMenos(-l.descuentoCentavos)}</span>
            {:else}
              <span role="cell" class="w-33.5 shrink-0 text-right text-detalle whitespace-nowrap text-tinta-suave">{textoMotivoEjemplo(l.motivo)}</span>
            {/if}
            <span role="cell" class="num w-20 shrink-0 text-right font-bold">{formatearConMenos(l.ganaCentavos)}</span>
          </div>
        {/each}
      </div>
      <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea">
        {#each renglones as r (r.rotulo)}
          <div class="flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-2.5 text-control last:border-b-0">
            <dt class="min-w-0">{r.rotulo}</dt>
            <dd class="num m-0 shrink-0 font-bold">{r.valor}</dd>
          </div>
        {/each}
      </dl>
    </div>
  {/if}
</Panel>
