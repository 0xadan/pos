<script lang="ts">
  // «¿Conviene?» de una oferta por categoría (láminas P-Oferta-categoria-*; RN-31, T-NUE-159): cuántos participan, los
  // que menos dejan, el que más deja y la comisión. Solo muestra lo que calculó el backend.
  import { formatearPantalla } from '../../lib/dinero'
  import type { Participantes } from '../../lib/ofertasApi'
  import { textoGanasEscalon, textoMargenPb } from '../../lib/ofertasVista'
  import { renglonesComision } from '../../lib/participantesOferta'
  import { gananciaVisible } from '../../lib/precioProducto'
  import Panel from '../base/Panel.svelte'

  interface Props {
    participantes: Participantes | null
    descuentoPb: number
    /** Por qué no hay nada que mostrar; en lugar de la cuenta. */
    motivo: string | null
  }
  let { participantes, descuentoPb, motivo }: Props = $props()

  const menos = $derived(participantes?.menosDejan[0] ?? null)
  const comision = $derived(participantes === null ? [] : renglonesComision(participantes))
  const mas = $derived(participantes?.masDeja ?? null)

  const FILA = 'flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-2.5 text-control last:border-b-0'
</script>

<Panel titulo="¿Conviene?" class="shrink-0" testid="simulador">
  {#if motivo !== null || participantes === null || menos === null}
    <p class="m-0 text-control text-tinta-suave" data-testid="sim-vacio">{motivo ?? 'Calculando…'}</p>
  {:else}
    {@const ganancia = gananciaVisible(menos.margenCentavos ?? 0)}
    <div class="rounded-control border border-linea px-3 py-2" data-testid="sim-margen">
      <div class="text-detalle font-bold text-tinta-suave">El que menos deja: {menos.nombre}</div>
      <div class="num text-precio font-black tracking-[-0.03em]">{ganancia.importe} por {menos.porKilo ? 'kilo' : 'unidad'}</div>
    </div>
    <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea">
      <div class={FILA} data-testid="sim-participan">
        <dt>Participan</dt>
        <dd class="num m-0 font-bold">{participantes.participan} de {participantes.total} productos</dd>
      </div>
      {#if mas !== null && mas.margenCentavos !== null}
        <div class={FILA}>
          <dt class="min-w-0 truncate" title={mas.nombre}>El que más deja: {mas.nombre}</dt>
          <dd class="num m-0 shrink-0 font-bold">{textoGanasEscalon(mas.margenCentavos, mas.margenPb)}</dd>
        </div>
      {/if}
      {#each comision as r, i (r.rotulo)}
        <div class={FILA} data-testid={i === 0 ? 'sim-comision' : undefined}>
          <dt class="min-w-0">{r.rotulo}</dt>
          <dd class="num m-0 shrink-0 font-bold">{r.valor}</dd>
        </div>
      {/each}
    </dl>
    <div class="shrink-0 overflow-hidden rounded-control border border-linea text-control" role="table" aria-label="Los que menos dejan">
      <div role="row" class="sobre-azul flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white">
        <span role="columnheader" class="min-w-0 flex-1 truncate">Los {participantes.menosDejan.length} que menos dejan</span>
        <span role="columnheader" class="w-17.5 shrink-0 text-right">Precio</span>
        <span role="columnheader" class="w-21.5 shrink-0 text-right whitespace-nowrap">Con el {textoMargenPb(descuentoPb)}</span>
        <span role="columnheader" class="w-28 shrink-0 text-right">Ganás</span>
      </div>
      {#each participantes.menosDejan as p (p.productoId)}
        <div role="row" class="flex min-h-7.5 items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0">
          <span role="cell" class="min-w-0 flex-1 truncate" title={p.nombre}>{p.nombre}</span>
          <span role="cell" class="num w-17.5 shrink-0 text-right">{formatearPantalla(p.precioCentavos)}</span>
          <span role="cell" class="num w-21.5 shrink-0 text-right font-bold">{formatearPantalla(p.precioOfertaCentavos)}</span>
          <span role="cell" class="num w-28 shrink-0 text-right whitespace-nowrap">{p.margenCentavos === null ? '—' : textoGanasEscalon(p.margenCentavos, p.margenPb)}</span>
        </div>
      {/each}
    </div>
  {/if}
</Panel>
