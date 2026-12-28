<script lang="ts">
  // «Qué se paga, de lo más viejo a lo más nuevo» (L-Cobrar-efectivo; T-NUE-41): las deudas abiertas que trae
  // cobro-previa y, con más de un cargo o pagando de más, el resumen «Debe ahora · Paga · Va a deber» («Queda a
  // favor»). Con un solo cargo la tabla ya lo dice todo (propuesta 0160-8). Sin la previa, «—».
  import type { PreviaCobroCC } from '../../lib/clientesApi'
  import { diaMes } from '../../lib/clientesVista'
  import { formatearPantalla, formatearRestado } from '../../lib/dinero'
  import { numeroVentaCorto } from '../../lib/ventasLista'

  interface Props {
    previa: PreviaCobroCC | null
    deudaCentavos: number
    montoCentavos: number | null
  }
  const { previa, deudaCentavos, montoCentavos }: Props = $props()

  const paga = $derived(montoCentavos !== null && montoCentavos > 0 ? montoCentavos : null)
  const aFavor = $derived(paga !== null && paga > deudaCentavos ? paga - deudaCentavos : 0)

  const conResumen = $derived(previa?.filas.length !== 1 || aFavor > 0)

  function compra(f: PreviaCobroCC['filas'][number]): string {
    const que =
      f.ventaNumeroTicket !== null
        ? `${f.tipo === 'AJUSTE' ? 'ajuste · ' : ''}venta ${numeroVentaCorto(f.ventaNumeroTicket)}`
        : f.tipo === 'SALDO_INICIAL'
          ? 'deuda inicial'
          : f.tipo === 'AJUSTE'
            ? 'ajuste'
            : 'compra'
    return `${diaMes(f.fechaHora)} · ${que}`
  }
</script>

<section class="flex min-w-0 flex-col gap-2" aria-label="Qué se paga">
  <h3 class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">Qué se paga, de lo más viejo a lo más nuevo</h3>
  <div role="table" aria-label="Qué se paga" class="max-h-44 shrink-0 overflow-y-auto rounded-control border border-linea text-control" data-testid="cc-que-se-paga">
    <div role="row" class="sobre-azul sticky top-0 flex h-6.5 items-center gap-2 bg-azul px-3 text-minimo font-bold text-white">
      <span role="columnheader" class="min-w-0 flex-1">Compra</span>
      <span role="columnheader" class="w-17 shrink-0 text-right">Debía</span>
      <span role="columnheader" class="w-17 shrink-0 text-right">Se paga</span>
      <span role="columnheader" class="w-15 shrink-0 text-right">Queda</span>
    </div>
    {#each previa?.filas ?? [] as f (f.movimientoId)}
      <div role="row" class="flex h-8.5 items-center gap-2 border-b border-linea-renglon px-3 last:border-b-0" data-testid="cc-fila-previa">
        <span role="cell" class="min-w-0 flex-1 truncate">{compra(f)}</span>
        <span role="cell" class="w-17 shrink-0 text-right">{formatearPantalla(f.debiaCentavos)}</span>
        <span role="cell" class="w-17 shrink-0 text-right">{f.pagaCentavos > 0 ? formatearPantalla(f.pagaCentavos) : '—'}</span>
        <span role="cell" class="w-15 shrink-0 text-right">{formatearPantalla(f.quedaCentavos)}</span>
      </div>
    {:else}
      <p class="m-0 px-3 py-2 text-tinta-suave">—</p>
    {/each}
  </div>
  {#if conResumen}
    <dl class="m-0 shrink-0 rounded-control border border-linea text-control">
      <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5">
        <dt class="flex-1">Debe ahora</dt>
        <dd class="m-0 font-bold" data-testid="cc-cliente-debe">{formatearPantalla(deudaCentavos)}</dd>
      </div>
      <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5">
        <dt class="flex-1">Paga</dt>
        <dd class="m-0 font-bold">{paga === null ? '—' : formatearRestado(paga)}</dd>
      </div>
      <div class="flex min-h-8 items-center gap-2 px-2.5 font-bold">
        <dt class="flex-1">{aFavor > 0 ? 'Queda a favor' : 'Va a deber'}</dt>
        <dd class="m-0 text-panel font-black" data-testid="cc-va-a-deber">{paga === null ? '—' : formatearPantalla(aFavor > 0 ? aFavor : deudaCentavos - paga)}</dd>
      </div>
    </dl>
  {/if}
</section>
