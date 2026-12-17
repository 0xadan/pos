<script lang="ts">
  // Pestaña «Devoluciones» (dibujos Almacén ConciliacionDevoluciones y ConciliacionNCEnTramite): cada devolución con el
  // estado de su Nota de Crédito, que calcula el backend (con CAE, en trámite o trabada).
  import type { DevolucionMes } from '../../lib/conciliacionApi'
  import { cuitConGuiones, estadoDevolucion, fechaHoraBA } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { numeroVenta } from '../../lib/ventasLista'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  let { filas }: { filas: readonly DevolucionMes[] } = $props()

  const COLUMNAS = 'grid-cols-[6.5em_4.375em_7.75em_6.25em_8.125em_minmax(0,1fr)]'
  const ENCABEZADOS = [
    { texto: 'Fecha' },
    { texto: 'Venta' },
    { texto: 'CUIT' },
    { texto: 'Monto', alinear: 'derecha' as const },
    { texto: 'A medio digital', alinear: 'derecha' as const },
    { texto: '' },
  ]
</script>

<TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Devoluciones" vacia={filas.length === 0} testid="tabla-devoluciones">
  {#snippet vacio()}
    <EstadoVacio icono="check" texto="No hubo devoluciones en el mes." testid="devoluciones-vacio" />
  {/snippet}
  {#each filas as d (d.id)}
    {@const e = estadoDevolucion(d)}
    <FilaGestion columnas={COLUMNAS} testid="fila-devolucion">
      <span role="cell" class="celda-gestion tabular-nums">{fechaHoraBA(d.fechaHora)}</span>
      <span role="cell" class="celda-gestion tabular-nums">{d.ventaNumero === null ? '—' : numeroVenta(d.ventaNumero)}</span>
      <span role="cell" class="celda-gestion text-[0.90625em] tabular-nums">{cuitConGuiones(d.cuit)}</span>
      <span role="cell" class="celda-gestion text-right tabular-nums">{formatearPantalla(d.montoCentavos)}</span>
      <span role="cell" class="celda-gestion text-right tabular-nums">{formatearPantalla(d.digitalDevueltoCentavos)}</span>
      <span role="cell" class="flex min-w-0"><Insignia tono={e.tono} texto={e.texto} testid="dev-estado" /></span>
    </FilaGestion>
  {/each}
</TablaGestion>
