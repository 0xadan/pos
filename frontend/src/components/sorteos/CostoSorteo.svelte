<script lang="ts">
  // «¿Cuánto te cuesta?» (RF-100; láminas P-Sorteo-nuevo, -en-marcha y -nuevo-sin-margen). Solo el Dueño. El costo, el
  // margen y las ventas de más los calcula el backend.
  import { bloqueCosto } from '../../lib/sorteosVista'
  import Panel from '../base/Panel.svelte'
  import TarjetaNumero from '../base/TarjetaNumero.svelte'
  import Renglones from './Renglones.svelte'

  interface Props {
    /** null: sin premio todavía. */
    costoCentavos: number | null
    margenPb: number | null
    ventasDeMasCentavos: number | null
  }
  let { costoCentavos, margenPb, ventasDeMasCentavos }: Props = $props()

  const bloque = $derived(costoCentavos === null ? null : bloqueCosto({ costoCentavos, margenPb, ventasDeMasCentavos }))
  const filas = $derived(
    bloque === null
      ? []
      : [
          ...(bloque.margen === null ? [] : [{ rotulo: 'De cada $100 que vendiste este mes te quedaron, ya sin comisiones', valor: bloque.margen }]),
          ...(bloque.calculable ? [{ rotulo: 'Se paga con', valor: bloque.sePagaCon }] : []),
        ],
  )
</script>

<Panel titulo="¿Cuánto te cuesta?" class="shrink-0" testid="sorteo-costo">
  <TarjetaNumero rotulo="El premio te cuesta" valor={bloque?.premio ?? '—'} tamano="precio" />
  {#if filas.length > 0}<Renglones {filas} />{/if}
  {#if bloque !== null && !bloque.calculable}
    <div class="flex min-h-7.5 items-center justify-between gap-3 rounded-control border border-linea px-2.5 py-1 text-control">
      <span>Se paga con</span><span class="text-right text-tinta-suave">{bloque.sePagaCon}</span>
    </div>
  {/if}
</Panel>
