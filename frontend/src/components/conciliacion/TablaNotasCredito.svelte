<script lang="ts">
  // Pestaña «Notas de Crédito» (dibujo Almacén ConciliacionNC): las NC del mes con la factura que anulan.
  import type { NotaCreditoMes } from '../../lib/conciliacionApi'
  import { cuitConGuiones, diaCorto, textoNC } from '../../lib/conciliacionVista'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  let { filas }: { filas: readonly NotaCreditoMes[] } = $props()

  const COLUMNAS = 'grid-cols-[3.5em_7.75em_10.625em_minmax(0,1fr)_7.5em]'
  const ENCABEZADOS = [{ texto: 'Fecha' }, { texto: 'CUIT' }, { texto: 'Número' }, { texto: 'Factura' }, { texto: 'Monto', alinear: 'derecha' as const }]
</script>

<TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Notas de Crédito" vacia={filas.length === 0} testid="tabla-nc">
  {#snippet vacio()}
    <EstadoVacio icono="check" texto="No hubo Notas de Crédito en el mes." testid="nc-vacio" />
  {/snippet}
  {#each filas as n (n.comprobanteId)}
    <FilaGestion columnas={COLUMNAS} testid="fila-nc">
      <span role="cell" class="celda-gestion tabular-nums">{diaCorto(n.fechaComprobante)}</span>
      <span role="cell" class="celda-gestion text-[0.90625em] tabular-nums">{cuitConGuiones(n.cuit)}</span>
      <span role="cell" class="celda-gestion tabular-nums">{n.numero}</span>
      <span role="cell" class="celda-gestion tabular-nums">{n.facturaAsociada}</span>
      <span role="cell" class="celda-gestion text-right tabular-nums">{textoNC(n.montoCentavos)}</span>
    </FilaGestion>
  {/each}
</TablaGestion>
